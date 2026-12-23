// @anchors
//   code: DRTSD
//   ref: DRFTC

package quality

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

// driftFixture is a project with a judgment gate whose guide changed after judging a.ts, a
// target b.ts that changed itself, c.ts judged before rulers were recorded, a spec realizing a
// doctrine that changed, and a closed and an open plan silent on the concern `security`.
func driftFixture(t *testing.T) (string, *mapx.Graph, *config.Config) {
	t.Helper()
	root := t.TempDir()
	for p, c := range map[string]string{
		"guides/G.md":           "# G v1\n",
		"plans/closed.md":       "# Closed\n",
		"plans/open.md":         "# Open\n",
		"a.ts":                  "a\n",
		"b.ts":                  "b\n",
		"c.ts":                  "c\n",
		"product/X.doctrine.md": "# X\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gt := config.Gate{Name: "atomic", Measures: "judgment", On: []string{"code"}, Guide: "guides/G.md", Ask: "drift fixture " + root}
	cfg := &config.Config{Gates: []config.Gate{gt}, Concerns: []config.Concern{{Name: "security"}}}
	g := &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "guides/G.md", Kind: mapx.KindGuide, Rev: "g1"},
			{ID: "a.ts", Kind: mapx.KindCode, Rev: "a1"}, {ID: "b.ts", Kind: mapx.KindCode, Rev: "b1"}, {ID: "c.ts", Kind: mapx.KindCode, Rev: "c1"},
			{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "s1"}, {ID: "product/X.doctrine.md", Kind: mapx.KindProduct, Rev: "x2"},
			{ID: "plans/closed.md", Kind: mapx.KindPlan, Rev: "p1"}, {ID: "plans/open.md", Kind: mapx.KindPlan, Rev: "p2"},
		},
		Edges: []mapx.Edge{{From: "a.spec.md", To: "product/X.doctrine.md", Type: mapx.EdgeRealizes,
			Stamp: &mapx.Stamp{ValidatedFromRev: "s1", ValidatedToRev: "x1", Verdict: "ok"}}},
	}
	g.SetRuler("atomic", "old-ruler")
	g.StampNodeByGate("a.ts", "ok", "now", "atomic")
	g.StampNodeByGate("b.ts", "ok", "now", "atomic")
	g.SetRuler("atomic", "")
	g.StampNodeByGate("c.ts", "ok", "now", "atomic")
	g.Node("b.ts").Rev = "b2"
	if err := progress.Update(root, "", func(f *progress.File) error {
		d, _ := f.AddDemand("Closed", "plans/closed.md")
		tk, _ := f.AddTask(d, "all", 1, false)
		return f.Done(tk, "agent:x", "2026-12-12", 0)
	}); err != nil {
		t.Fatal(err)
	}
	return root, g, cfg
}

func driftHas(items []driftItem, kind, source, target string) bool {
	for _, it := range items {
		if it.Kind == kind && it.Source == source && it.Target == target {
			return true
		}
	}
	return false
}

