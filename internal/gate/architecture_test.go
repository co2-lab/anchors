// @anchors
//   code: ARTSA
//   ref: ARGTR

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

func archGraph() *mapx.Graph {
	return &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "arch.spec.md", Kind: mapx.KindSpec, Code: "ARQSY", Architecture: &scan.Architecture{Level: "1-2", Element: "software-system",
				Containers: []scan.ArchContainer{
					{Name: "app", Layers: []string{"screen"}, Data: nil},
					{Name: "backend", Layers: []string{"handler"}, Data: []string{"dynamodb:Credits"}},
				},
				Relations: []scan.ArchRelation{{From: "app", To: "backend", Protocol: "HTTPS", Operation: "getCredits"}},
			}},
			{ID: "backend.spec.md", Kind: mapx.KindSpec, Code: "ARQBK", Parent: "ARQSY", Architecture: &scan.Architecture{Level: "3", Element: "container", Details: "backend",
				Components: []scan.ArchComponent{{Container: "backend", Name: "credits", Spec: "GCRSC"}},
			}},
			{ID: "credits.spec.md", Kind: mapx.KindSpec, Code: "GCRSC"},
			{ID: "api.openapi.yaml", Kind: "contract", Items: map[string]scan.Item{"operation:getCredits": {}}},
			{ID: "app/Screen.tsx", Kind: mapx.KindCode, Layer: "screen"},
			{ID: "backend/handler.ts", Kind: mapx.KindCode, Layer: "handler"},
		},
		Edges: []mapx.Edge{{From: "app/Screen.tsx", To: "backend/handler.ts", Type: mapx.EdgeDependsOn}},
	}
}

func archCfg() *config.Config {
	return &config.Config{Layers: map[string]config.Layer{"screen": {Kind: "code"}, "handler": {Kind: "code"}, "spec": {Kind: "spec"}}}
}

func TestArchitectureTree(t *testing.T) {
	g := archGraph()
	t.Run("ARGTR-B01: An architecture spec whose level, element, parent and details agree with its place passes", func(t *testing.T) {
		for _, n := range g.Nodes[:2] {
			if v, msg := checkArchitectureTree("", n, "", g, nil); v != Pass {
				t.Errorf("%s: %s %s", n.ID, v, msg)
			}
		}
	})
	t.Run("ARGTR-E01: A level that is none, an element its level does not detail, a parent no architecture spec or not one level up, details missing, unknown or given twice fail naming each", func(t *testing.T) {
		cases := map[string]mapx.Node{
			"c4-level \"7\"":                 {ID: "x", Architecture: &scan.Architecture{Level: "7"}},
			"that level details a container": {ID: "x", Architecture: &scan.Architecture{Level: "3", Element: "component"}},
			"is no architecture spec":        {ID: "x", Parent: "GCRSC", Architecture: &scan.Architecture{Level: "3", Element: "container", Details: "backend"}},
			"one level down":                 {ID: "x", Parent: "ARQSY", Architecture: &scan.Architecture{Level: "4", Element: "component", Details: "backend"}},
			"says no details":                {ID: "x", Parent: "ARQSY", Architecture: &scan.Architecture{Level: "3", Element: "container"}},
			"is no row of ARQSY":             {ID: "x", Parent: "ARQSY", Architecture: &scan.Architecture{Level: "3", Element: "container", Details: "ghost"}},
			"detailed twice":                 {ID: "y.spec.md", Parent: "ARQSY", Architecture: &scan.Architecture{Level: "3", Element: "container", Details: "backend"}},
		}
		for says, n := range cases {
			if v, msg := checkArchitectureTree("", n, "", g, nil); v != Fail || !strings.Contains(msg, says) {
				t.Errorf("%q: %s %s", says, v, msg)
			}
		}
	})
}

