// @anchors
//   code: CPTCN
//   ref: CNPRC

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

func TestVersionTested(t *testing.T) {
	contract := mapx.Node{ID: "api.openapi.yaml", Kind: "contract", Items: map[string]scan.Item{
		"operation:getCredits": {Version: "1.2.0", Serves: []string{"1.1.0"}},
		"schema:Credits":       {Version: "1.0.0"},
	}}
	graph := func(uses ...string) *mapx.Graph {
		return &mapx.Graph{Nodes: []mapx.Node{contract,
			{ID: "credits.test.ts", Kind: mapx.KindTest, ContractUses: uses},
			{ID: "app/credits.ts", Kind: mapx.KindCode, ContractUses: []string{"client:getCredits@1.1.0"}},
		}}
	}
	t.Run("CNPRC-B01: Every version an operation promises — its own and those it still serves — has a test that calls it at that version", func(t *testing.T) {
		if v, msg := checkVersionTested("", contract, "", graph("client:getCredits@1.2.0", "client:getCredits@1.1.0"), nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("CNPRC-E01: A promised version no test calls fails naming it; a call outside a test proves nothing", func(t *testing.T) {
		if v, msg := checkVersionTested("", contract, "", graph("client:getCredits@1.2.0"), nil); v != Fail || !strings.Contains(msg, "getCredits@1.1.0") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestWorkflowOfScenario(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "credits.spec.md"), []byte("# Credits\n\nCRDTS-B03 — the balance is shown.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "credits.spec.md", Kind: mapx.KindSpec, Code: "CRDTS"}}}
	flows := func(code string) mapx.Node {
		return mapx.Node{ID: "flows.arazzo.yaml", Kind: "contract", Items: map[string]scan.Item{"workflow:showBalance": {Code: code}}}
	}
	t.Run("CNPRC-B02: An API workflow tagged with a scenario a spec declares passes", func(t *testing.T) {
		if v, msg := checkWorkflowOfScenario("", flows("CRDTS-B03"), root, g, nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("CNPRC-E02: A workflow naming a scenario no spec declares fails naming it", func(t *testing.T) {
		if v, msg := checkWorkflowOfScenario("", flows("CRDTS-B09"), root, g, nil); v != Fail || !strings.Contains(msg, "showBalance → CRDTS-B09") {
			t.Errorf("%s %s", v, msg)
		}
	})
}
