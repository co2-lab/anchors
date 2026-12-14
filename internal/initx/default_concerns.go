// @anchors
//   code: DCIDF
//   ref: DFCND

package initx

import (
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
)

// defaultConcernNames are the subjects init offers every plan to answer. They cut across any
// stack — a project with no screen answers accessibility with "does not apply" in one line —,
// and the project edits the list in its own anchors.yaml: which subjects matter is its to say.
var defaultConcernNames = []string{"security", "performance", "privacy", "observability", "accessibility"}

// DefaultConcerns is the starting `concerns:` list init writes, each with its question in the
// language of the run.
func DefaultConcerns() []config.Concern {
	out := make([]config.Concern, 0, len(defaultConcernNames))
	for _, n := range defaultConcernNames {
		out = append(out, config.Concern{Name: n, Ask: i18n.T("init.concern." + n)})
	}
	return out
}

// SeedFlows writes Anchors' own flow into the project's configuration, so the project's
// anchors.yaml holds the board's flow it works by, to edit as its own (FLWCF).
func SeedFlows(cfg *config.Config) {
	if cfg.Workflow == nil {
		cfg.Workflow = &config.Workflow{}
	}
	if len(cfg.Workflow.Flows) == 0 {
		cfg.Workflow.Flows = []config.Flow{config.DefaultFlow()}
	}
}
