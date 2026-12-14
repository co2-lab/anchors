// @anchors
//   code: FLTSE
//   ref: FLWSO

package config

import (
	"github.com/co2-lab/anchors/internal/i18n"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const flowYAML = `workflow:
  flows:
    - id: hotfix
      name: Hotfix
      applies_to: { labels: [hotfix] }
      branches: { only: ["hotfix/*"] }
      columns:
        - { id: open, name: Open, category: todo, initial: true }
        - { id: fixing, name: Fixing, category: doing, active: true, claims: true, branch: "hotfix/{card}" }
        - { id: closed, name: Closed, category: done, final: true, resolution: done }
      transitions:
        - { id: fix, name: Fix, from: open, to: fixing }
        - id: close
          name: Close
          from: fixing
          to: closed
          requires: [pr-merged, { gate: "unit-*", clean: diverge, scope: card }, { branch: "hotfix/*" }]
    - id: judge
      name: Judgment
      applies_to: { kinds: [judgment] }
      columns:
        - { id: queued, name: Queued, category: todo, initial_for: [judgment] }
        - { id: judged, name: Judged, category: done, final: true, resolution: done }
      transitions:
        - { id: judge, name: Judge, from: queued, to: judged }
    - id: work
      name: Work
      default: true
      columns:
        - { id: todo, name: To do, category: todo, initial: true }
        - { id: done, name: Done, category: done, final: true, resolution: done }
      transitions:
        - { id: finish, name: Finish, from: todo, to: done }
gates:
  - name: unit-complete
`

func loadFlows(t *testing.T, body string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), DefaultFile)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestFlows_declaredOrDefault(t *testing.T) {
	t.Run("FLWSO-B01: The declared flows, or Anchors' own", func(t *testing.T) {})
	none, err := loadFlows(t, "version: 6\n")
	if err != nil {
		t.Fatal(err)
	}
	if none.FlowsDeclared() || len(none.FlowsOf()) != 1 || len(none.FlowsOf()[0].Columns) != 12 {
		t.Errorf("Anchors' own flow with twelve columns: %+v", none.FlowsOf())
	}
	if err := validateFlows([]Flow{DefaultFlow()}, nil); err != nil {
		t.Errorf("Anchors' own flow is valid: %v", err)
	}
	c, err := loadFlows(t, flowYAML)
	if err != nil {
		t.Fatal(err)
	}
	if !c.FlowsDeclared() || len(c.FlowsOf()) != 3 {
		t.Errorf("the declared flows: %+v", c.FlowsOf())
	}
}

func TestFlows_flowFor(t *testing.T) {
	t.Run("FLWSO-B02: A card follows the flow its kind or label picks", func(t *testing.T) {})
	c, err := loadFlows(t, flowYAML)
	if err != nil {
		t.Fatal(err)
	}
	if c.FlowFor("code", []string{"hotfix"}).ID != "hotfix" || c.FlowFor("judgment", nil).ID != "judge" || c.FlowFor("spec", nil).ID != "work" {
		t.Error("each card gets its flow")
	}
	if c.FlowFor("judgment", nil).InitialColumn("judgment") != "queued" || c.FlowFor("spec", nil).InitialColumn("spec") != "todo" {
		t.Error("born in the column initial for its kind, else the initial one")
	}
	if col, ok := c.FlowFor("code", []string{"hotfix"}).Column("fixing"); !ok || col.Branch != "hotfix/{card}" {
		t.Errorf("a column by id: %+v", col)
	}
}

