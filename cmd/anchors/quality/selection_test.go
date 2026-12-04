// @anchors
//   code: SLTSS
//   ref: SLCTN

package quality

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/oldlexicon"
	"github.com/co2-lab/anchors/internal/shell"
)

// testNode is a test file with a result: passed/failed cases, measured at rev atRev.
func testNode(id string, passed, failed int, fresh bool) mapx.Node {
	at := "r-" + id
	if !fresh {
		at = "old"
	}
	return mapx.Node{ID: id, Kind: mapx.KindTest, Rev: "r-" + id,
		Signal: &mapx.TestSignal{Passed: passed, Failed: failed, AtRev: at}}
}

func TestSelection_FourBoxes(t *testing.T) {
	t.Run("SLCTN-B01: A file is placed in one of four boxes", func(t *testing.T) {})
	g := &mapx.Graph{}
	for _, c := range []struct {
		n    mapx.Node
		want fileState
	}{
		{testNode("a", 3, 0, true), freshPassing},
		{testNode("b", 3, 0, false), stalePassing},
		{testNode("c", 2, 1, true), freshBelow},
		{testNode("d", 2, 1, false), staleBelow},
		{mapx.Node{ID: "e", Kind: mapx.KindTest}, unmeasured},
		{mapx.Node{ID: "f", Kind: mapx.KindTest, Signal: &mapx.TestSignal{SecondsBySuite: map[string]float64{"k": 1}}}, unmeasured},
	} {
		if got := testState(g, c.n, "unit"); got != c.want {
			t.Errorf("%s: want %v, got %v", c.n.ID, c.want, got)
		}
	}
}

func TestSelection_DefaultAndFlags(t *testing.T) {
	t.Run("SLCTN-B02: The default takes stale below the minimum and never measured, and each flag opens a side", func(t *testing.T) {})
	all := []fileState{freshPassing, stalePassing, freshBelow, staleBelow, unmeasured}
	takes := func(sel runSelection) []fileState {
		var out []fileState
		for _, st := range all {
			if sel.wants(st) {
				out = append(out, st)
			}
		}
		return out
	}
	for _, c := range []struct {
		sel  runSelection
		want []fileState
	}{
		{runSelection{}, []fileState{staleBelow, unmeasured}},
		{runSelection{IncludeFresh: true}, []fileState{freshBelow, staleBelow, unmeasured}},
		{runSelection{IncludePassing: true}, []fileState{stalePassing, staleBelow, unmeasured}},
		{runSelection{IncludeFresh: true, IncludePassing: true}, all},
		{runSelection{SkipUnmeasured: true}, []fileState{staleBelow}},
	} {
		if got := takes(c.sel); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%+v: want %v, got %v", c.sel, c.want, got)
		}
	}
}

func TestSelection_TestState(t *testing.T) {
	t.Run("SLCTN-B03: A test file is stale through what it exercises and passes by its own layer", func(t *testing.T) {})
	exercised := testNode("a_test.go", 2, 0, true)
	exercised.Signal.ClosureRev = map[string]string{"a.go": "before"}
	g := &mapx.Graph{Nodes: []mapx.Node{exercised, {ID: "a.go", Kind: mapx.KindCode, Rev: "after"}}}
	if got := testState(g, exercised, "unit"); got != stalePassing {
		t.Errorf("a test whose exercised code changed is stale, got %v", got)
	}
	byLayer := testNode("b_test.go", 5, 1, true)
	byLayer.Signal.ByLayer = map[string]mapx.LayerExec{"unit": {Passed: 4}, "integration": {Passed: 1, Failed: 1}}
	if got := testState(&mapx.Graph{}, byLayer, "unit"); got != freshPassing {
		t.Errorf("in its unit layer the file passes, got %v", got)
	}
	if got := testState(&mapx.Graph{}, byLayer, "integration"); got != freshBelow {
		t.Errorf("in its integration layer the file fails, got %v", got)
	}
	skipped := mapx.Node{ID: "c", Kind: mapx.KindTest, Rev: "r", Signal: &mapx.TestSignal{Skipped: 3, AtRev: "r"}}
	if got := testState(&mapx.Graph{}, skipped, "unit"); got != freshBelow {
		t.Errorf("a file whose cases were all skipped is not passing, got %v", got)
	}
}

