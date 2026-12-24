// @anchors
//   code: CNINB
//   ref: CNHLC

package health

import (
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/initx"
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

// checkFlowDeclared tells a project that declares no board flow that it works by Anchors' own,
// and how to make it its own.
func checkFlowDeclared(cfg *config.Config) []Finding {
	if cfg == nil || cfg.FlowsDeclared() {
		return nil
	}
	return []Finding{{"workflow-undeclared", Info, "workflow", i18n.T("health.workflow_undeclared")}}
}

// checkSetupDecided tells a project what of its setup nobody decided: a work mode left out of
// anchors.yaml — local by omission and by choice read the same —, and gates most of which only
// inform. The gates that measure an ingested signal are left out of the count: they inform by
// design until the suite reports. Both inform; a project started before the setup step learns
// of them without being barred.
func checkSetupDecided(cfg *config.Config) []Finding {
	if cfg == nil {
		return nil
	}
	var out []Finding
	if cfg.Workflow == nil || cfg.Workflow.Mode == "" {
		out = append(out, Finding{"workflow-mode-undeclared", Info, "workflow", i18n.T("health.workflow_mode_undeclared")})
	}
	total, informing := 0, 0
	for _, g := range cfg.Gates {
		if initx.MeasuresIngestedSignal(g.ID) || (g.Enabled != nil && !*g.Enabled) {
			continue
		}
		total++
		if !g.IsBlocking() {
			informing++
		}
	}
	if total > 0 && informing*2 > total {
		out = append(out, Finding{"gates-mostly-informing", Info, "gates", i18n.T("health.gates_mostly_informing", informing, total)})
	}
	// `codes.unique_stem` reports a shared stem as a divergence: said once, so a project that
	// meant it to bar knows the divergence of code-conforms informs.
	if cfg.UniqueStem() {
		for _, g := range cfg.Gates {
			if g.ID == "code-conforms" && g.IsBlocking() && g.ActionFor(config.LevelDivergence) != config.ActionBlock {
				out = append(out, Finding{"unique-stem-informs", Info, "codes", i18n.T("health.unique_stem_informs")})
			}
		}
	}
	return out
}
