// @anchors
//   code: CLAPC
//   ref: DSKIX

package disk

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

// Removal is one place the clearing would remove: an idle place of a `cache` or `build` item.
type Removal struct {
	Item       string        `json:"item"`
	Level      string        `json:"level"`
	Regenerate string        `json:"regenerate,omitempty"`
	Path       string        `json:"path"` // as the measure says it, relative to the root
	Abs        string        `json:"-"`
	Bytes      int64         `json:"bytes"`
	Idle       time.Duration `json:"-"`
}

// Kept is a place the clearing leaves, and why.
type Kept struct {
	Path   string
	Reason string
}

// Guard is what the clearing asks of the world before it removes a place: whether a process
// works inside it, and whether git tracks a file under it.
type Guard struct {
	InUse   func(abs string) (bool, string)
	Tracked func(abs string) bool
}

// Plan says what the clearing would remove, least important first — the ruler, then the
// largest —, until `need` bytes are freed (0: every place that may go), and what it keeps and
// why. Only a `cache` or a `build` is ever a candidate; with auto, only the items that allow
// `clear: auto`. A place must lie inside the project or one of its measured worktrees, be idle
// past its item's window, and lie in no worktree holding work that exists nowhere else.
func Plan(s *Snapshot, d *config.DiskWatch, root string, now time.Time, auto bool, need int64) ([]Removal, []Kept) {
	if s == nil || d == nil {
		return nil, nil
	}
	byName := map[string]config.DiskItem{}
	for _, it := range d.Watch {
		byName[it.Name] = it
	}
	var cands []Removal
	var kept []Kept
	for _, it := range s.Items {
		decl, ok := byName[it.Name]
		if !ok || !config.Clearable(decl.DiskLevel()) || (auto && !decl.AutoClear()) {
			continue
		}
		for _, p := range it.Places {
			abs := filepath.Clean(filepath.Join(root, filepath.FromSlash(p.Path)))
			switch {
			case !within(abs, root, s):
				kept = append(kept, Kept{p.Path, "outside the project and its worktrees"})
			case pendingAt(abs, root, s) != "":
				kept = append(kept, Kept{p.Path, "in a worktree with work pending (" + pendingAt(abs, root, s) + ")"})
			case now.Sub(p.Newest) < decl.IdleFor():
				kept = append(kept, Kept{p.Path, "touched within " + Age(decl.IdleFor())})
			default:
				cands = append(cands, Removal{Item: it.Name, Level: decl.DiskLevel(), Regenerate: decl.Regenerate,
					Path: p.Path, Abs: abs, Bytes: p.Bytes, Idle: decl.IdleFor()})
			}
		}
	}
	sort.SliceStable(cands, func(a, b int) bool {
		ra, rb := config.DiskLevelRank(cands[a].Level), config.DiskLevelRank(cands[b].Level)
		if ra != rb {
			return ra < rb
		}
		return cands[a].Bytes > cands[b].Bytes
	})
	if need <= 0 {
		return cands, kept
	}
	var out []Removal
	var freed int64
	for _, c := range cands {
		if freed >= need {
			break
		}
		out = append(out, c)
		freed += c.Bytes
	}
	return out, kept
}

// within says whether a path lies inside the project's root or one of its measured worktrees.
func within(abs, root string, s *Snapshot) bool {
	if inside(abs, root) {
		return true
	}
	for _, w := range s.Worktrees {
		if inside(abs, filepath.Join(root, filepath.FromSlash(w.Path))) {
			return true
		}
	}
	return false
}

// pendingAt is what is pending in the worktree a path lies in, "" when nothing is or it lies in
// none.
func pendingAt(abs, root string, s *Snapshot) string {
	for _, w := range s.Worktrees {
		if len(w.Pending) > 0 && inside(abs, filepath.Join(root, filepath.FromSlash(w.Path))) {
			return strings.Join(w.Pending, ", ")
		}
	}
	return ""
}

