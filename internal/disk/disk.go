// @anchors
//   code: DSAPD
//   ref: DSKIX

// Package disk measures what a project holds on disk: the free space of its volume, the outputs
// the project declares in `disk.watch`, and its worktrees. Measuring walks every file, which on
// a project with a hundred worktrees takes minutes: the measure is saved, and what reads it
// often — the doctor, the check — reads the saved one. The free space is read live, at no cost.
package disk

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/machine"
)

// Volume is the space of the volume the project lives on.
type Volume struct {
	Free  int64 `json:"free"`
	Total int64 `json:"total"`
}

// Free reads the volume the project lives on.
func Free(root string) (Volume, error) {
	f, t, err := volume(root)
	return Volume{Free: f, Total: t}, err
}

// Place is one path an item lies at: its size and its newest file.
type Place struct {
	Path   string    `json:"path"`
	Bytes  int64     `json:"bytes"`
	Newest time.Time `json:"newest"`
}

// Item is what was measured of one declared output, in the project and in its worktrees.
type Item struct {
	Name       string  `json:"name"`
	Level      string  `json:"level"`
	Regenerate string  `json:"regenerate,omitempty"`
	Max        int64   `json:"max,omitempty"`
	Bytes      int64   `json:"bytes"`
	IdleBytes  int64   `json:"idle_bytes"`
	Places     []Place `json:"places"`
}

// Worktree is one of the project's worktrees, or a folder where the project keeps them.
type Worktree struct {
	Path   string    `json:"path"`
	Branch string    `json:"branch,omitempty"`
	Bytes  int64     `json:"bytes"`
	Newest time.Time `json:"newest"`
	// Git is false for a folder with no repository in it — a copy, an output.
	Git bool `json:"git"`
	// Pending says what in it exists nowhere else: changes not committed, commits not pushed,
	// a merge open. A worktree with something pending is never suggested for removal.
	Pending []string `json:"pending,omitempty"`
	// Items are the bytes of each declared output inside it.
	Items map[string]int64 `json:"items,omitempty"`
}

// Snapshot is one measure of the project.
type Snapshot struct {
	MeasuredAt time.Time  `json:"measured_at"`
	Root       string     `json:"root"`
	Bytes      int64      `json:"bytes"`
	Items      []Item     `json:"items"`
	Worktrees  []Worktree `json:"worktrees"`
}

// File is where the measure is saved, inside the project's own folder.
func File(root string) string { return filepath.Join(root, ".anchors", "disk.json") }

// Save writes the measure.
func Save(root string, s Snapshot) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(File(root)), 0o755); err != nil {
		return err
	}
	tmp := File(root) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, File(root))
}

