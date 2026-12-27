// @anchors
//   code: BLTSB
//   ref: FLBLF

package flowx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/testkit"
)

// The flow that originated the feature, in miniature: an unblocking rotation.
const destravar = `<!-- @anchors
  code: DSTRV
  updated_at: 2026-09-21
-->
# Unblocking

### DSTRV-N01 — OPEN: the problem is described and nobody attacked it

Exits:
- ` + "`DSTRV-N02`" + ` always — measuring is the first attack, and the cheapest

### DSTRV-N02 — ATTACKING: one approach is under way

Exits:
- ` + "`DSTRV-N03`" + ` when the measurement isolated the term and there is a number
- ` + "`DSTRV-N04`" + ` when TWO attacks already failed on this approach

### DSTRV-N03 — MEASURED: the term was isolated and there is a number

Exits:
- ` + "`DSTRV-N05`" + ` when the measurement points at a concrete target

### DSTRV-N04 — ROTATION: the approach is exhausted, another has to step in

Exits:
- ` + "`DSTRV-N02`" + ` when there is still an approach nobody tried

### DSTRV-N05 — FIXED: the fix is in place and measured

> @terminal
`

func projectWithFlow(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, Dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, Dir, "unblock"+FlowSuffix), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// The exit→state association is POSITIONAL: an exit belongs to the last state declared
// above it. That is what lets the flow be written the way it reads.
func TestBuild_exitsBelongToTheStateAbove(t *testing.T) {
	t.Run("FLBLF-B02: Every coded heading is a state of its file", func(t *testing.T) {})
	t.Run("FLBLF-B03: Exits belong to the state above them", func(t *testing.T) {})
	g, err := Build(projectWithFlow(t, destravar))
	if err != nil || g == nil {
		t.Fatalf("build failed: %v", err)
	}
	if len(g.States) != 5 {
		t.Fatalf("expected 5 states, got %d", len(g.States))
	}
	got := Next(g, "DSTRV-N02")
	if len(got) != 2 {
		t.Fatalf("N02 has two exits, got %d: %+v", len(got), got)
	}
	// The condition travels with the exit: it is what whoever works reads to choose.
	if got[1].To != "DSTRV-N04" || got[1].When == "" {
		t.Errorf("the exit must carry its condition: %+v", got[1])
	}
}

// Terminal is DECLARED, never deduced from "has no exit": a state with no exit may be the
// end of the work or an oversight, and only the author knows which.
func TestBuild_terminalIsDeclared(t *testing.T) {
	t.Run("FLBLF-B05: Terminal is declared, not inferred", func(t *testing.T) {})
	g, _ := Build(projectWithFlow(t, destravar))
	s, ok := StateByCode(g, "DSTRV-N05")
	if !ok || !s.Terminal {
		t.Errorf("N05 declares @terminal: %+v", s)
	}
	if s, _ := StateByCode(g, "DSTRV-N03"); s.Terminal {
		t.Error("N03 has an exit and does not declare @terminal — it is not terminal")
	}
}

// A project with no `process/` has not declared any flow — that is not an error.
func TestBuild_projectWithoutFlowsIsNotAnError(t *testing.T) {
	t.Run("FLBLF-B01: Actions then flows are read in a stable order, and no flows give no graph", func(t *testing.T) {})
	g, err := Build(t.TempDir())
	if err != nil || g != nil {
		t.Errorf("expected nil graph and no error, got %+v / %v", g, err)
	}
}

