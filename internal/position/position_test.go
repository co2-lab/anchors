// @anchors
//   code: PSTNB
//   ref: PSTNA

package position

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/declare"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/journal"
	"github.com/co2-lab/anchors/internal/mapx"
)

var now = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

func graph() *mapx.Graph {
	return &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/login.ts", Kind: mapx.KindCode, Code: "LOGIN", Rev: "r1"},
		{ID: "src/login.spec.md", Kind: mapx.KindSpec, Code: "LOGIN", Rev: "r2"},
		{ID: "src/pay.ts", Kind: mapx.KindCode, Code: "PAYMT", Rev: "r3"},
		{ID: "src/pay.spec.md", Kind: mapx.KindSpec, Code: "PAYMT", Rev: "r4"},
	}}
}

func TestCompute_units(t *testing.T) {
	t.Run("PSTNA-B01: Files fall into their units, or outside the map", func(t *testing.T) {})
	t.Run("PSTNA-B02: The map is behind on a file that changed", func(t *testing.T) {})
	p := Compute(Inputs{Files: []string{"src/login.ts", "src/pay.ts", "src/new.ts"}, Graph: graph(), Now: now,
		CurrentRev: func(path string) (string, bool) {
			if path == "src/pay.ts" {
				return "changed", true
			}
			return map[string]string{"src/login.ts": "r1"}[path], true
		}})
	if p.Protocol != Protocol || !p.ComputedAt.Equal(now) || len(p.Units) != 2 || p.Units[0].Code != "LOGIN" || p.Units[1].Code != "PAYMT" {
		t.Fatalf("two units in order: %+v", p)
	}
	if !reflect.DeepEqual(p.OutsideMap, []string{"src/new.ts"}) {
		t.Errorf("the new file is outside: %v", p.OutsideMap)
	}
	if len(p.Units[0].MapBehind) != 0 || !reflect.DeepEqual(p.Units[1].MapBehind, []string{"src/pay.ts"}) {
		t.Errorf("the map is behind on pay.ts only: %+v", p.Units)
	}
}

func TestCompute_check(t *testing.T) {
	t.Run("PSTNA-B03: What the last check said of a unit", func(t *testing.T) {})
	checkAt := now.Add(-time.Hour)
	in := Inputs{Files: []string{"src/login.ts", "src/login.spec.md"}, Graph: graph(), Now: now, CheckAt: checkAt,
		Modified: func(path string) (time.Time, bool) {
			if path == "src/login.ts" {
				return now, true
			}
			return checkAt.Add(-time.Minute), true
		},
		Findings: []Finding{
			{Gate: "tests-green", Target: "src/login.ts", Verdict: "fail", Blocks: true},
			{Gate: "tests-green", Target: "src/login.spec.md", Verdict: "pending", Blocks: true},
			{Gate: "docs-fresh", Target: "src/login.ts", Verdict: "diverge"},
			{Gate: "gofmt", Target: "src/login.ts", Verdict: "fail", Blocks: true, WaivedBy: "abc123"},
			{Gate: "spec-judged", Target: "src/login.spec.md", Verdict: "judge"},
			{Gate: "build", Target: "src/login.ts", Verdict: "pass"},
			{Gate: "tests-green", Target: "src/pay.ts", Verdict: "fail", Blocks: true},
		}}
	c := Compute(in).Units[0].Check
	if c == nil || !c.Behind || c.Judgments != 1 {
		t.Fatalf("behind, one judgment: %+v", c)
	}
	if !reflect.DeepEqual(c.Blocking, []GateCount{{"tests-green", 2}}) || !reflect.DeepEqual(c.Informing, []GateCount{{"docs-fresh", 1}}) {
		t.Errorf("counts by gate: %+v %+v", c.Blocking, c.Informing)
	}
	if !reflect.DeepEqual(c.Waived, []Waived{{"gofmt", "src/login.ts", "abc123"}}) {
		t.Errorf("waived: %+v", c.Waived)
	}
	in.CheckAt = time.Time{}
	if Compute(in).Units[0].Check != nil {
		t.Error("with no check, nothing")
	}
}

func TestCompute_specAfter(t *testing.T) {
	t.Run("PSTNA-B04: A spec committed after its code", func(t *testing.T) {})
	p := Compute(Inputs{Files: []string{"src/login.ts", "src/pay.ts"}, Graph: graph(), Now: now, Commits: map[string]string{
		"src/login.ts": "2026-12-01T10:00:00Z", "src/login.spec.md": "2026-12-02T10:00:00Z",
		"src/pay.ts": "2026-12-03T10:00:00Z", "src/pay.spec.md": "2026-12-02T10:00:00Z",
	}})
	if s := p.Units[0].SpecAfter; s == nil || s.Spec != "src/login.spec.md" || s.Code != "src/login.ts" {
		t.Errorf("LOGIN's spec came after: %+v", s)
	}
	if p.Units[1].SpecAfter != nil {
		t.Errorf("PAYMT's code came after: %+v", p.Units[1].SpecAfter)
	}
}

