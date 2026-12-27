// @anchors
//   code: PFTPR
//   ref: PRFLA

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
)

// goalsFlow walks navProject's app: Home → GoalDetail → GoalEdit, which ends; GoalEdit also
// leads back to GoalDetail (its Out) and to Home (its flag).
const goalsFlow = "<!-- @anchors\n  code: GOALS\n-->\n# Goals\n\n" +
	"## Rules\n\n| `GOALS-B01` | a goal is edited only by its owner |\n\n" +
	"## Flow: edit a goal\n\n" +
	"Entry: HomeScreen\n" +
	"Out of flow: LonelyScreen\n\n" +
	"| Leg | Step | When | Next | Decided by |\n| --- | --- | --- | --- | --- |\n" +
	"| `GOALS-L01` | HomeScreen | taps a goal | GoalDetailScreen | `HOMEH-A01` |\n" +
	"| `GOALS-L02` | GoalDetailScreen | edits | GoalEditScreen | `GLDTG-A01` |\n" +
	"| `GOALS-L03` | GoalEditScreen | saves | end: the goal is saved | `GLETG-A02` |\n" +
	"| `GOALS-L04` | GoalEditScreen | goes back | GoalDetailScreen | `GLETG-A02` |\n" +
	"| `GOALS-L05` | GoalEditScreen | leaves | HomeScreen | `GLETG-A02` |\n\n" +
	"## Other\n\n| `GOALS-B02` | a rule |\n"

// flowProject is navProject with the goals doctrine and a feature tagging one leg.
func flowProject(t *testing.T) (string, *mapx.Graph, *config.Config, mapx.Node) {
	t.Helper()
	root, g, cfg := navProject(t)
	writeFile(t, root, "product/goals.doctrine.md", goalsFlow)
	writeFile(t, root, "s/goals.feature", "Feature: goals\n\n  @GOALS-L01\n  Scenario: open a goal\n")
	doc := mapx.Node{ID: "product/goals.doctrine.md", Kind: mapx.KindProduct, Code: "GOALS"}
	g.Nodes = append(g.Nodes, doc, mapx.Node{ID: "s/goals.feature", Kind: mapx.KindFeature, Code: "GOALS"})
	return root, g, cfg, doc
}