func TestFlows_movesFrom(t *testing.T) {
	t.Run("FLWSO-B03: The moves that leave a column", func(t *testing.T) {})
	f := DefaultFlow()
	var ids []string
	for _, m := range f.MovesFrom("in-review") {
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	if strings.Join(ids, ",") != "approve,discard,give-back,reject" || len(f.MovesFrom("done")) != 0 {
		t.Errorf("in-review leaves by %v; done by %v", ids, f.MovesFrom("done"))
	}
}

func TestFlows_requirementForms(t *testing.T) {
	t.Run("FLWSO-B04: A requirement is a name or a map", func(t *testing.T) {})
	c, err := loadFlows(t, flowYAML)
	if err != nil {
		t.Fatal(err)
	}
	req := c.FlowsOf()[0].Moves[1].Requires
	if req[0].Check != "pr-merged" || req[1].Gate != "unit-*" || req[1].Clean != "diverge" || req[2].Branch != "hotfix/*" {
		t.Fatalf("the three forms: %+v", req)
	}
	b, err := yaml.Marshal(req)
	if err != nil || !strings.Contains(string(b), "- pr-merged\n") || !strings.Contains(string(b), "gate: unit-*") {
		t.Errorf("written back in its form: %v\n%s", err, b)
	}
}

func TestFlows_refused(t *testing.T) {
	t.Run("FLWSO-B05: A flow a board could not follow is refused", func(t *testing.T) {})
	base := func(cols, moves string) string {
		return "workflow:\n  flows:\n    - id: f\n      name: F\n      columns:\n" + cols + "      transitions:\n" + moves
	}
	todo := "        - { id: a, name: A, category: todo, initial: true }\n"
	done := "        - { id: z, name: Z, category: done, final: true, resolution: done }\n"
	finish := "        - { id: m, name: M, from: a, to: z }\n"
	for body, want := range map[string]string{
		base(todo+todo+done, finish): "declared twice",
		base(todo+"        - { id: b, name: B, category: doing }\n", "        - { id: m, name: M, from: a, to: b }\n"):                            "no column is final",
		base(todo+done+"        - { id: x, name: X, category: doing }\n", finish+"        - { id: n, name: N, from: x, to: z }\n"):                "reached by no move",
		base(todo+"        - { id: b, name: B, category: doing }\n"+done, finish+"        - { id: n, name: N, from: a, to: b }\n"):                "leads to no final",
		base(todo+done, finish+"        - { id: r, name: R, from: z, to: a }\n"):                                                                  "reopen: true",
		base(todo+done, "        - { id: m, name: M, from: a, to: z, requires: [pr-sailed] }\n"):                                                  "none of",
		base(todo+done, "        - { id: m, name: M, from: a, to: z, requires: [{ gate: \"nope-*\" }] }\n") + "gates:\n  - name: unit-complete\n": "matches no gate",
	} {
		if _, err := loadFlows(t, body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("refused with %q: %v\n%s", want, err, body)
		}
	}
}

func TestFlows_label(t *testing.T) {
	t.Run("FLWSO-B06: A column's label", func(t *testing.T) {})
	if FlowLabel("in-review") != "anchors:in-review" {
		t.Error(FlowLabel("in-review"))
	}
	labels := (&Config{}).FlowLabels()
	if slices.Contains(labels, "anchors:done") || !slices.Contains(labels, "anchors:discarded") || !slices.Contains(labels, "anchors:production") {
		t.Errorf("done is the closed issue, discarded a label: %v", labels)
	}
}

func TestFlows_attention(t *testing.T) {
	t.Run("FLWSO-B07: One attention column per flow", func(t *testing.T) {})
	if DefaultFlow().AttentionColumn() != "needs-user" {
		t.Error(DefaultFlow().AttentionColumn())
	}
	two := DefaultFlow()
	two.Columns = append(two.Columns, FlowColumn{ID: "ask", Name: "Ask", Category: "waiting", Attention: true})
	if err := validateFlows([]Flow{two}, nil); err == nil || !strings.Contains(err.Error(), "one per flow") {
		t.Errorf("two attention columns refused: %v", err)
	}
	final := DefaultFlow()
	for i := range final.Columns {
		final.Columns[i].Attention = final.Columns[i].ID == "done"
	}
	if err := validateFlows([]Flow{final}, nil); err == nil || !strings.Contains(err.Error(), "attention column") {
		t.Errorf("a final attention column refused: %v", err)
	}
}

func TestFlows_events(t *testing.T) {
	t.Run("FLWSO-B08: Where the cards' events go", func(t *testing.T) {})
	c, err := loadFlows(t, "workflow:\n  events:\n    store: [files, hook]\n    hook: { command: \"cat\" }\n    trail: 5\n")
	if err != nil {
		t.Fatal(err)
	}
	if !c.EventsTo("files") || !c.EventsTo("hook") || c.TrailKeep() != 5 {
		t.Errorf("both, 5 stays: %+v", c.Workflow.Events)
	}
	if (&Config{}).TrailKeep() != 20 || (&Config{}).EventsTo("files") {
		t.Error("the default keeps 20 and goes nowhere")
	}
	for body, want := range map[string]string{
		"workflow:\n  events:\n    store: [disk]\n":                                              "none of files, hook",
		"workflow:\n  events:\n    store: [hook]\n":                                              "go together",
		"workflow:\n  events:\n    hook: { url: \"http://x\" }\n":                                "go together",
		"workflow:\n  events:\n    store: [hook]\n    hook: { command: a, url: \"http://x\" }\n": "not both",
	} {
		if _, err := loadFlows(t, body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("refused with %q: %v", want, err)
		}
	}
}

func TestFlows_namesInTheLanguage(t *testing.T) {
	t.Run("FLWSO-B09: Anchors' own flow speaks the project's language", func(t *testing.T) {})
	t.Cleanup(func() { _ = i18n.Set(i18n.Default) })
	_ = i18n.Set("pt-BR")
	pt := DefaultFlow()
	_ = i18n.Set("en")
	en := DefaultFlow()
	if pt.Name != "Trabalho" || pt.Columns[1].Name != "A fazer" || en.Columns[1].Name != "To do" || pt.Columns[1].ID != en.Columns[1].ID {
		t.Errorf("pt %q %q, en %q", pt.Name, pt.Columns[1].Name, en.Columns[1].Name)
	}
	for i, c := range pt.Columns {
		if c.Name == "" || c.ID != en.Columns[i].ID {
			t.Errorf("column %d: %+v", i, c)
		}
	}
}