// `Fits:` is what turns the flow into assembly rather than redrawing: the step names the
// piece, and the piece declares its own results. Without it every flow would repeat the
// description of `map build`, and the copies would diverge at the first change.
func TestBuild_readsThePieceEachStepFits(t *testing.T) {
	t.Run("FLBLF-B06: The piece a step fits is read in any language", func(t *testing.T) {})
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, Dir), 0o755)
	os.WriteFile(filepath.Join(root, Dir, "f"+FlowSuffix), []byte(
		"### FLOWX-T01 — a step\n\nFits: `ACMAP`\n\n### FLOWX-T02 — no piece\n\n> @terminal\n"), 0o644)
	g, _ := Build(root)
	s, _ := StateByCode(g, "FLOWX-T01")
	if s.Fits != "ACMAP" {
		t.Errorf("expected the step to fit ACMAP, got %q", s.Fits)
	}
	if s2, _ := StateByCode(g, "FLOWX-T02"); s2.Fits != "" {
		t.Errorf("a step that fits nothing must carry no piece, got %q", s2.Fits)
	}
}

// The THIRD category: a result that neither generates work by itself nor ends the matter —
// it SUGGESTS what to do, and the choice belongs to whoever works.
//
// Measured in the message catalog: 18 occurrences of "run `anchors <command>`" inside gate
// verdicts. Each is a flow edge hidden in prose, where it depends on somebody reading and
// remembering.
func TestBuild_readsTheSuggestedReaction(t *testing.T) {
	t.Run("FLBLF-B07: A suggested reaction is recorded as a suggestion", func(t *testing.T) {})
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ActionsDir), 0o755)
	os.MkdirAll(filepath.Join(root, Dir), 0o755)
	os.WriteFile(filepath.Join(root, ActionsDir, "a"+ActionSuffix), []byte(
		"### ACTST-O01 — STALE: the map aged\n\nSugere: `anchors map build`, and confront again.\n\n"+
			"### ACTST-O02 — FINE: nothing to do\n"), 0o644)
	os.WriteFile(filepath.Join(root, Dir, "f"+FlowSuffix), []byte(
		"### FLOWX-T01 — a step\n\nFits: `ACTST`\n\nResults:\n"+
			"- `ACTST-O01` STALE → `FLOWX-T01`\n- `ACTST-O02` FINE → `FLOWX-T02`\n\n"+
			"### FLOWX-T02 — done\n\n> @terminal\n"), 0o644)

	g, _ := Build(root)
	r1, _ := StateByCode(g, "ACTST-O01")
	if r1.Suggests == "" {
		t.Error("the suggested reaction was not read")
	}
	// A result with no suggestion carries none — the field is not filled by inheritance
	// from the result above it.
	if r2, _ := StateByCode(g, "ACTST-O02"); r2.Suggests != "" {
		t.Errorf("a result with no suggestion must carry none, got %q", r2.Suggests)
	}
}

// The flow keyword comes from the TRANSLATION CATALOG, never hardcoded.
//
// The first version read `(?:Encaixa|Fits)` — two languages nailed into the pattern, which
// is exactly what the catalog exists to avoid: a project writing in Spanish had no way to
// write in its own language, and adding one would mean editing the engine.
func TestBuild_theFlowKeywordIsTranslated(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, Dir), 0o755)
	// Written in Spanish — a language this engine has no clause for.
	os.WriteFile(filepath.Join(root, Dir, "f"+FlowSuffix), []byte(
		"### FLOWX-T01 — un paso\n\nEncaja: `ACTST`\n\n### FLOWX-T02 — el final\n\n> @terminal\n"), 0o644)
	g, _ := Build(root)
	s, ok := StateByCode(g, "FLOWX-T01")
	if !ok || s.Fits != "ACTST" {
		t.Errorf("the keyword must be read in any catalogued language, got %+v", s)
	}
}

func TestBuild_routedResultsAndStrayExits(t *testing.T) {
	t.Run("FLBLF-B03: Exits belong to the state above them", func(t *testing.T) {})
	t.Run("FLBLF-B04: A line with two codes routes a result", func(t *testing.T) {})
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, Dir), 0o755)
	os.WriteFile(filepath.Join(root, Dir, "f"+FlowSuffix), []byte(
		"- `FLOWX-T09` an exit above every state\n\n"+
			"### FLOWX-T01 — a step\n\nResults:\n- `ACTST-O01` STALE → `FLOWX-T01`\n"), 0o644)
	g, err := Build(root)
	if err != nil || g == nil {
		t.Fatalf("build: %v", err)
	}
	if len(g.Transitions) != 1 {
		t.Fatalf("want only the routed result as a transition (the stray exit has no owner), got %+v", g.Transitions)
	}
	tr := g.Transitions[0]
	if tr.From != "FLOWX-T01" || tr.On != "ACTST-O01" || tr.To != "FLOWX-T01" {
		t.Errorf("routed result = %+v, want from FLOWX-T01 on ACTST-O01 to FLOWX-T01", tr)
	}
}

