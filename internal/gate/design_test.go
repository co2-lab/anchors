// @anchors
//   code: DGTDS
//   ref: DSGTD

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

func designGraph() *mapx.Graph {
	return &mapx.Graph{Nodes: []mapx.Node{
		{ID: "design/tokens/color.json", Kind: "design", Items: map[string]scan.Item{"token:color.bg.app": {}, "token:space.md": {}}},
		{ID: "design/frames/CRDTS-S01.png", Kind: "design"},
		{ID: "design/frames/Button.CRDTS-S02.png", Kind: "design"},
		{ID: "design/components.yaml", Kind: "design", Items: map[string]scan.Item{"component:Button": {Code: "BTNUI"}}},
		{ID: "button.spec.md", Kind: mapx.KindSpec, Code: "BTNUI"},
	}}
}

func designCfg() *config.Config {
	return &config.Config{Layers: map[string]config.Layer{"tokens": {Kind: "design", TokenPattern: `token\(["']([\w.]+)["']\)`}}}
}

func TestDesignGates(t *testing.T) {
	g := designGraph()
	code := mapx.Node{ID: "src/Screen.tsx", Kind: mapx.KindCode}
	spec := mapx.Node{ID: "credits.spec.md", Kind: mapx.KindSpec, Code: "CRDTS"}
	states := "## States\n\n| CRDTS-S01 | empty |\n| CRDTS-S02 | loaded |\n"
	t.Run("DSGTD-B01: Every token the code uses is defined, every state has its frame, every component a spec; with no pattern, no state or no frame the gate is skipped", func(t *testing.T) {
		if v, msg := checkTokenDefined(`bg={token("color.bg.app")} pad={token('space.md')}`, code, "", g, designCfg()); v != Pass {
			t.Errorf("tokens: %s %s", v, msg)
		}
		if v, msg := checkStatesDesigned(states, spec, "", g, nil); v != Pass {
			t.Errorf("states: %s %s", v, msg)
		}
		if v, msg := checkInventorySpecified("", g.Nodes[3], "", g, nil); v != Pass {
			t.Errorf("components: %s %s", v, msg)
		}
		if v, _ := checkTokenDefined(`token("x")`, code, "", g, &config.Config{}); v != Skip {
			t.Errorf("no pattern: %s", v)
		}
		if v, _ := checkStatesDesigned(states, spec, "", &mapx.Graph{Nodes: []mapx.Node{spec}}, nil); v != Skip {
			t.Errorf("no frame: %s", v)
		}
	})
	t.Run("DSGTD-E01: A token the design lacks, a state with no frame, and a component with no spec fail naming each", func(t *testing.T) {
		if v, msg := checkTokenDefined(`token("color.bg.gone")`, code, "", g, designCfg()); v != Fail || !strings.Contains(msg, "color.bg.gone") {
			t.Errorf("tokens: %s %s", v, msg)
		}
		if v, msg := checkStatesDesigned(states+"| CRDTS-S03 | error |\n", spec, "", g, nil); v != Fail || !strings.Contains(msg, "CRDTS-S03") {
			t.Errorf("states: %s %s", v, msg)
		}
		inv := mapx.Node{ID: "c.yaml", Kind: "design", Items: map[string]scan.Item{"component:Card": {Code: "CARDX"}}}
		if v, msg := checkInventorySpecified("", inv, "", g, nil); v != Fail || !strings.Contains(msg, "Card (CARDX)") {
			t.Errorf("components: %s %s", v, msg)
		}
	})
}
