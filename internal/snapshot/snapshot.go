// @anchors
//   code: SNPSC
//   ref: SNPSH

// Package snapshot keeps a copy of the uncommitted files a command is about to discard: a
// `git checkout --`, a `reset --hard`, a `clean`, a `cp` over a file with changes of its own.
// Work lost that way was the real loss between sessions sharing a tree (reported from a
// project): an edit check never sees it, since none of those is an edit.
//
// Snapshots live in the git dir (`git rev-parse --git-path anchors/snapshots`): a `git clean
// -fdx` removes ignored files, `.anchors/` among them, in the very command it protects against.
// Each worktree has its own.
package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/shell"
)

// File is one file a snapshot holds: its content's hash when taken, and, once the command
// ran, the hash it was left with ("" when the command removed it).
type File struct {
	Path    string `json:"path"`
	Hash    string `json:"hash"`
	After   string `json:"after,omitempty"`
	Settled bool   `json:"settled,omitempty"`
}

// Manifest describes a snapshot.
type Manifest struct {
	ID      string   `json:"id"`
	At      string   `json:"at"`
	Command string   `json:"command"`
	Files   []File   `json:"files"`
	Stashes []string `json:"stashes,omitempty"` // stash commits a drop or clear removes
	Bytes   int64    `json:"bytes"`
}

// Limits cap what the snapshots keep: in all, and for how long.
type Limits struct {
	MaxBytes int64
	Keep     time.Duration
}

// DefaultLimits are the caps when the project says none.
var DefaultLimits = Limits{MaxBytes: 1 << 30, Keep: 14 * 24 * time.Hour}

// ErrTooLarge is a snapshot that does not fit the cap even after pruning: the command is not
// let through without it.
var ErrTooLarge = errors.New("the files to keep exceed the snapshots' size cap")

func git(root string, args ...string) (string, error) {
	c := exec.Command("git", append([]string{"-C", root}, args...)...)
	c.Env = shell.WithoutRepoEnv(os.Environ())
	out, err := c.Output()
	return string(out), err
}

// Dir is the folder the project's snapshots live in, inside the git dir of this worktree.
func Dir(root string) (string, error) {
	out, err := git(root, "rev-parse", "--git-path", "anchors/snapshots")
	if err != nil {
		return "", fmt.Errorf("not a git work tree: %w", err)
	}
	p := strings.TrimSpace(out)
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	return p, nil
}

func hashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])[:16]
}

// Take keeps a copy of the files, relative to root, before the command runs. A file that does
// not exist is skipped. With nothing to keep and no stash, it keeps nothing and says so (id "").
func Take(root, command string, files, stashes []string, lim Limits, now time.Time) (Manifest, error) {
	m := Manifest{ID: now.UTC().Format("20060102T150405.000000000Z"), At: now.Format(time.RFC3339), Command: command, Stashes: stashes}
	type kept struct {
		rel  string
		data []byte
	}
	var keep []kept
	seen := map[string]bool{}
	var size int64 // summed before anything is read: a clean -x may cover gigabytes
	for _, f := range files {
		if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(f))); err == nil && fi.Mode().IsRegular() {
			size += fi.Size()
		}
	}
	if size > lim.MaxBytes {
		return Manifest{}, fmt.Errorf("%w (%d bytes to keep, cap %d)", ErrTooLarge, size, lim.MaxBytes)
	}
	for _, f := range files {
		rel := filepath.ToSlash(f)
		if seen[rel] {
			continue
		}
		seen[rel] = true
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		keep = append(keep, kept{rel, b})
		m.Bytes += int64(len(b))
		m.Files = append(m.Files, File{Path: rel, Hash: hashOf(b)})
	}
	if len(keep) == 0 && len(stashes) == 0 {
		return Manifest{}, nil
	}
	dir, err := Dir(root)
	if err != nil {
		return Manifest{}, err
	}
	if _, err := Prune(root, lim, now, m.Bytes); err != nil {
		return Manifest{}, err
	}
	if used := usedBytes(root); used+m.Bytes > lim.MaxBytes {
		return Manifest{}, fmt.Errorf("%w (%d bytes to keep, %d in use, cap %d)", ErrTooLarge, m.Bytes, used, lim.MaxBytes)
	}
	at := filepath.Join(dir, m.ID)
	for _, k := range keep {
		p := filepath.Join(at, "files", filepath.FromSlash(k.rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return Manifest{}, err
		}
		if err := os.WriteFile(p, k.data, 0o644); err != nil {
			return Manifest{}, err
		}
	}
	if err := writeManifest(at, m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func writeManifest(at string, m Manifest) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(at, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(at, "manifest.json"), append(b, '\n'), 0o644)
}

// Settle records, in the latest snapshot of the command not yet settled, what the command left
// of each file: restore then refuses a file someone changed after it.
func Settle(root, command string) {
	ms, err := List(root)
	if err != nil {
		return
	}
	for _, m := range ms {
		if m.Command != command || len(m.Files) == 0 || m.Files[0].Settled {
			continue
		}
		for i, f := range m.Files {
			if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.Path))); err == nil {
				m.Files[i].After = hashOf(b)
			}
			m.Files[i].Settled = true
		}
		dir, _ := Dir(root)
		_ = writeManifest(filepath.Join(dir, m.ID), m)
		return
	}
}

