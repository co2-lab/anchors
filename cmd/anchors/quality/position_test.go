// @anchors
//   code: PSTNF
//   ref: PSTNE

package quality

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/declare"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/journal"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/position"
)

func TestBranchFiles(t *testing.T) {
	t.Run("PSTNE-B01: The branch's files when none is named", func(t *testing.T) {})
	root := t.TempDir()
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Skipf("git: %v %s", err, out)
		}
	}
	git("init", "-q", "-b", "main")
	write := func(p, c string) {
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "a")
	git("add", "a.txt")
	git("commit", "-q", "-m", "a")
	git("checkout", "-q", "-b", "work")
	write("a.txt", "b")
	git("commit", "-q", "-am", "b")
	write("new.txt", "n")
	got := branchFiles(root, "main")
	sort.Strings(got)
	if strings.Join(got, ",") != "a.txt,new.txt" {
		t.Errorf("the changed and the untracked file: %v", got)
	}
}

func positionProject(t *testing.T) string {
	t.Helper()
	t.Setenv(journal.DirEnv, t.TempDir())
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "src/a.go", Kind: mapx.KindCode, Code: "AAAAA", Rev: "x"}}}
	root := qProject(t, "version: 1\nlayers: {}\n", map[string]string{"src/a.go": "package a\n"}, g)
	lc := `{"protocol":"anchors.check/v1","scope":"changed","passed":false,"gates":[],"findings":[{"gate":"tests-green","target":"src/a.go","verdict":"fail","blocks":true,"detail":""}],"checked_at":"2099-01-01T00:00:00Z"}`
	p := checklog.LastPath(root, false)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(lc), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestPositionCmd(t *testing.T) {
	t.Run("PSTNE-B02: The position read from the project's map and last check", func(t *testing.T) {})
	t.Run("PSTNE-B03: The position in text", func(t *testing.T) {})
	root := positionProject(t)
	out, err := runQ(t, newPositionCmd(), "src/a.go", "--root", root, "--card", "303", "--json")
	var p position.Position
	if err != nil || json.Unmarshal([]byte(out), &p) != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if p.Protocol != position.Protocol || p.Card != 303 || len(p.Units) != 1 || p.Units[0].Check == nil ||
		len(p.Units[0].Check.Blocking) != 1 || p.Units[0].Check.Blocking[0].Gate != "tests-green" {
		t.Errorf("the unit with its blocking gate and the card: %+v", p)
	}
	if len(p.Units[0].MapBehind) != 1 {
		t.Errorf("the map's rev x is not the file's: %+v", p.Units[0])
	}
	text, _ := runQ(t, newPositionCmd(), "src/a.go", "--root", root)
	if !strings.Contains(text, "✗ tests-green: 1 blocking") || !strings.Contains(text, "the map is behind on src/a.go") {
		t.Errorf("text:\n%s", text)
	}
	none, _ := runQ(t, newPositionCmd(), "--root", root, "--base", "nowhere")
	if !strings.Contains(none, "name the files") {
		t.Errorf("no file, how to name them:\n%s", none)
	}
}

func TestPositionCmd_badRoot(t *testing.T) {
	t.Run("PSTNE-E01: A root that cannot be resolved fails", func(t *testing.T) {})
	wd, _ := os.Getwd()
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	if err := os.Remove(dir); err != nil {
		t.Skip("the working folder cannot be removed here")
	}
	if _, err := filepath.Abs("rel"); err == nil {
		t.Skip("this system still resolves a removed working folder")
	}
	if _, err := runQ(t, newPositionCmd(), "--root", "rel"); err == nil {
		t.Error("a root that cannot be made absolute fails")
	}
}

func TestPositionCmd_cardMarks(t *testing.T) {
	t.Run("PSTNE-B04: The card's marks in the position", func(t *testing.T) {})
	root := positionProject(t)
	if _, err := declare.Write(root, declare.Mark{Card: "303", Step: "PROCS-T02", State: "approved", By: "ana"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	out, err := runQ(t, newPositionCmd(), "src/a.go", "--root", root, "--card", "303", "--json")
	var p position.Position
	if err != nil || json.Unmarshal([]byte(out), &p) != nil || len(p.Marks) != 1 || p.Marks[0].By != "ana" {
		t.Errorf("the card's mark: %v %+v", err, p.Marks)
	}
}

func TestPrintPosition_everyPart(t *testing.T) {
	t.Run("PSTNE-B03: The position in text", func(t *testing.T) {})
	p := position.Position{Files: []string{"a.go"},
		Step: &position.Step{Command: "anchors check", Result: "failed", Candidates: []position.StepAt{
			{Code: "WORKR-T07", Title: "confront", Flow: "worker", Exits: []flowx.DocExit{{To: "WORKR-T08", ToTitle: "barred"}, {On: "X-O01", To: "WORKR-T12"}}}}},
		Units: []position.Unit{
			{Code: "AAAAA", Files: []position.UnitFile{{Path: "a.go"}}, MapBehind: []string{"a.go"},
				Check:     &position.UnitCheck{At: "t", Behind: true, Blocking: []position.GateCount{{Gate: "g", Count: 1}}, Waived: []position.Waived{{Gate: "w", Target: "a.go", By: "abc"}}, Judgments: 2},
				SpecAfter: &position.SpecAfter{Spec: "a.spec.md", Code: "a.go"}},
			{Code: "BBBBB", Files: []position.UnitFile{{Path: "b.go"}}, SpecAfter: &position.SpecAfter{Spec: "b.spec.md", Code: "b.go", Declared: true}},
			{Code: "CCCCC", Files: []position.UnitFile{{Path: "c.go"}}, Check: &position.UnitCheck{At: "t"}},
		},
		Marks:      []declare.Mark{{Step: "PROCS-T02", State: "approved", By: "ana"}},
		OutsideMap: []string{"new.go"},
	}
	out := captureStdout(t, func() { printPosition(p) })
	for _, want := range []string{"WORKR-T07", "always", "the map is behind", "changed after the last check", "✗ g: 1 blocking", "⏭ w waived", "2 judgment(s) wait",
		"say it: [spec-follows-code@AAAAA", "declared on purpose", "no check kept yet", "✓ nothing bars", "mark: PROCS-T02 approved by ana", "outside the map: new.go"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q:\n%s", want, out)
		}
	}
	p.Step.Candidates = append(p.Step.Candidates, position.StepAt{Code: "ENTRG-T02"})
	if out := captureStdout(t, func() { printPosition(p) }); !strings.Contains(out, "the same command is the work of each") {
		t.Errorf("several candidates:\n%s", out)
	}
	p.Step = nil
	if out := captureStdout(t, func() { printPosition(p) }); !strings.Contains(out, "no journaled run") {
		t.Errorf("no step:\n%s", out)
	}
}
