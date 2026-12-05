// @anchors
//   code: MDTSB
//   ref: MDLOU

package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runModule(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newModuleCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestModuleCmd(t *testing.T) {
	t.Run("MDLOU-B01: module list says each module Anchors has with how many gates it holds", func(t *testing.T) {
		out, err := runModule(t, "list")
		if err != nil || !strings.Contains(out, "architecture  ") {
			t.Errorf("%v %s", err, out)
		}
	})
	t.Run("MDLOU-B02: module show says each gate, which the project declares, the method guide in effect, and the block that adopts the module with its severity lowered and the gates not declared yet", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\ngates:\n  - name: matrix-floor\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := runModule(t, "show", "architecture", "--root", root)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"✓ matrix-floor on adr", "matrix-honours-guide (judgment)", "method guide: https://", "(the one Anchors ships)", "modules:\n  architecture:\n    severity: { fail: inform, pending: inform }", "  - name: matrix-history\n    blocking: true", "  - name: trigger-judged\n"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in\n%s", want, out)
			}
		}
		if strings.Contains(out, "  - name: matrix-floor\n") {
			t.Error("a gate the project declares is not offered again")
		}
	})
	t.Run("MDLOU-E01: A module Anchors does not have fails naming the ones it has", func(t *testing.T) {
		if _, err := runModule(t, "show", "cost", "--root", t.TempDir()); err == nil || !strings.Contains(err.Error(), "Anchors has: architecture, risk") {
			t.Errorf("%v", err)
		}
	})
}