// List are the snapshots, the latest first.
func List(root string) ([]Manifest, error) {
	dir, err := Dir(root)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Manifest
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name(), "manifest.json"))
		if err != nil {
			continue
		}
		var m Manifest
		if json.Unmarshal(b, &m) == nil {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

// Conflict is a file restore would overwrite after it changed past the command.
type Conflict struct {
	Path, Want, Now string
}

// Restore writes back the files a snapshot holds and stores back its stashes. A file changed
// after the command — its hash is neither what the command left nor the kept one — is not
// overwritten unless force; neither is one the command was never seen to settle.
func Restore(root, id string, force bool) (restored []string, conflicts []Conflict, err error) {
	dir, err := Dir(root)
	if err != nil {
		return nil, nil, err
	}
	at := filepath.Join(dir, id)
	b, err := os.ReadFile(filepath.Join(at, "manifest.json"))
	if err != nil {
		return nil, nil, fmt.Errorf("no snapshot %s (`anchors snapshot list`)", id)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, nil, err
	}
	for _, f := range m.Files {
		now := ""
		if cur, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.Path))); err == nil {
			now = hashOf(cur)
		}
		if now == f.Hash {
			continue // already as kept
		}
		if !force && (!f.Settled || now != f.After) {
			conflicts = append(conflicts, Conflict{Path: f.Path, Want: f.Hash, Now: now})
			continue
		}
		data, err := os.ReadFile(filepath.Join(at, "files", filepath.FromSlash(f.Path)))
		if err != nil {
			return restored, conflicts, err
		}
		p := filepath.Join(root, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return restored, conflicts, err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return restored, conflicts, err
		}
		restored = append(restored, f.Path)
	}
	for _, s := range m.Stashes {
		if _, err := git(root, "stash", "store", "-m", "restored by anchors snapshot "+id, s); err == nil {
			restored = append(restored, "stash "+s)
		}
	}
	return restored, conflicts, nil
}

// Kept is the content a snapshot holds of a file, to diff against what is there now.
func Kept(root, id, rel string) ([]byte, error) {
	dir, err := Dir(root)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, id, "files", filepath.FromSlash(rel)))
}

// Prune removes the snapshots older than the cap's age, then the oldest until room is left for
// incoming bytes; it gives how many it removed.
func Prune(root string, lim Limits, now time.Time, incoming int64) (int, error) {
	dir, err := Dir(root)
	if err != nil {
		return 0, err
	}
	ms, err := List(root)
	if err != nil {
		return 0, err
	}
	removed := 0
	var used int64
	for _, m := range ms {
		used += m.Bytes
	}
	for i := len(ms) - 1; i >= 0; i-- { // oldest first
		m := ms[i]
		at, _ := time.Parse(time.RFC3339, m.At)
		old := lim.Keep > 0 && now.Sub(at) > lim.Keep
		if !old && used+incoming <= lim.MaxBytes {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, m.ID)); err != nil {
			return removed, err
		}
		used -= m.Bytes
		removed++
	}
	return removed, nil
}

// usedBytes are the bytes the snapshots of the worktree hold.
func usedBytes(root string) int64 {
	ms, _ := List(root)
	var n int64
	for _, m := range ms {
		n += m.Bytes
	}
	return n
}
