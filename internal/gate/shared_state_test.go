// @anchors
//   code: SSTSH
//   ref: SHSTS

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/testkit"
)

func sharedProject(t *testing.T, doctrine, seatsSpec string) (string, *mapx.Graph) {
	root := t.TempDir()
	writeFile(t, root, "seats/seats.ts", "// @anchors\n//   code: SEATC\n//   ref: SEATS\n//   writes: OrgSeat\n")
	writeFile(t, root, "billing/billing.ts", "// @anchors\n//   code: BLLNC\n//   ref: BLLNG\n//   writes: OrgSeat, Invoice\n")
	writeFile(t, root, "seats/seats.spec.md", seatsSpec)
	writeFile(t, root, "billing/billing.spec.md", "<!-- @anchors\n  code: BLLNG\n-->\n# Billing\n\n| `BLLNG-B01` | renews @realizes SEATR-R02 |\n")
	writeFile(t, root, "product/seats.doctrine.md", doctrine)
	return root, &mapx.Graph{Nodes: []mapx.Node{
		{ID: "seats/seats.ts", Kind: mapx.KindCode, Code: "SEATS"},
		{ID: "billing/billing.ts", Kind: mapx.KindCode, Code: "BLLNG"},
		{ID: "seats/seats.spec.md", Kind: mapx.KindSpec, Code: "SEATS"},
		{ID: "billing/billing.spec.md", Kind: mapx.KindSpec, Code: "BLLNG"},
		{ID: "product/seats.doctrine.md", Kind: mapx.KindProduct, Code: "SEATR"},
	}}
}

const ruledDoctrine = "<!-- @anchors\n  code: SEATR\n-->\n# Seats\n\n### SEATR-R02 — an accepted seat replaces the plan it covers   @data: OrgSeat\n"
const seatsUnrealized = "<!-- @anchors\n  code: SEATS\n-->\n# Seats\n\n| `SEATS-B01` | accepts |\n"

func TestSharedWriteDecided(t *testing.T) {
	cfg := testkit.WithComments(nil)
	seats := mapx.Node{ID: "seats/seats.ts", Kind: mapx.KindCode, Code: "SEATS"}
	billing := mapx.Node{ID: "billing/billing.ts", Kind: mapx.KindCode, Code: "BLLNG"}
	t.Run("SHSTS-B01: Data written by two units with no product rule fails", func(t *testing.T) {
		root, g := sharedProject(t, "# Seats\n", seatsUnrealized)
		b, _ := readFile(root, seats.ID)
		v, msg := checkSharedWriteDecided(string(b), seats, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "`OrgSeat`") || !strings.Contains(msg, "BLLNG") || !strings.Contains(msg, "@data:") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("SHSTS-B02: A ruled data the unit does not realize fails", func(t *testing.T) {
		root, g := sharedProject(t, ruledDoctrine, seatsUnrealized)
		b, _ := readFile(root, seats.ID)
		if v, msg := checkSharedWriteDecided(string(b), seats, root, g, cfg); v != Fail || !strings.Contains(msg, "`SEATR-R02`") {
			t.Errorf("%v %s", v, msg)
		}
		bb, _ := readFile(root, billing.ID)
		if v, msg := checkSharedWriteDecided(string(bb), billing, root, g, cfg); v != Pass {
			t.Errorf("the billing unit realizes it, and Invoice is its alone: %v %s", v, msg)
		}
	})
	t.Run("SHSTS-B03: What only one unit writes passes, and what is out of scope has no verdict", func(t *testing.T) {
		root, g := sharedProject(t, ruledDoctrine, seatsUnrealized)
		alone := "// @anchors\n//   code: SEATC\n//   ref: SEATS\n//   writes: SeatLog\n"
		if v, msg := checkSharedWriteDecided(alone, seats, root, g, cfg); v != Pass {
			t.Errorf("a data no other unit writes: %v %s", v, msg)
		}
		if v, _ := checkSharedWriteDecided("// @anchors\n//   code: SEATC\n", seats, root, g, cfg); v != Skip {
			t.Errorf("writes nothing: %v", v)
		}
		if v, _ := checkSharedWriteDecided("", mapx.Node{ID: "seats/seats.spec.md", Kind: mapx.KindSpec}, root, g, cfg); v != Skip {
			t.Errorf("a spec: %v", v)
		}
		b, _ := readFile(root, seats.ID)
		if v, _ := checkSharedWriteDecided(string(b), seats, root, nil, cfg); v != Pending {
			t.Errorf("no map: %v", v)
		}
	})
}

func TestCacheGoneDecided(t *testing.T) {
	cfg := testkit.WithComments(nil)
	root := t.TempDir()
	writeFile(t, root, "list/list.ts", "// @anchors\n//   code: LSTCD\n//   ref: LSTSP\n//   caches: Invoice\n")
	writeFile(t, root, "plain/plain.ts", "// @anchors\n//   code: PLNCD\n//   ref: PLNSP\n")
	g := &mapx.Graph{
		Nodes: []mapx.Node{{ID: "list/list.spec.md", Kind: mapx.KindSpec}, {ID: "list/list.ts", Kind: mapx.KindCode},
			{ID: "plain/plain.spec.md", Kind: mapx.KindSpec}, {ID: "plain/plain.ts", Kind: mapx.KindCode}},
		Edges: []mapx.Edge{{From: "list/list.spec.md", To: "list/list.ts", Type: mapx.EdgeSpecifies},
			{From: "plain/plain.spec.md", To: "plain/plain.ts", Type: mapx.EdgeSpecifies}},
	}
	spec := mapx.Node{ID: "list/list.spec.md", Kind: mapx.KindSpec}
	t.Run("SHSTS-B04: A copy with no rule for the item already gone fails", func(t *testing.T) {
		v, msg := checkCacheGoneDecided("# List\n\n| `LSTSP-B01` | links an Invoice to a transaction |\n", spec, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "`Invoice`") || !strings.Contains(msg, "@variants: present, gone") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("SHSTS-B05: A copy decided passes, and what is out of scope has no verdict", func(t *testing.T) {
		decided := "# List\n\n| `LSTSP-B01` | links an Invoice to a transaction @variants: present, gone |\n"
		if v, msg := checkCacheGoneDecided(decided, spec, root, g, cfg); v != Pass {
			t.Errorf("%v %s", v, msg)
		}
		if v, _ := checkCacheGoneDecided("# Plain\n", mapx.Node{ID: "plain/plain.spec.md", Kind: mapx.KindSpec}, root, g, cfg); v != Skip {
			t.Errorf("caches nothing: %v", v)
		}
		if v, _ := checkCacheGoneDecided("", mapx.Node{ID: "list/list.ts", Kind: mapx.KindCode}, root, g, cfg); v != Skip {
			t.Errorf("a code node: %v", v)
		}
		if v, _ := checkCacheGoneDecided(decided, spec, root, nil, cfg); v != Pending {
			t.Errorf("no map: %v", v)
		}
	})
	t.Run("SHSTS-B06: The catalog holds both gates, informative", func(t *testing.T) {
		for name, on := range map[string]string{"shared-write-decided": "code", "cache-gone-decided": "spec"} {
			gt, ok := initx.CanonicalGate(name)
			if !ok || gt.IsBlocking() || len(gt.On) != 1 || gt.On[0] != on {
				t.Errorf("%s: %+v %v", name, gt, ok)
			}
		}
	})
}