func TestProductFlow(t *testing.T) {
	t.Run("PRFLA-B01: A flow's section is read into its entry, the screens aside and its legs", func(t *testing.T) {
		fs := ParseProductFlows(goalsFlow)
		if len(fs) != 1 {
			t.Fatalf("one flow: %+v", fs)
		}
		f := fs[0]
		if f.Name != "edit a goal" || f.Entry != "HomeScreen" || len(f.OutOfFlow) != 1 || f.OutOfFlow[0] != "LonelyScreen" || len(f.Legs) != 5 {
			t.Fatalf("the flow: %+v", f)
		}
		l1, l3 := f.Legs[0], f.Legs[2]
		if l1.Code != "GOALS-L01" || l1.Step != "HomeScreen" || l1.Next != "GoalDetailScreen" || l1.When != "taps a goal" || len(l1.DecidedBy) != 1 || l1.DecidedBy[0] != "HOMEH-A01" {
			t.Errorf("the first leg: %+v", l1)
		}
		if l3.Next != "" || l3.End != "the goal is saved" {
			t.Errorf("the ending leg: %+v", l3)
		}
		if pt := ParseProductFlows("## Fluxo: editar\n\nEntrada: Home\n\n| `GOALS-L01` | Home | toca | fim: salvo | `X-B01` |\n"); len(pt) != 1 || pt[0].Entry != "Home" || pt[0].Legs[0].End != "salvo" {
			t.Errorf("the Portuguese words: %+v", pt)
		}
	})

	t.Run("PRFLA-B02: A step that is no unit and a leg with no navigation fail flow-linked", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		if v, msg := checkFlowLinked(goalsFlow, doc, root, g, cfg); v != Pass {
			t.Errorf("every leg follows the app's navigation: %v %s", v, msg)
		}
		bad := "## Flow: shortcut\n\nEntry: HomeScreen\n\n" +
			"| `GOALS-L01` | HomeScreen | jumps | GoalEditScreen | `HOMEH-A01` |\n" +
			"| `GOALS-L02` | GoalEditScreen | goes on | NowhereScreen | `GLETG-A02` |\n"
		v, msg := checkFlowLinked(bad, doc, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "GOALS-L01") || !strings.Contains(msg, "NowhereScreen") || !strings.Contains(msg, "anchors guide product") {
			t.Errorf("the jump and the missing screen: %v %s", v, msg)
		}
		if v, msg := checkFlowLinked("## Flow: none\n\nEntry: HomeScreen\n", doc, root, g, cfg); v != Fail || !strings.Contains(msg, "no leg") {
			t.Errorf("a flow with no leg: %v %s", v, msg)
		}
		if v, msg := checkFlowLinked("## Flow: lost\n\n| `GOALS-L01` | HomeScreen | taps | end: x | `HOMEH-A01` |\n", doc, root, g, cfg); v != Fail || !strings.Contains(msg, "Entry:") {
			t.Errorf("a flow with no entry: %v %s", v, msg)
		}
	})

	t.Run("PRFLA-B03: Undecided legs and missing rules fail, a rule passed through and not named diverges", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		if v, msg := checkFlowDecided(goalsFlow, doc, root, g, cfg); v != Pass {
			t.Errorf("every leg is decided by rules that exist: %v %s", v, msg)
		}
		bad := "## Flow: loose\n\nEntry: HomeScreen\n\n" +
			"| `GOALS-L01` | HomeScreen | taps | GoalDetailScreen | |\n" +
			"| `GOALS-L02` | GoalDetailScreen | edits | end: x | `NOPEX-B09` |\n"
		v, msg := checkFlowDecided(bad, doc, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "`GOALS-L01`") || !strings.Contains(msg, "NOPEX-B09") {
			t.Errorf("the undecided leg and the missing rule: %v %s", v, msg)
		}
		writeFile(t, root, "s/GoalDetailScreen.spec.md", read(t, root, "s/GoalDetailScreen.spec.md")+"\n| `GLDTG-B02` | only the owner edits @realizes `GOALS-B01` |\n")
		v, msg = checkFlowDecided(goalsFlow, doc, root, g, cfg)
		if v != Diverge || !strings.Contains(msg, "GOALS-B01") {
			t.Errorf("the owner rule the flow passes through and names in no leg: %v %s", v, msg)
		}
	})

	t.Run("PRFLA-B04: No end, a dead end, an unreached leg and an untaken navigation fail flow-complete", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		if v, msg := checkFlowComplete(goalsFlow, doc, root, g, cfg); v != Pass {
			t.Errorf("every way leads somewhere, every navigation is a leg: %v %s", v, msg)
		}
		bad := "## Flow: open\n\nEntry: HomeScreen\n\n" +
			"| `GOALS-L01` | HomeScreen | taps | GoalDetailScreen | `HOMEH-A01` |\n" +
			"| `GOALS-L02` | LonelyScreen | waits | HomeScreen | `HOMEH-A01` |\n"
		v, msg := checkFlowComplete(bad, doc, root, g, cfg)
		for _, want := range []string{"never ends", "`GOALS-L01` → GoalDetailScreen", "`GOALS-L02`"} {
			if v != Fail || !strings.Contains(msg, want) {
				t.Errorf("%q: %v %s", want, v, msg)
			}
		}
		untaken := strings.Replace(goalsFlow, "| `GOALS-L05` | GoalEditScreen | leaves | HomeScreen | `GLETG-A02` |\n", "", 1)
		v, msg = checkFlowComplete(untaken, doc, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "GoalEditScreen → HomeScreen") {
			t.Errorf("GoalEdit's way back home left unsaid: %v %s", v, msg)
		}
		aside := strings.Replace(untaken, "Out of flow: LonelyScreen", "Out of flow: LonelyScreen, HomeScreen", 1)
		if v, msg := checkFlowComplete(aside, doc, root, g, cfg); v != Pass {
			t.Errorf("a navigation to a screen out of flow is not asked: %v %s", v, msg)
		}
	})

	t.Run("PRFLA-B05: A leg with no tagged scenario fails flow-proven", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		v, msg := checkFlowProven(goalsFlow, doc, root, g, cfg)
		if v != Fail || strings.Contains(msg, "GOALS-L01") || !strings.Contains(msg, "GOALS-L02") || !strings.Contains(msg, "GOALS-L05") {
			t.Errorf("four legs with no scenario: %v %s", v, msg)
		}
	})

	t.Run("PRFLA-B06: No flow, no verdict; no map, pending", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		for name, check := range map[string]func(string, mapx.Node, string, *mapx.Graph, *config.Config) (Verdict, string){
			"flow-linked": checkFlowLinked, "flow-decided": checkFlowDecided, "flow-complete": checkFlowComplete, "flow-proven": checkFlowProven,
		} {
			if v, _ := check("# Goals\n\n## Rules\n", doc, root, g, cfg); v != Skip {
				t.Errorf("%s: no flow is skipped, got %v", name, v)
			}
			if v, _ := check(goalsFlow, doc, root, nil, cfg); v != Pending {
				t.Errorf("%s: no map is pending, got %v", name, v)
			}
		}
	})

	t.Run("PRFLA-B07: A leg realizes no doctrine", func(t *testing.T) {
		if !isCombinationCode("GOALS-L01") || !isCombinationCode("INVTJ-J01") || isCombinationCode("GOALS-B01") {
			t.Error("legs and combinations are, rules are not")
		}
		if !defaultUsesExempt["L"] {
			t.Error("a leg uses no field")
		}
	})

	t.Run("PRFLA-B08: The catalog holds the four flow gates", func(t *testing.T) {
		for _, name := range []string{"flow-linked", "flow-decided", "flow-complete", "flow-proven"} {
			gt, ok := initx.CanonicalGate(name)
			if !ok || gt.IsBlocking() || len(gt.On) != 1 || gt.On[0] != "product" || gt.Check != name {
				t.Errorf("%s: %+v %v", name, gt, ok)
			}
		}
	})
}

