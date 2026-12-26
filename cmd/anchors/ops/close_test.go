// @anchors
//   code: CLTSC
//   ref: CLSPC

package ops

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// closeWith runs close in a project with the stand-ins: the staged files, whether the hook is
// installed, and a runner that records each step and fails the named one.
func closeWith(t *testing.T, yaml string, staged []string, hook bool, failAt string, args ...string) (string, [][]string, error) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	var ran [][]string
	origR, origS, origH := closeRunner, stagedFiles, hooksInstalled
	t.Cleanup(func() { closeRunner, stagedFiles, hooksInstalled = origR, origS, origH })
	closeRunner = func(_ string, argv []string, _ io.Writer) error {
		ran = append(ran, argv)
		if failAt != "" && strings.Contains(strings.Join(argv, " "), failAt) {
			return errors.New("exit status 1")
		}
		return nil
	}
	stagedFiles = func(string) ([]string, error) { return staged, nil }
	hooksInstalled = func(string) bool { return hook }
	c := newCloseCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetArgs(append(args, "--root", root))
	c.SilenceUsage, c.SilenceErrors = true, true
	err := c.Execute()
	return out.String(), ran, err
}

const withSuite = "version: 2\ntests:\n  - layer: unit\n    run: \"true\"\n    run_changed: \"true {{files}}\"\n"

func TestClose_message(t *testing.T) {
	t.Run("CLSPC-B01: A message the hook would refuse stops the close first", func(t *testing.T) {})
	t.Run("CLSPC-E01: The message is given once", func(t *testing.T) {})
	_, ran, err := closeWith(t, withSuite, []string{"a.go"}, true, "", "-m", "did stuff")
	if err == nil || !strings.Contains(err.Error(), "the subject") || len(ran) != 0 {
		t.Errorf("refused before any step: %v %v", err, ran)
	}
	if _, _, err := closeWith(t, withSuite, []string{"a.go"}, true, ""); err == nil || !strings.Contains(err.Error(), "-m") {
		t.Errorf("no message: %v", err)
	}
	if _, _, err := closeWith(t, withSuite, []string{"a.go"}, true, "", "-m", "fix: x", "-F", "f"); err == nil || !strings.Contains(err.Error(), "one of them") {
		t.Errorf("both: %v", err)
	}
	if _, _, err := closeWith(t, withSuite, []string{"a.go"}, true, "", "-F", filepath.Join(t.TempDir(), "none")); err == nil || !strings.Contains(err.Error(), "-F") {
		t.Errorf("unreadable -F: %v", err)
	}
}

func TestClose_plan(t *testing.T) {
	t.Run("CLSPC-B02: The steps follow the suites and the hooks", func(t *testing.T) {})
	join := func(steps []closeStep) string {
		var out []string
		for _, s := range steps {
			out = append(out, s.Name+"="+strings.Join(s.Argv, " "))
		}
		return strings.Join(out, " | ")
	}
	if got := join(closePlan([]string{"a.go", "b.go"}, "/m", true, true)); got != "tests=anchors test --skip-fresh --changed a.go b.go | commit=git commit -F /m" {
		t.Errorf("with the hook: %s", got)
	}
	if got := join(closePlan([]string{"a.go"}, "/m", false, false)); got != "touch=anchors touch --staged | gates=anchors verify --phase pre-commit --staged --no-record | commit=git commit -F /m" {
		t.Errorf("without suites nor hook: %s", got)
	}
	out, _, _ := closeWith(t, "version: 2\n", []string{"a.go"}, false, "", "-m", "fix: x", "--dry-run")
	if !strings.Contains(out, "no suite declares `run_changed:`") {
		t.Errorf("the missing suite is said:\n%s", out)
	}
}

func TestClose_run(t *testing.T) {
	t.Run("CLSPC-B03: The first failing step stops the close", func(t *testing.T) {})
	_, ran, err := closeWith(t, withSuite, []string{"a.go"}, true, "test --skip-fresh --changed", "-m", "fix(a): the thing")
	if err == nil || !strings.Contains(err.Error(), "close stopped at tests") || len(ran) != 1 {
		t.Errorf("stopped at the tests, the commit never ran: %v %v", err, ran)
	}
	out, ran, err := closeWith(t, withSuite, []string{"a.go"}, true, "", "-m", "fix(a): the thing")
	if err != nil || len(ran) != 2 || ran[1][0] != "git" || !strings.Contains(out, "━━━ close 2/2: commit ━━━") || !strings.Contains(out, "✓ closed: committed") {
		t.Errorf("every step passed: %v %v\n%s", err, ran, out)
	}
}

func TestClose_dryRun(t *testing.T) {
	t.Run("CLSPC-B04: A dry run lists the steps", func(t *testing.T) {})
	out, ran, err := closeWith(t, withSuite, []string{"a.go", "b.go"}, true, "", "-m", "fix(a): the thing", "--dry-run")
	if err != nil || len(ran) != 0 {
		t.Fatalf("nothing runs: %v %v", err, ran)
	}
	for _, want := range []string{"· close: 2 staged file(s); the commit's hook runs the gates", "  1. tests   anchors test --skip-fresh --changed a.go b.go", "  2. commit  git commit -F "} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestClose_nothingStaged(t *testing.T) {
	t.Run("CLSPC-E02: Nothing staged, nothing closed", func(t *testing.T) {})
	_, ran, err := closeWith(t, withSuite, nil, true, "", "-m", "fix(a): the thing")
	if err == nil || !strings.Contains(err.Error(), "git add <files>") || len(ran) != 0 {
		t.Errorf("refused, nothing ran: %v %v", err, ran)
	}
}
