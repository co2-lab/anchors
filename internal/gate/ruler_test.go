// @anchors
//   code: RLTSD
//   ref: RLRVG

package gate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func TestRulerRev_changesWithWhatTheJudgeReads(t *testing.T) {
	t.Run("RLRVG-B01: The ruler changes with the guide, the question and the Anchors guide it names", func(t *testing.T) {})
	t.Cleanup(func() { SetEmbeddedGuides(nil) })
	rev := func(root string, g config.Gate) string {
		rulerMemo.Range(func(k, _ interface{}) bool { rulerMemo.Delete(k); return true })
		return RulerRev(g, root)
	}
	root := t.TempDir()
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(root, "G.md"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("# G\nrule one\n")
	SetEmbeddedGuides(map[string]string{"guidance": "v1"})
	g := config.Gate{Name: "j", Measures: "judgment", Guide: "G.md", Ask: "read it against `anchors guide guidance`"}
	base := rev(root, g)
	if base == "" || rev(root, g) != base {
		t.Fatalf("a stable ruler: %q", base)
	}
	write("# G\nrule two\n")
	guideMoved := rev(root, g)
	if guideMoved == base {
		t.Error("the guide's content moves the ruler")
	}
	g2 := g
	g2.Ask = "read it against `anchors guide guidance`, strictly"
	if rev(root, g2) == guideMoved {
		t.Error("the question moves the ruler")
	}
	SetEmbeddedGuides(map[string]string{"guidance": "v2"})
	if rev(root, g) == guideMoved {
		t.Error("the Anchors guide the question names moves the ruler")
	}
}

func TestRulerRev_emptyWithoutJudgmentOrGuide(t *testing.T) {
	t.Run("RLRVG-B02: No judgment, or no readable guide, has no ruler", func(t *testing.T) {})
	root := t.TempDir()
	if RulerRev(config.Gate{Name: "m", Check: "x"}, root) != "" {
		t.Error("a gate that is not a judgment has no ruler")
	}
	if RulerRev(config.Gate{Name: "j2", Measures: "judgment", Guide: "missing.md"}, root) != "" {
		t.Error("an unread guide has no ruler")
	}
}
