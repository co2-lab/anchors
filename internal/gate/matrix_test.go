// @anchors
//   code: MGTMA
//   ref: MTGTM

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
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
	fresh := floorADR + "\n<!-- radar:start -->\n" + r.Table() + "<!-- radar:end -->\n"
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