// Load reads the saved measure; nil when there is none.
func Load(root string) (*Snapshot, error) {
	b, err := os.ReadFile(File(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Measure walks the project and its worktrees and says what each declared output holds.
func Measure(root string, d *config.DiskWatch, now time.Time) Snapshot {
	snap := Snapshot{MeasuredAt: now, Root: root}
	var items []config.DiskItem
	if d != nil {
		items = d.Watch
	}
	byName := map[string]*Item{}
	vol, _ := Free(root)
	machine := machine.This()
	for _, it := range items {
		snap.Items = append(snap.Items, Item{Name: it.Name, Level: it.DiskLevel(), Regenerate: it.Regenerate, Max: it.MaxBytes(machine, vol.Total)})
	}
	for i := range snap.Items {
		byName[snap.Items[i].Name] = &snap.Items[i]
	}
	var wtCfg *config.DiskWorktrees
	if d != nil {
		wtCfg = d.Worktrees
	}
	wts := worktreesOf(root, wtCfg)
	skip := map[string]bool{}
	for _, w := range wts {
		skip[w.Path] = true
	}
	add := func(base string, within map[string]int64) func(string, Place) {
		return func(name string, p Place) {
			it := byName[name]
			it.Bytes += p.Bytes
			for _, src := range items {
				if src.Name == name && now.Sub(p.Newest) >= src.IdleFor() {
					it.IdleBytes += p.Bytes
				}
			}
			if rel, err := filepath.Rel(root, p.Path); err == nil {
				p.Path = filepath.ToSlash(rel)
			}
			it.Places = append(it.Places, p)
			if within != nil {
				within[name] += p.Bytes
			}
		}
	}
	snap.Bytes, _ = walk(root, items, skip, add(root, nil))
	for i := range wts {
		w := &wts[i]
		w.Items = map[string]int64{}
		var newest time.Time
		w.Bytes, newest = walk(w.Path, items, nil, add(w.Path, w.Items))
		if newest.After(w.Newest) {
			w.Newest = newest
		}
		if len(w.Items) == 0 {
			w.Items = nil
		}
		if rel, err := filepath.Rel(root, w.Path); err == nil {
			w.Path = filepath.ToSlash(rel)
		}
	}
	for i := range snap.Items {
		sort.Slice(snap.Items[i].Places, func(a, b int) bool { return snap.Items[i].Places[a].Bytes > snap.Items[i].Places[b].Bytes })
	}
	sort.Slice(wts, func(a, b int) bool { return wts[a].Bytes > wts[b].Bytes })
	snap.Worktrees = wts
	return snap
}

// walk sums a tree, and hands each path a declared item matches to found, without descending
// into it twice. A repository's `.git` is left out, and so are the folders in skip.
func walk(base string, items []config.DiskItem, skip map[string]bool, found func(string, Place)) (total int64, newest time.Time) {
	_ = filepath.WalkDir(base, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if p != base && (skip[p] || (e.IsDir() && e.Name() == ".git")) {
			return fs.SkipDir
		}
		rel, _ := filepath.Rel(base, p)
		if name := matchItem(filepath.ToSlash(rel), items); name != "" && p != base {
			b, n := sizeOf(p)
			total += b
			if n.After(newest) {
				newest = n
			}
			found(name, Place{Path: p, Bytes: b, Newest: n})
			if e.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !e.IsDir() {
			if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
				total += info.Size()
				if info.ModTime().After(newest) {
					newest = info.ModTime()
				}
			}
		}
		return nil
	})
	return total, newest
}

// matchItem is the first item whose paths match rel.
func matchItem(rel string, items []config.DiskItem) string {
	for _, it := range items {
		for _, p := range it.Paths {
			if ok, _ := doublestar.Match(strings.TrimPrefix(filepathClean(p), "./"), rel); ok {
				return it.Name
			}
		}
	}
	return ""
}

func filepathClean(p string) string { return filepath.ToSlash(filepath.Clean(strings.TrimSpace(p))) }

// sizeOf is the bytes of the regular files under a path, and its newest file.
func sizeOf(p string) (total int64, newest time.Time) {
	_ = filepath.WalkDir(p, func(q string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		total += info.Size()
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		return nil
	})
	return total, newest
}

// worktreesOf are the project's worktrees — git's own list, the main one left out — and the
// folders its declared paths find, each once.
func worktreesOf(root string, w *config.DiskWorktrees) []Worktree {
	seen := map[string]bool{}
	main, _ := filepath.EvalSymlinks(root)
	seen[main] = true
	var out []Worktree
	addPath := func(p, branch string) {
		real, err := filepath.EvalSymlinks(p)
		if err != nil || seen[real] {
			return
		}
		if info, err := os.Stat(real); err != nil || !info.IsDir() {
			return
		}
		seen[real] = true
		out = append(out, inspect(real, branch))
	}
	if b, err := exec.Command("git", "-C", root, "worktree", "list", "--porcelain").Output(); err == nil {
		var path, branch string
		for _, l := range append(strings.Split(string(b), "\n"), "") {
			switch {
			case strings.HasPrefix(l, "worktree "):
				path = strings.TrimPrefix(l, "worktree ")
			case strings.HasPrefix(l, "branch "):
				branch = strings.TrimPrefix(strings.TrimPrefix(l, "branch "), "refs/heads/")
			case l == "" && path != "":
				addPath(path, branch)
				path, branch = "", ""
			}
		}
	}
	if w != nil {
		for _, pat := range w.Paths {
			matches, _ := doublestar.FilepathGlob(filepath.Join(root, filepath.FromSlash(pat)))
			for _, m := range matches {
				addPath(m, "")
			}
		}
	}
	return out
}

// inspect reads what a worktree holds that exists nowhere else.
func inspect(p, branch string) Worktree {
	w := Worktree{Path: p, Branch: branch}
	if _, err := os.Stat(filepath.Join(p, ".git")); err != nil {
		return w
	}
	w.Git = true
	git := func(args ...string) string {
		b, err := exec.Command("git", append([]string{"-C", p}, args...)...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	}
	if w.Branch == "" {
		w.Branch = git("rev-parse", "--abbrev-ref", "HEAD")
	}
	// A repository that does not answer is not a clean one: what it holds is unknown, and
	// unknown is pending — never suggested for removal (DSKIX-E02).
	status, err := exec.Command("git", "-C", p, "status", "--porcelain", "--untracked-files=no").Output()
	switch {
	case err != nil:
		w.Pending = append(w.Pending, "unreadable")
	case strings.TrimSpace(string(status)) != "":
		w.Pending = append(w.Pending, "changes")
	}
	if git("rev-parse", "-q", "--verify", "MERGE_HEAD") != "" {
		w.Pending = append(w.Pending, "merge")
	}
	if git("rev-parse", "-q", "--verify", "HEAD") != "" && git("branch", "-r", "--contains", "HEAD") == "" {
		w.Pending = append(w.Pending, "unpushed")
	}
	if s := git("log", "-1", "--format=%ct"); s != "" {
		var sec int64
		for _, c := range s {
			sec = sec*10 + int64(c-'0')
		}
		w.Newest = time.Unix(sec, 0)
	}
	return w
}

// Stale says whether a worktree went untouched past the window.
func (w Worktree) Stale(now time.Time, window time.Duration) bool {
	return !w.Newest.IsZero() && now.Sub(w.Newest) >= window
}

// WorktreeDirs are the project's folders a process may work in: the root, git's worktrees and
// the folders the declared worktree paths find — without measuring them —, each once and by its
// real path: the folder the system says a process works in has its links resolved.
func WorktreeDirs(root string, w *config.DiskWorktrees) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			real = filepath.Clean(p)
		}
		if !seen[real] {
			seen[real] = true
			out = append(out, real)
		}
	}
	add(root)
	if b, err := exec.Command("git", "-C", root, "worktree", "list", "--porcelain").Output(); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if p, ok := strings.CutPrefix(l, "worktree "); ok {
				add(p)
			}
		}
	}
	if w != nil {
		for _, pat := range w.Paths {
			matches, _ := doublestar.FilepathGlob(filepath.Join(root, filepath.FromSlash(pat)))
			for _, m := range matches {
				add(m)
			}
		}
	}
	return out
}
