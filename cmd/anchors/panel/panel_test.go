// @anchors
//   code: PNTSP
//   ref: CLPNC

package panel

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/cmd/anchors/flow"
	"github.com/co2-lab/anchors/cmd/anchors/governance"
	"github.com/co2-lab/anchors/cmd/anchors/mapcmd"
	"github.com/co2-lab/anchors/cmd/anchors/ops"
	"github.com/co2-lab/anchors/cmd/anchors/quality"
	"github.com/spf13/cobra"
)

// sawNested counts the parts that ran marked as the panel's: the entry point's pre-run reads
// the same mark.
var sawNested int

// testRoot is the command tree the entry point builds, with a pre-run that reads the mark.
func testRoot() *cobra.Command {
	root := &cobra.Command{Use: "anchors", PersistentPreRunE: func(*cobra.Command, []string) error {
		if Nested {
			sawNested++
		}
		return nil
	}}
	governance.Register(root)
	mapcmd.Register(root)
	quality.Register(root)
	flow.Register(root)
	ops.Register(root)
	return root
}

func panelProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 6\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestPanelWritesEachPart(t *testing.T) {
	t.Run("CLPNC-B01: Each part is the document its command writes, and a part with none is in errors", func(t *testing.T) {})
	root := panelProject(t)
	p := runPanel(testRoot, panelOptions{root: root, resolvedSince: "7d", limit: 500}, []string{"board", "check", "runs"}, nil, time.Now())
	if p.Protocol != PanelProtocol || p.AnchorsVersion != common.Version {
		t.Errorf("the protocol: %q", p.Protocol)
	}
	var board, runs struct {
		Protocol string `json:"protocol"`
	}
	if err := json.Unmarshal(p.Parts["board"], &board); err != nil || board.Protocol != "anchors.board/v1" {
		t.Errorf("the board is its command's document: %v %s", err, p.Parts["board"])
	}
	if err := json.Unmarshal(p.Parts["runs"], &runs); err != nil || runs.Protocol != "anchors.runs/v1" {
		t.Errorf("the runs are their command's document: %v %s", err, p.Parts["runs"])
	}
	if _, ok := p.Parts["check"]; ok || p.Errors["check"] == "" {
		t.Errorf("no check kept: in errors, with what it said: %+v", p.Errors)
	}
	for _, part := range []string{"board", "check", "runs"} {
		if _, ok := p.Took[part]; !ok {
			t.Errorf("%s has its time", part)
		}
	}
}

func TestPanelChoosesItsParts(t *testing.T) {
	t.Run("CLPNC-B02: The parts are chosen", func(t *testing.T) {})
	root := panelProject(t)
	o := panelOptions{root: root, resolvedSince: "7d"}
	p := runPanel(testRoot, o, []string{"board"}, nil, time.Now())
	if len(p.Took) != 1 || p.Took["board"] < 0 {
		t.Errorf("only the board: %+v", p.Took)
	}
	p = runPanel(testRoot, o, []string{"board", "runs"}, []string{"board"}, time.Now())
	if _, ok := p.Took["board"]; ok || len(p.Took) != 1 {
		t.Errorf("the board skipped: %+v", p.Took)
	}
}

func TestPanelPartsAreThePanelsRun(t *testing.T) {
	t.Run("CLPNC-B03: A part runs as a part of the panel", func(t *testing.T) {})
	root := panelProject(t)
	stdout := os.Stdout
	sawNested = 0
	_ = runPanel(testRoot, panelOptions{root: root, resolvedSince: "7d"}, []string{"runs", "progress"}, nil, time.Now())
	if sawNested != 2 {
		t.Errorf("each part runs marked as the panel's: %d of 2", sawNested)
	}
	if Nested {
		t.Error("the mark ends with the part")
	}
	if os.Stdout != stdout {
		t.Error("the process's output is the panel's again")
	}
	if entries, _ := os.ReadDir(filepath.Join(root, ".anchors", "runs")); len(entries) != 0 {
		t.Errorf("a part records no run of its own: %d", len(entries))
	}
}