func TestBuild_readsActionsThenFlowsSorted(t *testing.T) {
	t.Run("FLBLF-B01: Actions then flows are read in a stable order, and no flows give no graph", func(t *testing.T) {})
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ActionsDir), 0o755)
	for name, code := range map[string]string{"b": "ACTBB", "a": "ACTAA"} {
		os.WriteFile(filepath.Join(root, ActionsDir, name+ActionSuffix), []byte("### "+code+"-R01 — a result\n"), 0o644)
	}
	for name, code := range map[string]string{"z": "FLOWZ", "m": "FLOWM"} {
		os.WriteFile(filepath.Join(root, Dir, name+FlowSuffix), []byte("### "+code+"-P01 — a step\n"), 0o644)
	}
	g, err := Build(root)
	if err != nil || g == nil {
		t.Fatalf("build: %v", err)
	}
	var files []string
	for _, s := range g.States {
		files = append(files, s.Flow)
	}
	want := []string{"process/actions/a.action.md", "process/actions/b.action.md", "process/m.process.md", "process/z.process.md"}
	if strings.Join(files, ",") != strings.Join(want, ",") {
		t.Errorf("read order = %v, want %v", files, want)
	}
}

func TestBuild_aRoutedResultKeepsItsCondition(t *testing.T) {
	t.Run("FLBLF-B08: A routed result keeps the prose around its two codes as its condition", func(t *testing.T) {})
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, Dir), 0o755)
	os.WriteFile(filepath.Join(root, Dir, "f"+FlowSuffix), []byte(
		"### FLOWX-T01 — a step\n\nResults:\n"+
			"- `ACTST-O01` STALE → `FLOWX-T02`\n"+
			"- `ACTST-O02` BLOCKED -> `FLOWX-T03` when the fix is ready.\n"+
			"- on `ACTST-O03` go to `FLOWX-T04`\n"), 0o644)
	g, err := Build(root)
	if err != nil || g == nil || len(g.Transitions) != 3 {
		t.Fatalf("build: %+v, %v", g, err)
	}
	// Before: the whole match, from the first code to the second, was dropped with the
	// codes, so the condition between them was lost ("STALE" became "").
	want := []string{"STALE", "BLOCKED when the fix is ready", "on go to"}
	for i, tr := range g.Transitions {
		if tr.When != want[i] {
			t.Errorf("transition %d (%s→%s) condition = %q, want %q", i, tr.On, tr.To, tr.When, want[i])
		}
	}
}

func TestBuild_aReadFailureIsAnError(t *testing.T) {
	t.Run("FLBLF-E01: A flows folder, actions folder or flow file that cannot be read is an error", func(t *testing.T) {})
	testkit.SkipWithoutPOSIXPermissions(t)
	// process/ exists but is a file: reading it fails with something other than "does not exist".
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, Dir), []byte("x"), 0o644)
	if g, err := Build(root); err == nil {
		t.Errorf("Build over an unreadable process/ = %+v, nil; want the error", g)
	}

	// process/actions exists but is a file.
	root = projectWithFlow(t, destravar)
	os.WriteFile(filepath.Join(root, ActionsDir), []byte("x"), 0o644)
	if g, err := Build(root); err == nil {
		t.Errorf("Build over an unreadable process/actions/ = %+v, nil; want the error", g)
	}

	// A flow file that cannot be read: before, it was skipped and its states vanished.
	root = projectWithFlow(t, destravar)
	p := filepath.Join(root, Dir, "locked"+FlowSuffix)
	os.WriteFile(p, []byte(destravar), 0o000)
	if _, err := os.ReadFile(p); err == nil {
		t.Skip("this user reads a 0000 file (root?): no read failure to observe")
	}
	if g, err := Build(root); err == nil {
		t.Errorf("Build with an unreadable flow file = %+v, nil; want the error", g)
	}

	// An action file that cannot be read.
	root = projectWithFlow(t, destravar)
	os.MkdirAll(filepath.Join(root, ActionsDir), 0o755)
	os.WriteFile(filepath.Join(root, ActionsDir, "locked"+ActionSuffix), []byte("### ACTST-O01 — a result\n"), 0o000)
	if g, err := Build(root); err == nil {
		t.Errorf("Build with an unreadable action file = %+v, nil; want the error", g)
	}
}

