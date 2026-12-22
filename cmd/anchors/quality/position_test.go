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

	"github.com/co2-lab/anchors/internal/checklog"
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