func codeNode(id string, killed, survived, timedOut int, low float64, fresh bool) mapx.Node {
	at := "r-" + id
	if !fresh {
		at = "old"
	}
	score := 0.0
	if killed+survived > 0 {
		score = 100 * float64(killed) / float64(killed+survived)
	}
	return mapx.Node{ID: id, Kind: mapx.KindCode, Rev: "r-" + id, Signal: &mapx.TestSignal{AtRev: at,
		MutantsKilled: killed, MutantsSurvived: survived, MutantsTimedOut: timedOut, MutationScore: score, MutationLow: low}}
}

func TestSelection_MutationState(t *testing.T) {
	t.Run("SLCTN-B04: A mutation result under load counts as stale and passes at the floor", func(t *testing.T) {})
	for _, c := range []struct {
		n    mapx.Node
		want fileState
	}{
		{codeNode("load", 74, 4, 65, 0, true), stalePassing},
		{codeNode("atceiling", 100, 0, 20, 0, true), freshPassing}, // exactly 20% timed out
		{codeNode("overceiling", 100, 0, 21, 0, true), stalePassing},
		{codeNode("edge", 21, 9, 0, 0, true), freshPassing}, // exactly 70%
		{codeNode("low", 20, 10, 0, 0, true), freshBelow},   // 66.7%
		{codeNode("floor", 6, 4, 0, 60, true), freshPassing},
		{codeNode("stale", 1, 9, 0, 0, false), staleBelow},
		{mapx.Node{ID: "none", Kind: mapx.KindCode, Rev: "r", Signal: &mapx.TestSignal{AtRev: "r", MutantsNoCoverage: 3}}, freshPassing},
		{mapx.Node{ID: "never", Kind: mapx.KindCode}, unmeasured},
		{mapx.Node{ID: "recovered", Kind: mapx.KindCode, Rev: "r2", Signal: &mapx.TestSignal{AtRev: "r2", MutationAtRev: "r1", MutantsKilled: 9, MutantsSurvived: 1, MutationScore: 90}}, stalePassing},
	} {
		if got := mutationState(c.n, config.DefaultTimeoutCeiling); got != c.want {
			t.Errorf("%s: want %v, got %v", c.n.ID, c.want, got)
		}
	}
}

func TestSelection_Ownership(t *testing.T) {
	t.Run("SLCTN-B05: A test file belongs to the suite that ran it", func(t *testing.T) {})
	timedHere := mapx.Node{ID: "a", Signal: &mapx.TestSignal{SecondsBySuite: map[string]float64{"out/unit.xml": 1}}}
	timedElsewhere := mapx.Node{ID: "b", Signal: &mapx.TestSignal{SecondsBySuite: map[string]float64{"web/unit.xml": 1}}}
	layerHere := mapx.Node{ID: "c", Signal: &mapx.TestSignal{ByLayer: map[string]mapx.LayerExec{"unit": {Passed: 1}}}}
	layerElsewhere := mapx.Node{ID: "d", Signal: &mapx.TestSignal{ByLayer: map[string]mapx.LayerExec{"e2e": {Passed: 1}}}}
	for n, want := range map[*mapx.Node]bool{&timedHere: true, &timedElsewhere: false, &layerHere: true, &layerElsewhere: false, {ID: "e"}: true} {
		if got := ownedBy(*n, "out/unit.xml", "unit", nil); got != want {
			t.Errorf("%s: want %v, got %v", n.ID, want, got)
		}
	}
}