// inside says whether p is dir or lies under it.
func inside(p, dir string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// Cleared is one place the clearing removed, as recorded.
type Cleared struct {
	At         time.Time `json:"at"`
	Item       string    `json:"item"`
	Level      string    `json:"level"`
	Path       string    `json:"path"`
	Bytes      int64     `json:"bytes"`
	Regenerate string    `json:"regenerate,omitempty"`
	Auto       bool      `json:"auto,omitempty"`
}

// ClearedFile is where each removal is recorded.
// @no-rule: the path of the removals' record, read by the report
func ClearedFile(root string) string { return filepath.Join(root, ".anchors", "disk-cleared.jsonl") }

// Clear removes the planned places, each confronted again at the moment of removing: still
// there, still idle — measured again, not as the saved measure said —, no process working
// inside it, and no file under it tracked by git. Each removal is recorded; what is left is
// said with why.
func Clear(plan []Removal, root string, now time.Time, auto bool, g Guard) ([]Cleared, []Kept) {
	var done []Cleared
	var kept []Kept
	for _, r := range plan {
		if _, err := os.Lstat(r.Abs); err != nil {
			kept = append(kept, Kept{r.Path, "no longer there"})
			continue
		}
		b, newest := sizeOf(r.Abs)
		if now.Sub(newest) < r.Idle {
			kept = append(kept, Kept{r.Path, "touched since the measure"})
			continue
		}
		if g.InUse != nil {
			if busy, why := g.InUse(r.Abs); busy {
				kept = append(kept, Kept{r.Path, why})
				continue
			}
		}
		tracked := g.Tracked
		if tracked == nil {
			tracked = GitTracks
		}
		if tracked(r.Abs) {
			kept = append(kept, Kept{r.Path, "git tracks a file under it"})
			continue
		}
		if err := os.RemoveAll(r.Abs); err != nil {
			kept = append(kept, Kept{r.Path, "could not be removed: " + err.Error()})
			continue
		}
		c := Cleared{At: now, Item: r.Item, Level: r.Level, Path: r.Path, Bytes: b, Regenerate: r.Regenerate, Auto: auto}
		done = append(done, c)
		_ = record(root, c)
	}
	return done, kept
}

// GitTracks says whether git tracks a file at or under a path; a path git cannot answer for is
// taken as tracked, so nothing it might hold is removed.
func GitTracks(abs string) bool {
	dir := abs
	if info, err := os.Stat(abs); err == nil && !info.IsDir() {
		dir = filepath.Dir(abs)
	}
	out, err := exec.Command("git", "-C", dir, "ls-files", "--", abs).Output()
	if err != nil {
		// Not inside a repository at all is nothing tracked; any other failure is unknown.
		if exec.Command("git", "-C", dir, "rev-parse", "--git-dir").Run() != nil {
			return false
		}
		return true
	}
	return strings.TrimSpace(string(out)) != ""
}

func record(root string, c Cleared) error {
	if err := os.MkdirAll(filepath.Dir(ClearedFile(root)), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(ClearedFile(root), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.Marshal(c)
	_, err = f.Write(append(b, '\n'))
	return err
}

// ReadCleared are the removals recorded after a moment, oldest first.
func ReadCleared(root string, after time.Time) []Cleared {
	f, err := os.Open(ClearedFile(root))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Cleared
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var c Cleared
		if json.Unmarshal(sc.Bytes(), &c) == nil && c.At.After(after) {
			out = append(out, c)
		}
	}
	return out
}

// Forget takes the cleared places out of a measure, so what reads it does not count them again
// before the next measure.
func Forget(s *Snapshot, cleared []Cleared) {
	if s == nil || len(cleared) == 0 {
		return
	}
	gone := map[string]bool{}
	for _, c := range cleared {
		gone[c.Path] = true
	}
	for i := range s.Items {
		it := &s.Items[i]
		var keep []Place
		for _, p := range it.Places {
			if !gone[p.Path] {
				keep = append(keep, p)
				continue
			}
			it.Bytes -= p.Bytes
			it.IdleBytes -= p.Bytes // only an idle place is ever cleared
			if inside(filepath.FromSlash(p.Path), ".") {
				s.Bytes -= p.Bytes
			}
			for j := range s.Worktrees {
				w := &s.Worktrees[j]
				if inside(filepath.Clean(filepath.FromSlash(p.Path)), filepath.Clean(filepath.FromSlash(w.Path))) {
					w.Bytes -= p.Bytes
					if w.Items != nil {
						w.Items[it.Name] -= p.Bytes
					}
				}
			}
		}
		it.Places = keep
		if it.IdleBytes < 0 {
			it.IdleBytes = 0
		}
	}
}
