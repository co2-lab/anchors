// @anchors
//   code: CRTSB
//   ref: CRDSS

package cardstate

import (
	"os"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

func TestLoadRender(t *testing.T) {
	t.Run("CRDSS-B01: The state is read back as written, cards by id", func(t *testing.T) {})
	root := t.TempDir()
	f, err := Load(root)
	if err != nil || len(f.Cards) != 0 {
		t.Fatalf("no file is an empty state: %v %+v", err, f)
	}
	f.Ensure("b", "work", "to-do", t0)
	f.Ensure("a", "work", "to-do", t0)
	b, err := Render(f)
	if err != nil || strings.Index(string(b), "id: a") > strings.Index(string(b), "id: b") {
		t.Fatalf("written by id: %v\n%s", err, b)
	}
	back, err := Parse(b)
	if err != nil || len(back.Cards) != 2 || back.Cards[0].Since != Stamp(t0) {
		t.Errorf("read back the same: %v %+v", err, back)
	}
	if Path(root) != root+string(os.PathSeparator)+FileName {
		t.Error(Path(root))
	}
}

func TestEnsure(t *testing.T) {
	t.Run("CRDSS-B02: A card is found, or created in a column", func(t *testing.T) {})
	f := &File{}
	c := f.Ensure("c1", "work", "to-do", t0)
	c.ClaimedBy = "x"
	again := f.Ensure("c1", "work", "done", t0.Add(time.Hour))
	if len(f.Cards) != 1 || again.Column != "to-do" || again.ClaimedBy != "x" || len(again.Trail) != 1 || again.Trail[0].Left != "" {
		t.Errorf("created once and kept: %+v", f.Cards)
	}
	if f.Card("nope") != nil {
		t.Error("no card of an unknown id")
	}
}

func TestEnter(t *testing.T) {
	t.Run("CRDSS-B03: Moving a card records its stays", func(t *testing.T) {})
	f := &File{}
	c := f.Ensure("c1", "work", "to-do", t0)
	c.Enter("in-progress", t0.Add(time.Hour), 2)
	c.Enter("done", t0.Add(2*time.Hour), 2)
	if c.Column != "done" || c.Since != Stamp(t0.Add(2*time.Hour)) || len(c.Trail) != 2 ||
		c.Trail[0].Column != "in-progress" || c.Trail[0].Left != Stamp(t0.Add(2*time.Hour)) || c.Trail[1].Left != "" {
		t.Errorf("stays recorded and capped: %+v", c)
	}
}

func TestCountIn(t *testing.T) {
	t.Run("CRDSS-B04: The cards in a column are counted", func(t *testing.T) {})
	f := &File{}
	f.Ensure("a", "work", "in-progress", t0)
	f.Ensure("b", "work", "in-progress", t0)
	f.Ensure("c", "hotfix", "in-progress", t0)
	if f.CountIn("work", "in-progress") != 2 {
		t.Error(f.CountIn("work", "in-progress"))
	}
}

func TestUpdate(t *testing.T) {
	t.Run("CRDSS-B05: A change is written whole under the lock", func(t *testing.T) {})
	root := t.TempDir()
	if err := Update(root, func(f *File) error { f.Ensure("a", "work", "to-do", t0); return nil }); err != nil {
		t.Fatal(err)
	}
	f, err := Load(root)
	if err != nil || f.Card("a") == nil {
		t.Errorf("the file holds it: %v %+v", err, f)
	}
}

func TestMerge(t *testing.T) {
	t.Run("CRDSS-B06: Two sides merge card by card", func(t *testing.T) {})
	base := &File{}
	base.Ensure("moved", "work", "to-do", t0)
	base.Ensure("removed", "work", "to-do", t0)
	base.Ensure("kept", "work", "to-do", t0)
	clone := func(f *File) *File {
		b, _ := Render(f)
		g, _ := Parse(b)
		return g
	}
	ours, theirs := clone(base), clone(base)
	ours.Card("moved").Enter("in-progress", t0.Add(time.Hour), 0)
	ours.Ensure("added", "work", "to-do", t0)
	theirs.Card("moved").Enter("in-review", t0.Add(2*time.Hour), 0)
	var kept []Card
	for _, c := range theirs.Cards {
		if c.ID != "removed" {
			kept = append(kept, c)
		}
	}
	theirs.Cards = kept
	m := Merge(base, ours, theirs)
	if m.Card("added") == nil || m.Card("removed") != nil || m.Card("kept") == nil {
		t.Fatalf("added stays, removed goes: %+v", m.Cards)
	}
	mv := m.Card("moved")
	if mv.Column != "in-review" || len(mv.Trail) != 3 || mv.Trail[1].Column != "in-progress" {
		t.Errorf("the latest move, both stays in order: %+v", mv)
	}
}

func TestParseRefused(t *testing.T) {
	t.Run("CRDSS-E01: A newer or broken state is refused", func(t *testing.T) {})
	if _, err := Parse([]byte("version: 99\ncards: []\n")); err == nil || !strings.Contains(err.Error(), "update Anchors") {
		t.Errorf("a newer format says to update: %v", err)
	}
	if _, err := Parse([]byte("cards: [\n")); err == nil || !strings.Contains(err.Error(), FileName) {
		t.Errorf("a broken file names it: %v", err)
	}
}