// miniFlow is a flow file of code `code` with the steps given as raw markdown.
func miniFlow(code, body string) string {
	return "<!-- @anchors\n  code: " + code + "\n-->\n# " + code + "\n\n" + body
}

// A project file with an Anchors file's code replaces it in its place; the others add.
func TestLoad_projectOverridesByCode(t *testing.T) {
	t.Run("FLBLF-B09: The project's flows replace Anchors' by code and add to them", func(t *testing.T) {})
	base := []source{
		{DefaultPrefix + "process/a.process.md", miniFlow("AAAAA", "### AAAAA-T01 — from Anchors\n\n> @terminal\n")},
		{DefaultPrefix + "process/b.process.md", miniFlow("BBBBB", "### BBBBB-T01 — b\n\n> @terminal\n")},
	}
	project := []source{
		{"process/mine.process.md", miniFlow("AAAAA", "### AAAAA-T01 — from the project\n\n> @terminal\n")},
		{"process/c.process.md", miniFlow("CCCCC", "### CCCCC-T01 — c\n\n> @terminal\n")},
	}
	out := overlay(base, project)
	if len(out) != 3 || out[0].rel != "process/mine.process.md" || out[1].rel != DefaultPrefix+"process/b.process.md" || out[2].rel != "process/c.process.md" {
		t.Fatalf("the project's AAAAA replaces Anchors' in place and CCCCC comes after: %+v", out)
	}
	g := assemble(nil, out, Options{})
	if st, _ := StateByCode(g, "AAAAA-T01"); st.Title != "from the project" {
		t.Errorf("the replaced flow is the project's: %+v", st)
	}
	// The binary's own flows load with the Anchors prefix.
	if g, err := Load(t.TempDir(), Options{}); err != nil {
		t.Fatal(err)
	} else {
		for _, s := range g.States {
			if !strings.HasPrefix(s.Flow, DefaultPrefix) {
				t.Errorf("a project with no flows follows only Anchors' own, marked as such: %s", s.Flow)
			}
		}
	}
}

// `@slot: <name>` marks the step a project fills.
func TestBuild_readsTheSlot(t *testing.T) {
	t.Run("FLBLF-B10: A step's slot is read from its section", func(t *testing.T) {})
	states, _ := parse(miniFlow("PRCSS", "### PRCSS-T01 — before the plan\n\n> @slot: before_plan\n\n- `PRCSS-T02` when the project declares none\n\n### PRCSS-T02 — plan\n\n> @terminal\n"), "x.process.md")
	if len(states) != 2 || states[0].Slot != "before_plan" || states[1].Slot != "" {
		t.Errorf("only the step that declares it has the slot: %+v", states)
	}
}

