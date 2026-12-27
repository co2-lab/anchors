// @anchors
//   code: JRTSJ
//   ref: JRNYO

package gate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
)

const inviteJourney = "<!-- @anchors\n  code: INVTJ\n-->\n# Invites\n\n" +
	"## Journey: invite acceptance\n\n" +
	"Entries: link, login\n" +
	"Dimensions:\n" +
	"- account: none, confirmed\n" +
	"- seat: individual, family @critical\n\n" +
	"| Code | When | Decided by |\n| --- | --- | --- |\n" +
	"| `INVTJ-J01` | account=confirmed, seat=family | `SEATS-B04` |\n" +
	"| `INVTJ-J02` | entry=login, account=none | impossible: login asks an account |\n" +
	"| `INVTJ-J03` | entry=link, account=none | `SEATS-B05` |\n\n" +
	"## Other\n\n| `INVTJ-B01` | a rule |\n"

// journeyProject is a map with a seats spec defining two rules, a feature tagging one row, and
// the doctrine.
func journeyProject(t *testing.T) (string, *mapx.Graph) {
	root := t.TempDir()
	writeFile(t, root, "seats.spec.md", "<!-- @anchors\n  code: SEATS\n-->\n# Seats\n\n| `SEATS-B04` | four |\n| `SEATS-B05` | five |\n")
	writeFile(t, root, "seats.feature", "Feature: seats\n\n  @INVTJ-J01\n  Scenario: confirmed\n")
	return root, &mapx.Graph{Nodes: []mapx.Node{
		{ID: "seats.spec.md", Kind: mapx.KindSpec, Code: "SEATS"},
		{ID: "seats.feature", Kind: mapx.KindFeature, Code: "SEATS"},
		{ID: "invites.doctrine.md", Kind: mapx.KindProduct, Code: "INVTJ"},
	}}
}

