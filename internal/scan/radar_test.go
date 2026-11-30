// @anchors
//   code: DMTDC
//   ref: DCMTD

package scan

import (
	"strings"
	"testing"
)

const adrWithRadar = "# ADR-0003: the queue\n\n```radar\nscale: { min: 1, max: 5 }\ncriteria:\n  - { name: Operability, weight: 3 }\n  - { name: Cost, weight: 2 }\n  - { name: Security, weight: 1 }\noptions:\n  - name: PubSub\n    scores: { Operability: 4, Cost: 3, Security: 4 }\n    evidence: { Operability: a, Cost: b, Security: c }\n  - name: SQS\n    scores: { Operability: 5, Cost: 5, Security: 5 }\n    evidence: { Operability: a, Cost: b, Security: c }\n    veto: lock-in\n  - name: Kafka\n    scores: { Operability: 2, Cost: 2, Security: 5 }\n    evidence: { Operability: a, Cost: b, Security: c }\nchosen: PubSub\n```\n\n<!-- radar:start -->\nold\n<!-- radar:end -->\n"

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
	t.Run("DCMTD-B02: The derived table lists each criterion's weight and scores, the means with the vetoes, and the winner and the choice, written between the ADR's markers", func(t *testing.T) {
		r, _ := ExtractRadar([]byte(adrWithRadar))
		table := r.Table()
		for _, want := range []string{"| Operability | 3 | 4 | 5 | 2 |", "**3.67**", "(vetoed: lock-in)", "Winner: **PubSub** · Chosen: **PubSub**"} {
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
