// @anchors
//   code: RDTSB
//   ref: RDCMR

package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/roadmap"
)

func TestPrintRoadmap(t *testing.T) {
	t.Run("RDCMR-B01: The roadmap as a person reads it", func(t *testing.T) {})
	slip := 14
	d := &roadmap.Document{Today: "2026-12-12", Unit: "points",
		Plans: []boardproto.Plan{{Path: "plans/b.md", Title: "Billing", Dates: boardproto.Dates{Target: "2027-03-01", SlipDays: &slip,
			Baseline: &boardproto.Baseline{Ref: "abc123", Target: "2027-02-15"}, Work: &boardproto.WorkTotal{Done: 3, Total: 6},
			Actual: &boardproto.Actual{Start: "2026-12-01"}}}},
		Releases: []boardproto.Release{{Name: "v2", Target: "2027-Q1", Plans: []string{"plans/b.md"}}},
		Forecast: &boardproto.Forecast{Remaining: 3, Unit: "points", Velocity: 1.5, WindowWeeks: 6, Expected: "2026-12-28"},
		Warnings: []string{"a warning"},
	}
	out := captureStdout(t, func() { printRoadmap(d) })
	for _, want := range []string{"plans/b.md", "→ 2027-03-01", "2027-02-15 (abc123)", "14", "3/6 points", "v2", "2026-12-28", "a warning"} {
		if !strings.Contains(out, want) {
			t.Errorf("the roadmap lacks %q:\n%s", want, out)
		}
	}
}

func TestRoadmapCmd_json(t *testing.T) {
	t.Run("RDCMR-B02: The roadmap as JSON", func(t *testing.T) {})
	root := t.TempDir()
	for p, c := range map[string]string{
		"anchors.yaml":     "layers:\n  plans:\n    pattern: \"plans/*.md\"\n    kind: plan\n",
		"plans/billing.md": "<!-- @anchors\n  code: BLLNG\n-->\n# Billing\n\n@target: 2027-Q1\n",
	} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755)
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "plans/billing.md", Kind: mapx.KindPlan, Code: "BLLNG"}}}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	cmd := newRoadmapCmd()
	cmd.SetArgs([]string{"--root", root, "--json"})
	out := captureStdout(t, func() {
		if err := cmd.Execute(); err != nil {
			t.Errorf("roadmap --json: %v", err)
		}
	})
	var d roadmap.Document
	if err := json.Unmarshal([]byte(out), &d); err != nil {
		t.Fatalf("the JSON parses: %v\n%s", err, out)
	}
	if d.Protocol != "anchors.roadmap/v1" || len(d.Plans) != 1 || d.Plans[0].Target != "2027-Q1" {
		t.Errorf("the document with the plan: %+v", d)
	}
}

func TestRoadmapCmd_help(t *testing.T) {
	t.Run("RDCMR-B03: The help explains the dates", func(t *testing.T) {})
	long := newRoadmapCmd().Long
	for _, want := range []string{"`@target:`", "2027-Q1", "`roadmap:`", "never replaces a planned date", "--baseline"} {
		if !strings.Contains(long, want) {
			t.Errorf("the help lacks %q", want)
		}
	}
}

func TestRoadmapCmd_noMap(t *testing.T) {
	t.Run("RDCMR-E01: With no map the roadmap says how to build it", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("layers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := newRoadmapCmd()
	cmd.SetArgs([]string{"--root", root})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "anchors map build") {
		t.Errorf("no map says how to build it: %v", err)
	}
}
