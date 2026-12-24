// @anchors
//   code: SNPTS
//   ref: SNPSH

package snapshot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	run(t, root, "init", "-q")
	write(t, root, "a.txt", "one\n")
	write(t, root, "b.txt", "two\n")
	write(t, root, "dir/c.txt", "three\n")
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "init")
	return root
}

func run(t *testing.T, root string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, root, rel, s string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func discards(root, line string) ([]string, []string, bool) {
	f, s, ok := Discards(root, root, strings.Fields(line))
	sort.Strings(f)
	return f, s, ok
}

func TestDiscards(t *testing.T) {
	t.Run("SNPSH-B01: The commands that discard uncommitted work are recognized", func(t *testing.T) {})
	root := repo(t)
	write(t, root, "a.txt", "edited\n")
	write(t, root, "dir/c.txt", "edited\n")
	write(t, root, "new.txt", "untracked\n")
	cases := map[string]string{
		"git checkout -- a.txt":             "a.txt",
		"git checkout HEAD -- dir":          "dir/c.txt",
		"git checkout a.txt":                "a.txt",
		"git checkout -f":                   "a.txt,dir/c.txt",
		"git restore .":                     "a.txt,dir/c.txt",
		"git reset --hard":                  "a.txt,dir/c.txt",
		"git switch --discard-changes main": "a.txt,dir/c.txt",
		"git stash":                         "a.txt,dir/c.txt",
		"git stash -u":                      "a.txt,dir/c.txt,new.txt",
		"git clean -fd":                     "new.txt",
		"git rm -f a.txt":                   "a.txt",
		"rm a.txt":                          "a.txt",
		"cp b.txt a.txt":                    "a.txt",
		"mv b.txt dir":                      "",
	}
	for line, want := range cases {
		f, _, ok := discards(root, line)
		if !ok || strings.Join(f, ",") != want {
			t.Errorf("%s: %v %v, want %q", line, ok, f, want)
		}
	}
	for _, line := range []string{"git log", "git restore --staged a.txt", "git clean -n", "ls -la", "git rm --cached a.txt"} {
		if f, _, ok := discards(root, line); ok && len(f) > 0 {
			t.Errorf("%s discards nothing: %v", line, f)
		}
	}
	write(t, root, "b.txt", "changed\n")
	run(t, root, "stash")
	if _, s, ok := discards(root, "git stash drop"); !ok || len(s) != 1 {
		t.Errorf("a drop names its stash: %v", s)
	}
}

func TestTakeAndRestore(t *testing.T) {
	t.Run("SNPSH-B02: A snapshot keeps the files and their hashes in the git dir", func(t *testing.T) {})
	t.Run("SNPSH-B04: Restore writes back what the command discarded, not what changed after", func(t *testing.T) {})
	t.Run("SNPSH-B05: Snapshots are listed with the latest first", func(t *testing.T) {})
	root := repo(t)
	write(t, root, "a.txt", "edited\n")
	write(t, root, "b.txt", "edited b\n")
	now := time.Now()
	m, err := Take(root, "git reset --hard", []string{"a.txt", "b.txt", "gone.txt"}, nil, DefaultLimits, now)
	if err != nil || len(m.Files) != 2 {
		t.Fatalf("two files kept: %+v %v", m, err)
	}
	dir, _ := Dir(root)
	if !strings.Contains(filepath.ToSlash(dir), ".git/anchors/snapshots") {
		t.Errorf("kept in the git dir: %s", dir)
	}
	if e, _ := Take(root, "x", nil, nil, DefaultLimits, now); e.ID != "" {
		t.Error("nothing to keep, no snapshot")
	}
	run(t, root, "reset", "--hard")
	Settle(root, "git reset --hard")
	write(t, root, "b.txt", "someone else\n")
	done, conflicts, err := Restore(root, m.ID, false)
	if err != nil || strings.Join(done, ",") != "a.txt" || len(conflicts) != 1 || conflicts[0].Path != "b.txt" {
		t.Fatalf("a.txt back, b.txt refused: %v %+v %v", done, conflicts, err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "a.txt")); string(b) != "edited\n" {
		t.Errorf("the kept content: %q", b)
	}
	if done, _, _ := Restore(root, m.ID, true); strings.Join(done, ",") != "b.txt" {
		t.Errorf("forced, b.txt too: %v", done)
	}
	m2, _ := Take(root, "rm a.txt", []string{"a.txt"}, nil, DefaultLimits, now.Add(time.Second))
	if ms, _ := List(root); len(ms) != 2 || ms[0].ID != m2.ID {
		t.Errorf("the latest first: %+v", ms)
	}
}

func TestPruneAndCap(t *testing.T) {
	t.Run("SNPSH-B03: Snapshots are capped in size and age", func(t *testing.T) {})
	t.Run("SNPSH-E02: Files that do not fit the cap are refused", func(t *testing.T) {})
	root := repo(t)
	write(t, root, "a.txt", strings.Repeat("x", 100))
	now := time.Now()
	lim := Limits{MaxBytes: 250, Keep: time.Hour}
	old, _ := Take(root, "one", []string{"a.txt"}, nil, lim, now.Add(-2*time.Hour))
	if _, err := Take(root, "two", []string{"a.txt"}, nil, lim, now); err != nil {
		t.Fatal(err)
	}
	ms, _ := List(root)
	for _, m := range ms {
		if m.ID == old.ID {
			t.Error("the one past its age is pruned")
		}
	}
	write(t, root, "b.txt", strings.Repeat("y", 300))
	if _, err := Take(root, "three", []string{"b.txt"}, nil, lim, now); !errors.Is(err, ErrTooLarge) {
		t.Errorf("past the cap, refused: %v", err)
	}
}

func TestNotAWorkTree(t *testing.T) {
	t.Run("SNPSH-E01: Outside a git work tree there is nowhere to keep them", func(t *testing.T) {})
	root := t.TempDir()
	write(t, root, "a.txt", "x")
	if _, err := Take(root, "rm a.txt", []string{"a.txt"}, nil, DefaultLimits, time.Now()); err == nil {
		t.Error("no git dir, an error")
	}
}
