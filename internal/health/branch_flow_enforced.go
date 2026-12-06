// @anchors
//   code: BFEIB
//   ref: BFEBR

package health

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
)

// --- is the branch flow enforced where the work merges? ---
//
// The branch flow — which branch takes which, what each must carry back (`propagate`) — is
// confronted in three places: the pull request (`anchors branch check` in the CI), the push
// that reaches a branch (`branch check --push`), and the pre-push hook. The hook is the
// author's own and `--no-verify` skips it; only the CI's check, required by the branch's
// protection, keeps a merge out. A flow declared and run by no CI is a flow nobody enforces,
// and nothing says so: the work merges as if the flow allowed it.

// ciFiles are the CI definitions read: GitHub's workflows and the single files of the other
// common CIs.
func ciFiles(root string) []string {
	var out []string
	for _, pat := range []string{".github/workflows/*.yml", ".github/workflows/*.yaml"} {
		m, _ := filepath.Glob(filepath.Join(root, pat))
		out = append(out, m...)
	}
	for _, f := range []string{".gitlab-ci.yml", ".circleci/config.yml", "bitbucket-pipelines.yml", "azure-pipelines.yml", "Jenkinsfile"} {
		if _, err := os.Stat(filepath.Join(root, f)); err == nil {
			out = append(out, filepath.Join(root, f))
		}
	}
	return out
}

// checkBranchFlowEnforced warns when the project declares a branch flow and no CI file runs
// `anchors branch check`.
func checkBranchFlowEnforced(cfg *config.Config, root string) []Finding {
	if cfg == nil || cfg.BranchFlow == nil {
		return nil
	}
	for _, f := range ciFiles(root) {
		if b, err := os.ReadFile(f); err == nil && strings.Contains(string(b), "anchors branch check") {
			return nil
		}
	}
	return []Finding{{"branch-flow-unenforced", Warn, config.DefaultFile, i18n.T("health.branch_flow_unenforced")}}
}