func TestCompute_step(t *testing.T) {
	t.Run("PSTNA-B05: The step of the newest run on the files", func(t *testing.T) {})
	flows, err := flowx.Read(t.TempDir(), flowx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	runs := []journal.Run{
		{ID: "1", Command: "anchors check", Files: []string{"src/login.ts"}, Steps: []string{"WORKR-T05"}},
		{ID: "2", Command: "anchors check", Files: []string{"src/login.ts"}, Steps: []string{"WORKR-T07"}, Result: "failed", StartedAt: now},
		{ID: "3", Command: "anchors check", Files: []string{"src/pay.ts"}, Steps: []string{"ENTRG-T02"}},
		{ID: "4", Command: "anchors guide", Files: []string{"src/login.ts"}},
	}
	p := Compute(Inputs{Files: []string{"src/login.ts"}, Graph: graph(), Now: now, Runs: runs, Flows: flows})
	s := p.Step
	if s == nil || s.Run != "2" || s.Result != "failed" || len(s.Candidates) != 1 || s.Candidates[0].Code != "WORKR-T07" || s.Candidates[0].Flow != "worker" || len(s.Candidates[0].Exits) == 0 {
		t.Errorf("the newest run with a step on the file: %+v", s)
	}
	if p.FlowFingerprint != flows.Fingerprint {
		t.Error("the fingerprint the step was read against")
	}
	if Compute(Inputs{Files: []string{"src/other.ts"}, Runs: runs, Now: now}).Step != nil {
		t.Error("no run on the file, no step")
	}
}

func TestPositionSchema(t *testing.T) {
	t.Run("PSTNA-B06: The schema names every field a position writes", func(t *testing.T) {})
	b, err := os.ReadFile(filepath.Join("..", "..", "protocols", "anchors.position.v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]struct {
			Properties map[string]any `json:"properties"`
			Items      struct {
				Properties map[string]any `json:"properties"`
			} `json:"items"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	same := func(what string, props map[string]any, typ reflect.Type) {
		var fields []string
		for i := 0; i < typ.NumField(); i++ {
			fields = append(fields, strings.Split(typ.Field(i).Tag.Get("json"), ",")[0])
		}
		for _, f := range fields {
			if _, ok := props[f]; !ok {
				t.Errorf("%s: the schema does not name %s", what, f)
			}
		}
		if len(fields) != len(props) {
			t.Errorf("%s: %d fields in the schema, %d written", what, len(props), len(fields))
		}
	}
	top := map[string]any{}
	for k := range schema.Properties {
		top[k] = true
	}
	same("position", top, reflect.TypeOf(Position{}))
	same("step", schema.Properties["step"].Properties, reflect.TypeOf(Step{}))
	same("unit", schema.Properties["units"].Items.Properties, reflect.TypeOf(Unit{}))
}

func TestCompute_missingInputs(t *testing.T) {
	t.Run("PSTNA-E01: A missing map or missing commit dates leave their part out", func(t *testing.T) {})
	p := Compute(Inputs{Files: []string{"src/login.ts"}, Now: now})
	if len(p.Units) != 0 || !reflect.DeepEqual(p.OutsideMap, []string{"src/login.ts"}) {
		t.Errorf("with no map, every file is outside: %+v", p)
	}
	if u := Compute(Inputs{Files: []string{"src/login.ts"}, Graph: graph(), Now: now}).Units[0]; u.SpecAfter != nil {
		t.Errorf("with no dates, nothing is said: %+v", u.SpecAfter)
	}
}

func TestWhereAndNext(t *testing.T) {
	t.Run("PSTNA-B07: Where the work in a worktree was", func(t *testing.T) {})
	t.Run("PSTNA-B08: Where a result takes the work", func(t *testing.T) {})
	flows, err := flowx.Read(t.TempDir(), flowx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	checkSteps := []string{"ENTRG-T02", "WORKR-T07"}
	runs := []journal.Run{
		{ID: "1", Worktree: "/a", Command: "anchors test", Steps: []string{"WORKR-T05"}},
		{ID: "2", Worktree: "/a", Command: "anchors check", Steps: checkSteps, Result: "failed"},
		{ID: "3", Worktree: "/b", Command: "anchors next", Steps: []string{"WORKR-T01"}},
	}
	s := Where(runs, "/a", flows)
	if s == nil || s.Run != "2" || len(s.Candidates) != 1 || s.Candidates[0].Code != "WORKR-T07" {
		t.Errorf("the check's step in the worker flow: %+v", s)
	}
	if Where(nil, "/a", flows) != nil {
		t.Error("no run, nothing")
	}
	m := Next(flows, runs[:1], "/a", checkSteps, "ACHCK-O02")
	if len(m) != 1 || m[0].From != "WORKR-T07" || m[0].To != "WORKR-T08" || m[0].OnTitle == "" {
		t.Errorf("barred in the worker flow goes to WORKR-T08: %+v", m)
	}
}

func TestCompute_marksAndDeclared(t *testing.T) {
	t.Run("PSTNA-B09: Marks, and a spec after its code declared", func(t *testing.T) {})
	marks := []declare.Mark{
		{ID: "1", Card: "303", Step: "PROTO-T02", State: "approved"},
		{ID: "2", Card: "303", Step: "PROTO-T02", State: "reopen"},
	}
	p := Compute(Inputs{Files: []string{"src/login.ts"}, Graph: graph(), Now: now, Marks: marks,
		Commits: map[string]string{"src/login.ts": "2026-12-01T10:00:00Z", "src/login.spec.md": "2026-12-02T10:00:00Z"},
		LastMessage: func(p string) string {
			if p == "src/login.spec.md" {
				return "fix: x\n\n[spec-follows-code@LOGIN-B01: the code was right]"
			}
			return ""
		}})
	if len(p.Marks) != 1 || p.Marks[0].State != "reopen" {
		t.Errorf("the newest mark: %+v", p.Marks)
	}
	if s := p.Units[0].SpecAfter; s == nil || !s.Declared {
		t.Errorf("declared: %+v", s)
	}
}
