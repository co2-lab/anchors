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