func TestDrift_olderRuler(t *testing.T) {
	t.Run("DRFTC-B01: A target judged against an older ruler is drift", func(t *testing.T) {})
	root, g, cfg := driftFixture(t)
	items, err := driftItems(root, g, cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	if !driftHas(items, "older-ruler", "atomic", "a.ts") {
		t.Errorf("a.ts was judged against an older ruler: %+v", items)
	}
	for _, it := range items {
		if it.Target == "b.ts" {
			t.Errorf("a target that changed is not drift: %+v", it)
		}
	}
}

func TestDrift_unrecordedRuler(t *testing.T) {
	t.Run("DRFTC-B02: A judgment recorded with no ruler is listed as unrecorded", func(t *testing.T) {})
	root, g, cfg := driftFixture(t)
	items, _ := driftItems(root, g, cfg, "")
	if !driftHas(items, "unrecorded-ruler", "atomic", "c.ts") {
		t.Errorf("c.ts was judged before rulers were recorded: %+v", items)
	}
}

func TestDrift_doctrine(t *testing.T) {
	t.Run("DRFTC-B03: A spec realizing a changed doctrine is drift", func(t *testing.T) {})
	root, g, cfg := driftFixture(t)
	items, _ := driftItems(root, g, cfg, "")
	if !driftHas(items, "doctrine", "product/X.doctrine.md", "a.spec.md") {
		t.Errorf("the spec realizes a doctrine that changed: %+v", items)
	}
}

func TestDrift_closedPlanConcern(t *testing.T) {
	t.Run("DRFTC-B04: A closed plan silent on a declared concern is drift", func(t *testing.T) {})
	root, g, cfg := driftFixture(t)
	items, _ := driftItems(root, g, cfg, "")
	if !driftHas(items, "concern", "security", "plans/closed.md") || driftHas(items, "concern", "security", "plans/open.md") {
		t.Errorf("only the closed plan is drift: %+v", items)
	}
}

func TestDrift_subjectNarrows(t *testing.T) {
	t.Run("DRFTC-B05: A subject narrows the drift", func(t *testing.T) {})
	root, g, cfg := driftFixture(t)
	for subject, kinds := range map[string]string{
		"guides/G.md": "older-ruler unrecorded-ruler", "atomic": "older-ruler unrecorded-ruler",
		"product/X.doctrine.md": "doctrine", "concerns": "concern",
	} {
		items, err := driftItems(root, g, cfg, subject)
		if err != nil || len(items) == 0 {
			t.Errorf("%s: %v %+v", subject, err, items)
		}
		for _, it := range items {
			if !strings.Contains(kinds, it.Kind) {
				t.Errorf("%s lists only its own: %+v", subject, it)
			}
		}
	}
	if _, err := driftItems(root, g, cfg, "nowhere.md"); err == nil {
		t.Error("an unknown subject is refused")
	}
}

func TestDrift_markdownPhases(t *testing.T) {
	t.Run("DRFTC-B06: The drift as the phases of a revision plan", func(t *testing.T) {})
	var items []driftItem
	for _, tg := range []string{"a", "b", "c", "d", "e"} {
		items = append(items, driftItem{"older-ruler", "atomic", tg + ".ts"})
	}
	md := driftPhases(items, 2)
	if strings.Count(md, "### {id}-W") != 3 || !strings.Contains(md, "{id}-W03") || !strings.Contains(md, "- `e.ts`") || !strings.Contains(md, "atomic") {
		t.Errorf("three phases of 2, 2 and 1:\n%s", md)
	}
	if strings.Count(driftPhases(items, 0), "### ") != 1 {
		t.Error("at 0 every target of a source is one phase")
	}
}

func TestDrift_print(t *testing.T) {
	t.Run("DRFTC-B07: The drift says nothing drifted, or lists each group with the way forward", func(t *testing.T) {})
	none := captureStdout(t, func() { printDriftItems(nil) })
	if !strings.Contains(none, "nothing was done under a directive") {
		t.Errorf("nothing drifted: %s", none)
	}
	out := captureStdout(t, func() { printDriftItems([]driftItem{{"older-ruler", "atomic", "a.ts"}}) })
	for _, want := range []string{"atomic", "a.ts", "anchors drift --markdown", "anchors new plan"} {
		if !strings.Contains(out, want) {
			t.Errorf("the list lacks %q:\n%s", want, out)
		}
	}
}

func TestDrift_noMap(t *testing.T) {
	t.Run("DRFTC-E01: With no map the drift says how to build it", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("layers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := newDriftCmd()
	cmd.SetArgs([]string{"--root", root})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "anchors map build") {
		t.Errorf("no map says how to build it: %v", err)
	}
}

func TestDrift_unreadableSkipped(t *testing.T) {
	t.Run("DRFTC-E03: An unreadable plan is skipped and the rest is listed", func(t *testing.T) {})
	root, g, cfg := driftFixture(t)
	if err := os.Remove(filepath.Join(root, "plans", "closed.md")); err != nil {
		t.Fatal(err)
	}
	items, err := driftItems(root, g, cfg, "")
	if err != nil || !driftHas(items, "older-ruler", "atomic", "a.ts") || driftHas(items, "concern", "security", "plans/closed.md") {
		t.Errorf("the gate's drift listed, the gone plan not: %v %+v", err, items)
	}
}