func TestArchitectureAgainstTheCode(t *testing.T) {
	root := archGraph().Nodes[0]
	t.Run("ARGTR-B02: Every code layer in one container, every dependency across containers along a relationship, every component a spec, every HTTP relationship on operations of the contract, every store owned once", func(t *testing.T) {
		g := archGraph()
		for name, check := range map[string]func(string, mapx.Node, string, *mapx.Graph, *config.Config) (Verdict, string){
			"layer-in-container": checkLayerInContainer, "relationship-honored": checkRelationshipHonored,
			"api-on-relationship": checkAPIOnRelationship, "data-ownership": checkDataOwnership,
		} {
			if v, msg := check("", root, "", g, archCfg()); v != Pass {
				t.Errorf("%s: %s %s", name, v, msg)
			}
		}
		if v, msg := checkComponentSpecified("", g.Nodes[1], "", g, archCfg()); v != Pass {
			t.Errorf("component-specified: %s %s", v, msg)
		}
	})
	t.Run("ARGTR-E02: A layer in two containers, a dependency with no relationship, a component with no spec, an operation the contract lacks, a store owned twice fail; a code layer in no container diverges", func(t *testing.T) {
		g := archGraph()
		g.Nodes[0].Architecture.Containers[0].Layers = []string{"screen", "handler"}
		g.Nodes[0].Architecture.Containers[0].Data = []string{"dynamodb:Credits"}
		if v, msg := checkLayerInContainer("", g.Nodes[0], "", g, archCfg()); v != Fail || !strings.Contains(msg, "handler (app, backend)") {
			t.Errorf("layer twice: %s %s", v, msg)
		}
		if v, msg := checkDataOwnership("", g.Nodes[0], "", g, archCfg()); v != Fail || !strings.Contains(msg, "dynamodb:Credits (app, backend)") {
			t.Errorf("store twice: %s %s", v, msg)
		}
		g = archGraph()
		g.Nodes[0].Architecture.Relations = []scan.ArchRelation{{From: "app", To: "backend", Protocol: "HTTPS", Operation: "gone"}}
		if v, msg := checkAPIOnRelationship("", g.Nodes[0], "", g, archCfg()); v != Fail || !strings.Contains(msg, "app → backend: gone") {
			t.Errorf("operation unknown: %s %s", v, msg)
		}
		g.Nodes[0].Architecture.Relations = nil
		if v, msg := checkRelationshipHonored("", g.Nodes[0], "", g, archCfg()); v != Fail || !strings.Contains(msg, "app→backend has no relationship") {
			t.Errorf("dependency undeclared: %s %s", v, msg)
		}
		g.Nodes[1].Architecture.Components[0].Spec = "NOPEX"
		if v, msg := checkComponentSpecified("", g.Nodes[1], "", g, archCfg()); v != Fail || !strings.Contains(msg, "credits (NOPEX)") {
			t.Errorf("component unspecified: %s %s", v, msg)
		}
		cfg := archCfg()
		cfg.Layers["worker"] = config.Layer{Kind: "code"}
		if v, msg := checkLayerInContainer("", archGraph().Nodes[0], "", archGraph(), cfg); v != Diverge || !strings.Contains(msg, "worker") {
			t.Errorf("layer orphan: %s %s", v, msg)
		}
	})
}

func TestContainersAgree(t *testing.T) {
	root := archGraph().Nodes[0]
	none := func() *config.Config {
		cfg := archCfg()
		cfg.ArchitectureMode = "none"
		cfg.ContainersDecl = []config.Container{{Name: "app", Layers: []string{"screen"}}, {Name: "backend", Layers: []string{"handler"}}}
		return cfg
	}
	t.Run("ARGTR-B03: In none mode the specs and containers: agree on the containers and their layers, in dsl mode the specs and the workspace's containers on their names; one source alone is skipped", func(t *testing.T) {
		if v, msg := checkContainersAgree("", root, "", archGraph(), none()); v != Pass {
			t.Errorf("none: %s %s", v, msg)
		}
		g := archGraph()
		g.Nodes = append(g.Nodes, mapx.Node{ID: "workspace.json", Kind: "architecture", Items: map[string]scan.Item{"container:app": {}, "container:backend": {}}})
		cfg := archCfg()
		cfg.ArchitectureMode = "dsl"
		if v, msg := checkContainersAgree("", root, "", g, cfg); v != Pass {
			t.Errorf("dsl: %s %s", v, msg)
		}
		if v, _ := checkContainersAgree("", root, "", archGraph(), archCfg()); v != Skip {
			t.Errorf("config mode: %s", v)
		}
	})
	t.Run("ARGTR-E03: A container one source has and the other lacks, or held with other layers, fails naming both sides", func(t *testing.T) {
		cfg := none()
		cfg.ContainersDecl = []config.Container{{Name: "app", Layers: []string{"screen", "handler"}}, {Name: "queue"}}
		v, msg := checkContainersAgree("", root, "", archGraph(), cfg)
		if v != Fail || !strings.Contains(msg, "backend is in the specs and not in containers:") || !strings.Contains(msg, "queue is in containers: and not in the specs") || !strings.Contains(msg, "app holds [screen]") {
			t.Errorf("%s %s", v, msg)
		}
	})
}
