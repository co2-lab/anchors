// @anchors
//   code: DMTDC
//   ref: DCMTD

package scan

import (
	"strings"
	"testing"
)

const adrWithRadar = "# ADR-0003: the queue\n\n```radar\nscale: { min: 1, max: 5 }\ncriteria:\n  - { name: Operability, weight: 3 }\n  - { name: Cost, weight: 2 }\n  - { name: Security, weight: 1 }\noptions:\n  - name: PubSub\n    scores: { Operability: 4, Cost: 3, Security: 4 }\n    evidence: { Operability: a, Cost: b, Security: c }\n  - name: SQS\n    scores: { Operability: 5, Cost: 5, Security: 5 }\n    evidence: { Operability: a, Cost: b, Security: c }\n    veto: lock-in\n  - name: Kafka\n    scores: { Operability: 2, Cost: 2, Security: 5 }\n    evidence: { Operability: a, Cost: b, Security: c }\nchosen: PubSub\n```\n\n<!-- radar:start -->\nold\n<!-- radar:end -->\n"

var enLabels = RadarLabels{Hint: "Farther from the centre is better", Chosen: "chosen", Vetoed: "Eliminated by veto", Criterion: "Criterion", Weight: "Weight", Result: "Result", Veto: "Veto", Eliminated: "Eliminated"}

func TestRadar_sensitivity(t *testing.T) {
	t.Run("DCMTD-B03: The winner is also computed with every criterion weighed the same and without a criterion", func(t *testing.T) {})
	r := Radar{Criteria: []RadarCriterion{{Name: "Business", Weight: 4}, {Name: "Cost", Weight: 1}, {Name: "Ops", Weight: 1}},
		Options: []RadarOption{{Name: "A", Scores: map[string]float64{"Business": 5, "Cost": 1, "Ops": 1}}, {Name: "B", Scores: map[string]float64{"Business": 2, "Cost": 4, "Ops": 4}}}}
	if r.Winner() != "A" || r.EqualWinner() != "B" || r.WinnerWithout("Business") != "B" || r.WinnerWithout("nothing") != "" {
		t.Errorf("%s %s %s", r.Winner(), r.EqualWinner(), r.WinnerWithout("Business"))
	}
	moved := r
	moved.Criteria = []RadarCriterion{{Name: "Business", Weight: 3}, {Name: "Cost", Weight: 1}, {Name: "Ops", Weight: 1}}
	if r.Weighed() == moved.Weighed() || r.Weighed() != r.Weighed() {
		t.Error("a weight changed changes what the radar weighs")
	}
}

func TestRadar_chart(t *testing.T) {
	t.Run("DCMTD-B04: The chart draws an axis per criterion with its weight, a polygon per option not vetoed, the chosen said in the legend with its mean, and the vetoed named under it", func(t *testing.T) {})
	r, _ := ExtractRadar([]byte(adrWithRadar))
	svg := r.SVGChart("ADR-0003", ScanTitle(), RadarLabels{Hint: "Quanto mais longe do centro, melhor", Chosen: "escolhida", Vetoed: "Eliminadas por veto", Comma: true})
	for _, want := range []string{"<title>ADR-0003: the queue</title>", "Operability (3)", "PubSub (escolhida): 3,67", "Kafka: 2,50", "Eliminadas por veto: SQS", `viewBox="0 0 760 551"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(svg, `fill-opacity="0.08"`) != 2 {
		t.Error("a polygon per option not vetoed")
	}
}

// ScanTitle is the fixture ADR's title, as ADRTitle reads it.
func ScanTitle() string { return ADRTitle([]byte(adrWithRadar), "ADR-0003") }

func TestRadar(t *testing.T) {
	t.Run("DCMTD-B01: An ADR's radar block is read, each option's weighted mean computed, and the winner is the best one no criterion vetoes", func(t *testing.T) {
		r, why := ExtractRadar([]byte(adrWithRadar))
		if why != "" || r == nil || len(r.Criteria) != 3 || len(r.Options) != 3 {
			t.Fatalf("%q %+v", why, r)
		}
		if m := r.Mean(r.Options[0]); m < 3.66 || m > 3.67 {
			t.Errorf("PubSub's mean (3·4+2·3+1·4)/6: %v", m)
		}
		if w := r.Winner(); w != "PubSub" {
			t.Errorf("SQS is vetoed, Kafka lower: %s", w)
		}
		if a, why := ExtractRadar([]byte("# ADR-0004\nno radar\n")); a != nil || why != "" {
			t.Errorf("no block, no radar: %+v %q", a, why)
		}
	})
	t.Run("DCMTD-B02: The derived table lists each criterion's weight and scores, the chosen option in bold, each mean, an option vetoed eliminated, written between the ADR's markers in the project's words", func(t *testing.T) {
		r, _ := ExtractRadar([]byte(adrWithRadar))
		table := r.Table(enLabels)
		for _, want := range []string{"| Criterion | Weight | **PubSub** | SQS | Kafka |", "|---|---:|---:|---:|---:|", "| Operability | 3 | 4 | 5 | 2 |", "| **Result** | | **3.67** | Eliminated | **2.50** |"} {
			if !strings.Contains(table, want) {
				t.Errorf("missing %q in\n%s", want, table)
			}
		}
		written := WithRadarTable([]byte(adrWithRadar), table)
		if got, ok := RenderedRadar(written); !ok || got != table {
			t.Errorf("the table between the markers: %q", got)
		}
		if _, ok := RenderedRadar([]byte("# no markers\n")); ok {
			t.Error("no markers, no table")
		}
	})
	t.Run("DCMTD-E01: A radar block that does not read, or has a field it lacks, is said", func(t *testing.T) {
		if _, why := ExtractRadar([]byte("```radar\nscale: [\n```\n")); why == "" {
			t.Error("bad yaml")
		}
		if _, why := ExtractRadar([]byte("```radar\nwinner: X\n```\n")); !strings.Contains(why, "winner") {
			t.Errorf("unknown field: %q", why)
		}
	})
}
