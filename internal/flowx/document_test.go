// @anchors
//   code: DCMND
//   ref: FLDCF

package flowx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func docFixture(opt Options) *Reading {
	act := source{DefaultPrefix + "process/actions/check.action.md", "<!-- @anchors\n  code: ACHCK\n-->\n# Action: `anchors check` — confront\n\n### ACHCK-O01 — PROMOTABLE: nothing bars\n\nSuggests: close the task\n\n### ACHCK-O02 — BARRED: a gate failed\n"}
	inner := source{"process/inner.process.md", miniFlow("INNER", "### INNER-T01 — confront\n\nFits: `ACHCK`\n\n- `ACHCK-O01` PROMOTABLE → `INNER-T02`\n- `ACHCK-O02` BARRED → `INNER-T03`\n\n### INNER-T02 — closed\n\n> @terminal\n\n### INNER-T03 — lost\n")}
	procs := source{DefaultPrefix + "process/process.process.md", miniFlow("PROCS", "### PROCS-T01 — the work\n\nFits: `INNER`\n\n- `INNER-T02` CLOSED → `PROCS-T02`\n\n### PROCS-T02 — missing piece\n\nFits: `NOPEX`\n\n> @terminal\n")}
	actions, flows := []source{act}, []source{inner, procs}
	r := &Reading{Graph: assemble(actions, flows, opt), Fingerprint: "f"}
	for _, list := range [][]source{actions, flows} {
		for _, s := range list {
			f := File{Path: s.rel, Code: fileCode(s.content), Action: list[0].rel == act.rel}
			if f.Action {
				f.Command = "anchors check"
			}
			r.Files = append(r.Files, f)
		}
	}
	return r
}

func TestDescribe(t *testing.T) {
	t.Run("FLDCF-B01: The document names its protocol, fingerprint and process", func(t *testing.T) {})
	t.Run("FLDCF-B02: Flows and actions carry where they came from", func(t *testing.T) {})
	t.Run("FLDCF-B03: A step says what it fits and where each exit goes", func(t *testing.T) {})
	t.Run("FLDCF-B04: A command maps to the steps that fit its action", func(t *testing.T) {})
	d := Describe(docFixture(Options{}))
	if d.Protocol != Protocol || d.Fingerprint != "f" || d.Process != ProcessCode {
		t.Errorf("header: %+v", d)
	}
	if len(d.Actions) != 1 || d.Actions[0].Source != "anchors" || d.Actions[0].Command != "anchors check" || len(d.Actions[0].Results) != 2 || d.Actions[0].Results[0].Suggests != "close the task" {
		t.Errorf("action: %+v", d.Actions)
	}
	if len(d.Flows) != 2 || d.Flows[0].Code != "INNER" || d.Flows[0].Source != "project" || d.Flows[0].Entry != "INNER-T01" || len(d.Flows[0].Steps) != 3 {
		t.Fatalf("flows: %+v", d.Flows)
	}
	s := d.Flows[0].Steps[0]
	if s.FitsKind != "action" || len(s.Exits) != 2 || s.Exits[0].ToTitle != "closed" || s.Exits[0].OnTitle == "" || s.Exits[0].Suggests != "close the task" {
		t.Errorf("an action's step: %+v", s)
	}
	if k := d.Flows[1].Steps[0].FitsKind; k != "flow" {
		t.Errorf("a flow's step: %s", k)
	}
	if k := d.Flows[1].Steps[1].FitsKind; k != "missing" {
		t.Errorf("a missing piece: %s", k)
	}
	if len(d.Commands) != 1 || d.Commands[0].Command != "anchors check" || len(d.Commands[0].Steps) != 1 || d.Commands[0].Steps[0] != "INNER-T01" {
		t.Errorf("commands: %+v", d.Commands)
	}
}

func TestDescribeStep(t *testing.T) {
	t.Run("FLDCF-B05: The document of one step says when it is stuck", func(t *testing.T) {})
	r := docFixture(Options{})
	sd, ok := DescribeStep(r, "INNER-T03")
	if !ok || !sd.Stuck || sd.Flow != "inner" || sd.Protocol != Protocol {
		t.Errorf("INNER-T03 is stuck: %+v", sd)
	}
	if sd, _ := DescribeStep(r, "INNER-T02"); sd.Stuck {
		t.Error("a terminal step is not stuck")
	}
	if _, ok := DescribeStep(r, "NOPEX-T01"); ok {
		t.Error("an unknown code gives no document")
	}
}

func TestReadFingerprint(t *testing.T) {
	t.Run("FLDCF-B06: The fingerprint follows the definition", func(t *testing.T) {})
	root := t.TempDir()
	a, err := Read(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Read(root, Options{})
	c, _ := Read(root, Options{BeforePlan: []string{"PROTO"}})
	if a.Fingerprint == "" || a.Fingerprint != b.Fingerprint || a.Fingerprint == c.Fingerprint {
		t.Errorf("same reading, same fingerprint; another process, another: %s %s %s", a.Fingerprint, b.Fingerprint, c.Fingerprint)
	}
}

func TestFlowSchemaMatchesTheDocument(t *testing.T) {
	t.Run("FLDCF-B07: The schema in protocols names every field the document writes", func(t *testing.T) {})
	b, err := os.ReadFile(filepath.Join("..", "..", "protocols", "anchors.process.v1.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	for def, typ := range map[string]reflect.Type{
		"Document": reflect.TypeOf(Document{}), "StepDocument": reflect.TypeOf(StepDocument{}),
		"Flow": reflect.TypeOf(DocFlow{}), "Step": reflect.TypeOf(DocStep{}), "Exit": reflect.TypeOf(DocExit{}),
		"Action": reflect.TypeOf(DocAction{}), "CommandStep": reflect.TypeOf(CommandStep{}),
	} {
		props := schema.Defs[def].Properties
		var fields []string
		for i := 0; i < typ.NumField(); i++ {
			name := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
			fields = append(fields, name)
			if _, ok := props[name]; !ok {
				t.Errorf("%s.%s is written and the schema does not name it", def, name)
			}
		}
		if len(props) != len(fields) {
			t.Errorf("%s: the schema names %d fields, the document writes %d", def, len(props), len(fields))
		}
	}
}
