// @anchors
//   code: OPTSB
//   ref: PRTNS

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/mapx"
)

func TestRunbookForFailure(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "credits.md"), []byte("# Credits down\n\nAnswers CRDTS-E01.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := mapx.Node{ID: "credits.spec.md", Kind: mapx.KindSpec, Code: "CRDTS"}
	g := &mapx.Graph{Nodes: []mapx.Node{spec, {ID: "credits.md", Kind: "runbook"}}}
	t.Run("PRTNS-B01: Every failure a spec declares that a runbook names passes; a project with no runbook, or a spec with no failure, is skipped", func(t *testing.T) {
		if v, msg := checkRunbookForFailure("| `CRDTS-E01` | the store is down |", spec, root, g, nil); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
		if v, _ := checkRunbookForFailure("| `CRDTS-E01` | x |", spec, root, &mapx.Graph{Nodes: []mapx.Node{spec}}, nil); v != Skip {
			t.Errorf("no runbook layer: %s", v)
		}
		if v, _ := checkRunbookForFailure("| `CRDTS-B01` | x |", spec, root, g, nil); v != Skip {
			t.Errorf("no failure: %s", v)
		}
	})
	t.Run("PRTNS-E01: A failure no runbook names fails naming it", func(t *testing.T) {
		g := &mapx.Graph{Nodes: []mapx.Node{spec, {ID: "credits.md", Kind: "runbook"}}}
		if v, msg := checkRunbookForFailure("| `CRDTS-E01` | x |\n| `CRDTS-E02` | y |", spec, root, g, nil); v != Fail || !strings.Contains(msg, "CRDTS-E02") || strings.Contains(msg, "CRDTS-E01") {
			t.Errorf("%s %s", v, msg)
		}
	})
}

func TestIncidentClosed(t *testing.T) {
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "credits.spec.md", Kind: mapx.KindSpec, Code: "CRDTS"}}}
	n := mapx.Node{ID: "incidents/2026-11-30.md", Kind: "incident"}
	t.Run("PRTNS-B02: An incident that names a rule of a spec that exists is closed", func(t *testing.T) {
		if v, msg := checkIncidentClosed("Seen CRDTS-E01; added CRDTS-B07 and its test.", n, "", g, nil); v != Pass || !strings.Contains(msg, "CRDTS-E01") || !strings.Contains(msg, "CRDTS-B07") {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("PRTNS-E02: An incident that names no rule of a spec that exists fails", func(t *testing.T) {
		if v, _ := checkIncidentClosed("The store went down; we restarted it. GHOST-B01.", n, "", g, nil); v != Fail {
			t.Errorf("%s", v)
		}
	})
}