func TestPlanProductFlow(t *testing.T) {
	t.Run("PRFLA-B09: The plan walks the navigation from the entry and proposes the legs", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		only := strings.Split(goalsFlow, "| `GOALS-L02`")[0] + "\n"
		plan, err := PlanProductFlow(only, doc.ID, root, g, cfg, "HomeScreen", "edit a goal", nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, l := range plan.Legs {
			got = append(got, l.Step+">"+l.Next+":"+strings.Join(l.Rules, ",")+":"+l.When)
		}
		want := "GoalDetailScreen>GoalEditScreen:GLDTG-A01:edit|GoalEditScreen>GoalDetailScreen:GLETG-A02:save|GoalEditScreen>HomeScreen::"
		if strings.Join(got, "|") != want {
			t.Errorf("legs:\n got %s\nwant %s", strings.Join(got, "|"), want)
		}
		stopped, _ := PlanProductFlow(only, doc.ID, root, g, cfg, "HomeScreen", "edit a goal", []string{"GoalEditScreen"})
		if n := len(stopped.Legs); n != 2 || !stopped.Legs[1].End || stopped.Legs[1].Step != "GoalEditScreen" {
			t.Errorf("the stop ends the way: %+v", stopped.Legs)
		}
		writeFile(t, root, "s/GoalEditScreen.spec.md", read(t, root, "s/GoalEditScreen.spec.md")+"\n| `GLETG-B03` | owner @realizes `GOALS-B01` |\n")
		screensMu.Lock()
		delete(screensCache, root)
		screensMu.Unlock()
		if p, _ := PlanProductFlow(only, doc.ID, root, g, cfg, "HomeScreen", "edit a goal", nil); len(p.Realized["GoalEditScreen"]) != 1 || p.Realized["GoalEditScreen"][0] != "GOALS-B01" {
			t.Errorf("the doctrine rule GoalEdit realizes: %+v", p.Realized)
		}
		if _, err := PlanProductFlow(only, doc.ID, root, g, cfg, "NowhereScreen", "x", nil); err == nil {
			t.Error("an entry that is no screen is an error")
		}
	})
}