// The project's flows before the plan are chained into the slot.
func TestLoad_fillsTheSlotWithTheProjectsFlows(t *testing.T) {
	t.Run("FLBLF-B11: The project's flows before the plan fill the slot in order", func(t *testing.T) {})
	procs := source{"process/p.process.md", miniFlow("PRCSS", "### PRCSS-T01 — before the plan\n\n> @slot: before_plan\n\n- `PRCSS-T02` when the project declares none\n\n### PRCSS-T02 — plan\n\n> @terminal\n")}
	proto := source{"process/proto.process.md", miniFlow("PROTO", "### PROTO-T01 — sketch\n\n- `PROTO-T02` always\n\n### PROTO-T02 — approved\n\n> @terminal\n")}
	valid := source{"process/valid.process.md", miniFlow("VALID", "### VALID-T01 — with users\n\n> @terminal\n")}
	has := func(g []string, want string) bool {
		for _, x := range g {
			if x == want {
				return true
			}
		}
		return false
	}
	links := func(opt Options) []string {
		g := assemble(nil, []source{procs, proto, valid}, opt)
		var out []string
		for _, tr := range g.Transitions {
			out = append(out, tr.From+">"+tr.To)
		}
		return out
	}
	none := links(Options{})
	if !has(none, "PRCSS-T01>PRCSS-T02") {
		t.Errorf("with no project flows the slot leads where it says: %v", none)
	}
	got := links(Options{BeforePlan: []string{"PROTO", "NOPEX", "VALID"}})
	for _, want := range []string{"PRCSS-T01>PROTO-T01", "PROTO-T02>VALID-T01", "VALID-T01>PRCSS-T02"} {
		if !has(got, want) {
			t.Errorf("the chain should have %s: %v", want, got)
		}
	}
	if has(got, "PRCSS-T01>PRCSS-T02") {
		t.Errorf("a filled slot no longer skips the project's flows: %v", got)
	}
}

// The flows the binary carries are whole: every link lands, every step is reached, every
// fitted flow's ends lead on.
func TestLoad_defaultFlowsAreWhole(t *testing.T) {
	t.Run("FLBLF-B12: The flows the binary carries have no dangling link, unreachable step or end leading nowhere", func(t *testing.T) {})
	g, err := Load(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.States) == 0 {
		t.Skip("no default flows yet")
	}
	for _, d := range Dangling(g) {
		t.Errorf("%s leads to %s, which no flow declares", d.From, d.To)
	}
	for _, u := range Unreachable(g) {
		t.Errorf("%s (%s) is reached by no link", u.Code, u.Flow)
	}
	for _, u := range Uncovered(g) {
		t.Errorf("%s fits a flow whose end %s it leads nowhere", u.Step, u.Terminal.Code)
	}
}

func TestMoveLegacy(t *testing.T) {
	t.Run("FLBLF-B13: The process flows at the old place are listed and moved to process/", func(t *testing.T) {
		root := t.TempDir()
		for rel, body := range map[string]string{"flows/work.flow.md": "w", "flows/actions/check.action.md": "c", "flows/login.yaml": "e2e"} {
			p := filepath.Join(root, filepath.FromSlash(rel))
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(body), 0o644)
		}
		want := []Relocation{{"flows/actions/check.action.md", "process/actions/check.action.md"}, {"flows/work.flow.md", "process/work.process.md"}}
		if got := LegacyFiles(root); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("listed: %+v", got)
		}
		if _, err := RelocateLegacy(root, false); err != nil {
			t.Fatal(err)
		}
		for rel, body := range map[string]string{"process/work.process.md": "w", "process/actions/check.action.md": "c", "flows/login.yaml": "e2e"} {
			if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err != nil || string(b) != body {
				t.Errorf("%s: %q %v", rel, b, err)
			}
		}
		if _, err := os.Stat(filepath.Join(root, "flows", "actions")); err == nil {
			t.Error("the emptied actions folder stays")
		}
		if again := LegacyFiles(root); len(again) != 0 {
			t.Errorf("a second run finds %v", again)
		}
		os.WriteFile(filepath.Join(root, "flows", "work.flow.md"), []byte("again"), 0o644)
		if got, _ := RelocateLegacy(root, false); len(got) != 1 || got[0].To != "" {
			t.Errorf("a taken place is left and reported: %+v", got)
		}
	})
}
