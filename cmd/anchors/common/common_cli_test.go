// @anchors
//   code: CCTCM
//   ref: CMCLC

package common

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/spf13/cobra"
)

// The message names the path that is not governed, so whoever reads it knows WHICH file the
// Structure does not reach — and the exit code is the one scripts branch on.
func TestErrNotGoverned_namesThePath(t *testing.T) {
	t.Run("CMCLC-B01: The not-governed error names the path", func(t *testing.T) {})
	t.Run("CMCLC-B02: The not-governed exit code is 3", func(t *testing.T) {})
	var err error = ErrNotGoverned{Path: "docs/notes.txt"}
	msg := err.Error()
	if !strings.Contains(msg, `"docs/notes.txt"`) {
		t.Errorf("the message does not name the path: %q", msg)
	}
	if !strings.Contains(msg, "not governed") {
		t.Errorf("the message does not say the path is not governed: %q", msg)
	}
	var ng ErrNotGoverned
	if !errors.As(err, &ng) || ng.Path != "docs/notes.txt" {
		t.Errorf("errors.As lost the path: %+v", ng)
	}
	if ExitNotGoverned != 3 {
		t.Errorf("ExitNotGoverned = %d; scripts branch on 3", ExitNotGoverned)
	}
}

// The two legitimate origins of an argument: relative to the ROOT (what Anchors' prompts
// print) and relative to the CWD or absolute (what a shell hands over). Both must land on
// the node ID, with forward slashes.
func TestRelTo_resolvesToTheNodeID(t *testing.T) {
	t.Run("CMCLC-B03: A root-relative path is kept, cleaned", func(t *testing.T) {})
	t.Run("CMCLC-B04: A path absent under the root is resolved from the working directory", func(t *testing.T) {})
	t.Run("CMCLC-I01: Root-relative and absolute names of one file resolve to one node", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "pkg", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "pkg", "a", "x.spec.md"), "# x\n")

	if got := RelTo(root, "pkg/a/../a/x.spec.md"); got != "pkg/a/x.spec.md" {
		t.Errorf("root-relative path: got %q", got)
	}
	if got := RelTo(root, filepath.Join(root, "pkg", "a", "x.spec.md")); got != "pkg/a/x.spec.md" {
		t.Errorf("absolute path: got %q", got)
	}
	// Not under the root and not existing: resolved against the CWD, relative to the root.
	cwd, _ := os.Getwd()
	want, err := filepath.Rel(root, filepath.Join(cwd, "ghost.ts"))
	if err != nil {
		want = "ghost.ts" // on another drive (Windows) there is no relative path: kept as given
	}
	if got := RelTo(root, "ghost.ts"); got != filepath.ToSlash(want) {
		t.Errorf("cwd-relative path: got %q, want %q", got, filepath.ToSlash(want))
	}
}

// A path that cannot be expressed relative to the root comes back as given: a relative
// root and an absolute argument cannot be related, and an empty answer would hide why.
func TestRelTo_unrelatablePathIsKept(t *testing.T) {
	t.Run("CMCLC-E01: A path that cannot be related to the root is kept as given", func(t *testing.T) {})
	if got := RelTo("relroot", "/abs/x"); got != "/abs/x" {
		t.Errorf("got %q, want the argument as given", got)
	}
}

