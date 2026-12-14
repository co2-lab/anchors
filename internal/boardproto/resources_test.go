// @anchors
//   code: RSTSA
//   ref: RSRCP

package boardproto

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestBoardContracts(t *testing.T) {
	t.Run("RSRCP-B01: The board names the resources it carries", func(t *testing.T) {})
	b := New("local", "2026-12-12T00:00:00Z")
	var sb strings.Builder
	if err := b.Write(&sb); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"anchors.plan": "v1"`, `"anchors.phase": "v1"`, `"anchors.ticket": "v1"`, `"anchors.date": "v1"`, `"anchors.workflow": "v1"`} {
		if !strings.Contains(sb.String(), want) {
			t.Errorf("contracts lacks %s:\n%s", want, sb.String())
		}
	}
}

func TestPlanDatesOptional(t *testing.T) {
	t.Run("RSRCP-B02: A plan with no date is written as before", func(t *testing.T) {})
	bare, _ := json.Marshal(Plan{Code: "BLLNG", Path: "plans/b.md", Title: "B", Needs: []string{}})
	if string(bare) != `{"code":"BLLNG","path":"plans/b.md","title":"B","needs":[]}` {
		t.Errorf("a plan with no date is written as before: %s", bare)
	}
	slip := 14
	dated, _ := json.Marshal(Plan{Code: "BLLNG", Path: "plans/b.md", Title: "B", Needs: []string{}, Dates: Dates{Target: "2027-Q1", SlipDays: &slip}})
	if !strings.Contains(string(dated), `"target":"2027-Q1"`) || !strings.Contains(string(dated), `"slipDays":14`) {
		t.Errorf("its target and slip are added: %s", dated)
	}
}

func TestProtocolSchemas(t *testing.T) {
	t.Run("RSRCP-B03: Every contract has its schema", func(t *testing.T) {})
	dir := filepath.Join("..", "..", "protocols")
	for _, name := range []string{PlanContract, PhaseContract, TaskContract, TicketContract, DependencyContract, ReleaseContract,
		MilestoneContract, CalendarContract, ForecastContract, DateContract, WorkflowContract, "anchors.board", "anchors.roadmap"} {
		b, err := os.ReadFile(filepath.Join(dir, name+"."+ResourceVersion+".schema.json"))
		var schema map[string]any
		if err != nil || json.Unmarshal(b, &schema) != nil {
			t.Errorf("%s has no valid schema: %v", name, err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "anchors.task.v1.schema.json"))
	var schema struct {
		Properties map[string]any `json:"properties"`
	}
	_ = json.Unmarshal(b, &schema)
	var got, want []string
	for k := range schema.Properties {
		got = append(got, k)
	}
	rt := reflect.TypeOf(WorkTask{})
	for i := 0; i < rt.NumField(); i++ {
		want = append(want, strings.Split(rt.Field(i).Tag.Get("json"), ",")[0])
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the task schema's properties %v are the task's fields %v", got, want)
	}
}
