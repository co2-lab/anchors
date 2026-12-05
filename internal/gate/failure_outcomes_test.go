// @anchors
//   code: FOTFL
//   ref: FLOTF

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/testkit"
)

const inviteSpec = "<!-- @anchors\n  code: INVTS\n-->\n# Invite\n\n## Errors\n\n" +
	"| `INVTS-E01` | an invite nobody issued answers invalid |\n" +
	"| `INVTS-E02` | an expired invite answers gone |\n" +
	"| `INVTS-E03` | the store is down |\n"

// borderGraph is a screen whose code imports the invite service's file.
func borderGraph() *mapx.Graph {
	return &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "screen.spec.md", Kind: mapx.KindSpec, Code: "SCRNS"},
			{ID: "screen.ts", Kind: mapx.KindCode, Code: "SCRNS"},
			{ID: "invite.ts", Kind: mapx.KindCode, Code: "INVTS"},
			{ID: "invite.spec.md", Kind: mapx.KindSpec, Code: "INVTS"},
		},
		Edges: []mapx.Edge{
			{From: "screen.spec.md", To: "screen.ts", Type: mapx.EdgeSpecifies},
			{From: "screen.ts", To: "invite.ts", Type: mapx.EdgeDependsOn},
			{From: "invite.spec.md", To: "invite.ts", Type: mapx.EdgeSpecifies},
		},
	}
}

func consumerSpec(errors string) string {
	return "<!-- @anchors\n  code: SCRNS\n-->\n# Screen\n\n## Errors\n\n" + errors
}

func TestFailureOutcomesAnswered(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "invite.spec.md", inviteSpec)
	g := borderGraph()
	n := mapx.Node{ID: "screen.spec.md", Kind: mapx.KindSpec, Code: "SCRNS"}
	run := func(spec string) (Verdict, string) {
		return checkFailureOutcomesAnswered(spec, n, root, g, testkit.WithComments(nil))
	}
	t.Run("FLOTF-B01: An outcome with no answer fails, named with its provider", func(t *testing.T) {
		v, msg := run(consumerSpec("| `SCRNS-E01` | any failure shows session ended |\n"))
		if v != Fail || !strings.Contains(msg, "3 failure(s)") || !strings.Contains(msg, "`INVTS-E02` (invite.spec.md)") ||
			!strings.Contains(msg, "@answers: PROVR-E03") || !strings.Contains(msg, "PROVR-*: <why>") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("FLOTF-B02: Outcomes answered by name and by the provider's wildcard pass", func(t *testing.T) {
		spec := consumerSpec("| `SCRNS-E01` | an invalid or expired invite says so @answers: INVTS-E01, INVTS-E02 |\n" +
			"| `SCRNS-E02` | anything else shows a retry @answers: INVTS-*: the store recovers by itself |\n")
		if v, msg := run(spec); v != Pass {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("FLOTF-B03: A wildcard with no reason answers nothing", func(t *testing.T) {
		spec := consumerSpec("| `SCRNS-E01` | invalid @answers: INVTS-E01 |\n| `SCRNS-E02` | the rest @answers: INVTS-*: |\n")
		if v, msg := run(spec); v != Fail || !strings.Contains(msg, "INVTS-E02") || !strings.Contains(msg, "INVTS-E03") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("FLOTF-B04: An answer to an outcome the provider does not declare is drift", func(t *testing.T) {
		spec := consumerSpec("| `SCRNS-E01` | handled @answers: INVTS-E01, INVTS-E02, INVTS-E03, INVTS-E09 |\n")
		if v, msg := run(spec); v != Fail || !strings.Contains(msg, "`INVTS-E09`") || strings.Contains(msg, "with no answer") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("FLOTF-B05: A resilient failure of the provider asks no answer", func(t *testing.T) {
		r := t.TempDir()
		writeFile(t, r, "invite.spec.md", strings.Replace(inviteSpec, "the store is down |", "the store is down @resilient: retried inside |", 1))
		spec := consumerSpec("| `SCRNS-E01` | handled @answers: INVTS-E01, INVTS-E02 |\n")
		if v, msg := checkFailureOutcomesAnswered(spec, n, r, g, testkit.WithComments(nil)); v != Pass {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("FLOTF-B06: The providers are the units the specified code imports", func(t *testing.T) {
		self := borderGraph()
		self.Edges[1] = mapx.Edge{From: "screen.ts", To: "screen.ts", Type: mapx.EdgeDependsOn}
		if v, _ := checkFailureOutcomesAnswered(consumerSpec(""), n, root, self, nil); v != Skip {
			t.Errorf("its own unit is no provider: %v", v)
		}
		nospec := borderGraph()
		nospec.Nodes = nospec.Nodes[:3]
		if v, _ := checkFailureOutcomesAnswered(consumerSpec(""), n, root, nospec, nil); v != Skip {
			t.Errorf("a unit with no spec is no provider: %v", v)
		}
	})
	t.Run("FLOTF-B07: Outside a spec, or with no map, there is no verdict", func(t *testing.T) {
		if v, _ := checkFailureOutcomesAnswered("", mapx.Node{ID: "screen.ts", Kind: mapx.KindCode}, root, g, nil); v != Skip {
			t.Errorf("a code node: %v", v)
		}
		if v, _ := checkFailureOutcomesAnswered(consumerSpec(""), n, root, nil, nil); v != Pending {
			t.Errorf("no map: %v", v)
		}
	})
	t.Run("FLOTF-B08: An answer is no cross-unit citation", func(t *testing.T) {
		spec := consumerSpec("| `SCRNS-E01` | invalid says so @answers: INVTS-E01 |\n")
		if v, msg := checkCrossUnitCitation(spec, n, root, g, testkit.WithComments(nil)); v != Pass {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("FLOTF-B09: The catalog holds the gate for specs, informative", func(t *testing.T) {
		gt, ok := initx.CanonicalGate("failure-outcomes-answered")
		if !ok || gt.IsBlocking() || len(gt.On) != 1 || gt.On[0] != "spec" {
			t.Errorf("%+v %v", gt, ok)
		}
	})
}
