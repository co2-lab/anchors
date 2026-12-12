// @anchors
//   code: RDTHR
//   ref: RDHLT

package health

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
)

func TestCheckRoadmapDates(t *testing.T) {
	t.Run("RDHLT-B01: A plan date that is no date is warned", func(t *testing.T) {})
	root := t.TempDir()
	plan := "# P\n\n@target: 2027-Q1\n\n## Phases\n\n### PLANX-W01 — One\n\n@target: soon\n"
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "plans", "p.md"), []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "plans/p.md", Kind: mapx.KindPlan}}}
	got := checkRoadmapDates(g, root)
	if len(got) != 1 || got[0].Check != "roadmap-date-invalid" || got[0].Severity != Warn ||
		got[0].Subject != "plans/p.md PLANX-W01" || !strings.Contains(got[0].Detail, "`@target: soon`") {
		t.Fatalf("only the phase's target is warned: %+v", got)
	}
	if checkRoadmapDates(nil, root) != nil {
		t.Error("no map, nothing said")
	}
}

func TestCheckRoadmapDates_unreadable(t *testing.T) {
	t.Run("RDHLT-E01: An unreadable plan is skipped", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "plans/gone.md", Kind: mapx.KindPlan}}}
	if got := checkRoadmapDates(g, t.TempDir()); len(got) != 0 {
		t.Errorf("an unreadable plan says nothing: %+v", got)
	}
}
