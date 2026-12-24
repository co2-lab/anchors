// @anchors
//   code: FLPST
//   ref: FLPSS

package fileops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, s := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func content(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const ten = "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\n"

func TestResolve(t *testing.T) {
	t.Run("FLPSS-B01: A path that leaves the root is refused", func(t *testing.T) {})
	root := project(t, map[string]string{"src/a.go": "x"})
	if rel, _, err := Resolve(root, "src/../src/a.go"); err != nil || rel != "src/a.go" {
		t.Errorf("relative: %q %v", rel, err)
	}
	if rel, _, err := Resolve(root, filepath.Join(root, "src", "a.go")); err != nil || rel != "src/a.go" {
		t.Errorf("absolute inside: %q %v", rel, err)
	}
	for _, p := range []string{"../x", "src/../../x", filepath.Join(filepath.Dir(root), "other")} {
		if _, _, err := Resolve(root, p); err == nil {
			t.Errorf("%s leaves the root", p)
		}
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink(t.TempDir(), filepath.Join(root, "out")); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Resolve(root, "out/f"); err == nil || !strings.Contains(err.Error(), "link") {
			t.Errorf("a link out of the root: %v", err)
		}
	}
}

func TestRead(t *testing.T) {
	t.Run("FLPSS-B02: A read gives the lines numbered and the hashes", func(t *testing.T) {})
	t.Run("FLPSS-E01: A file that does not exist is refused", func(t *testing.T) {})
	nb := `{"cells":[{"cell_type":"code","source":["x = 1\n","x"],"outputs":[{"text":["1"]}]}]}`
	root := project(t, map[string]string{"a.txt": ten, "p.png": "\x89PNG", "n.ipynb": nb})
	r, err := Read(root, "a.txt", 2, 3)
	if err != nil || r.Text != "2\tl2\n3\tl3\n4\tl4\n" || r.Hash != Hash([]byte(ten)) || r.RangeHash != RangeHash(ten, 2, 4) || r.LinesTotal != 10 {
		t.Errorf("a range: %+v %v", r, err)
	}
	if r, _ := Read(root, "a.txt", 0, 0); r.RangeHash != "" || !strings.HasPrefix(r.Text, "1\tl1\n") {
		t.Errorf("whole: %+v", r)
	}
	if r, _ := Read(root, "p.png", 0, 0); r.Kind != "image" || r.Mime != "image/png" || string(r.Data) != "\x89PNG" {
		t.Errorf("image: %+v", r)
	}
	if r, _ := Read(root, "n.ipynb", 0, 0); r.Kind != "notebook" || !strings.Contains(r.Text, "# cell 1 (code)") || !strings.Contains(r.Text, "x = 1") || !strings.Contains(r.Text, "# output") {
		t.Errorf("notebook: %+v", r)
	}
	if _, err := Read(root, "none.txt", 0, 0); err == nil {
		t.Error("no file, refused")
	}
}

func TestWrite(t *testing.T) {
	t.Run("FLPSS-B03: A write creates, or overwrites with the whole file's hash", func(t *testing.T) {})
	root := project(t, map[string]string{"a.txt": ten})
	if r := Write(root, "new.txt", []byte("hi\n"), "", Policy{}); r.Outcome != Applied || content(t, root, "new.txt") != "hi\n" {
		t.Errorf("create: %+v", r)
	}
	if r := Write(root, "a.txt", []byte("x"), "", Policy{}); r.Outcome != Refused {
		t.Errorf("exists, no hash: %+v", r)
	}
	if r := Write(root, "a.txt", []byte("x"), RangeHash(ten, 1, 2), Policy{}); r.Outcome != Refused {
		t.Errorf("a range's hash: %+v", r)
	}
	if r := Write(root, "a.txt", []byte("x\n"), Hash([]byte(ten)), Policy{}); r.Outcome != Applied || content(t, root, "a.txt") != "x\n" {
		t.Errorf("overwrite: %+v", r)
	}
	if r := Write(root, "a.txt", []byte("y\n"), Hash([]byte(ten)), Policy{}); r.Outcome != Conflict || content(t, root, "a.txt") != "x\n" {
		t.Errorf("changed since: %+v", r)
	}
}

func TestEdit(t *testing.T) {
	t.Run("FLPSS-B04: An edit is checked against the hash: whole file, or the lines read", func(t *testing.T) {})
	whole := Hash([]byte(ten))
	edit := func(root, hash, old, new string) FileResult {
		return Edit(root, map[string]string{"a.txt": hash}, []Change{{File: "a.txt", OldText: old, NewText: new}}, Policy{})[0]
	}
	root := project(t, map[string]string{"a.txt": ten})
	if r := edit(root, whole, "l3", "three"); r.Outcome != Applied || !strings.Contains(content(t, root, "a.txt"), "three\n") {
		t.Errorf("as read: %+v", r)
	}
	if r := edit(root, whole, "l4", "four"); r.Outcome != Conflict {
		t.Errorf("whole hash, changed since: %+v", r)
	}
	if r := edit(root, "", "l4", "four"); r.Outcome != Refused || !strings.Contains(r.Reason, "read it first") {
		t.Errorf("no hash: %+v", r)
	}
	// a range: lines 6-8 read, then two lines added above and line 2 changed
	root = project(t, map[string]string{"a.txt": ten})
	rng := RangeHash(ten, 6, 8)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("new\nnew\n"+strings.Replace(ten, "l2\n", "two\n", 1)), 0o644)
	if r := edit(root, rng, "l7", "seven"); r.Outcome != Rebased || !strings.Contains(content(t, root, "a.txt"), "l6\nseven\nl8") {
		t.Errorf("moved: %+v", r)
	}
	root = project(t, map[string]string{"a.txt": ten})
	if r := edit(root, rng, "l2", "two"); r.Outcome != Refused || !strings.Contains(r.Reason, "lines read") {
		t.Errorf("outside the lines read: %+v", r)
	}
	// someone else's change holds the old text inside it: never found there
	os.WriteFile(filepath.Join(root, "a.txt"), []byte(strings.Replace(ten, "l7\n", "l7l7\n", 1)), 0o644)
	if r := edit(root, rng, "l7", "seven"); r.Outcome != Conflict || !strings.Contains(r.Hunks, "l7l7") {
		t.Errorf("the lines read changed: %+v", r)
	}
}

