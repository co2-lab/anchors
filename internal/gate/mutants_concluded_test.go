// @anchors
//   code: MCTMT
//   ref: MTCNM

package gate

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/mapx"
)

// mutantNode is a code node whose mutation run, at its own revision, reported survivors on
// the given lines.
func mutantNode(survived string) mapx.Node {
	return mapx.Node{ID: "src/pay.go", Kind: mapx.KindCode, Rev: "r1",
		Signal: &mapx.TestSignal{MutationAtRev: "r1", MutantsKilled: 4, SurvivedAt: survived}}
}

const payCode = "package src\n" + // 1
	"func Pay(a int) int {\n" + // 2
	"\tif a > 10 {\n" + // 3
	"\t\treturn a * 2\n" + // 4
	"\t}\n" + // 5
	"\treturn a\n" + // 6
	"}\n" // 7

func withLine(code string, line int, text string) string {
	lines := strings.Split(code, "\n")
	lines[line-1] += " " + text
	return strings.Join(lines, "\n")
}

func TestMutantsConcluded(t *testing.T) {
	t.Run("MTCNM-B01: A survivor with no conclusion fails, naming its lines and the ways out", func(t *testing.T) {
		v, msg := checkMutantsConcluded(payCode, mutantNode("3-4"), "", nil, nil)
		if v != Fail || !strings.Contains(msg, "2 surviving") || !strings.Contains(msg, "3, 4") ||
			!strings.Contains(msg, "@equivalent") || !strings.Contains(msg, "@spec-gap") || !strings.Contains(msg, "citing the rule") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("MTCNM-B02: A survivor marked equivalent is concluded", func(t *testing.T) {
		code := withLine(payCode, 4, "// @equivalent: doubling and shifting are the same here")
		code = withLine(code, 2, "// @equivalent: the comparison's boundary is unreachable")
		if v, msg := checkMutantsConcluded(code, mutantNode("3-4"), "", nil, nil); v != Pass {
			t.Errorf("on the line and on the line above: %v %s", v, msg)
		}
	})
	t.Run("MTCNM-B03: A survivor marked as a spec gap waits for the spec", func(t *testing.T) {
		code := withLine(payCode, 4, "// @spec-gap: #42 nobody decided the doubling")
		if v, msg := checkMutantsConcluded(code, mutantNode("4"), "", nil, nil); v != Awaiting || !strings.Contains(msg, "4") {
			t.Errorf("a gap waits: %v %s", v, msg)
		}
		if v, _ := checkMutantsConcluded(code, mutantNode("4,6"), "", nil, nil); v != Fail {
			t.Errorf("an open survivor fails before a gap waits: %v", v)
		}
	})
	t.Run("MTCNM-B04: A mark with no reason concludes nothing", func(t *testing.T) {
		code := withLine(payCode, 4, "// @equivalent")
		if v, msg := checkMutantsConcluded(code, mutantNode("4"), "", nil, nil); v != Fail || !strings.Contains(msg, "no reason") || !strings.Contains(msg, "4") {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("MTCNM-B05: A file with no survivor passes", func(t *testing.T) {
		if v, msg := checkMutantsConcluded(payCode, mutantNode(""), "", nil, nil); v != Pass {
			t.Errorf("%v %s", v, msg)
		}
	})
	t.Run("MTCNM-B06: What has no current run leaves without a verdict", func(t *testing.T) {
		spec := mapx.Node{ID: "src/pay.spec.md", Kind: mapx.KindSpec}
		none := mapx.Node{ID: "src/pay.go", Kind: mapx.KindCode, Rev: "r1"}
		old := mutantNode("4")
		old.Rev = "r2"
		for _, n := range []mapx.Node{spec, none, old} {
			if v, msg := checkMutantsConcluded(payCode, n, "", nil, nil); v != Skip || msg == "" {
				t.Errorf("%s: %v %q", n.ID, v, msg)
			}
		}
	})
	t.Run("MTCNM-B07: The catalog holds the gate, informative, waiting for an ingested signal", func(t *testing.T) {
		g, ok := initx.CanonicalGate("mutants-concluded")
		if !ok || g.IsBlocking() || len(g.On) != 1 || g.On[0] != "code" || g.Check != "mutants-concluded" {
			t.Fatalf("%+v %v", g, ok)
		}
		seeded := false
		for _, x := range initx.DefaultGates(map[string]bool{"test": true, "code": true}, true) {
			if x.Name == "mutants-concluded" {
				seeded = !x.IsBlocking()
			}
		}
		if !seeded {
			t.Error("a new project is seeded the gate informative: it waits for an ingested signal")
		}
	})
}

func TestMutantsConcluded_byScope(t *testing.T) {
	t.Run("MTCNM-B08: The survivors are read by the current scope, not by the last run", func(t *testing.T) {})
	n := mutantNode("6")
	n.Signal.MutationByScope = map[string]mapx.MutationScope{
		"isolated": {AtRev: "r1", Survived: 1, SurvivedAt: "4"},
		"full":     {AtRev: "r1", Survived: 1, SurvivedAt: "6"},
	}
	v, msg := checkMutantsConcluded(payCode, n, "", nil, nil)
	if v != Fail || !strings.Contains(msg, "4") || strings.Contains(msg, "6") {
		t.Errorf("the isolated run's survivor is asked: %v %s", v, msg)
	}
	n.Signal.MutationByScope = map[string]mapx.MutationScope{"isolated": {AtRev: "r1", Survived: 1}}
	if v, msg := checkMutantsConcluded(payCode, n, "", nil, nil); v != Fail || !strings.Contains(msg, "6") {
		t.Errorf("a scope with no lines recorded falls back to the signal's: %v %s", v, msg)
	}
}
