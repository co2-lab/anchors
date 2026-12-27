// @anchors
//   code: FLTSA
//   ref: FLWOX

package mapcmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/declare"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/mapx"
)

// A worker flow in miniature: a step that fits an action and routes two of its three
// results, a step with a conditional exit, a terminal, a step stuck with no exit, and a
// step that fits an action nobody wrote.
const workerFlow = "# Worker\n\n" +
	"### TOYWK-T01 — PULL: take the next card\n\nFits: `TOYPL`\n\nResults:\n" +
	"- `TOYPL-O01` GOT → `TOYWK-T02`\n- `TOYPL-O02` EMPTY → `TOYWK-T03`\n\n" +
	"### TOYWK-T02 — WORK: do the \"card\"\n\nFits: `ACGHO`\n\nExits:\n" +
	"- `TOYWK-T03` when the gates are green\n- `TOYWK-T04` when a gate is red\n\n" +
	"### TOYWK-T03 — DONE: the work ends\n\n> @terminal\n\n" +
	"### TOYWK-T04 — STUCK: nobody knows where to go\n"

const pullAction = "# pull\n\n" +
	"### TOYPL-O01 — GOT: a card was served\n\nSugere: `anchors work`, and read the card.\n\n" +
	"### TOYPL-O02 — EMPTY: the queue is empty\n\n" +
	"### TOYPL-O03 — BROKEN: nobody routes this one\n"

func flowProject(t *testing.T) string {
	t.Helper()
	root := fixtureProject(t)
	writeProjectFile(t, root, "process/toy.process.md", workerFlow)
	writeProjectFile(t, root, "process/actions/pull.action.md", pullAction)
	return root
}

// The build writes the flow into the map, counts steps and results, and names the result
// no flow routes.
func TestFlowBuild_writesTheFlowAndNamesTheHole(t *testing.T) {
	t.Run("FLWOX-B02: Building the flow writes it into the map and keeps the map nodes", func(t *testing.T) {})
	t.Run("FLWOX-B03: A result no flow routes is named as a warning and the build still succeeds", func(t *testing.T) {})
	root := flowProject(t)
	out := runCmd(t, newFlowCmd(), "build", "--root", root)

	base, _ := flowx.Load(t.TempDir(), flowx.Options{})
	steps, results := 0, 0
	for _, s := range base.States {
		if flowx.IsResult(s.Code) {
			results++
		} else {
			steps++
		}
	}
	if want := fmt.Sprintf("process built: %d step(s), %d result(s)", steps+4, results+3); !strings.Contains(out, want) {
		t.Errorf("Anchors' flows and the project's four steps and three results, %q:\n%s", want, out)
	}
	if !strings.Contains(out, "1 result(s) no flow handles") || !strings.Contains(out, "TOYPL-O03") {
		t.Errorf("the unrouted result was not named:\n%s", out)
	}
	g := loadMap(t, root)
	if g.Flow == nil || len(g.Flow.States) != len(base.States)+7 {
		t.Errorf("the flow graph did not reach the map: %+v", g.Flow)
	}
	// The map's own nodes survive: the flow is added, nothing replaced.
	if len(g.Nodes) != 5 {
		t.Errorf("writing the flow changed the nodes: %d", len(g.Nodes))
	}
}

