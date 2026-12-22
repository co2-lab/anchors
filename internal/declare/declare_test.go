// @anchors
//   code: DCLRB
//   ref: DCLRA

package declare

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMarkers(t *testing.T) {
	t.Run("DCLRA-B01: The markers a message writes", func(t *testing.T) {})
	msg := "fix(x): y\n\n[spec-follows-code@LOGIN-B03: the code was right] [fix-turn: tests-green]"
	ms := Markers(msg)
	if len(ms) != 2 || ms[0].String() != "spec-follows-code@LOGIN-B03" || ms[0].Reason != "the code was right" || ms[1].String() != "fix-turn" || ms[1].Reason != "tests-green" {
		t.Errorf("both markers: %+v", ms)
	}
	if !Writes(msg) || Writes("fix: nothing here") {
		t.Error("Writes says whether a marker is written")
	}
	if got := Markers("x [fix-turn]"); len(got) != 1 || got[0].Reason != "" {
		t.Errorf("a fix-turn with no reason: %+v", got)
	}
}

func TestProblems(t *testing.T) {
	t.Run("DCLRA-B02: Markers that would not do what they say", func(t *testing.T) {})
	known := func(c string) bool { return c == "LOGIN" }
	for msg, want := range map[string]string{
		"x [spec-follows-code@LOGIN]":          "read as no marker",
		"x [spec-follows-code@LOGIN:   ]":      "says no why",
		"x [spec-follows-code@ZZZZZ: because]": "no file of the map carries",
	} {
		if got := strings.Join(Problems(msg, known), "\n"); !strings.Contains(got, want) {
			t.Errorf("%q: want %q in %q", msg, want, got)
		}
	}
	if p := Problems("x [spec-follows-code@LOGIN-B01: ok] [fix-turn]", known); len(p) != 0 {
		t.Errorf("good markers: %v", p)
	}
	if p := Problems("x [spec-follows-code@ZZZZZ: ok]", nil); len(p) != 0 {
		t.Errorf("no map, no code judged: %v", p)
	}
}

func TestDeclares(t *testing.T) {
	t.Run("DCLRA-B03: A message declares a unit's spec follows its code", func(t *testing.T) {})
	msg := "x [spec-follows-code@LOGIN-B02: the code was right]"
	if !Declares(msg, "LOGIN") || Declares(msg, "PAYMT") || Declares("", "LOGIN") {
		t.Error("only LOGIN is declared")
	}
}

func TestMarks(t *testing.T) {
	t.Run("DCLRA-B04: Marks, one file each, the newest is the state", func(t *testing.T) {})
	root := t.TempDir()
	at := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	a, err := Write(root, Mark{Card: "303", Step: "PROTO-T02", State: "approved", By: "ana"}, at)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Write(root, Mark{Card: "303", Step: "PROTO-T02", State: "reopen", By: "bo"}, at.Add(time.Millisecond))
	_, _ = Write(root, Mark{Card: "7", Step: "PROTO-T02", State: "done", By: "cy"}, at)
	ms, err := Read(root, "303")
	if err != nil || len(ms) != 2 || ms[0].ID != a.ID || ms[1].ID != b.ID || ms[0].Protocol != MarkProtocol {
		t.Fatalf("the card's marks, oldest first: %v %+v", err, ms)
	}
	if l := Latest(ms); len(l) != 1 || l[0].State != "reopen" {
		t.Errorf("the newest is the state: %+v", l)
	}
	if all, _ := Read(root, ""); len(all) != 3 {
		t.Errorf("every card: %d", len(all))
	}
	if none, err := Read(t.TempDir(), ""); err != nil || none != nil {
		t.Errorf("no folder, no mark: %v %v", none, err)
	}
}

func TestMarksUnreadable(t *testing.T) {
	t.Run("DCLRA-E01: A mark file that does not read fails", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, MarksDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, MarksDir, "x.json"), []byte("{no"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(root, ""); err == nil || !strings.Contains(err.Error(), "x.json") {
		t.Errorf("reading fails naming the file: %v", err)
	}
}
