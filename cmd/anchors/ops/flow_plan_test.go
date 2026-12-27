// @anchors
//   code: FPTFL
//   ref: FLPLF

package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
)

const checkoutDoctrine = "<!-- @anchors\n  code: CHKOT\n-->\n# Checkout\n\n## Flow: checkout\n\nEntry: CartScreen\n\n" +
	"| `CHKOT-L04` | CartScreen | pays | end: paid | `CARTS-A01` |\n"

func TestFlowPlan(t *testing.T) {
	t.Run("FLPLF-B01: The plan prints the section to write, numbered after the last leg", func(t *testing.T) {
		plan := gate.FlowPlan{Entry: "CartScreen", Legs: []gate.PlannedLeg{
			{Step: "CartScreen", Next: "PaymentScreen", When: "pays", Rules: []string{"CARTS-A01"}},
			{Step: "PaymentScreen", End: true},
		}, Realized: map[string][]string{"PaymentScreen": {"CHKOT-R02"}}}
		out := flowPlanText(checkoutDoctrine, "checkout", plan)
		for _, want := range []string{"## Flow: checkout", "Entry: CartScreen", "Out of flow:",
			"| `CHKOT-L05` | CartScreen | pays | PaymentScreen | `CARTS-A01` |",
			"| `CHKOT-L06` | PaymentScreen | <when> | end: <outcome> | <the rules that decide it> |",
			"- PaymentScreen: `CHKOT-R02`"} {
			if !strings.Contains(out, want) {
				t.Errorf("%q missing:\n%s", want, out)
			}
		}
	})
	t.Run("FLPLF-B02: A flow with nothing to add says so", func(t *testing.T) {
		if out := flowPlanText(checkoutDoctrine, "checkout", gate.FlowPlan{Entry: "CartScreen"}); !strings.Contains(out, "already a leg") {
			t.Errorf("%s", out)
		}
	})
	t.Run("FLPLF-B03: The entry defaults to the first entry route", func(t *testing.T) {
		root := flowPlanProject(t, "navigation:\n  entry: [Cart]\n")
		err, out := runCmd(t, newFlowPlanCmd(), "--root", root, "product/checkout.doctrine.md")
		if err != nil || !strings.Contains(out, "Entry: CartScreen") || !strings.Contains(out, "end: <outcome>") {
			t.Errorf("%v %s", err, out)
		}
	})
	t.Run("FLPLF-E01: No entry, or an unreadable doctrine, fails", func(t *testing.T) {
		root := flowPlanProject(t, "")
		if err, _ := runCmd(t, newFlowPlanCmd(), "--root", root, "product/checkout.doctrine.md"); err == nil || !strings.Contains(err.Error(), "--entry") {
			t.Errorf("no entry: %v", err)
		}
		if err, _ := runCmd(t, newFlowPlanCmd(), "--root", root, "--entry", "Cart", "product/none.doctrine.md"); err == nil {
			t.Error("a doctrine that cannot be read fails")
		}
	})
}

// flowPlanProject is a project with one screen, Cart, its spec in the map, and the doctrine.
func flowPlanProject(t *testing.T, yaml string) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("anchors.yaml", "version: 9\n"+yaml)
	write("product/checkout.doctrine.md", checkoutDoctrine)
	write("s/CartScreen.spec.md", "<!-- @anchors\n  code: CARTS\n  layer: screen\n-->\n# Cart\n\n> **Route**: `Cart`\n")
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "s/CartScreen.spec.md", Kind: mapx.KindSpec, Code: "CARTS", Layer: "screen"}}}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestFlowTreeCmd(t *testing.T) {
	t.Run("FLPLF-B04: The tree command draws a doctrine's flows", func(t *testing.T) {
		root := flowPlanProject(t, "")
		err, out := runCmd(t, newFlowTreeCmd(), "--root", root, "product/checkout.doctrine.md")
		if err != nil || !strings.Contains(out, "flow checkout — entry CartScreen") || !strings.Contains(out, "CHKOT-L04 pays → ■ paid") {
			t.Errorf("%v %s", err, out)
		}
	})
}
