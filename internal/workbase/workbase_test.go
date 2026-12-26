// @anchors
//   code: WRBTS
//   ref: WRBSW

package workbase

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

func judgmentCfg() *config.Config {
	return &config.Config{Gates: []config.Gate{{Name: "spec-clear", Measures: config.MeasuresJudgment, On: []string{"spec"}}}}
}

func graph() *mapx.Graph {
	return &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "a.spec.md", Kind: mapx.KindSpec, Code: "AAAAA", Rev: "r1", Judgments: []mapx.Judgment{{Gate: "spec-clear", Verdict: "pass", ValidatedFromRev: "r1"}}},
			{ID: "b.spec.md", Kind: mapx.KindSpec, Code: "BBBBB", Rev: "r2", Judgments: []mapx.Judgment{{Gate: "spec-clear", Verdict: "pass", ValidatedFromRev: "old"}}},
			{ID: "c.spec.md", Kind: mapx.KindSpec, Code: "CCCCC", Rev: "r3", WorkTask: "OTHER-K01"},
			{ID: "plans/base.md", Kind: mapx.KindPlan},
		},
		Edges: []mapx.Edge{{From: "plans/base.md", To: "a.spec.md", Type: mapx.EdgeSeeds}},
	}
}

func TestJudgments(t *testing.T) {
	t.Run("WRBSW-B01: The map says which judgments are asked and which are answered", func(t *testing.T) {})
	js := Judgments(t.TempDir(), judgmentCfg(), graph())
	got := map[string]bool{}
	for _, j := range js {
		got[j.Target] = j.Answered
	}
	if len(js) != 3 || !got["a.spec.md"] || got["b.spec.md"] || got["c.spec.md"] {
		t.Errorf("a answered at its rev, b judged at an old one and c never: %+v", js)
	}
}

func baseFile() *progress.File {
	f := &progress.File{Unit: "points"}
	_, _ = f.AddDemand("Base", "plans/base.md")
	o, _ := f.AddDemand("Other", "")
	_, _ = f.AddTask(o, "work", 1, false)
	return f
}

func TestCountJudgments(t *testing.T) {
	t.Run("WRBSW-B02: A judgment counts in its task's demand, else its plan's, else none", func(t *testing.T) {})
	f, g := baseFile(), graph()
	base, other := f.Demands[0].ID, f.Demands[1].ID
	g.Nodes[2].WorkTask = other + "-K01"
	c := CountJudgments(f, g, Judgments(t.TempDir(), judgmentCfg(), g))
	if c[base] == nil || *c[base] != [2]int{0, 1} || c[other] == nil || *c[other] != [2]int{1, 0} || c[""] == nil || *c[""] != [2]int{1, 0} {
		t.Errorf("a answered in Base, c open in Other, b open in none: %v %v %v", c[base], c[other], c[""])
	}
}

