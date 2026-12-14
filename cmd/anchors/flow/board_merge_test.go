// @anchors
//   code: BMTBR
//   ref: BRMRB

package flow

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/cardstate"
)

func writeState(t *testing.T, p string, f *cardstate.File) {
	t.Helper()
	b, err := cardstate.Render(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBoardStateMerge(t *testing.T) {
	t.Run("BRMRB-B01: The driver merges the state card by card", func(t *testing.T) {})
	dir := t.TempDir()
	at := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	base := &cardstate.File{}
	base.Ensure("a", "work", "to-do", at)
	ours := &cardstate.File{}
	ours.Ensure("a", "work", "to-do", at)
	ours.Ensure("b", "work", "to-do", at)
	theirs := &cardstate.File{}
	theirs.Ensure("a", "work", "to-do", at).Enter("in-progress", at.Add(time.Hour), 0)
	p := func(n string) string { return filepath.Join(dir, n) }
	writeState(t, p("base"), base)
	writeState(t, p("ours"), ours)
	writeState(t, p("theirs"), theirs)
	cmd := newBoardStateMergeCmd()
	cmd.SetArgs([]string{p("base"), p("ours"), p("theirs")})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p("ours"))
	m, err := cardstate.Parse(b)
	if err != nil || m.Card("b") == nil || m.Card("a").Column != "in-progress" {
		t.Errorf("both cards, the first moved: %v %+v", err, m)
	}
}

func TestBoardStateMerge_broken(t *testing.T) {
	t.Run("BRMRB-E01: A broken side fails the merge", func(t *testing.T) {})
	dir := t.TempDir()
	for _, n := range []string{"base", "ours"} {
		_ = os.WriteFile(filepath.Join(dir, n), []byte("version: 1\ncards: []\n"), 0o644)
	}
	_ = os.WriteFile(filepath.Join(dir, "theirs"), []byte("cards: [\n"), 0o644)
	cmd := newBoardStateMergeCmd()
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs([]string{filepath.Join(dir, "base"), filepath.Join(dir, "ours"), filepath.Join(dir, "theirs")})
	if err := cmd.Execute(); err == nil {
		t.Error("a broken side fails")
	}
}
