// @anchors
//   code: DSTSB
//   ref: DSKIX

package disk

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

func write(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Skipf("git %v: %v %s", args, err, out)
	}
}

func TestFree_readsTheVolume(t *testing.T) {
	t.Run("DSKIX-B01: The volume's free space is read live", func(t *testing.T) {})
	v, err := Free(t.TempDir())
	if err != nil || v.Free <= 0 || v.Free > v.Total {
		t.Errorf("free and total of the volume: %+v %v", v, err)
	}
}

func TestMeasure_items(t *testing.T) {
	t.Run("DSKIX-B02: Each declared output is measured once where it lies, with its idle share", func(t *testing.T) {})
	root := t.TempDir()
	write(t, filepath.Join(root, "src/a.ts"), 100)
	write(t, filepath.Join(root, "node_modules/x/index.js"), 1000)
	write(t, filepath.Join(root, "node_modules/x/node_modules/y/index.js"), 500)
	write(t, filepath.Join(root, "coverage/old.json"), 300)
	write(t, filepath.Join(root, ".git/objects/big"), 9000)
	old := time.Now().Add(-10 * 24 * time.Hour)
	if err := os.Chtimes(filepath.Join(root, "coverage/old.json"), old, old); err != nil {
		t.Fatal(err)
	}
	d := &config.DiskWatch{Watch: []config.DiskItem{
		{Name: "deps", Paths: []string{"**/node_modules"}, Level: "build"},
		{Name: "cache", Paths: []string{"coverage"}, Level: "cache"},
	}}
	s := Measure(root, d, time.Now())
	deps, cache := s.Items[0], s.Items[1]
	if deps.Bytes != 1500 || len(deps.Places) != 1 || deps.Places[0].Path != "node_modules" {
		t.Errorf("the outer folder once, with what it holds: %+v", deps)
	}
	if cache.Bytes != 300 || cache.IdleBytes != 300 || deps.IdleBytes != 0 {
		t.Errorf("the old cache is idle, the fresh deps are not: %+v %+v", cache, deps)
	}
	if s.Bytes != 1900 {
		t.Errorf("the project holds 1900 bytes, .git left out; got %d", s.Bytes)
	}
}

func TestMeasure_worktrees(t *testing.T) {
	t.Run("DSKIX-B03: The worktrees are listed with what in each exists nowhere else", func(t *testing.T) {})
	base := t.TempDir()
	root := filepath.Join(base, "main")
	write(t, filepath.Join(root, "a.txt"), 10)
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "base")
	git(t, root, "worktree", "add", "-q", filepath.Join(base, "wt", "clean"), "-b", "clean")
	git(t, root, "worktree", "add", "-q", filepath.Join(base, "wt", "changed"), "-b", "changed")
	write(t, filepath.Join(base, "wt", "changed", "a.txt"), 20)
	write(t, filepath.Join(base, "wt", "copy", "x.txt"), 5)
	d := &config.DiskWatch{Worktrees: &config.DiskWorktrees{Paths: []string{"../wt/*"}}}
	s := Measure(root, d, time.Now())
	by := map[string]Worktree{}
	for _, w := range s.Worktrees {
		by[filepath.Base(w.Path)] = w
	}
	if len(s.Worktrees) != 3 {
		t.Fatalf("each once: %+v", s.Worktrees)
	}
	if !strings.Contains(strings.Join(by["changed"].Pending, ","), "changes") || slicesHas(by["clean"].Pending, "changes") {
		t.Errorf("the changed one says its pending changes: %+v / %+v", by["changed"], by["clean"])
	}
	if by["copy"].Git || !by["clean"].Git || by["clean"].Branch != "clean" {
		t.Errorf("the copy has no repository, the clean one its branch: %+v %+v", by["copy"], by["clean"])
	}
}

