// @anchors
//   code: MGTMA
//   ref: MTGTM

package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

const floorADR = "```radar\nscale: { min: 1, max: 5 }\ncriteria:\n  - { name: A, weight: 3 }\n  - { name: B, weight: 2 }\n  - { name: C, weight: 1 }\noptions:\n  - { name: X, scores: { A: 4, B: 3, C: 4 }, evidence: { A: e, B: e, C: e } }\n  - { name: Y, scores: { A: 2, B: 2, C: 5 }, evidence: { A: e, B: e, C: e } }\nchosen: X\n```\n"

func TestMatrixFloor(t *testing.T) {
	n := mapx.Node{ID: "docs/adr/0003.md", Kind: "adr"}
	t.Run("MTGTM-B01: A radar on the floor — enough criteria and options, weights, scores in scale with evidence, the winner chosen or the choice explained — passes; an ADR with none is skipped", func(t *testing.T) {
		if v, msg := checkMatrixFloor(floorADR, n, "", nil, nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		explained := strings.Replace(floorADR, "chosen: X\n", "chosen: Y\nadjustments: [{ option: Y, reason: the team knows it }]\n", 1)
		if v, msg := checkMatrixFloor(explained, n, "", nil, nil); v != Pass {
			t.Errorf("an explained choice: %s %s", v, msg)
		}
		if v, _ := checkMatrixFloor("# no radar\n", n, "", nil, nil); v != Skip {
			t.Errorf("%s", v)
		}
	})
	t.Run("MTGTM-E01: Too few criteria or options, a weight missing, a score out of scale or without evidence, a vetoed choice, or a choice other than the winner unexplained fail naming each", func(t *testing.T) {
		for change, says := range map[string][2]string{
			"few":      {"  - { name: C, weight: 1 }\n", ""},
			"weight":   {"{ name: B, weight: 2 }", "{ name: B, weight: 0 }"},
			"scale":    {"A: 4, B: 3", "A: 9, B: 3"},
			"evidence": {"evidence: { A: e, B: e, C: e } }\n  - { name: Y", "evidence: { A: e, B: e } }\n  - { name: Y"},
			"unchosen": {"chosen: X", "chosen: Y"},
			"vetoed":   {"chosen: X", "chosen: X\n"},
		} {
			adr := strings.Replace(floorADR, says[0], says[1], 1)
			if change == "few" {
				adr = strings.Replace(floorADR, says[0], "", 1)
			}
			if change == "vetoed" {
				adr = strings.Replace(floorADR, "{ name: X, scores", "{ name: X, veto: cost, scores", 1)
			}
			want := map[string]string{"few": "2 criteria", "weight": "B has no weight", "scale": "outside 1–5", "evidence": "on C carries no evidence", "unchosen": "Y is chosen and X wins", "vetoed": "X is chosen and vetoed"}[change]
			if v, msg := checkMatrixFloor(adr, n, "", nil, nil); v != Fail || !strings.Contains(msg, want) {
				t.Errorf("%s: %s %s, want %q", change, v, msg, want)
			}
		}
	})
}

func TestRadarRendered(t *testing.T) {
	n := mapx.Node{ID: "docs/adr/0003.md", Kind: "adr"}
	r, _ := scan.ExtractRadar([]byte(floorADR))
	fresh := floorADR + "\n<!-- radar:start -->\n" + r.Table(scan.Labels()) + "<!-- radar:end -->\n"
	t.Run("MTGTM-B02: The table between the markers being the one the data computes passes", func(t *testing.T) {
		if v, msg := checkRadarRendered(fresh, n, "", nil, nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("MTGTM-E02: No markers, or a table other than the one the data computes, fails", func(t *testing.T) {
		if v, msg := checkRadarRendered(floorADR, n, "", nil, nil); v != Fail || !strings.Contains(msg, "radar:start") {
			t.Errorf("%s %s", v, msg)
		}
		if v, msg := checkRadarRendered(strings.Replace(fresh, "**3.67**", "**4.00**", 1), n, "", nil, nil); v != Fail || !strings.Contains(msg, "anchors radar") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestMatrixGuideShape(t *testing.T) {
	cfg := &config.Config{Modules: map[string]config.Module{"architecture": {Method: "docs/radar-guide.md"}}}
	guide := mapx.Node{ID: "docs/radar-guide.md", Kind: "guide"}
	t.Run("MTGTM-B03: A module's method guide with its scale, criteria, weights and vetoes passes, in English or Portuguese; another file is skipped", func(t *testing.T) {
		if v, msg := checkMatrixGuideShape("# Guide\n## Escala\n## Critérios\n## Pesos\n## Vetos\n", guide, "", nil, cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		if v, _ := checkMatrixGuideShape("# x", mapx.Node{ID: "other.md"}, "", nil, cfg); v != Skip {
			t.Errorf("%s", v)
		}
	})
	t.Run("MTGTM-E03: A guide missing one of its sections fails naming it", func(t *testing.T) {
		if v, msg := checkMatrixGuideShape("# Guide\n## Scale\n## Criteria\n## Weights\n", guide, "", nil, cfg); v != Fail || !strings.Contains(msg, "vetoes") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestModuleSeverity(t *testing.T) {
	t.Run("MTGTM-B04: A module's severity caps what its gates' verdicts do", func(t *testing.T) {})
	cfg := &config.Config{Modules: map[string]config.Module{"architecture": {Severity: &config.Severity{Fail: config.ActionInform}}}}
	r := Result{Gate: "matrix-floor", Verdict: Fail, Action: config.ActionBlock}
	capByLayer(cfg, mapx.Node{}, &r)
	if r.Action != config.ActionInform || r.Blocks() {
		t.Errorf("%+v", r)
	}
	other := Result{Gate: "unit-complete", Verdict: Fail, Action: config.ActionBlock}
	capByLayer(cfg, mapx.Node{}, &other)
	if other.Action != config.ActionBlock {
		t.Errorf("a gate of no module is left: %+v", other)
	}
}

func TestMatrixFragile(t *testing.T) {
	t.Run("MTGTM-B05: A winner that moves with equal weights or without the decisive criterion diverges, naming who wins then; one that holds passes", func(t *testing.T) {})
	fragile := "```radar\nscale: { min: 1, max: 5 }\ndecisive: Business\ncriteria:\n  - { name: Business, weight: 4 }\n  - { name: Cost, weight: 1 }\n  - { name: Ops, weight: 1 }\noptions:\n  - { name: A, scores: { Business: 5, Cost: 1, Ops: 1 } }\n  - { name: B, scores: { Business: 2, Cost: 4, Ops: 4 } }\nchosen: A\n```\n"
	v, msg := checkMatrixFragile(fragile, mapx.Node{}, "", nil, nil)
	if v != Diverge || !strings.Contains(msg, "with equal weights B wins") || !strings.Contains(msg, "without Business, B wins") {
		t.Errorf("%s %s", v, msg)
	}
	if v, msg := checkMatrixFragile(floorADR, mapx.Node{}, "", nil, nil); v != Pass {
		t.Errorf("a winner that holds: %s %s", v, msg)
	}
}

func TestMatrixHistory(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	t.Setenv("GITHUB_BASE_REF", "")
	git("init", "-q")
	if err := os.MkdirAll(filepath.Join(root, "docs/adr"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs/adr/0003.md"), []byte(floorADR), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	git("commit", "-q", "-m", "adr")
	n := mapx.Node{ID: "docs/adr/0003.md", Kind: "adr", Records: []scan.Record{{Code: "ADR-0003", Status: "accepted"}}}
	reweighed := strings.Replace(floorADR, "{ name: A, weight: 3 }", "{ name: A, weight: 2 }", 1)
	t.Run("MTGTM-B06: An accepted decision whose weights or scores changed since the base carries a new revision row with its date and why; unchanged, or not accepted, it is free", func(t *testing.T) {
		if v, msg := checkMatrixHistory(floorADR, n, root, nil, nil); v != Pass {
			t.Errorf("unchanged: %s %s", v, msg)
		}
		revised := strings.Replace(reweighed, "chosen: X", "chosen: X\nrevisions:\n  - { date: 2026-11-30, what: A weighs 2, why: the constraint left }", 1)
		if v, msg := checkMatrixHistory(revised, n, root, nil, nil); v != Pass || !strings.Contains(msg, "2026-11-30") {
			t.Errorf("revised: %s %s", v, msg)
		}
		proposed := n
		proposed.Records = []scan.Record{{Code: "ADR-0003", Status: "proposed"}}
		if v, _ := checkMatrixHistory(reweighed, proposed, root, nil, nil); v != Skip {
			t.Errorf("a proposed decision is free: %s", v)
		}
	})
	t.Run("MTGTM-E04: An accepted decision reweighed or rescored with no new revision row, or a row with no date or why, fails", func(t *testing.T) {
		if v, msg := checkMatrixHistory(reweighed, n, root, nil, nil); v != Fail || !strings.Contains(msg, "no revision row") {
			t.Errorf("%s %s", v, msg)
		}
		noWhy := strings.Replace(reweighed, "chosen: X", "chosen: X\nrevisions:\n  - { date: 2026-11-30, what: A weighs 2, why: \"\" }", 1)
		if v, _ := checkMatrixHistory(noWhy, n, root, nil, nil); v != Fail {
			t.Errorf("a row with no why: %s", v)
		}
	})
}

func TestRadarRendered_chart(t *testing.T) {
	t.Run("MTGTM-E05: A radar naming an svg whose chart is missing or not the one the data computes fails; the one computed passes", func(t *testing.T) {})
	root := t.TempDir()
	adr := strings.Replace(floorADR, "chosen: X", "chosen: X\nsvg: radar/ADR-0003.svg", 1)
	r, _ := scan.ExtractRadar([]byte(adr))
	content := "# ADR-0003: the queue\n\n" + adr + "\n<!-- radar:start -->\n" + r.Table(scan.Labels()) + "<!-- radar:end -->\n"
	n := mapx.Node{ID: "docs/adr/0003.md", Kind: "adr", Records: []scan.Record{{Code: "ADR-0003"}}}
	if v, msg := checkRadarRendered(content, n, root, nil, nil); v != Fail || !strings.Contains(msg, "docs/adr/radar/ADR-0003.svg") {
		t.Errorf("missing: %s %s", v, msg)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs/adr/radar"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs/adr/radar/ADR-0003.svg"), []byte(r.SVGChart("ADR-0003", "the queue", scan.Labels())), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, msg := checkRadarRendered(content, n, root, nil, nil); v != Pass {
		t.Errorf("the chart computed: %s %s", v, msg)
	}
}

func TestMatrixHonoursGuideIsAJudgment(t *testing.T) {
	t.Run("MTGTM-B07: matrix-honours-guide is a judgment on the ADRs whose question reads the radar against the method guide, the default method carried in it", func(t *testing.T) {})
	for _, g := range initx.DefaultGates(map[string]bool{"code": true}, false) {
		if g.Name != "matrix-honours-guide" {
			continue
		}
		if !g.IsJudgment() || g.IsBlocking() || !strings.Contains(g.Ask, "method guide") || !strings.Contains(g.Ask, "1 plus the yes answers") {
			t.Errorf("%+v", g)
		}
		return
	}
	t.Error("matrix-honours-guide is not in the catalog")
}

func TestShippedGuideKeepsItsShape(t *testing.T) {
	t.Run("MTGTM-B08: The method guide Anchors ships for the architecture module keeps its scale, criteria, weights and vetoes", func(t *testing.T) {})
	b, err := os.ReadFile(filepath.Join("..", "..", "modules", "architecture", "RADAR_GUIDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	n := mapx.Node{ID: "modules/architecture/RADAR_GUIDE.md"}
	cfg := &config.Config{Modules: map[string]config.Module{"architecture": {Method: n.ID}}}
	if v, msg := checkMatrixGuideShape(string(b), n, "", nil, cfg); v != Pass {
		t.Errorf("%s %s", v, msg)
	}
	if !strings.HasSuffix(config.DefaultMethods["architecture"], "/"+n.ID) {
		t.Errorf("the URL names the file shipped: %s", config.DefaultMethods["architecture"])
	}
}
