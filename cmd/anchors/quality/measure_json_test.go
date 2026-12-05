// @anchors
//   code: MJTMS
//   ref: MSJSM

package quality

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/health"
	"github.com/co2-lab/anchors/internal/mapx"
)

func TestCheckReport(t *testing.T) {
	t.Run("MSJSM-B01: A check's report names its contract, the scope, whether the blocking gates passed, each gate's counts and every verdict that is not a pass", func(t *testing.T) {})
	p := gate.Aggregate([]gate.Result{
		{Gate: "b-gate", Target: "a.go", Verdict: gate.Pass, Blocking: true},
		{Gate: "b-gate", Target: "b.go", Verdict: gate.Fail, Blocking: true, Detail: "broken"},
		{Gate: "a-gate", Target: "c.go", Verdict: gate.Pending, Detail: "no report"},
		{Gate: "a-gate", Target: "d.go", Verdict: gate.Skip},
	})
	r := checkReport(p, "--all", time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	if r.Protocol != "anchors.check/v1" || r.Scope != "--all" || r.Passed || r.GeneratedAt != "2026-12-04T00:00:00Z" {
		t.Errorf("the envelope: %+v", r)
	}
	if len(r.Gates) != 2 || r.Gates[0].Name != "a-gate" || r.Gates[0].Pending != 1 || r.Gates[0].Indeterminate != 1 || r.Gates[1].Fail != 1 || !r.Gates[1].Blocking {
		t.Errorf("the counts, by gate name: %+v", r.Gates)
	}
	if len(r.Findings) != 2 || r.Findings[0].Verdict != "pending" || r.Findings[1].Verdict != "fail" || !r.Findings[1].Blocks || r.Findings[1].Detail != "broken" {
		t.Errorf("the findings, no pass nor indeterminate: %+v", r.Findings)
	}
}

func TestDoctorReport(t *testing.T) {
	t.Run("MSJSM-B02: The doctor's report names its contract, the map's size and every finding with its severity", func(t *testing.T) {})
	d := doctorReport(health.Report{Nodes: 3, Edges: 2, Layers: 1, Findings: []health.Finding{{Check: "aresta-morta", Severity: health.Warn, Subject: "a", Detail: "x"}}}, time.Now())
	if d.Protocol != "anchors.doctor/v1" || d.Nodes != 3 || len(d.Findings) != 1 || d.Findings[0].Severity != "warn" || d.Findings[0].Check != "aresta-morta" {
		t.Errorf("%+v", d)
	}
	if empty := doctorReport(health.Report{}, time.Now()); empty.Findings == nil {
		t.Error("no finding is an empty list, never null")
	}
}

func TestCheckAndDoctorJSON(t *testing.T) {
	t.Run("MSJSM-B03: check --json and doctor --json write their report on stdout, and the text a person reads goes to stderr", func(t *testing.T) {})
	englishOutput(t)
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}}}
	dir := qProject(t, "version: 2\nlayers:\n  code:\n    kind: code\n    pattern: \"*.go\"\ngates:\n  - name: present\n    on: [code]\n    run: \"true\"\n", map[string]string{"a.go": "package a\n"}, g)
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var r CheckReport
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Protocol != "anchors.check/v1" || !r.Passed || len(r.Gates) != 1 || r.Gates[0].Pass != 1 {
		t.Errorf("stdout is the report alone: %v %+v\n%s", err, r, out)
	}
	out, err = runQ(t, newDoctorCmd(), "--root", dir, "--json")
	if err != nil {
		t.Fatal(err)
	}
	var d DoctorReport
	if err := json.Unmarshal([]byte(out), &d); err != nil || d.Protocol != "anchors.doctor/v1" || d.Nodes != 1 || !strings.HasPrefix(strings.TrimSpace(out), "{") {
		t.Errorf("stdout is the diagnosis alone: %v %+v\n%s", err, d, out)
	}
}
