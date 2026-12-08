// @anchors
//   code: BFETB
//   ref: BFEBR

package health

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func TestBranchFlowEnforced(t *testing.T) {
	flow := &config.Config{BranchFlow: &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"production": {To: []string{"review"}}}}}
	write := func(t *testing.T, root, rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("BFEBR-B01: A declared flow no CI runs is warned", func(t *testing.T) {
		root := t.TempDir()
		write(t, root, ".github/workflows/ci.yml", "jobs:\n  t:\n    steps:\n      - run: go test ./...\n")
		f := checkBranchFlowEnforced(flow, root)
		if len(f) != 1 || f[0].Check != "branch-flow-unenforced" || !strings.Contains(f[0].Detail, "--no-verify") {
			t.Errorf("%+v", f)
		}
	})
	t.Run("BFEBR-B02: A flow a CI runs, or no flow, leaves no finding", func(t *testing.T) {
		gh := t.TempDir()
		write(t, gh, ".github/workflows/flow.yaml", "      - run: anchors branch check\n")
		gl := t.TempDir()
		write(t, gl, ".gitlab-ci.yml", "flow:\n  script: anchors branch check\n")
		for _, root := range []string{gh, gl} {
			if f := checkBranchFlowEnforced(flow, root); len(f) != 0 {
				t.Errorf("%s: %+v", root, f)
			}
		}
		if f := checkBranchFlowEnforced(&config.Config{}, t.TempDir()); len(f) != 0 {
			t.Errorf("no flow: %+v", f)
		}
	})
}