func TestFlowBuild_withoutFlowsOrMap(t *testing.T) {
	t.Run("FLWOX-B01: A project with no flows of its own follows Anchors' flows", func(t *testing.T) {})
	t.Run("FLWOX-E01: Building a flow without a map is refused and no map is created", func(t *testing.T) {})
	root := fixtureProject(t)
	out := runCmd(t, newFlowCmd(), "build", "--root", root)
	if !strings.Contains(out, "process built:") {
		t.Errorf("a project with no process/ builds Anchors' own:\n%s", out)
	}
	if show := runCmd(t, newFlowCmd(), "show", "process", "--root", root); !strings.Contains(show, "anchors:process/lifecycle.process.md") || !strings.Contains(show, "PROCS-T01") {
		t.Errorf("Anchors' process is drawn, marked as Anchors' own:\n%s", show)
	}

	bare := t.TempDir()
	writeProjectFile(t, bare, "process/toy.process.md", workerFlow)
	if _, err := runCmdErr(newFlowCmd(), t, "build", "--root", bare); err == nil ||
		!strings.Contains(err.Error(), "build the map first") {
		t.Errorf("a flow with no map must ask for the map first, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(bare, mapx.DefaultPath)); !os.IsNotExist(err) {
		t.Errorf("a refused process build must not create a map (stat: %v)", err)
	}
}

// `process next` answers the valid exits of a step, with the suggestion the result carries.
func TestFlowNext_theValidExits(t *testing.T) {
	t.Run("FLWOX-B04: The next command lists the valid exits of a step with the suggestion of each result", func(t *testing.T) {})
	t.Run("FLWOX-B05: A step that fits an action no file declares is flagged", func(t *testing.T) {})
	t.Run("FLWOX-B06: A terminal step says the work ends and a step with no exit and no terminal mark says it is stuck", func(t *testing.T) {})
	t.Run("FLWOX-E02: Asking the exits of a step that is not in the flow graph fails", func(t *testing.T) {})
	root := flowProject(t)
	runCmd(t, newFlowCmd(), "build", "--root", root)

	out := runCmd(t, newFlowCmd(), "next", "toywk-t01", "--root", root)
	for _, want := range []string{
		"TOYWK-T01 — PULL: take the next card",
		"fits: TOYPL (anchors pull)",
		"valid exits (2):",
		"TOYPL-O01    → TOYWK-T02 (WORK: do the \"card\")",
		"↳ `anchors work`",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	work := runCmd(t, newFlowCmd(), "next", "TOYWK-T02", "--root", root)
	if !strings.Contains(work, "⚠ no action file declares it") {
		t.Errorf("a step fitting an unwritten action must say so:\n%s", work)
	}
	if !strings.Contains(work, "—            → TOYWK-T03") || !strings.Contains(work, "when the gates are green") {
		t.Errorf("a conditional exit shows the dash label and its condition:\n%s", work)
	}

	if done := runCmd(t, newFlowCmd(), "next", "TOYWK-T03", "--root", root); !strings.Contains(done, "▣ terminal") {
		t.Errorf("the terminal step must say the work ends:\n%s", done)
	}
	if stuck := runCmd(t, newFlowCmd(), "next", "TOYWK-T04", "--root", root); !strings.Contains(stuck, "whoever arrives here is stuck") {
		t.Errorf("a step with no exit and no @terminal is the defect to show:\n%s", stuck)
	}
	if _, err := runCmdErr(newFlowCmd(), t, "next", "TOYWK-T99", "--root", root); err == nil ||
		!strings.Contains(err.Error(), "not in the flow graph") {
		t.Errorf("an unknown step: got %v", err)
	}
}

// The text drawing: steps in file order, results hidden, exits sorted, terminal marked.
func TestFlowShow_drawsTheFlow(t *testing.T) {
	t.Run("FLWOX-B07: The text drawing keeps the file order, hides the results and sorts each step exits", func(t *testing.T) {})
	t.Run("FLWOX-E03: Showing a flow no name matches fails listing the available flows", func(t *testing.T) {})
	t.Run("FLWOX-I01: Show and next read the flows at the moment, without a build", func(t *testing.T) {})
	root := flowProject(t)

	out := runCmd(t, newFlowCmd(), "show", "toy", "--root", root)
	for _, want := range []string{
		"● TOYWK-T01  PULL: take the next card   [TOYPL]",
		"├─ TOYPL-O01    → TOYWK-T02",
		"└─ TOYPL-O02    → TOYWK-T03",
		"└─ always       → TOYWK-T04  when a gate is red",
		"▣ TOYWK-T03  DONE: the work ends",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Index(out, "TOYWK-T01") > strings.Index(out, "TOYWK-T04") {
		t.Errorf("the steps must keep the file's order:\n%s", out)
	}
	if strings.Contains(out, "● TOYPL") {
		t.Errorf("results are not steps, and must not be drawn as one:\n%s", out)
	}

	if _, err := runCmdErr(newFlowCmd(), t, "show", "nonexistent", "--root", root); err == nil ||
		!strings.Contains(err.Error(), "available:") {
		t.Errorf("an unknown flow must list the available ones, got %v", err)
	}
	if part := runCmd(t, newFlowCmd(), "show", "oy", "--root", root); !strings.Contains(part, "TOYWK-T01") {
		t.Errorf("a part of the flow's name must select it:\n%s", part)
	}
}

// The mermaid drawing: native `\n` breaks, the stadium shape for terminals, labels from
// the result's short name, and the entry and terminals highlighted.
func TestFlowShow_mermaid(t *testing.T) {
	t.Run("FLWOX-B08: The mermaid drawing emits valid identifiers, native line breaks, the stadium shape for terminals and highlights the entry and the ends", func(t *testing.T) {})
	t.Run("FLWOX-B09: An unknown mermaid direction falls back to top-down", func(t *testing.T) {})
	root := flowProject(t)
	runCmd(t, newFlowCmd(), "build", "--root", root)

	out := runCmd(t, newFlowCmd(), "show", "--mermaid", "--direction", "lr", "--root", root)
	for _, want := range []string{
		"flowchart LR",
		`TOYWK_T01["PULL: take the next card\nTOYPL"]`,
		`TOYWK_T02["WORK: do the 'card'\nACGHO"]`,
		`TOYWK_T03(["DONE: the work ends"])`,
		"TOYWK_T01 -->|GOT| TOYWK_T02",
		"TOYWK_T01 -->|EMPTY| TOYWK_T03",
		"TOYWK_T02 -->|when a gate is red| TOYWK_T04",
		"class TOYWK_T01 inicio",
		"class TOYWK_T03 fim",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	// An unknown direction falls back to top-down instead of emitting invalid mermaid.
	td := runCmd(t, newFlowCmd(), "show", "--mermaid", "--direction", "sideways", "--root", root)
	if !strings.HasPrefix(td, "flowchart TD\n") {
		t.Errorf("an unknown direction must fall back to TD:\n%s", td)
	}
	for _, dir := range []string{"rl", "BT"} {
		got := runCmd(t, newFlowCmd(), "show", "--mermaid", "--direction", dir, "--root", root)
		if !strings.HasPrefix(got, "flowchart "+strings.ToUpper(dir)+"\n") {
			t.Errorf("direction %s must be kept:\n%s", dir, got)
		}
	}
}

// Only `process build` writes: drawing and navigating read the map and leave it as it was.
func TestFlow_showAndNextWriteNothing(t *testing.T) {
	t.Run("FLWOX-X01: Showing and navigating the flow leave the map unchanged", func(t *testing.T) {})
	root := flowProject(t)
	runCmd(t, newFlowCmd(), "build", "--root", root)
	path := filepath.Join(root, mapx.DefaultPath)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	runCmd(t, newFlowCmd(), "show", "--root", root)
	runCmd(t, newFlowCmd(), "show", "--mermaid", "--root", root)
	runCmd(t, newFlowCmd(), "next", "TOYWK-T01", "--root", root)
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("show or next changed the map")
	}
}

// A step that fits a flow names it; the end of the fitted flow says where the work returns;
// --json prints anchors.process/v1; a code in process.before_plan no flow declares is warned.
func TestFlow_fitsAFlowAndPrintsTheContract(t *testing.T) {
	t.Run("FLWOX-B10: A step that fits a flow names it, and its ends return there", func(t *testing.T) {})
	t.Run("FLWOX-B11: show --json and next --json print anchors.process/v1", func(t *testing.T) {})
	t.Run("FLWOX-E04: A flow before the plan no flow declares is warned by the build", func(t *testing.T) {})
	root := fixtureProjectWith(t, "\nprocess:\n  before_plan: [NOPEX]\n", fixtureSpec)
	if out := runCmd(t, newFlowCmd(), "next", "PROCS-T04", "--root", root); !strings.Contains(out, "fits the flow WORKR (worker)") {
		t.Errorf("PROCS-T04 fits the worker flow:\n%s", out)
	}
	ends := flowx.Terminals(mustLoad(t, root), "anchors:process/judge.process.md")
	if len(ends) == 0 {
		t.Fatal("the judge flow has ends")
	}
	if out := runCmd(t, newFlowCmd(), "next", ends[0].Code, "--root", root); !strings.Contains(out, "end of this flow — the work goes on where it was fitted") {
		t.Errorf("the end of a fitted flow says where the work returns:\n%s", out)
	}
	doc := runCmd(t, newFlowCmd(), "show", "--json", "--root", root)
	var d flowx.Document
	if err := json.Unmarshal([]byte(doc), &d); err != nil || d.Protocol != flowx.Protocol || d.Process != flowx.ProcessCode || d.Fingerprint == "" {
		t.Errorf("show --json is the contract: %v %+v", err, d.Protocol)
	}
	var sd flowx.StepDocument
	if err := json.Unmarshal([]byte(runCmd(t, newFlowCmd(), "next", "PROCS-T04", "--json", "--root", root)), &sd); err != nil || sd.Step.FitsKind != "flow" {
		t.Errorf("next --json names the step and its piece: %v %+v", err, sd.Step)
	}
	if out := runCmd(t, newFlowCmd(), "build", "--root", root); !strings.Contains(out, "process.before_plan names flow(s) that do not exist: NOPEX") {
		t.Errorf("an unknown flow before the plan is warned:\n%s", out)
	}
}

func mustLoad(t *testing.T, root string) *mapx.FlowGraph {
	t.Helper()
	g, err := flowx.Load(root, flowx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestFlowMarkAndMarks(t *testing.T) {
	t.Run("FLWOX-B12: A step of a card is marked", func(t *testing.T) {})
	t.Run("FLWOX-B13: The marks are listed", func(t *testing.T) {})
	root := fixtureProject(t)
	if out := runCmd(t, newFlowCmd(), "mark", "303", "procs-t02", "--approved", "--by", "ana", "--evidence", "doc", "--root", root); !strings.Contains(out, "303 PROCS-T02 approved by ana") {
		t.Errorf("the mark is written:\n%s", out)
	}
	for _, args := range [][]string{
		{"mark", "303", "NOPEX-T01", "--done", "--by", "x"},
		{"mark", "303", "PROCS-T02", "--by", "x"},
		{"mark", "303", "PROCS-T02", "--done", "--blocked", "--by", "x"},
		{"mark", "303", "PROCS-T02", "--done"},
		{"mark", "303", "ACHCK-O01", "--done", "--by", "x"},
	} {
		if _, err := runCmdErr(newFlowCmd(), t, append(args, "--root", root)...); err == nil {
			t.Errorf("%v is refused", args)
		}
	}
	runCmd(t, newFlowCmd(), "mark", "303", "PROCS-T02", "--reopen", "--by", "bo", "--root", root)
	if out := runCmd(t, newFlowCmd(), "marks", "303", "--root", root); !strings.Contains(out, "reopen") || strings.Contains(out, "approved") {
		t.Errorf("the newest only:\n%s", out)
	}
	if out := runCmd(t, newFlowCmd(), "marks", "--all", "--root", root); !strings.Contains(out, "reopen") || !strings.Contains(out, "approved") {
		t.Errorf("--all lists both:\n%s", out)
	}
	var doc struct {
		Protocol string         `json:"protocol"`
		Marks    []declare.Mark `json:"marks"`
	}
	if err := json.Unmarshal([]byte(runCmd(t, newFlowCmd(), "marks", "--json", "--root", root)), &doc); err != nil || doc.Protocol != "anchors.marks/v1" || len(doc.Marks) != 1 {
		t.Errorf("json: %v %+v", err, doc)
	}
	if out := runCmd(t, newFlowCmd(), "marks", "--root", fixtureProject(t)); !strings.Contains(out, "no mark declared") {
		t.Errorf("none, how to mark:\n%s", out)
	}
}
