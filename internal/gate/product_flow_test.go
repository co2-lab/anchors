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

// withLeg is a flow document with one more leg at the end of its first flow's table.
func withLeg(doc, row string) string {
	return strings.Replace(doc, "\n\n## Other", "\n"+row+"\n\n## Other", 1)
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
		unwritten, _, _ := strings.Cut(msg, "\n")
		if v != Fail || strings.Contains(unwritten, "GOALS-L01") || !strings.Contains(unwritten, "GOALS-L02") || !strings.Contains(unwritten, "GOALS-L05") {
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

	t.Run("PRFLA-B08: The catalog holds the five flow gates", func(t *testing.T) {
		for _, name := range []string{"flow-linked", "flow-decided", "flow-complete", "flow-exceptions", "flow-proven"} {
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

func TestProductFlow_doctrineRule(t *testing.T) {
	t.Run("PRFLA-B10: A doctrine's own rule decides a leg", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		f := strings.Replace(goalsFlow, "| `GLETG-A02` |\n| `GOALS-L04`", "| `GLETG-A02`, `GOALS-B01` |\n| `GOALS-L04`", 1)
		if v, msg := checkFlowDecided(f, doc, root, g, cfg); v != Pass {
			t.Errorf("the doctrine's rule exists: %v %s", v, msg)
		}
		if definedRules(root, g)["GOALS-L01"] {
			t.Error("a leg is no rule that decides")
		}
	})
}

func TestProductFlow_splice(t *testing.T) {
	t.Run("PRFLA-B11: A leg goes on in another flow", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		spliced := strings.Replace(goalsFlow, "end: the goal is saved", "flow: recover", 1) + "\n## Flow: recover\n\nEntry: LonelyScreen\n\n| `GOALS-L09` | LonelyScreen | waits | end: back home | `HOMEH-A01` |\n"
		writeFile(t, root, doc.ID, spliced)
		fs := ParseProductFlows(spliced)
		if l := fs[0].Legs[2]; l.Splice != "recover" || l.Next != "" || l.End != "" {
			t.Fatalf("the splice: %+v", l)
		}
		if v, msg := checkFlowLinked(spliced, doc, root, g, cfg); v != Pass {
			t.Errorf("the flow it goes on in exists: %v %s", v, msg)
		}
		if v, msg := checkFlowComplete(spliced, doc, root, g, cfg); v != Pass {
			t.Errorf("going on in another flow ends this one: %v %s", v, msg)
		}
		lost := strings.Replace(spliced, "flow: recover", "flow: nowhere", 1)
		if v, msg := checkFlowLinked(lost, doc, root, g, cfg); v != Fail || !strings.Contains(msg, "nowhere") || !strings.Contains(msg, "no doctrine") {
			t.Errorf("a flow no doctrine has: %v %s", v, msg)
		}
		for _, d := range []string{"product/a.doctrine.md", "product/b.doctrine.md"} {
			writeFile(t, root, d, "## Flow: shared\n\nEntry: HomeScreen\n")
			g.Nodes = append(g.Nodes, mapx.Node{ID: d, Kind: mapx.KindProduct})
		}
		both := strings.Replace(goalsFlow, "end: the goal is saved", "flow: shared", 1)
		if v, msg := checkFlowLinked(both, doc, root, g, cfg); v != Fail || !strings.Contains(msg, "product/a.doctrine.md, product/b.doctrine.md") {
			t.Errorf("a name two doctrines share: %v %s", v, msg)
		}
	})
}

func TestProductFlow_exceptions(t *testing.T) {
	t.Run("PRFLA-B12: Every error of a step's spec is a leg out of it", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		if v, msg := checkFlowExceptions(goalsFlow, doc, root, g, cfg); v != Pass {
			t.Errorf("no error declared: %v %s", v, msg)
		}
		writeFile(t, root, "s/GoalEditScreen.spec.md", read(t, root, "s/GoalEditScreen.spec.md")+
			"\n## Errors\n\n| Code | Condition | Response |\n| --- | --- | --- |\n| `GLETG-E01` | the save fails | says so |\n| `GLETG-E02` | the goal was removed | goes back |\n")
		v, msg := checkFlowExceptions(goalsFlow, doc, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "GoalEditScreen") || !strings.Contains(msg, "GLETG-E01") || !strings.Contains(msg, "GLETG-E02") || !strings.Contains(msg, "flow: <name>") {
			t.Errorf("both errors open: %v %s", v, msg)
		}
		one := withLeg(goalsFlow, "| `GOALS-L06` | GoalEditScreen | the save fails | GoalEditScreen | `GLETG-E01` |")
		if ParseProductFlows(one)[0].Legs[5].Exception() != true {
			t.Error("a leg an error decides is an exception")
		}
		v, msg = checkFlowExceptions(one, doc, root, g, cfg)
		if v != Fail || strings.Contains(msg, "GLETG-E01") || !strings.Contains(msg, "GLETG-E02") {
			t.Errorf("only the second open: %v %s", v, msg)
		}
		if es := specErrors(read(t, root, "s/GoalEditScreen.spec.md")); len(es) != 2 || es[0].When != "the save fails" {
			t.Errorf("the errors and their conditions: %+v", es)
		}
	})
}

func TestPlanProductFlow_errors(t *testing.T) {
	t.Run("PRFLA-B13: The plan proposes a leg for each error left open", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		writeFile(t, root, "s/GoalEditScreen.spec.md", read(t, root, "s/GoalEditScreen.spec.md")+
			"\n## Errors\n\n| Code | Condition | Response |\n| --- | --- | --- |\n| `GLETG-E01` | the save fails | says so |\n")
		p, err := PlanProductFlow(goalsFlow, doc.ID, root, g, cfg, "HomeScreen", "edit a goal", nil)
		if err != nil {
			t.Fatal(err)
		}
		var errs []PlannedLeg
		for _, l := range p.Legs {
			if l.Error {
				errs = append(errs, l)
			}
		}
		if len(errs) != 1 || errs[0].Step != "GoalEditScreen" || errs[0].When != "the save fails" || errs[0].Rules[0] != "GLETG-E01" {
			t.Errorf("the open error: %+v", errs)
		}
		taken := withLeg(goalsFlow, "| `GOALS-L06` | GoalEditScreen | the save fails | GoalEditScreen | `GLETG-E01` |")
		p, _ = PlanProductFlow(taken, doc.ID, root, g, cfg, "HomeScreen", "edit a goal", nil)
		for _, l := range p.Legs {
			if l.Error {
				t.Errorf("an error the flow takes is not proposed again: %+v", l)
			}
		}
	})
}

func TestFlowTree(t *testing.T) {
	t.Run("PRFLA-B14: The tree draws every way, the exceptions, the splices and the cycles", func(t *testing.T) {
		root, g, _, doc := flowProject(t)
		f := withLeg(strings.Replace(goalsFlow, "end: the goal is saved", "flow: recover", 1),
			"| `GOALS-L06` | GoalEditScreen | the save fails | GoalEditScreen | `GLETG-E01` |") +
			"\n## Flow: recover\n\nEntry: LonelyScreen\n\n| `GOALS-L09` | LonelyScreen | waits | end: back home | `HOMEH-A01` |\n"
		writeFile(t, root, doc.ID, f)
		out, err := FlowTree(f, doc.ID, root, g, "edit a goal")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"flow edit a goal — entry HomeScreen", "└─ GOALS-L01 taps a goal → GoalDetailScreen",
			"GOALS-L03 saves → flow recover", "LonelyScreen", "GOALS-L09 waits → ■ back home",
			"GOALS-L04 goes back → ↺ GoalDetailScreen", "GOALS-L05 leaves → ↺ HomeScreen", "GOALS-L06 ! the save fails → ↺ GoalEditScreen"} {
			if !strings.Contains(out, want) {
				t.Errorf("%q missing:\n%s", want, out)
			}
		}
		if strings.Contains(out, "flow recover — entry") {
			t.Errorf("only the flow asked is drawn:\n%s", out)
		}
		if _, err := FlowTree(f, doc.ID, root, g, "absent"); err == nil {
			t.Error("a flow not in the document is an error")
		}
		if _, err := FlowTree("# none\n", doc.ID, root, g, ""); err == nil {
			t.Error("a document with no flow is an error")
		}
	})
}

