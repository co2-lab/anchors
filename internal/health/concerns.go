// @anchors
//   code: CNINB
//   ref: CNHLC

package health

import (
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// checkConcerns tells a project that writes plans and declares no `concerns:` that nothing asks
// its plans about security, performance or any subject that cuts across them — once, with how
// to declare them. A project with no plan is not told: there is nothing to answer.
func checkConcerns(cfg *config.Config, g *mapx.Graph) []Finding {
	if g == nil || len(cfg.ConcernNames()) > 0 {
		return nil
	}
	for _, n := range g.Nodes {
		if n.Kind == mapx.KindPlan {
			return []Finding{{"concerns-undeclared", Info, "concerns", i18n.T("health.concerns_undeclared")}}
		}
	}
	return nil
}
