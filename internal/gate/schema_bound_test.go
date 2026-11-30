// @anchors
//   code: SBTSC
//   ref: SCBNS

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/testkit"
)

func contractGraph() *mapx.Graph {
	return &mapx.Graph{Nodes: []mapx.Node{
		{ID: "contracts/api.openapi.yaml", Kind: "contract", Items: map[string]scan.Item{
			"schema:OrgCredits":     {Code: "CRDTS", Fields: []string{"balance", "orgId"}},
			"operation:getCredits":  {Code: "CRDTS"},
			"operation:postCredits": {Code: "CRDTS"},
		}},
		{ID: "src/handler.ts", Kind: mapx.KindCode, ContractUses: []string{"operation:getCredits"}},
		{ID: "src/other.ts", Kind: mapx.KindCode, ContractUses: []string{"operation:postCredits"}},
		{ID: "src/again.ts", Kind: mapx.KindCode, ContractUses: []string{"operation:postCredits"}},
	}}
}

const boundObject = `// @schema: OrgCredits properties=2
export interface OrgCredits {
  orgId: string    // @property: orgId
  balance: number  // @property: balance
  note?: string
}
// @schema-end: OrgCredits
`

func TestSchemaBound(t *testing.T) {
	cfg := testkit.WithComments(nil)
	n := mapx.Node{ID: "src/credits.ts", Kind: mapx.KindCode}
	t.Run("SCBNS-B01: An object bound between @schema and @schema-end, its count, its marks and the contract's properties agreeing, passes", func(t *testing.T) {
		if v, msg := checkSchemaBound(boundObject, n, "", contractGraph(), cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		loose := "const b = c.balance // @property: OrgCredits.balance\n"
		if v, msg := checkSchemaBound(loose, n, "", contractGraph(), cfg); v != Pass {
			t.Errorf("a loose use, qualified: %s %s", v, msg)
		}
		if v, _ := checkSchemaBound("const x = 1\n", n, "", contractGraph(), cfg); v != Skip {
			t.Errorf("no annotation, nothing to confront: %s", v)
		}
	})
	t.Run("SCBNS-B02: An object that binds a subset says partial, and is confronted only on its names", func(t *testing.T) {
		partial := "// @schema: OrgCredits properties=1 partial\n// @property: balance\n// @schema-end: OrgCredits\n"
		if v, msg := checkSchemaBound(partial, n, "", contractGraph(), cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		whole := strings.Replace(partial, " partial", "", 1)
		if v, msg := checkSchemaBound(whole, n, "", contractGraph(), cfg); v != Fail || !strings.Contains(msg, "contract has 2 (balance, orgId)") {
			t.Errorf("a subset not said partial: %s %s", v, msg)
		}
	})
	t.Run("SCBNS-E01: A block unclosed, nested, closed by another name, with no count or another count, a loose property unqualified, a schema or a property the contract lacks, fails naming each", func(t *testing.T) {
		for src, says := range map[string]string{
			"// @schema: OrgCredits properties=2\n// @property: orgId\n":                                                    "has no @schema-end",
			"// @schema: OrgCredits properties=0\n// @schema: Other properties=0\n// @schema-end: Other\n":                  "opens inside",
			"// @schema: OrgCredits properties=0\n// @schema-end: Other\n":                                                  "closes no open @schema",
			"// @schema: OrgCredits\n// @property: orgId\n// @property: balance\n// @schema-end: OrgCredits\n":              "declares no properties=N",
			"// @schema: OrgCredits properties=3\n// @property: orgId\n// @property: balance\n// @schema-end: OrgCredits\n": "declares properties=3, and 2 @property marks",
			"// @property: balance\n":                                 "write it qualified",
			"// @schema: Ghost properties=0\n// @schema-end: Ghost\n": "Ghost is no schema",
			"// @schema: OrgCredits properties=2\n// @property: orgId\n// @property: amount\n// @schema-end: OrgCredits\n": "amount is no property of OrgCredits",
		} {
			if v, msg := checkSchemaBound(src, n, "", contractGraph(), cfg); v != Fail || !strings.Contains(msg, says) {
				t.Errorf("%q: %s %s, want %q", src, v, msg, says)
			}
		}
	})
}

func TestOperationImplemented(t *testing.T) {
	cfg := testkit.WithComments(nil)
	g := contractGraph()
	t.Run("SCBNS-B03: Every operation of a contract has one handler; one with none, or with several, fails naming them", func(t *testing.T) {
		v, msg := checkOperationImplemented("", g.Nodes[0], "", g, cfg)
		if v != Fail || !strings.Contains(msg, "postCredits has several handlers: src/again.ts, src/other.ts") || strings.Contains(msg, "getCredits has") {
			t.Errorf("%s %s", v, msg)
		}
		once := contractGraph()
		once.Nodes = once.Nodes[:3]
		if v, msg := checkOperationImplemented("", once.Nodes[0], "", once, cfg); v != Pass {
			t.Errorf("each served once: %s %s", v, msg)
		}
	})
	t.Run("SCBNS-B04: Every @operationId of a file of code names an operation of the contract", func(t *testing.T) {
		code := mapx.Node{ID: "src/client.ts", Kind: mapx.KindCode}
		if v, msg := checkOperationImplemented("// @operationId: getCredits@1.1.0\n", code, "", contractGraph(), cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		if v, msg := checkOperationImplemented("// @operationId: gone\n", code, "", contractGraph(), cfg); v != Fail || !strings.Contains(msg, "gone names no operation") {
			t.Errorf("%s %s", v, msg)
		}
	})
}