func TestProductFlow_retry(t *testing.T) {
	t.Run("PRFLA-B15: A leg back to its own step needs no navigation", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		f := withLeg(goalsFlow, "| `GOALS-L06` | GoalEditScreen | the save fails | GoalEditScreen | `GLETG-A02` |")
		if v, msg := checkFlowLinked(f, doc, root, g, cfg); v != Pass {
			t.Errorf("trying again stays on the screen: %v %s", v, msg)
		}
	})
}

func TestProductFlow_run(t *testing.T) {
	t.Run("PRFLA-B16: A tagged leg needs a run that proved it", func(t *testing.T) {
		root, g, cfg, doc := flowProject(t)
		writeFile(t, root, "s/goals.feature", "Feature: goals\n\n  @GOALS-L01 @GOALS-L02 @GOALS-L03 @GOALS-L04 @GOALS-L05\n  Scenario: every way\n")
		if v, msg := checkFlowProven(goalsFlow, doc, root, g, cfg); v != Pending || !strings.Contains(msg, "anchors ingest") {
			t.Errorf("tagged, never run: %v %s", v, msg)
		}
		doc.Signal = &mapx.TestSignal{ProvenCodes: []string{"GOALS-L01", "GOALS-L02", "GOALS-L03", "GOALS-L04#01"}}
		v, msg := checkFlowProven(goalsFlow, doc, root, g, cfg)
		if v != Fail || !strings.Contains(msg, "`GOALS-L05`") || strings.Contains(msg, "`GOALS-L04`") {
			t.Errorf("the leg no run proves: %v %s", v, msg)
		}
		doc.Signal.ProvenCodes = append(doc.Signal.ProvenCodes, "GOALS-L05")
		if v, msg := checkFlowProven(goalsFlow, doc, root, g, cfg); v != Pass {
			t.Errorf("every leg run and green: %v %s", v, msg)
		}
	})
}