func TestJourney(t *testing.T) {
	doc := mapx.Node{ID: "invites.doctrine.md", Kind: mapx.KindProduct, Code: "INVTJ"}
	t.Run("JRNYO-B01: A journey's section is read into dimensions and rows", func(t *testing.T) {
		js := ParseJourneys(inviteJourney)
		if len(js) != 1 || js[0].Name != "invite acceptance" || len(js[0].Dimensions) != 3 || len(js[0].Rows) != 3 {
			t.Fatalf("%+v", js)
		}
		j := js[0]
		if j.Dimensions[0].Name != "entry" || !j.Dimensions[2].Critical || j.Dimensions[1].Critical {
			t.Errorf("dimensions: %+v", j.Dimensions)
		}
		if r := j.Rows[0]; r.When["account"] != "confirmed" || len(r.DecidedBy) != 1 || r.DecidedBy[0] != "SEATS-B04" {
			t.Errorf("a decided row: %+v", r)
		}
		if r := j.Rows[1]; r.Impossible != "login asks an account" || len(r.When) != 2 {
			t.Errorf("an impossible row: %+v", r)
		}
	})
	t.Run("JRNYO-B02: The required combinations are the pairs, and the critical dimensions whole", func(t *testing.T) {
		three := Journey{Dimensions: []JourneyDimension{{Name: "a", Values: []string{"1", "2"}}, {Name: "b", Values: []string{"1", "2"}}, {Name: "c", Values: []string{"1", "2"}}}}
		if n := len(three.Required()); n != 12 {
			t.Errorf("three dimensions of two values ask 12 pairs, got %d", n)
		}
		for i := range three.Dimensions {
			three.Dimensions[i].Critical = true
		}
		if n := len(three.Required()); n != 20 {
			t.Errorf("three critical dimensions also ask their 8 combinations: 20, got %d", n)
		}
		one := Journey{Dimensions: []JourneyDimension{{Name: "a", Values: []string{"1", "2", "3"}}}}
		if n := len(one.Required()); n != 3 {
			t.Errorf("one dimension asks each value, got %d", n)
		}
	})
	t.Run("JRNYO-B03: A decided row holds what it leaves free, an impossible one only what it fixes", func(t *testing.T) {
		j := Journey{Dimensions: []JourneyDimension{{Name: "a", Values: []string{"1", "2"}}, {Name: "b", Values: []string{"1", "2"}}}}
		j.Rows = []JourneyRow{{Code: "X-J01", When: map[string]string{"a": "1"}, DecidedBy: []string{"R-B01"}}}
		if n := len(j.Uncovered()); n != 2 {
			t.Errorf("a=1 with any b is decided, a=2 is not: want 2 open, got %d", n)
		}
		j.Rows = []JourneyRow{{Code: "X-J01", When: map[string]string{"a": "1"}, Impossible: "never"}}
		if n := len(j.Uncovered()); n != 4 {
			t.Errorf("an impossible row fixing only a decides no pair with b: want 4 open, got %d", n)
		}
		j.Rows = []JourneyRow{{Code: "X-J01", When: map[string]string{"a": "1", "b": "2"}, Impossible: "never"}}
		if n := len(j.Uncovered()); n != 3 {
			t.Errorf("an impossible row fixing both decides its pair: want 3 open, got %d", n)
		}
	})
	t.Run("JRNYO-B04: Open combinations fail, named", func(t *testing.T) {
		root, g := journeyProject(t)
		v, msg := checkJourneyDecided(inviteJourney, doc, root, g, nil)
		if v != Fail || !strings.Contains(msg, "invite acceptance") || !strings.Contains(msg, "undecided") ||
			!strings.Contains(msg, "anchors journey plan") || !strings.Contains(msg, "entry=login, seat=individual") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("JRNYO-B05: An undecided row, an undeclared value and a missing rule fail", func(t *testing.T) {
		root, g := journeyProject(t)
		bad := strings.Replace(inviteJourney, "| `INVTJ-J03` | entry=link, account=none | `SEATS-B05` |",
			"| `INVTJ-J03` | entry=link, account=none | to decide |\n| `INVTJ-J04` | account=guest | `SEATS-B04` |\n| `INVTJ-J05` | seat=family | `SEATS-B09` |", 1)
		v, msg := checkJourneyDecided(bad, doc, root, g, nil)
		for _, want := range []string{"`INVTJ-J03`", "decided by nothing", "account=guest", "`SEATS-B09`"} {
			if v != Fail || !strings.Contains(msg, want) {
				t.Errorf("want %q: %v %s", want, v, msg)
			}
		}
		nodims := "## Journey: empty\n\n| `INVTJ-J01` | | `SEATS-B04` |\n"
		if v, msg := checkJourneyDecided(nodims, doc, root, g, nil); v != Fail || !strings.Contains(msg, "no dimension") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("JRNYO-B06: A decided row asks a scenario tagged with its code", func(t *testing.T) {
		root, g := journeyProject(t)
		v, msg := checkJourneyProven(inviteJourney, doc, root, g, nil)
		unwritten, _, _ := strings.Cut(msg, "\n")
		if v != Fail || !strings.Contains(unwritten, "`INVTJ-J03`") || strings.Contains(unwritten, "J01") || strings.Contains(msg, "J02") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("JRNYO-B07: No journey, no verdict; no map, pending", func(t *testing.T) {
		for _, check := range []func(string, mapx.Node, string, *mapx.Graph, *config.Config) (Verdict, string){checkJourneyDecided, checkJourneyProven} {
			if v, _ := check("# Nothing\n", doc, "", &mapx.Graph{}, nil); v != Skip {
				t.Errorf("no journey: %v", v)
			}
			if v, _ := check(inviteJourney, doc, "", nil, nil); v != Pending {
				t.Errorf("no map: %v", v)
			}
		}
	})
	t.Run("JRNYO-B08: The plan's rows leave nothing open, and avoid what is impossible", func(t *testing.T) {
		j := ParseJourneys(inviteJourney)[0]
		j.Rows = j.Rows[1:2] // only the impossible one
		rows := PlanJourney(j)
		for i, r := range rows {
			if len(r) != len(j.Dimensions) {
				t.Errorf("a row fixes every dimension: %v", r)
			}
			if r["entry"] == "login" && r["account"] == "none" {
				t.Errorf("a row falls in what is impossible: %v", r)
			}
			j.Rows = append(j.Rows, JourneyRow{Code: fmt.Sprintf("INVTJ-J%02d", i+10), When: r, DecidedBy: []string{"SEATS-B04"}})
		}
		if open := j.Uncovered(); len(open) != 0 {
			t.Errorf("decided, the plan leaves nothing open: %v", open)
		}
	})
	t.Run("JRNYO-B09: A journey's rows realize no doctrine and use no field", func(t *testing.T) {
		root, g := journeyProject(t)
		only := "<!-- @anchors\n  code: INVTJ\n-->\n# Invites\n\n## Journey: x\n\nDimensions:\n- a: 1, 2\n\n| `INVTJ-J01` | a=1 | `SEATS-B04` |\n"
		if v, msg := checkDoctrineRealized(only, doc, root, g, nil); v == Fail || strings.Contains(msg, "INVTJ-J01") {
			t.Errorf("a journey row asks no realizer: %v %s", v, msg)
		}
		if !defaultUsesExempt["J"] || !isJourneyCode("INVTJ-J01") || isJourneyCode("INVTJ-B01") {
			t.Error("a journey row uses no field")
		}
	})
	t.Run("JRNYO-B10: The catalog holds both gates for product doctrines", func(t *testing.T) {
		for _, name := range []string{"journey-decided", "journey-proven"} {
			gt, ok := initx.CanonicalGate(name)
			if !ok || gt.IsBlocking() || len(gt.On) != 1 || gt.On[0] != "product" || gt.Check != name {
				t.Errorf("%s: %+v %v", name, gt, ok)
			}
		}
	})
}

func TestJourney_decidedByALeg(t *testing.T) {
	t.Run("JRNYO-B11: A journey's row may be decided by a product flow's leg", func(t *testing.T) {
		root, g := journeyProject(t)
		writeFile(t, root, "goals.doctrine.md", "<!-- @anchors\n  code: GOALS\n-->\n## Flow: f\n\nEntry: A\n\n| `GOALS-L01` | A | taps | end: x | `SEATS-B04` |\n")
		g.Nodes = append(g.Nodes, mapx.Node{ID: "goals.doctrine.md", Kind: mapx.KindProduct, Code: "GOALS"})
		doc := mapx.Node{ID: "invites.doctrine.md", Kind: mapx.KindProduct, Code: "INVTJ"}
		j := "## Journey: j\n\nDimensions:\n- account: none\n\n| `INVTJ-J01` | account=none | `GOALS-L01` |\n"
		if v, msg := checkJourneyDecided(j, doc, root, g, nil); v != Pass {
			t.Errorf("decided by the leg: %v %s", v, msg)
		}
		missing := strings.Replace(j, "GOALS-L01", "GOALS-L09", 1)
		if v, msg := checkJourneyDecided(missing, doc, root, g, nil); v != Fail || !strings.Contains(msg, "GOALS-L09") {
			t.Errorf("a leg no flow has: %v %s", v, msg)
		}
	})
}
