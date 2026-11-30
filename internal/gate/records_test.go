// @anchors
//   code: RGTRC
//   ref: RCGTR

package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/shell"
)

func recordGraph() *mapx.Graph {
	return &mapx.Graph{Nodes: []mapx.Node{
		{ID: "docs/decisions.md", Kind: "decision", Records: []scan.Record{
			{Code: "D-14", Kind: "decision", Status: "accepted"},
			{Code: "D-15", Kind: "decision", Status: "superseded", Successor: "D-21"},
			{Code: "D-16", Kind: "decision", Status: "accepted", NoCode: "a team process"},
			{Code: "D-21", Kind: "decision", Status: "accepted"},
		}},
		{ID: "src/consumer.ts", Kind: mapx.KindCode, RecordCites: []string{"D-14", "D-21"}},
	}}
}

func TestRecordGates(t *testing.T) {
	g := recordGraph()
	log := g.Nodes[0]
	t.Run("RCGTR-B01: Records in shape, each code once, each citation of a standing record, and each accepted decision realised or a process one pass", func(t *testing.T) {
		for name, check := range map[string]func(string, mapx.Node, string, *mapx.Graph, *config.Config) (Verdict, string){
			"record-code-unique": checkRecordCodeUnique, "record-shape": checkRecordShape, "decision-realised": checkDecisionRealised,
		} {
			if v, msg := check("", log, "", g, nil); v != Pass {
				t.Errorf("%s: %s %s", name, v, msg)
			}
		}
		for name, check := range map[string]func(string, mapx.Node, string, *mapx.Graph, *config.Config) (Verdict, string){
			"record-cited-exists": checkRecordCitedExists, "record-cited-superseded": checkRecordCitedSuperseded,
		} {
			if v, msg := check("", g.Nodes[1], "", g, nil); v != Pass {
				t.Errorf("%s: %s %s", name, v, msg)
			}
		}
	})
	t.Run("RCGTR-E01: A code twice, a record with no status or one the vocabulary lacks, a superseded one with no successor, a citation of a record no file declares or of a superseded one fail naming each; an accepted decision nothing realises is pending", func(t *testing.T) {
		g := recordGraph()
		g.Nodes = append(g.Nodes, mapx.Node{ID: "docs/old.md", Kind: "decision", Records: []scan.Record{{Code: "D-14", Status: "accepted"}}})
		if v, msg := checkRecordCodeUnique("", g.Nodes[0], "", g, nil); v != Fail || !strings.Contains(msg, "D-14 (docs/decisions.md, docs/old.md)") {
			t.Errorf("twice: %s %s", v, msg)
		}
		bad := mapx.Node{ID: "x.md", Records: []scan.Record{{Code: "D-1", Line: 3}, {Code: "D-2", Status: "pondering"}, {Code: "D-3", Status: "superseded"}}}
		v, msg := checkRecordShape("", bad, "", g, nil)
		if v != Fail || !strings.Contains(msg, "D-1 (line 3) says no status") || !strings.Contains(msg, `"pondering"`) || !strings.Contains(msg, "D-3 is superseded and names no successor") {
			t.Errorf("shape: %s %s", v, msg)
		}
		citing := mapx.Node{ID: "src/a.ts", RecordCites: []string{"D-15", "D-99"}}
		if v, msg := checkRecordCitedExists("", citing, "", g, nil); v != Fail || !strings.Contains(msg, "D-99") {
			t.Errorf("missing: %s %s", v, msg)
		}
		if v, msg := checkRecordCitedSuperseded("", citing, "", g, nil); v != Fail || !strings.Contains(msg, "D-15 (superseded by D-21)") {
			t.Errorf("superseded: %s %s", v, msg)
		}
		g.Nodes[1].RecordCites = []string{"D-21"}
		if v, msg := checkDecisionRealised("", g.Nodes[0], "", g, nil); v != Pending || !strings.Contains(msg, "D-14") || strings.Contains(msg, "D-16") {
			t.Errorf("unrealised: %s %s", v, msg)
		}
	})
}

func TestRecordHistoryKept(t *testing.T) {
	root := t.TempDir()
	layer := config.Layer{Kind: "decision", CodePattern: `D-\d+`}
	cfg := &config.Config{Layers: map[string]config.Layer{"decisions": layer}}
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(root, "decisions.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("| D-14 | batch | accepted |\n| D-15 | wait | accepted |\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "base"}} {
		c := exec.Command("git", append([]string{"-C", root}, args...)...)
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := c.CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	t.Setenv("GITHUB_BASE_REF", "")
	node := func(body string) mapx.Node {
		return mapx.Node{ID: "decisions.md", Kind: "decision", Layer: "decisions", Records: scan.ExtractRecords([]byte(body), layer)}
	}
	t.Run("RCGTR-B02: A record file that keeps every record it had at the base passes, a revision or a new record included", func(t *testing.T) {
		body := "| D-14 | batch of 200 | accepted |\n| D-15 | wait | superseded by D-16 |\n| D-16 | wait less | accepted |\n"
		if v, msg := checkRecordHistoryKept(body, node(body), root, nil, cfg); v != Pass {
			t.Errorf("%s %s", v, msg)
		}
	})
	t.Run("RCGTR-E02: A record the file had at the base and no longer has fails naming it", func(t *testing.T) {
		body := "| D-14 | batch | accepted |\n"
		if v, msg := checkRecordHistoryKept(body, node(body), root, nil, cfg); v != Fail || !strings.Contains(msg, "D-15") {
			t.Errorf("%s %s", v, msg)
		}
	})
}