func TestSelection_OwnershipByDeclaredReports(t *testing.T) {
	t.Run("SLCTN-B20: A time under a report no suite declares names no suite", func(t *testing.T) {})
	declared := map[string]bool{"out/unit.xml": true, "out/integration.xml": true}
	byHand := func(layer string) mapx.Node {
		return mapx.Node{ID: layer, Signal: &mapx.TestSignal{
			SecondsBySuite: map[string]float64{"out/fx.xml": 1},
			ByLayer:        map[string]mapx.LayerExec{layer: {Passed: 1}}}}
	}
	if !ownedBy(byHand("unit"), "out/unit.xml", "unit", declared) {
		t.Error("a test timed only under a report ingested by hand belongs to the suite of its layer")
	}
	if ownedBy(byHand("integration"), "out/unit.xml", "unit", declared) {
		t.Error("its layer is another suite's: the time by hand does not make it this one's")
	}
	other := mapx.Node{ID: "o", Signal: &mapx.TestSignal{SecondsBySuite: map[string]float64{"out/fx.xml": 1, "out/integration.xml": 1}}}
	if ownedBy(other, "out/unit.xml", "unit", declared) {
		t.Error("a test a declared suite timed is that suite's")
	}

	// Measured on a project: the stale proof the hook refused was left out of the selection, and not
	// counted either.
	root := t.TempDir()
	cfg := &config.Config{Tests: []config.Suite{
		{Layer: "unit", JUnit: "out/unit.xml"},
		{Layer: "integration", JUnit: "out/integration.xml"},
	}}
	stale := testNode("models/a.test.ts", 4, 0, false)
	stale.Signal.SecondsBySuite = map[string]float64{"out/fx.xml": 1.8}
	stale.Signal.ByLayer = map[string]mapx.LayerExec{"unit": {Passed: 4}}
	g := &mapx.Graph{Nodes: []mapx.Node{stale}}
	if run, _ := selectFiles(g, cfg, root, false, "out/unit.xml", cfg.Tests[0], runSelection{}); !reflect.DeepEqual(run, []string{"models/a.test.ts"}) {
		t.Errorf("the stale test timed by hand runs in its layer's suite, got %v", run)
	}
}

func TestSelection_NeverSupportOrNoSignal(t *testing.T) {
	t.Run("SLCTN-B06: Support files and no_signal targets never run", func(t *testing.T) {})
	support := testNode("helpers_test.go", 0, 1, false)
	support.Support = true
	g := &mapx.Graph{Nodes: []mapx.Node{support, testNode("a_test.go", 0, 1, false),
		codeNode("gen.go", 0, 5, 0, 0, false), codeNode("a.go", 0, 5, 0, 0, false)}}
	cfg := &config.Config{Gates: []config.Gate{{Name: "mutation-score", Check: "mutation-score", NoSignal: map[string]string{"gen.go": "generated"}}}}
	if run, _ := selectFiles(g, cfg, "", false, "k", config.Suite{Layer: "unit"}, runSelection{}); !reflect.DeepEqual(run, []string{"a_test.go"}) {
		t.Errorf("the support file is never run, got %v", run)
	}
	if run, _ := selectFiles(g, cfg, "", true, "k", config.Suite{Layer: "unit"}, runSelection{}); !reflect.DeepEqual(run, []string{"a.go"}) {
		t.Errorf("the no_signal target is never run, got %v", run)
	}
	// A test file another suite owns is not this suite's to run.
	other := testNode("web_test.go", 0, 1, false)
	other.Signal.SecondsBySuite = map[string]float64{"web/junit.xml": 1}
	g.Nodes = append(g.Nodes, other)
	if run, _ := selectFiles(g, cfg, "", false, "k", config.Suite{Layer: "unit"}, runSelection{}); !reflect.DeepEqual(run, []string{"a_test.go"}) {
		t.Errorf("another suite's test file is left to it, got %v", run)
	}
}