func slicesHas(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func TestSaveLoad(t *testing.T) {
	t.Run("DSKIX-B04: The measure is saved and read back", func(t *testing.T) {})
	root := t.TempDir()
	if s, err := Load(root); s != nil || err != nil {
		t.Fatalf("none saved reads as none: %v %v", s, err)
	}
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	in := Snapshot{MeasuredAt: at, Root: root, Bytes: 42, Items: []Item{{Name: "deps", Bytes: 7}}}
	if err := Save(root, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(root)
	if err != nil || out == nil || !out.MeasuredAt.Equal(at) || out.Bytes != 42 || out.Items[0].Bytes != 7 {
		t.Errorf("read back as it was: %+v %v", out, err)
	}
}

func TestWarnings(t *testing.T) {
	t.Run("DSKIX-B05: A limit past is said, with commands only for what can go", func(t *testing.T) {})
	now := time.Now()
	old := now.Add(-5 * 24 * time.Hour)
	s := &Snapshot{
		Items: []Item{{Name: "deps", Level: "build", Regenerate: "pnpm install", Max: 100, Bytes: 500, Places: []Place{{Path: "node_modules", Bytes: 500}}}},
		Worktrees: []Worktree{
			{Path: "../wt/a", Branch: "a", Git: true, Bytes: 10, Newest: old},
			{Path: "../wt/b", Branch: "b", Git: true, Bytes: 20, Newest: old, Pending: []string{"changes"}},
			{Path: "../wt/c", Git: true, Bytes: 5, Newest: now},
		},
	}
	d := &config.DiskWatch{Watch: []config.DiskItem{{Name: "deps"}}, Worktrees: &config.DiskWorktrees{MaxCount: 2}}
	ws := Warnings(s, Volume{Free: 1 << 40, Total: 2 << 40}, d, now)
	kinds := map[string]Warning{}
	for _, w := range ws {
		kinds[w.Kind] = w
	}
	if _, ok := kinds["low-free"]; ok {
		t.Error("a volume with room is not warned")
	}
	if w := kinds["item-over"]; !strings.Contains(strings.Join(w.Suggest, ""), "pnpm install") {
		t.Errorf("the item over its limit, with how it is made again: %+v", w)
	}
	if _, ok := kinds["worktrees-over"]; !ok {
		t.Error("three worktrees over two")
	}
	st := kinds["worktrees-stale"]
	all := strings.Join(st.Suggest, "\n")
	if !strings.Contains(st.Detail, "2 untouched") || !strings.Contains(all, "../wt/a") || strings.Contains(all, "../wt/b") {
		t.Errorf("two stale, a command for the clean one and none for the pending one: %+v", st)
	}
	if low := Warnings(nil, Volume{Free: 1 << 20, Total: 1 << 40}, nil, now); len(low) != 1 || low[0].Kind != "low-free" {
		t.Errorf("a volume below the default limit is warned: %+v", low)
	}
}

func TestLines(t *testing.T) {
	t.Run("DSKIX-B06: The measure is said as lines", func(t *testing.T) {})
	now := time.Now()
	vol := Volume{Free: 50 << 30, Total: 900 << 30}
	if l := strings.Join(Lines(nil, vol, nil, now), "\n"); !strings.Contains(l, "50.0 GB free") || !strings.Contains(l, "--measure") {
		t.Errorf("with no measure, the volume and how to measure: %s", l)
	}
	s := &Snapshot{MeasuredAt: now, Root: "/p/proj", Items: []Item{{Name: "deps", Level: "build", Bytes: 3 << 30}},
		Worktrees: []Worktree{{Path: "../wt/a", Branch: "a", Git: true, Bytes: 1 << 30, Newest: now, Pending: []string{"merge"}}}}
	l := strings.Join(Lines(s, vol, &config.DiskWatch{Watch: []config.DiskItem{{Name: "deps"}}}, now), "\n")
	for _, want := range []string{"measured", "deps (build): 3.0 GB", "worktrees  1, 1.0 GB", "pending: merge"} {
		if !strings.Contains(l, want) {
			t.Errorf("the lines say %q:\n%s", want, l)
		}
	}
}

func TestErrors_volumeAndUnreadablePath(t *testing.T) {
	t.Run("DSKIX-E01: A volume that is not there, and a path that cannot be read", func(t *testing.T) {})
	if _, err := Free(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("a root that does not exist has no volume")
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "ok.txt"), 100)
	write(t, filepath.Join(root, "locked", "x.txt"), 50)
	if err := os.Chmod(filepath.Join(root, "locked"), 0o000); err != nil {
		t.Skip(err)
	}
	defer os.Chmod(filepath.Join(root, "locked"), 0o755)
	if _, err := os.ReadDir(filepath.Join(root, "locked")); err == nil {
		t.Skip("permissions are not enforced here")
	}
	if s := Measure(root, nil, time.Now()); s.Bytes != 100 {
		t.Errorf("the unreadable folder is left out and the rest measured: %d", s.Bytes)
	}
}

func TestErrors_brokenWorktree(t *testing.T) {
	t.Run("DSKIX-E02: A worktree whose repository does not answer is pending", func(t *testing.T) {})
	base := t.TempDir()
	root := filepath.Join(base, "main")
	write(t, filepath.Join(root, "a.txt"), 1)
	write(t, filepath.Join(base, "wt", "broken", ".git"), 0) // a .git that is no repository
	write(t, filepath.Join(base, "wt", "broken", "f.txt"), 1)
	old := time.Now().Add(-10 * 24 * time.Hour)
	d := &config.DiskWatch{Worktrees: &config.DiskWorktrees{Paths: []string{"../wt/*"}}}
	s := Measure(root, d, time.Now())
	if len(s.Worktrees) != 1 || !slicesHas(s.Worktrees[0].Pending, "unreadable") {
		t.Fatalf("listed as unreadable: %+v", s.Worktrees)
	}
	s.Worktrees[0].Newest = old
	for _, w := range Warnings(&s, Volume{Free: 1 << 40, Total: 2 << 40}, d, time.Now()) {
		if strings.Contains(strings.Join(w.Suggest, ""), "broken") {
			t.Errorf("no command removes what could not be read: %+v", w)
		}
	}
}

func TestErrors_savedMeasureBroken(t *testing.T) {
	t.Run("DSKIX-E03: A saved measure that does not parse", func(t *testing.T) {})
	root := t.TempDir()
	write(t, File(root), 0)
	if err := os.WriteFile(File(root), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := Load(root); err == nil || s != nil {
		t.Errorf("the read fails: %v %v", s, err)
	}
}

func TestConstraints_removesNothing(t *testing.T) {
	t.Run("DSKIX-X01: Measuring removes nothing", func(t *testing.T) {})
	root := t.TempDir()
	write(t, filepath.Join(root, "node_modules", "x.js"), 4096)
	d := &config.DiskWatch{Watch: []config.DiskItem{{Name: "deps", Paths: []string{"node_modules"}, Level: "build", Max: config.Single("1KB")}}}
	s := Measure(root, d, time.Now())
	_ = Warnings(&s, Volume{Free: 1, Total: 1 << 40}, d, time.Now())
	if _, err := os.Stat(filepath.Join(root, "node_modules", "x.js")); err != nil {
		t.Errorf("every file is still there: %v", err)
	}
}

func TestConstraints_noStackKnown(t *testing.T) {
	t.Run("DSKIX-X02: No stack's output is known by itself", func(t *testing.T) {})
	root := t.TempDir()
	write(t, filepath.Join(root, "node_modules", "x.js"), 4096)
	write(t, filepath.Join(root, "target", "debug", "bin"), 4096)
	if s := Measure(root, nil, time.Now()); len(s.Items) != 0 || s.Bytes != 8192 {
		t.Errorf("nothing is an item unless declared: %+v", s)
	}
}

func TestPlan_order(t *testing.T) {
	t.Run("DSKIX-B07: The clearing plans the least important and largest idle places first", func(t *testing.T) {})
	root := "/p/main"
	now := time.Now()
	old := now.Add(-10 * 24 * time.Hour)
	s := &Snapshot{
		Items: []Item{
			{Name: "deps", Places: []Place{{Path: "node_modules", Bytes: 500, Newest: old}, {Path: "fresh/node_modules", Bytes: 900, Newest: now},
				{Path: "../wt/a/node_modules", Bytes: 700, Newest: old}}},
			{Name: "cache", Places: []Place{{Path: "coverage", Bytes: 100, Newest: old}}},
			{Name: "logs", Places: []Place{{Path: "logs", Bytes: 999, Newest: old}}},
		},
		Worktrees: []Worktree{{Path: "../wt/a", Pending: []string{"changes"}}},
	}
	d := &config.DiskWatch{Watch: []config.DiskItem{
		{Name: "deps", Level: "build"}, {Name: "cache", Level: "cache"}, {Name: "logs", Level: "record"}}}
	plan, kept := Plan(s, d, root, now, false, 0)
	if len(plan) != 2 || plan[0].Path != "coverage" || plan[1].Path != "node_modules" {
		t.Fatalf("the cache then the build: %+v", plan)
	}
	reasons := map[string]string{}
	for _, k := range kept {
		reasons[k.Path] = k.Reason
	}
	if !strings.Contains(reasons["fresh/node_modules"], "touched") || !strings.Contains(reasons["../wt/a/node_modules"], "pending") {
		t.Errorf("the fresh and the pending are kept, saying why: %+v", kept)
	}
	if few, _ := Plan(s, d, root, now, false, 50); len(few) != 1 {
		t.Errorf("stops once the bytes asked are freed: %+v", few)
	}
	if none, _ := Plan(s, d, root, now, true, 0); len(none) != 0 {
		t.Errorf("auto plans only what allows clear: auto: %+v", none)
	}
}

func TestClear_guarded(t *testing.T) {
	t.Run("DSKIX-B08: Each place is confronted again before it goes, and recorded", func(t *testing.T) {})
	root := t.TempDir()
	old := time.Now().Add(-10 * 24 * time.Hour)
	for _, d := range []string{"free", "busy", "tracked"} {
		f := filepath.Join(root, d, "x.js")
		write(t, f, 10)
		if err := os.Chtimes(f, old, old); err != nil {
			t.Fatal(err)
		}
	}
	plan := []Removal{}
	for _, d := range []string{"free", "busy", "tracked"} {
		plan = append(plan, Removal{Item: "deps", Level: "build", Regenerate: "pnpm install", Path: d, Abs: filepath.Join(root, d), Idle: time.Hour})
	}
	g := Guard{
		InUse:   func(abs string) (bool, string) { return strings.HasSuffix(abs, "busy"), "a process works there" },
		Tracked: func(abs string) bool { return strings.HasSuffix(abs, "tracked") },
	}
	now := time.Now()
	done, kept := Clear(plan, root, now, true, g)
	if len(done) != 1 || done[0].Path != "free" || done[0].Bytes != 10 || len(kept) != 2 {
		t.Fatalf("only the free one goes: %+v %+v", done, kept)
	}
	if _, err := os.Stat(filepath.Join(root, "free")); !os.IsNotExist(err) {
		t.Error("the free one is removed")
	}
	if _, err := os.Stat(filepath.Join(root, "busy")); err != nil {
		t.Error("the busy one stays")
	}
	if rec := ReadCleared(root, now.Add(-time.Minute)); len(rec) != 1 || rec[0].Regenerate != "pnpm install" || !rec[0].Auto {
		t.Errorf("recorded with how it is made again: %+v", rec)
	}
	if again := ReadCleared(root, now); len(again) != 0 {
		t.Errorf("read after the moment, nothing: %+v", again)
	}
	repo := t.TempDir()
	write(t, filepath.Join(repo, "lib", "a.go"), 1)
	git(t, repo, "init", "-q")
	git(t, repo, "add", ".")
	if !GitTracks(filepath.Join(repo, "lib")) {
		t.Error("git tracks a file under lib")
	}
	if GitTracks(t.TempDir()) {
		t.Error("outside any repository nothing is tracked")
	}
}

func TestForget(t *testing.T) {
	t.Run("DSKIX-B09: The saved measure forgets what was cleared", func(t *testing.T) {})
	s := &Snapshot{Bytes: 300, Items: []Item{{Name: "deps", Bytes: 300, IdleBytes: 300,
		Places: []Place{{Path: "a/node_modules", Bytes: 100}, {Path: "b/node_modules", Bytes: 200}}}}}
	Forget(s, []Cleared{{Path: "a/node_modules", Bytes: 100}})
	if it := s.Items[0]; it.Bytes != 200 || len(it.Places) != 1 || it.IdleBytes != 200 || s.Bytes != 200 {
		t.Errorf("only the other counts: %+v %d", it, s.Bytes)
	}
}

func TestWorktreeDirs(t *testing.T) {
	t.Run("DSKIX-B10: The project's folders are its root and its worktrees", func(t *testing.T) {})
	base := t.TempDir()
	root := filepath.Join(base, "main")
	write(t, filepath.Join(root, "a.txt"), 1)
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "add", ".")
	git(t, root, "commit", "-qm", "base")
	git(t, root, "worktree", "add", "-q", filepath.Join(base, "wt", "one"), "-b", "one")
	write(t, filepath.Join(base, "wt", "copy", "x"), 1)
	dirs := WorktreeDirs(root, &config.DiskWorktrees{Paths: []string{"../wt/*"}})
	names := map[string]int{}
	for _, d := range dirs {
		names[filepath.Base(d)]++
	}
	if len(dirs) != 3 || names["main"] != 1 || names["one"] != 1 || names["copy"] != 1 {
		t.Errorf("the root, the worktree and the copy, each once: %v", dirs)
	}
}
