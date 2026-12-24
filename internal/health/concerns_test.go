// @anchors
//   code: CNTHC
//   ref: CNHLC

package health

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
)

func TestCheckConcerns(t *testing.T) {
	t.Run("CNHLC-B01: A project with plans and no concerns is told how to declare them", func(t *testing.T) {})
	withPlan := &mapx.Graph{Nodes: []mapx.Node{{ID: "plans/a.md", Kind: mapx.KindPlan}}}
	got := checkConcerns(&config.Config{}, withPlan)
	if len(got) != 1 || got[0].Check != "concerns-undeclared" || got[0].Severity != Info ||
		!strings.Contains(got[0].Detail, "concerns:") || !strings.Contains(got[0].Detail, "plan-concerns") {
		t.Fatalf("a project with plans and no concerns is told: %+v", got)
	}
	declared := &config.Config{Concerns: []config.Concern{{Name: "security"}}}
	noPlan := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec}}}
	for name, n := range map[string]int{
		"declared": len(checkConcerns(declared, withPlan)),
		"no plan":  len(checkConcerns(nil, noPlan)),
		"no map":   len(checkConcerns(nil, nil)),
	} {
		if n != 0 {
			t.Errorf("%s: nothing is said, got %d", name, n)
		}
	}
}

func TestCheckFlowDeclared(t *testing.T) {
	t.Run("CNHLC-B02: A project with no board flow is told how to declare it", func(t *testing.T) {})
	got := checkFlowDeclared(&config.Config{})
	if len(got) != 1 || got[0].Check != "workflow-undeclared" || !strings.Contains(got[0].Detail, "anchors workflow --yaml") {
		t.Fatalf("told how to declare it: %+v", got)
	}
	own := &config.Config{Workflow: &config.Workflow{Flows: []config.Flow{config.DefaultFlow()}}}
	if len(checkFlowDeclared(own)) != 0 {
		t.Error("a declared flow says nothing")
	}
}

func TestCheckSetupDecided(t *testing.T) {
	t.Run("CNHLC-B03: What of the setup nobody decided is told, and bars nothing", func(t *testing.T) {})
	yes, no := true, false
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "a", ID: "a"}, {Name: "b", ID: "b", Blocking: &yes}, {Name: "c", ID: "c"},
		{Name: "tests-green", ID: "tests-green"}, {Name: "d", ID: "d", Enabled: &no},
	}}
	got := map[string]Finding{}
	for _, f := range checkSetupDecided(cfg) {
		got[f.Check] = f
	}
	if f, ok := got["workflow-mode-undeclared"]; !ok || f.Severity != Info {
		t.Errorf("no work mode declared is told as information: %+v", got)
	}
	if f, ok := got["gates-mostly-informing"]; !ok || f.Severity != Info || !strings.Contains(f.Detail, "2") || !strings.Contains(f.Detail, "3") {
		t.Errorf("2 of 3 gates inform (the signal gate and the disabled one left out): %+v", got)
	}
	cfg.Workflow = &config.Workflow{Mode: config.ModeLocal}
	cfg.Gates[0].Blocking = &yes
	if f := checkSetupDecided(cfg); len(f) != 0 {
		t.Errorf("a decided mode and gates that mostly bar are told nothing: %+v", f)
	}
	t.Run("CNHLC-E01: With no configuration, the setup check tells nothing", func(t *testing.T) {})
	if f := checkSetupDecided(nil); f != nil {
		t.Errorf("no configuration, nothing to tell: %+v", f)
	}
}

func TestCheckSetupDecided_uniqueStem(t *testing.T) {
	t.Run("CNHLC-B04: unique_stem with divergences that inform is said", func(t *testing.T) {})
	cfg := &config.Config{Workflow: &config.Workflow{Mode: config.ModeLocal}, Codes: &config.CodesConfig{UniqueStem: true},
		Gates: []config.Gate{{ID: "code-conforms", Name: "code-conforms", Blocking: config.Bool(true)}}}
	has := func() bool {
		for _, f := range checkSetupDecided(cfg) {
			if f.Check == "unique-stem-informs" {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Error("divergence informs: said")
	}
	cfg.Gates[0].Severity = &config.Severity{Divergence: config.ActionBlock}
	if has() {
		t.Error("divergence bars: nothing to say")
	}
}