func TestSelection_ArgvBatches(t *testing.T) {
	t.Run("SLCTN-B10: The selected files run in as few batches as the ceiling allows", func(t *testing.T) {})
	s := config.Suite{RunChanged: "run {{files}}"} // 4 characters without the placeholder
	got := argvBatches(s, []string{"aaaa", "bbbb", "cccc", strings.Repeat("x", 40), "dd"}, 20)
	want := [][]string{{"aaaa", "bbbb", "cccc"}, {strings.Repeat("x", 40)}, {"dd"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	// A first file already over the ceiling goes alone, with no empty batch before it.
	got = argvBatches(s, []string{strings.Repeat("y", 40), "dd"}, 20)
	if want := [][]string{{strings.Repeat("y", 40)}, {"dd"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

// selectionProject: a suite with run_changed over four test files, one in each box.
func selectionProject(t *testing.T, runChanged string) string {
	t.Helper()
	g := &mapx.Graph{Nodes: []mapx.Node{
		testNode("fp_test.go", 1, 0, true), testNode("sp_test.go", 1, 0, false),
		testNode("fb_test.go", 0, 1, true), testNode("sb_test.go", 0, 1, false),
		{ID: "new_test.go", Kind: mapx.KindTest, Rev: "r"},
	}}
	return budgetProject(t, "tests", runChanged, g)
}

func TestSelection_RunSaysWhatItTookAndLeft(t *testing.T) {
	t.Run("SLCTN-B07: The run says what it selected and what it left out", func(t *testing.T) {})
	dir := selectionProject(t, "sh run.sh {{files}}")
	out, err := runQ(t, newTestCmd(), "--root", dir)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := readLog(t, dir); !reflect.DeepEqual(got, []string{"new_test.go sb_test.go sp_test.go"}) {
		t.Fatalf("by default the stale and the never measured run, in one batch, got %v", got)
	}
	for _, want := range []string{
		"[unit] selected 3 file(s) to run",
		"1 fresh and passing (--include-fresh --include-passing)",
		"1 fresh and below the minimum (--include-fresh)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestSelection_SuiteWithoutRunChanged(t *testing.T) {
	t.Run("SLCTN-B08: A suite without run_changed runs whole", func(t *testing.T) {})
	yaml := suiteLayers + `tests:
  - layer: unit
    run: "echo whole-run"
    junit: "out/junit.xml"
`
	dir := qProject(t, yaml, map[string]string{"a_test.go": "x", "out/.keep": ""}, &mapx.Graph{Nodes: []mapx.Node{testNode("a_test.go", 0, 1, false)}})
	out, err := runQ(t, newTestCmd(), "--root", dir)
	if err != nil || !strings.Contains(out, "cannot run a subset, and runs whole") || !strings.Contains(out, "whole-run") {
		t.Fatalf("the suite runs whole saying why, got %v\n%s", err, out)
	}
	if _, err := runQ(t, newTestCmd(), "--root", dir, "--budget", "60s"); err == nil || !strings.Contains(err.Error(), "run_changed") {
		t.Fatalf("with a budget it is refused, got %v", err)
	}
}

func TestSelection_NothingToRun(t *testing.T) {
	t.Run("SLCTN-B09: A selection that takes nothing runs nothing", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{testNode("a_test.go", 1, 0, true)}}
	dir := budgetProject(t, "tests", "sh run.sh {{files}}", g)
	out, err := runQ(t, newTestCmd(), "--root", dir)
	if err != nil || !strings.Contains(out, "nothing to run") {
		t.Fatalf("a selection that takes nothing says so, got %v\n%s", err, out)
	}
	if got := readLog(t, dir); len(got) != 0 {
		t.Fatalf("no command runs, got %v", got)
	}
}

func TestSelection_AllAndConflicts(t *testing.T) {
	t.Run("SLCTN-B11: --all runs whole and does not combine with the other choices", func(t *testing.T) {})
	dir := selectionProject(t, "sh run.sh {{files}}")
	out, err := runQ(t, newTestCmd(), "--root", dir, "--all")
	if err != nil || !strings.Contains(out, "echo full") {
		t.Fatalf("--all runs the whole command, got %v\n%s", err, out)
	}
	if got := readLog(t, dir); len(got) != 0 {
		t.Fatalf("--all does not go through run_changed, got %v", got)
	}
	for _, args := range [][]string{
		{"--all", "--changed", "a_test.go"},
		{"--all", "--include-fresh"},
		{"--include-passing", "--changed", "a_test.go"},
	} {
		if _, err := runQ(t, newTestCmd(), append([]string{"--root", dir}, args...)...); err == nil {
			t.Errorf("%v must be refused", args)
		}
	}
}

func TestSelection_NoMap(t *testing.T) {
	t.Run("SLCTN-E01: A selective run without a map is refused", func(t *testing.T) {})
	dir := selectionProject(t, "sh run.sh {{files}}")
	if err := os.Remove(filepath.Join(dir, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := runQ(t, newTestCmd(), "--root", dir); err == nil || !strings.Contains(err.Error(), "--all") {
		t.Fatalf("refused saying to build the map or use --all, got %v", err)
	}
}

func TestSelection_SuitePaths(t *testing.T) {
	t.Run("SLCTN-B12: A suite with paths is handed only its own files", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "apps/mobile/a.ts", Kind: mapx.KindCode}, {ID: "apps/landing/page.tsx", Kind: mapx.KindCode},
		{ID: "apps/mobile/a.test.ts", Kind: mapx.KindTest}, {ID: "apps/landing/page.test.tsx", Kind: mapx.KindTest},
	}}
	mobile := config.Suite{Layer: "unit", Paths: []string{"apps/mobile/**"}}
	run, left := selectFiles(g, nil, "", true, "k", mobile, runSelection{})
	if !reflect.DeepEqual(run, []string{"apps/mobile/a.ts"}) || len(left) != 0 {
		t.Fatalf("only the mobile code file, nothing counted as left, got %v %v", run, left)
	}
	if run, _ := selectFiles(g, nil, "", false, "k", mobile, runSelection{}); !reflect.DeepEqual(run, []string{"apps/mobile/a.test.ts"}) {
		t.Fatalf("only the mobile test file, got %v", run)
	}
}

// The case from the reference app: a budgeted mutation run picked 37 `resource.ts` files the
// gate excludes by tag, and the script skipped each one, slot and budget spent.
func TestSelection_onlyWhatTheGateConfronts(t *testing.T) {
	t.Run("SLCTN-B13: A file the gate does not confront is not run for it", func(t *testing.T) {})
	res := codeNode("stack/resource.ts", 0, 5, 0, 0, false)
	res.Tags = []string{"resource"}
	logic := codeNode("src/logic.ts", 0, 5, 0, 0, false)
	logic.Tags = []string{"logic"}
	spec := mapx.Node{ID: "src/logic.spec.md", Kind: mapx.KindSpec}
	g := &mapx.Graph{Nodes: []mapx.Node{res, logic, codeNode("src/plain.ts", 0, 5, 0, 0, false), spec}}
	cfg := &config.Config{Gates: []config.Gate{{Name: "mutation-score", Check: "mutation-score", On: []string{"code"}, ExcludeTags: []string{"resource"}}}}
	if run, _ := selectFiles(g, cfg, "", true, "k", config.Suite{Layer: "unit"}, runSelection{}); !reflect.DeepEqual(run, []string{"src/logic.ts", "src/plain.ts"}) {
		t.Errorf("the excluded tag is not run, got %v", run)
	}
	cfg.Gates[0].ExcludeTags, cfg.Gates[0].Tags = nil, []string{"logic"}
	if run, _ := selectFiles(g, cfg, "", true, "k", config.Suite{Layer: "unit"}, runSelection{}); !reflect.DeepEqual(run, []string{"src/logic.ts"}) {
		t.Errorf("only the tags the gate asks for run, got %v", run)
	}
	cfg.Gates[0].On, cfg.Gates[0].Tags = nil, nil
	if run, _ := selectFiles(g, cfg, "", true, "k", config.Suite{Layer: "unit"}, runSelection{}); len(run) != 3 {
		t.Errorf("a gate entry with no kinds filters nothing, got %v", run)
	}
}

func TestSelection_takesTheTestsOfAChangedField(t *testing.T) {
	t.Run("SLCTN-B14: The tests of the rules a changed contract field reaches are taken", func(t *testing.T) {})
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := c.CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	spec := "## Data contract\n\n| Field | Format |\n| --- | --- |\n| `amount` | cents |\n\n## Rule uses\n\n| Rule | Uses |\n| --- | --- |\n| `PAYMT-B01` | `amount` |\n"
	write := func(rel, s string) {
		t.Helper()
		must := os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o755)
		if must == nil {
			must = os.WriteFile(filepath.Join(root, rel), []byte(s), 0o644)
		}
		if must != nil {
			t.Fatal(must)
		}
	}
	git("init", "-q")
	write("pay.spec.md", spec)
	write("pay_test.go", "package pay\nfunc TestPay(t *testing.T) { t.Run(\"PAYMT-B01: charges\", func(t *testing.T) {}) }\n")
	git("add", ".")
	git("commit", "-q", "-m", "init")
	write("pay.spec.md", strings.Replace(spec, "cents", "decimal", 1))
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "pay.spec.md", Kind: mapx.KindSpec}, testNode("pay_test.go", 1, 0, true)}}
	cfg := &config.Config{Dialect: oldlexicon.FamilyLexicon("go")}
	var run []string
	out := captureStdout(t, func() { run = withImpactedTests(nil, g, cfg, root, "k", config.Suite{Layer: "unit"}) })
	if !reflect.DeepEqual(run, []string{"pay_test.go"}) || !strings.Contains(out, "a contract field their rules use changed") {
		t.Fatalf("the test of the affected rule is taken and said; got %v\n%s", run, out)
	}
	if again := withImpactedTests(run, g, cfg, root, "k", config.Suite{Layer: "unit"}); len(again) != 1 {
		t.Errorf("a test already in the run is not taken twice, got %v", again)
	}
}

func TestSelection_readsTheFileAsItIsNow(t *testing.T) {
	t.Run("SLCTN-B15: A file edited since the map was built is read as it is now", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{testNode("a_test.go", 1, 0, true), testNode("b_test.go", 1, 0, true)}}
	dir := budgetProject(t, "tests", "sh run.sh {{files}}", g)
	if out, err := runQ(t, newTestCmd(), "--root", dir); err != nil || !strings.Contains(out, "nothing to run") {
		t.Fatalf("at the map's revisions both are fresh and passing, got %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "a_test.go"), []byte("package b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// b only gains a flag of the chains: nothing its result proved changed.
	if err := os.WriteFile(filepath.Join(dir, "b_test.go"), []byte("// @dep: AAAAA\npackage a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runQ(t, newTestCmd(), "--root", dir)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := readLog(t, dir); !reflect.DeepEqual(got, []string{"a_test.go"}) || !strings.Contains(out, "1 fresh and passing") {
		t.Errorf("the edited test runs as never measured and the flagged one is left out with its result, got %v\n%s", got, out)
	}
}

func TestSelection_FrozenNeverRuns(t *testing.T) {
	t.Run("SLCTN-B16: A frozen file is never run", func(t *testing.T) {})
	ft, fc := testNode("frozen_test.go", 0, 1, false), codeNode("frozen.go", 1, 3, 0, 0, false)
	ft.Frozen, fc.Frozen = "QLDTQ-F01", "QLDTQ-F01"
	g := &mapx.Graph{Nodes: []mapx.Node{ft, fc, testNode("a_test.go", 0, 1, false), codeNode("a.go", 1, 3, 0, 0, false)}}
	for _, c := range []struct {
		mutation bool
		want     string
	}{{false, "a_test.go"}, {true, "a.go"}} {
		run, left := selectFiles(g, nil, "", c.mutation, "k", config.Suite{Layer: "unit"}, runSelection{IncludeFresh: true, IncludePassing: true})
		if !reflect.DeepEqual(run, []string{c.want}) || left[frozen] != 1 || !strings.Contains(describeLeftOut(left), "1 frozen") {
			t.Errorf("mutation=%v: run %v, left %v (%s)", c.mutation, run, left, describeLeftOut(left))
		}
	}
}

func TestSelection_StaleTestsRunByDefault(t *testing.T) {
	t.Run("SLCTN-B17: A test run takes every stale file by default, whatever its last result; a mutation run keeps the stale passing out", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{testNode("sp_test.go", 3, 0, false)}}
	run, left := selectFiles(g, nil, t.TempDir(), false, "k", config.Suite{Layer: "unit"}, runSelection{})
	if !reflect.DeepEqual(run, []string{"sp_test.go"}) || left[stalePassing] != 0 {
		t.Errorf("a stale test that passed once runs: %v %v", run, left)
	}
	code := codeNode("a.go", 9, 1, 0, 70, false)
	run, left = selectFiles(&mapx.Graph{Nodes: []mapx.Node{code}}, nil, t.TempDir(), true, "k", config.Suite{Layer: "unit"}, runSelection{})
	if len(run) != 0 || left[stalePassing] != 1 {
		t.Errorf("a stale mutation score at the floor stays out: %v %v", run, left)
	}
}

func TestSelection_ReportsFilesTheSuiteDoesNotRun(t *testing.T) {
	t.Run("SLCTN-B18: A file handed to the suite that comes back with no result is named as unproven", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "a_test.go", Kind: mapx.KindTest, Rev: "r"},
		{ID: "flow_test.go", Kind: mapx.KindTest, Rev: "r"},
	}}
	dir := budgetProject(t, "tests", "sh skip.sh {{files}}", g)
	skip := "#!/bin/sh\n{\n  echo '<testsuites><testsuite name=\"s\">'\n  for f in \"$@\"; do case \"$f\" in *flow_test.go) ;; *) echo \"<testcase name=\\\"case\\\" file=\\\"$f\\\" time=\\\"0.4\\\"/>\";; esac; done\n  echo '</testsuite></testsuites>'\n} > out/junit.xml\n"
	if err := os.WriteFile(filepath.Join(dir, "skip.sh"), []byte(skip), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runQ(t, newTestCmd(), "--root", dir)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "1 file(s) handed to the suite came back with no result") || !strings.Contains(out, "flow_test.go") ||
		strings.Contains(out, "unproven: a_test.go") {
		t.Errorf("the file the suite did not run is named, and only it:\n%s", out)
	}
}

func TestSelection_FailsARunThatProvedNothing(t *testing.T) {
	t.Run("SLCTN-B19: A run whose suite reports a result for none of the files handed to it fails, naming the first", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a_test.go", Kind: mapx.KindTest, Rev: "r"}, {ID: "b_test.go", Kind: mapx.KindTest, Rev: "r"}}}
	dir := budgetProject(t, "tests", "sh none.sh {{files}}", g)
	none := "#!/bin/sh\necho '<testsuites><testsuite name=\"s\"></testsuite></testsuites>' > out/junit.xml\n"
	if err := os.WriteFile(filepath.Join(dir, "none.sh"), []byte(none), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := runQ(t, newTestCmd(), "--root", dir)
	if err == nil || !strings.Contains(err.Error(), "handed 2 file(s) and reported a result for none") || !strings.Contains(err.Error(), "a_test.go") {
		t.Fatalf("a run that proved nothing passed: %v", err)
	}
}
