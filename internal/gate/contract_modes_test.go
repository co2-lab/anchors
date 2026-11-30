// @anchors
//   code: CMTCB
//   ref: CNMDC

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

func TestContractGenerated(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "routes.txt"), []byte("openapi: 3.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Layers: map[string]config.Layer{
		"api":     {Kind: "contract", Mode: "code", Generate: "cat routes.txt"},
		"written": {Kind: "contract", Mode: "contract"},
	}}
	n := mapx.Node{ID: "api.openapi.yaml", Kind: "contract", Layer: "api"}
	t.Run("CNMDC-B01: A contract in code mode is the file its generate command prints; another mode is skipped", func(t *testing.T) {
		if v, msg := checkContractGenerated("openapi: 3.1.0\n", n, root, nil, cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		if v, _ := checkContractGenerated("x", mapx.Node{ID: "w.yaml", Layer: "written"}, root, nil, cfg); v != Skip {
			t.Errorf("a contract written by hand: %s", v)
		}
	})
	t.Run("CNMDC-E01: A contract that differs from what its command prints fails; a command that fails is pending", func(t *testing.T) {
		if v, msg := checkContractGenerated("openapi: 3.0.0\n", n, root, nil, cfg); v != Fail || !strings.Contains(msg, "differs from what cat routes.txt prints") {
			t.Errorf("%s %s", v, msg)
		}
		cfg.Layers["api"] = config.Layer{Kind: "contract", Mode: "code", Generate: "exit 4"}
		if v, msg := checkContractGenerated("x", n, root, nil, cfg); v != Pending || !strings.Contains(msg, "exit 4 failed") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestTwinsAgree(t *testing.T) {
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "api.openapi.yaml", Kind: "contract", Items: map[string]scan.Item{"schema:Credits": {Fields: []string{"balance", "orgId"}}}},
		{ID: "schema.graphql", Kind: "contract", Items: map[string]scan.Item{
			"type:Credits": {Fields: []string{"balance", "orgId"}, Twin: "schema"},
			"type:Query":   {Fields: []string{"credits"}},
		}},
	}}
	t.Run("CNMDC-B02: A twin with its namesake's fields passes; one with no namesake diverges; a file with no twin is skipped", func(t *testing.T) {
		if v, msg := checkTwinsAgree("", g.Nodes[1], "", g, nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		lone := mapx.Node{ID: "x.graphql", Items: map[string]scan.Item{"type:Ghost": {Twin: "schema"}}}
		if v, msg := checkTwinsAgree("", lone, "", g, nil); v != Diverge || !strings.Contains(msg, "Ghost") {
			t.Errorf("%s %s", v, msg)
		}
		if v, _ := checkTwinsAgree("", g.Nodes[0], "", g, nil); v != Skip {
			t.Errorf("no twin: %s", v)
		}
	})
	t.Run("CNMDC-E02: A twin missing a field of its namesake, or carrying one it lacks, fails naming both", func(t *testing.T) {
		drift := mapx.Node{ID: "schema.graphql", Items: map[string]scan.Item{"type:Credits": {Fields: []string{"amount", "orgId"}, Twin: "schema"}}}
		if v, msg := checkTwinsAgree("", drift, "", g, nil); v != Fail || !strings.Contains(msg, "missing: [balance], extra: [amount]") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestDataModel(t *testing.T) {
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "credits.spec.md", Kind: mapx.KindSpec, Code: "CRDTS"}}}
	model := mapx.Node{ID: "db/app.dbml", Kind: "schema", Items: map[string]scan.Item{"table:credits": {Code: "CRDTS"}}}
	t.Run("CNMDC-B03: A data model whose every table names a spec passes, and its file is confronted with what its command prints in migrations or dbml mode", func(t *testing.T) {
		if v, msg := checkTableSpecified("", model, "", g, nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "dump.dbml"), []byte("Table credits {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"migrations", "dbml"} {
			cfg := &config.Config{Layers: map[string]config.Layer{"data": {Kind: "schema", Mode: mode, Generate: "cat dump.dbml"}}}
			if v, msg := checkContractGenerated("Table credits {}\n", mapx.Node{ID: "db/app.dbml", Layer: "data"}, root, nil, cfg); v != Pass {
				t.Errorf("%s: %s %s", mode, v, msg)
			}
		}
	})
	t.Run("CNMDC-E03: A table naming no spec of the map fails naming it", func(t *testing.T) {
		bad := mapx.Node{ID: "db/app.dbml", Kind: "schema", Items: map[string]scan.Item{"table:ghost": {Code: "GHOST"}, "table:loose": {}}}
		if v, msg := checkTableSpecified("", bad, "", g, nil); v != Fail || !strings.Contains(msg, "ghost (GHOST)") || !strings.Contains(msg, "loose ()") {
			t.Errorf("%s %s", v, msg)
		}
	})
}
