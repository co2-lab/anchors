// @anchors
//   code: UOTNT
//   ref: UOSNT

package quality

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// opsProject is lookupProject with the map's rebuild stood in, a plan in the progress file,
// and the test case frame declared when frame is set.
func opsProject(t *testing.T, frame bool) (string, *int) {
	t.Helper()
	dir := lookupProject(t)
	if frame {
		yaml, _ := os.ReadFile(filepath.Join(dir, "anchors.yaml"))
		y := strings.Replace(string(yaml), "dialect:\n", "dialect:\n  tests:\n    pattern: 't\\.Run\\('\n    case_template: |\n      func Test{{ident}}(t *testing.T) {\n      \tt.Run(\"{{code}}: {{title}}\", func(t *testing.T) {})\n      }\n", 1)
		if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte(y), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "anchors.progress.md"), []byte("## LOGIN — login (plan: src/login.spec.md) — 0% (0/1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	builds := 0
	orig := rebuildMap
	t.Cleanup(func() { rebuildMap = orig })
	rebuildMap = func(string, io.Writer) error { builds++; return nil }
	return dir, &builds
}

func exists(dir, rel string) bool {
	_, err := os.Stat(filepath.Join(dir, rel))
	return err == nil
}

func TestUnitMove(t *testing.T) {
	t.Run("UOSNT-B01: Move takes every piece of the unit into the folder", func(t *testing.T) {})
	t.Run("UOSNT-B02: The lines that still name an old path are listed", func(t *testing.T) {})
	dir, builds := opsProject(t, false)
	if err := os.WriteFile(filepath.Join(dir, "src/other.go"), []byte("package src\n\nimport \"x/src/login\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runQ(t, newUnitRelocateCmd(), "src/login.go", "auth", "--root", dir, "--dry-run")
	if err != nil || !strings.Contains(out, "  src/login.spec.md → auth/login.spec.md") || !strings.Contains(out, "(dry run: 4 file(s) of LOGIN would move)") || !exists(dir, "src/login.go") {
		t.Fatalf("dry run lists and moves nothing: %v\n%s", err, out)
	}
	out, err = runQ(t, newUnitRelocateCmd(), "LOGIN", "auth", "--root", dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"auth/login.spec.md", "auth/login.feature", "auth/login_test.go", "auth/login.go"} {
		if !exists(dir, f) {
			t.Errorf("%s not moved:\n%s", f, out)
		}
	}
	if exists(dir, "src/login.go") || *builds != 1 {
		t.Errorf("the old file stays or the map was not rebuilt (%d)", *builds)
	}
	prog, _ := os.ReadFile(filepath.Join(dir, "anchors.progress.md"))
	if !strings.Contains(string(prog), "(plan: auth/login.spec.md)") {
		t.Errorf("the plan's path did not follow:\n%s", prog)
	}
	if !strings.Contains(out, "src/other.go:3") || !strings.Contains(out, "still naming an old path") {
		t.Errorf("the import naming the old path is listed:\n%s", out)
	}
	if _, err := runQ(t, newUnitRelocateCmd(), "NOPE", "auth", "--root", dir); err == nil || !strings.Contains(err.Error(), "map build") {
		t.Errorf("an unknown unit is refused: %v", err)
	}
}

func TestUnitRename(t *testing.T) {
	t.Run("UOSNT-B03: Rename gives each piece the new name in its folder", func(t *testing.T) {})
	dir, _ := opsProject(t, false)
	out, err := runQ(t, newUnitRenameCmd(), "src/login.go", "signin", "--root", dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"src/signin.spec.md", "src/signin.feature", "src/signin_test.go", "src/signin.go"} {
		if !exists(dir, f) {
			t.Errorf("%s missing:\n%s", f, out)
		}
	}
	if _, err := runQ(t, newUnitRenameCmd(), "OTHER", "a/b", "--root", dir); err == nil || !strings.Contains(err.Error(), "unit move") {
		t.Errorf("a path is refused: %v", err)
	}
}

func TestUnitRemove(t *testing.T) {
	t.Run("UOSNT-B04: Remove is refused while another file cites the unit", func(t *testing.T) {})
	dir, builds := opsProject(t, false)
	out, err := runQ(t, newUnitRemoveCmd(), "LOGIN", "--root", dir)
	if err == nil || !strings.Contains(err.Error(), "cited by") || !strings.Contains(out, "src/other.go") || !exists(dir, "src/login.go") {
		t.Errorf("refused naming the citer: %v\n%s", err, out)
	}
	out, err = runQ(t, newUnitRemoveCmd(), "OTHER", "--root", dir)
	if err != nil || exists(dir, "src/other.go") || *builds != 1 || !strings.Contains(out, "1 file(s) of OTHER removed") {
		t.Errorf("an uncited unit goes: %v\n%s", err, out)
	}
}

func TestRuleAdd(t *testing.T) {
	t.Run("UOSNT-B05: rule add writes the next code in the spec, the feature and the test", func(t *testing.T) {})
	t.Run("UOSNT-E01: The rule is one line, after a first one written by hand", func(t *testing.T) {})
	dir, _ := opsProject(t, true)
	out, err := runQ(t, newRuleCmd(), "add", "src/login.go", "Three wrong passwords lock the account", "--root", dir)
	if err != nil {
		t.Fatal(err)
	}
	spec, _ := os.ReadFile(filepath.Join(dir, "src/login.spec.md"))
	feat, _ := os.ReadFile(filepath.Join(dir, "src/login.feature"))
	test, _ := os.ReadFile(filepath.Join(dir, "src/login_test.go"))
	if !strings.Contains(string(spec), "| `LOGIN-B02` | locks |\n| `LOGIN-B03` | Three wrong passwords lock the account |") {
		t.Errorf("spec row:\n%s", spec)
	}
	if !strings.Contains(string(feat), "  @LOGIN-B03 @unit-level\n  Scenario: Three wrong passwords lock the account\n") {
		t.Errorf("scenario:\n%s", feat)
	}
	if !strings.Contains(string(test), "func TestLOGINB03(t *testing.T) {\n\tt.Run(\"LOGIN-B03: Three wrong passwords lock the account\"") {
		t.Errorf("test case:\n%s", test)
	}
	if !strings.HasPrefix(out, "LOGIN-B03 — ") {
		t.Errorf("says the code:\n%s", out)
	}
	if _, err := runQ(t, newRuleCmd(), "add", "LOGIN", "a | b", "--root", dir); err == nil {
		t.Errorf("a `|` is refused")
	}
	if _, err := runQ(t, newRuleCmd(), "add", "OTHER", "x", "--root", dir); err == nil || !strings.Contains(err.Error(), "no spec") {
		t.Errorf("no spec: %v", err)
	}
	if _, _, _, err := nextRule("# X\n", "X"); err == nil || !strings.Contains(err.Error(), "by hand") {
		t.Errorf("a spec with no rule: %v", err)
	}
	dir2, _ := opsProject(t, false)
	out, _ = runQ(t, newRuleCmd(), "add", "LOGIN", "y", "--root", dir2, "--dry-run")
	if !strings.Contains(out, "declare `dialect.tests.case_template`") || !strings.Contains(out, "(dry run: nothing written)") {
		t.Errorf("without the frame the test is left to write, said:\n%s", out)
	}
}