func TestEditAllOrNone(t *testing.T) {
	t.Run("FLPSS-B05: An edit of several files writes all or none", func(t *testing.T) {})
	root := project(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	hs := map[string]string{"a.txt": Hash([]byte("a\n")), "b.txt": Hash([]byte("b\n"))}
	rs := Edit(root, hs, []Change{{File: "a.txt", OldText: "a", NewText: "A"}, {File: "b.txt", OldText: "zz", NewText: "B"}}, Policy{})
	if len(rs) != 2 || rs[0].Outcome != Refused || !strings.Contains(rs[0].Reason, "another file") || rs[1].Outcome != Refused || content(t, root, "a.txt") != "a\n" {
		t.Errorf("one refused, none written: %+v", rs)
	}
	rs = Edit(root, hs, []Change{{File: "a.txt", OldText: "a", NewText: "A"}, {File: "b.txt", OldText: "b", NewText: "B"}}, Policy{})
	if rs[0].Outcome != Applied || rs[1].Outcome != Applied || content(t, root, "b.txt") != "B\n" {
		t.Errorf("both: %+v", rs)
	}
}

func TestPolicy(t *testing.T) {
	t.Run("FLPSS-B06: Forbidden files and writes over the cap are refused", func(t *testing.T) {})
	root := project(t, map[string]string{"go.sum": "x\n", "a.txt": "a\n"})
	pol := Policy{Forbidden: func(rel string) string {
		if rel == "go.sum" {
			return "kept by go"
		}
		return ""
	}, MaxWrite: 10, Finish: func(_ string, b []byte) []byte { return append([]byte("// stamped\n"), b...) }}
	if r := Edit(root, map[string]string{"go.sum": Hash([]byte("x\n"))}, []Change{{File: "go.sum", OldText: "x", NewText: "y"}}, pol)[0]; r.Outcome != Refused || r.Reason != "kept by go" {
		t.Errorf("forbidden: %+v", r)
	}
	if r := Write(root, "big.txt", []byte(strings.Repeat("x", 11)), "", pol); r.Outcome != Refused || !strings.Contains(r.Reason, "max_write") {
		t.Errorf("over the cap: %+v", r)
	}
	if r := Edit(root, map[string]string{"a.txt": Hash([]byte("a\n"))}, []Change{{File: "a.txt", OldText: "a", NewText: "A"}}, pol)[0]; r.Outcome != Applied || content(t, root, "a.txt") != "// stamped\nA\n" {
		t.Errorf("the finish runs before the write: %+v", r)
	}
}

func TestOneAtATime(t *testing.T) {
	t.Run("FLPSS-B07: Two calls with the same hash never both pass", func(t *testing.T) {})
	t.Run("FLPSS-B08: An applied edit answers its diff and the lines it touched", func(t *testing.T) {})
	root := project(t, map[string]string{"a.txt": ten})
	h := Hash([]byte(ten))
	var wg sync.WaitGroup
	out := make([]FileResult, 8)
	for i := range out {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			out[i] = Edit(root, map[string]string{"a.txt": h}, []Change{{File: "a.txt", OldText: "l5", NewText: "five"}}, Policy{})[0]
		}(i)
	}
	wg.Wait()
	applied := 0
	for _, r := range out {
		if r.Outcome == Applied {
			applied++
			if r.Added != 1 || r.Removed != 1 || !strings.Contains(r.Diff, "-l5\n+five\n") || !strings.Contains(r.Touched, "5\tfive") {
				t.Errorf("the answer: %+v", r)
			}
		}
	}
	if applied != 1 {
		t.Errorf("one call passes, the rest are conflicts: %d applied", applied)
	}
}

func TestLog(t *testing.T) {
	t.Run("FLPSS-B09: Each call leaves a line per file, refused ones too", func(t *testing.T) {})
	root := project(t, nil)
	t.Setenv("ANCHORS_SESSION", "")
	if err := Log(root, "edit", []FileResult{{Path: "a.txt", Outcome: Refused, Reason: "why"}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANCHORS_SESSION", "s1")
	_ = Log(root, "write", []FileResult{{Path: "b.txt", Outcome: Applied, Added: 2}}, time.Now())
	ls := strings.Split(strings.TrimSpace(content(t, root, LogFile)), "\n")
	var a, b map[string]any
	if len(ls) != 2 || json.Unmarshal([]byte(ls[0]), &a) != nil || json.Unmarshal([]byte(ls[1]), &b) != nil {
		t.Fatalf("two lines: %q", ls)
	}
	if a["session"] != nil || a["outcome"] != "refused" || a["reason"] != "why" || b["session"] != "s1" || b["added"] != 2.0 {
		t.Errorf("the lines: %v %v", a, b)
	}
}

func TestLockRefused(t *testing.T) {
	t.Run("FLPSS-E02: A lock that cannot be taken refuses the call", func(t *testing.T) {})
	root := project(t, map[string]string{".anchors": "a file, not a folder"})
	if r := Write(root, "a.txt", []byte("x"), "", Policy{}); r.Outcome != Refused {
		t.Errorf("no lock, refused: %+v", r)
	}
}
