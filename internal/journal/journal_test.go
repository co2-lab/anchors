// @anchors
//   code: JRNLB
//   ref: JRNLA

package journal

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDir(t *testing.T) {
	t.Run("JRNLA-B01: The journal lives in git's common folder, or in the user's cache", func(t *testing.T) {})
	t.Setenv(DirEnv, "")
	repo := t.TempDir()
	if err := exec.Command("git", "init", "-q", repo).Run(); err != nil {
		t.Skip("no git here")
	}
	d := Dir(repo)
	if !strings.HasSuffix(filepath.ToSlash(d), ".git/anchors/journal") {
		t.Errorf("inside git, under the common folder: %s", d)
	}
	out := t.TempDir()
	cache, _ := os.UserCacheDir()
	if d := Dir(out); cache != "" && !strings.HasPrefix(d, filepath.Join(cache, "anchors", "journal")) {
		t.Errorf("outside git, in the user's cache: %s", d)
	}
	t.Setenv(DirEnv, "/somewhere")
	if Dir(repo) != "/somewhere" {
		t.Error("ANCHORS_JOURNAL_DIR names another folder")
	}
}

func TestBeginAddEnd(t *testing.T) {
	t.Run("JRNLA-B02: A run is opened with its command, session and parent", func(t *testing.T) {})
	t.Run("JRNLA-B03: Findings sum per gate, waivers are kept by name", func(t *testing.T) {})
	t.Run("JRNLA-B04: Ending a run writes it with its result", func(t *testing.T) {})
	dir := t.TempDir()
	t.Setenv(DirEnv, dir)
	t.Setenv("ANCHORS_SESSION", "s1")
	t.Setenv("HOST_SID", "h1")
	t.Setenv(ParentEnv, "p0")
	AddFindings(GateFindings{Gate: "x", Failures: 1}) // no run under way: nothing
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	wt := t.TempDir()
	Begin(wt, "anchors check", []string{"changed"}, []string{"a.go"}, []string{"WORKR-T07"}, Settings{SessionEnv: "HOST_SID"}, now)
	if CurrentID() == "" {
		t.Fatal("a run is under way")
	}
	if len(ids(dir)) != 0 {
		t.Error("nothing is written before the end")
	}
	AddFindings(GateFindings{Gate: "tests-green", Failures: 1, Blocking: 1})
	AddFindings(GateFindings{Gate: "tests-green", Pending: 2})
	AddWaivers("gofmt@ABCDE")
	AddMarks("fix-turn")
	End(1, now.Add(1500*time.Millisecond))
	l, err := Read(dir, "", 0)
	if err != nil || len(l.Runs) != 1 {
		t.Fatalf("one run written: %v %+v", err, l)
	}
	r := l.Runs[0]
	if r.Protocol != Protocol || r.Command != "anchors check" || r.Result != "failed" || r.Exit != 1 || r.DurationMs != 1500 || r.Parent != "p0" {
		t.Errorf("the run: %+v", r)
	}
	if r.Worktree != wt {
		t.Errorf("the worktree it ran in: %q", r.Worktree)
	}
	if r.Session.Anchors != "s1" || r.Session.External != "h1" {
		t.Errorf("the session: %+v", r.Session)
	}
	// Without session_env, or with its variable empty, the id comes from ANCHORS_EXTERNAL_SESSION.
	t.Setenv(ExternalSessionEnv, "x9")
	for _, set := range []Settings{{}, {SessionEnv: "UNSET_SID"}} {
		Begin(wt, "anchors test", nil, nil, nil, set, now)
		End(0, now.Add(time.Second))
	}
	l2, _ := Read(dir, "", 0)
	fixed := 0
	for _, x := range l2.Runs {
		if x.Command == "anchors test" && x.Session.External == "x9" {
			fixed++
		}
	}
	if fixed != 2 {
		t.Errorf("the fixed variable: %+v", l2.Runs)
	}
	if len(r.Findings) != 1 || r.Findings[0].Failures != 1 || r.Findings[0].Pending != 2 || r.Findings[0].Blocking != 1 {
		t.Errorf("findings summed per gate: %+v", r.Findings)
	}
	if !reflect.DeepEqual(r.Marks, []string{"fix-turn"}) {
		t.Errorf("marks: %v", r.Marks)
	}
	if !reflect.DeepEqual(r.Waivers, []string{"gofmt@ABCDE"}) {
		t.Errorf("waivers: %v", r.Waivers)
	}
	if CurrentID() != "" {
		t.Error("no run under way after the end")
	}
}

func writeRun(t *testing.T, dir string, at time.Time) string {
	t.Helper()
	r := &Run{Protocol: Protocol, ID: newID(at), Command: "anchors x", Result: "ok", StartedAt: at}
	if err := Write(dir, r); err != nil {
		t.Fatal(err)
	}
	return r.ID
}