func TestWriteTallies(t *testing.T) {
	t.Run("WRBSW-B03: The counts are written in the progress file", func(t *testing.T) {})
	root := t.TempDir()
	f := baseFile()
	if err := os.WriteFile(filepath.Join(root, progress.FileName), []byte(progress.Render(f)), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Progress: &config.ProgressConfig{Weights: map[string]float64{"judgment": 0.5}}}
	base := f.Demands[0].ID
	if ch, err := WriteTallies(root, cfg, Counts{base: {2, 3}, "": {1, 0}}); err != nil || !ch {
		t.Fatalf("written: %v", err)
	}
	out, _ := os.ReadFile(filepath.Join(root, progress.FileName))
	for _, want := range []string{"judgments · 0.5 each · 2 open · 3 answered", "Unplanned work", "judgments · 0.5 each · 1 open · 0 answered"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if ch, _ := WriteTallies(root, cfg, Counts{base: {2, 3}, "": {1, 0}}); ch {
		t.Error("the same counts change nothing")
	}
	if _, err := WriteTallies(root, cfg, Counts{"": {1, 0}}); err != nil {
		t.Fatal(err)
	}
	back, _ := progress.Load(root)
	if _, ok := back.Tallies()[base]; ok {
		t.Error("a demand that counts none loses its tally")
	}
	if ch, err := WriteTallies(t.TempDir(), cfg, Counts{"": {1, 0}}); ch || err != nil {
		t.Errorf("no progress file, nothing written: %v", err)
	}
}

func TestTaskInProgress(t *testing.T) {
	t.Run("WRBSW-B04: An open judgment records the task in progress", func(t *testing.T) {})
	f := baseFile()
	other := f.Demands[1].ID
	k2, _ := f.AddTask(other, "more", 1, false)
	if TaskInProgress(f, "a") != "" {
		t.Error("none in progress, none recorded")
	}
	_ = f.Start(other+"-K01", "a", "2026-12-25 10:00", false)
	if got := TaskInProgress(f, "b"); got != other+"-K01" {
		t.Errorf("the one task in progress: %q", got)
	}
	_ = f.Start(k2, "b", "2026-12-25 10:00", false)
	if got := TaskInProgress(f, "b"); got != k2 {
		t.Errorf("the actor's of the two: %q", got)
	}
	if got := TaskInProgress(f, "c"); got != "" {
		t.Errorf("two held by others do not decide: %q", got)
	}
}

func TestRefreshEditedFile(t *testing.T) {
	t.Run("WRBSW-E01: A progress file edited by hand is not counted in", func(t *testing.T) {})
	root := t.TempDir()
	p := filepath.Join(root, progress.FileName)
	edited := strings.Replace(progress.Render(baseFile()), "work", "worked", 1)
	if err := os.WriteFile(p, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, mapx.DefaultPath), []byte("nodes: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Refresh(root, judgmentCfg(), "a"); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("the edit is said: %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != edited {
		t.Error("the file is as it was")
	}
}

func TestFindings(t *testing.T) {
	t.Run("WRBSW-B05: The findings in issues/ are counted by their target's demand", func(t *testing.T) {})
	root := t.TempDir()
	write := func(state, name, target string) {
		dir := filepath.Join(root, "issues", state)
		_ = os.MkdirAll(dir, 0o755)
		body := "# VIOLATION: " + target + "\n\n- **kind:** violation\n- **target (ruled):** " + target + "\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("todo", "2026-12-26--violation--x--a.spec.md.md", "a.spec.md")
	write("done", "2026-12-26--violation--y--a.spec.md.md", "a.spec.md")
	write("future", "2026-12-26--violation--z--a.spec.md.md", "a.spec.md")
	write("todo", "2026-12-26--violation--w--(project).md", "(project)")
	fs := Findings(root)
	if len(fs) != 3 {
		t.Fatalf("todo, done and the project's; future waits: %+v", fs)
	}
	f, g := baseFile(), graph()
	base := f.Demands[0].ID
	c := CountFindings(f, g, fs)
	if c[base] == nil || *c[base] != [2]int{1, 1} || c[""] == nil || *c[""] != [2]int{1, 0} {
		t.Fatalf("the plan's 1 open 1 answered, the project's in none: %v %v", c[base], c[""])
	}
	if err := os.WriteFile(filepath.Join(root, progress.FileName), []byte(progress.Render(f)), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Progress: &config.ProgressConfig{Weights: map[string]float64{"finding": 1}}}
	if _, err := WriteKind(root, cfg, "finding", c); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(filepath.Join(root, progress.FileName))
	for _, want := range []string{"findings · 1 each · 1 open · 1 answered", "Unplanned work", "findings · 1 each · 1 open · 0 answered"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	back, err := progress.Load(root)
	if err != nil {
		t.Fatalf("the file reads back: %v", err)
	}
	if k := back.Tallies()[base]; k == nil || k["finding"] == nil {
		t.Errorf("the finding tally reads back: %v", back.Tallies()[base])
	}
}