func TestNodeExists(t *testing.T) {
	t.Run("CMCLC-B05: A node exists only by its exact identifier", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a/x.spec.md"}, {ID: "a/x.ts"}}}
	if !NodeExists(g, "a/x.ts") {
		t.Error("a node in the map was not found")
	}
	if NodeExists(g, "a/y.ts") {
		t.Error("a node absent from the map was found")
	}
	if NodeExists(nil, "a/x.ts") {
		t.Error("a nil map has no node")
	}
}

func TestRelSlug_dropsOnlyTheLastExtension(t *testing.T) {
	t.Run("CMCLC-B06: A task slug drops only the last extension", func(t *testing.T) {})
	for in, want := range map[string]string{
		"pkg/a/x.ts":      "pkg/a/x",
		"pkg/a/x.spec.md": "pkg/a/x.spec",
		"Makefile":        "Makefile",
	} {
		if got := RelSlug(in); got != want {
			t.Errorf("RelSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

// The test binary is built without -ldflags, so it carries the defaults an unstamped
// build reports.
func TestVersion_unstampedBuildSaysDev(t *testing.T) {
	t.Run("CMCLC-B07: An unstamped build says it is a development build", func(t *testing.T) {})
	if Version != "dev" || Commit != "none" || Date != "unknown" {
		t.Errorf("unstamped build reports %q / %q / %q, want dev / none / unknown", Version, Commit, Date)
	}
}

// A Windows-native path given on the command line becomes the map's form.
func TestRelTo_windowsSeparators(t *testing.T) {
	t.Run("CMCLC-B03: A root-relative path is kept, cleaned", func(t *testing.T) {})
	if runtime.GOOS != "windows" {
		t.Skip("`\\` is a separator only on Windows")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "src", "a.ts"), "x\n")
	if got := RelTo(root, `src\a.ts`); got != "src/a.ts" {
		t.Errorf("a native relative path, got %q", got)
	}
	if got := RelTo(root, filepath.Join(root, "src", "a.ts")); got != "src/a.ts" {
		t.Errorf("a native absolute path, got %q", got)
	}
}

func TestFileArgs_theListOfFiles(t *testing.T) {
	t.Run("CMCLC-B08: A list of files is read the same way by every command", func(t *testing.T) {})
	want := []string{"a.ts", "b.ts", "c.ts"}
	if got := FileArgs([]string{"a.ts", "b.ts, ,c.ts", "a.ts"}); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("each file once, in order, got %v", got)
	}
	var seen []string
	cmd := TakesFiles(&cobra.Command{Use: "x <file>...", RunE: func(_ *cobra.Command, args []string) error { seen = args; return nil }})
	cmd.SetArgs([]string{"a.ts,b.ts", "c.ts"})
	if err := cmd.Execute(); err != nil || strings.Join(seen, "|") != strings.Join(want, "|") {
		t.Errorf("the command gets the files, got %v %v", seen, err)
	}
	if cmd.Annotations[FilesAnnotation] != "true" {
		t.Error("the command is marked as taking files")
	}
}

func TestTakesFiles_fromFile(t *testing.T) {
	t.Run("CMCLC-B12: A command that takes files reads them from a list too", func(t *testing.T) {})
	list := filepath.Join(t.TempDir(), "list.txt")
	if err := os.WriteFile(list, []byte("  a.ts \n\n# skipped\nb.ts\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(stdin string, args ...string) ([]string, error) {
		var seen []string
		cmd := TakesFiles(&cobra.Command{Use: "x <file>...", Args: cobra.MinimumNArgs(1),
			RunE: func(_ *cobra.Command, args []string) error { seen = args; return nil }})
		cmd.SetArgs(args)
		cmd.SetIn(strings.NewReader(stdin))
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		err := cmd.Execute()
		return seen, err
	}
	if got, err := run("", "--from-file", list); err != nil || strings.Join(got, "|") != "a.ts|b.ts" {
		t.Errorf("the list alone passes the count check and gives its paths, got %v %v", got, err)
	}
	if got, err := run("a.ts\nb.ts\n", "c.ts", "--from-file", "-"); err != nil || strings.Join(got, "|") != "c.ts|a.ts|b.ts" {
		t.Errorf("stdin after the arguments, got %v %v", got, err)
	}
	if _, err := run("", "--from-file", list+".gone"); err == nil || !strings.Contains(err.Error(), "--from-file") {
		t.Errorf("a missing list fails naming it, got %v", err)
	}
}

func TestExitCode(t *testing.T) {
	t.Run("CMCLC-B09: An exit code is an error carrying the code", func(t *testing.T) {})
	var err error = ExitCode{Code: 4}
	var ec ExitCode
	if err.Error() != "exit status 4" || !errors.As(err, &ec) || ec.Code != 4 {
		t.Errorf("got %v %+v", err, ec)
	}
}

func TestLoadConfig_absentOrBroken(t *testing.T) {
	t.Run("CMCLC-B10: A configuration that does not load is an error, an absent one is not", func(t *testing.T) {})
	if cfg, err := LoadConfig(t.TempDir()); cfg != nil || err != nil {
		t.Errorf("absent: nil, nil — got %v %v", cfg, err)
	}
	ok := t.TempDir()
	if err := os.WriteFile(filepath.Join(ok, "anchors.yaml"), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, err := LoadConfig(ok); cfg == nil || err != nil {
		t.Errorf("valid: loads — got %v %v", cfg, err)
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "anchors.yaml"), []byte("version: 8\nnot_a_field: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(bad); err == nil || !strings.Contains(err.Error(), "not_a_field") {
		t.Errorf("broken: its error — got %v", err)
	}
}

func TestExpandFolders(t *testing.T) {
	t.Run("CMCLC-B11: A folder argument is replaced by the map's files inside it, sorted; a file, or what names nothing, is kept", func(t *testing.T) {})
	root := t.TempDir()
	for _, p := range []string{"apps/mobile/.maestro/a.yaml", "apps/mobile/.maestro/b.yaml", "apps/web/c.ts"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "apps/mobile/.maestro/b.yaml"}, {ID: "apps/mobile/.maestro/a.yaml"}, {ID: "apps/web/c.ts"}}}
	got := ExpandFolders(root, []string{"apps/mobile/.maestro", "apps/web/c.ts", "gone"}, g)
	if strings.Join(got, ",") != "apps/mobile/.maestro/a.yaml,apps/mobile/.maestro/b.yaml,apps/web/c.ts,gone" {
		t.Errorf("%v", got)
	}
}

// gitRepo is a repository with one committed file.
func gitRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	for _, f := range []string{"kept.txt", "changed.txt", "staged.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-q", "-m", "base"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return root
}

func TestResolveChanged_fromTheDiff(t *testing.T) {
	t.Run("CMCLC-B13: --changed alone takes what the worktree changed", func(t *testing.T) {})
	root := gitRepo(t)
	if _, err := ResolveChanged(root, []string{FromDiff}); err == nil || !strings.Contains(err.Error(), "nothing changed against HEAD") {
		t.Errorf("a clean repository is refused: %v", err)
	}
	_ = os.WriteFile(filepath.Join(root, "changed.txt"), []byte("b\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "staged.txt"), []byte("b\n"), 0o644)
	_ = exec.Command("git", "-C", root, "add", "staged.txt").Run()
	_ = os.WriteFile(filepath.Join(root, "new.txt"), []byte("n\n"), 0o644)
	got, err := ResolveChanged(root, []string{FromDiff})
	if err != nil || strings.Join(got, ",") != "changed.txt,new.txt,staged.txt" {
		t.Errorf("alone: %v %v", got, err)
	}
	if got, _ := ResolveChanged(root, []string{FromDiff, "kept.txt"}); strings.Join(got, ",") != "kept.txt" {
		t.Errorf("beside a file, the file: %v", got)
	}
	if got, _ := ResolveChanged(root, []string{"a", "b"}); strings.Join(got, ",") != "a,b" {
		t.Errorf("without the sentinel, the list as it is: %v", got)
	}
	c := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	var changed []string
	c.Flags().StringSliceVar(&changed, "changed", nil, "")
	ChangedFlagDefault(c)
	c.SetArgs([]string{"--changed"})
	if err := c.Execute(); err != nil || len(changed) != 1 || changed[0] != FromDiff {
		t.Errorf("the flag stands alone: %v %v", changed, err)
	}
}