func TestTrim(t *testing.T) {
	t.Run("JRNLA-B05: The journal keeps the newest runs and none too old", func(t *testing.T) {})
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	old := writeRun(t, dir, now.Add(-40*24*time.Hour))
	var recent []string
	for i := 4; i >= 1; i-- {
		recent = append(recent, writeRun(t, dir, now.Add(-time.Duration(i)*time.Hour)))
	}
	if err := Trim(dir, Settings{Keep: 3}, now); err != nil {
		t.Fatal(err)
	}
	got := ids(dir)
	if !reflect.DeepEqual(got, recent[1:]) {
		t.Errorf("the three newest remain: %v (old %s)", got, old)
	}
	if s := SettingsOf(nil); s.Keep != DefaultKeep || s.MaxAge != DefaultMaxAge {
		t.Errorf("defaults: %+v", s)
	}
}

func TestRead(t *testing.T) {
	t.Run("JRNLA-B06: Reading after a cursor", func(t *testing.T) {})
	dir := t.TempDir()
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	a := writeRun(t, dir, now)
	b := writeRun(t, dir, now.Add(time.Second))
	broken := newID(now.Add(2 * time.Second))
	if err := os.WriteFile(filepath.Join(dir, broken+".json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := writeRun(t, dir, now.Add(3*time.Second))
	l, err := Read(dir, a, 0)
	if err != nil || len(l.Runs) != 2 || l.Runs[0].ID != b || l.Runs[1].ID != c || l.Cursor != c || l.Gap {
		t.Errorf("after a: %v %+v", err, l)
	}
	if !reflect.DeepEqual(l.Unreadable, []string{broken}) {
		t.Errorf("the broken file is named: %v", l.Unreadable)
	}
	if l, _ := Read(dir, a, 1); len(l.Runs) != 1 || l.Cursor != b {
		t.Errorf("a limit stops at the oldest after the cursor: %+v", l)
	}
	if l, _ := Read(dir, "20000101T000000.000000000Z-00000000", 0); !l.Gap {
		t.Error("a cursor older than every run answers a gap")
	}
}

func TestOpen(t *testing.T) {
	t.Run("JRNLA-B07: Opening keeps only the project's files and the command's steps", func(t *testing.T) {})
	dir := t.TempDir()
	t.Setenv(DirEnv, dir)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, c := range map[string]string{"anchors.yaml": "version: 1\nlayers: {}\n", "src/a.go": "package a\n"} {
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "b.go")
	_ = os.WriteFile(outside, []byte("x"), 0o644)
	Open(root, "anchors check", []string{"changed"}, []string{"src/a.go", filepath.Join(root, "src", "a.go"), outside, "free text", "--x"}, time.Now())
	mu.Lock()
	r := current
	mu.Unlock()
	if r == nil {
		t.Fatal("a run is open")
	}
	if !reflect.DeepEqual(r.Files, []string{"src/a.go"}) {
		t.Errorf("only the project's file, once: %v", r.Files)
	}
	if len(r.Steps) == 0 {
		t.Errorf("anchors check is the work of some step of the process: %v", r.Steps)
	}
	End(0, time.Now())

	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 1\nlayers: {}\njournal:\n  enabled: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	Open(root, "anchors check", nil, nil, time.Now())
	if CurrentID() != "" {
		t.Error("journal.enabled: false opens no run")
	}
	Open(t.TempDir(), "anchors check", nil, nil, time.Now())
	if CurrentID() != "" {
		t.Error("a folder with no anchors.yaml opens no run")
	}
	if commandWords("anchors work <step> --for x") != "anchors work" {
		t.Error("the command up to its first placeholder")
	}
}

func TestSchemas(t *testing.T) {
	t.Run("JRNLA-B08: The schemas name every field written", func(t *testing.T) {})
	for file, typ := range map[string]reflect.Type{"anchors.run.v1.schema.json": reflect.TypeOf(Run{}), "anchors.journal.v1.schema.json": reflect.TypeOf(List{})} {
		b, err := os.ReadFile(filepath.Join("..", "..", "protocols", file))
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Properties map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(b, &schema); err != nil {
			t.Fatal(err)
		}
		var fields []string
		for i := 0; i < typ.NumField(); i++ {
			fields = append(fields, strings.Split(typ.Field(i).Tag.Get("json"), ",")[0])
		}
		for _, f := range fields {
			if _, ok := schema.Properties[f]; !ok {
				t.Errorf("%s does not name %s", file, f)
			}
		}
		if len(fields) != len(schema.Properties) {
			t.Errorf("%s names %d fields, %d are written", file, len(schema.Properties), len(fields))
		}
	}
}

func TestEndUnwritable(t *testing.T) {
	t.Run("JRNLA-E01: A journal that cannot be written costs the command nothing", func(t *testing.T) {})
	f := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(DirEnv, filepath.Join(f, "journal"))
	Begin(t.TempDir(), "anchors x", nil, nil, nil, Settings{}, time.Now())
	End(0, time.Now())
	if _, err := os.Stat(filepath.Join(f, "journal")); err == nil {
		t.Error("nothing is written")
	}
}
