// @anchors
//   code: JRNLF
//   ref: JRNLE

package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/journal"
)

func journalWith(t *testing.T) (dir string, ids []string) {
	t.Helper()
	dir = t.TempDir()
	t.Setenv(journal.DirEnv, dir)
	at := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	for i, r := range []journal.Run{
		{Command: "anchors next", Result: "ok"},
		{Command: "anchors check", Result: "failed", Exit: 1, Steps: []string{"WORKR-T07"}, Findings: []journal.GateFindings{{Gate: "tests-green", Failures: 1, Blocking: 1}}},
		{Command: "anchors done", Result: "ok", Session: journal.Session{Anchors: "s1"}},
	} {
		r.Protocol = journal.Protocol
		r.StartedAt = at.Add(time.Duration(i) * time.Second)
		r.ID = r.StartedAt.Format("20060102T150405.000000000Z") + "-0000000" + string(rune('0'+i))
		if err := journal.Write(dir, &r); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
	}
	return dir, ids
}

func TestJournalCmd(t *testing.T) {
	t.Run("JRNLE-B01: The latest runs in text", func(t *testing.T) {})
	t.Run("JRNLE-B02: The runs after a cursor as anchors.journal/v1", func(t *testing.T) {})
	t.Run("JRNLE-B03: The journal's folder", func(t *testing.T) {})
	dir, ids := journalWith(t)
	root := t.TempDir()
	err, out := runCmd(t, newJournalCmd(), "--root", root, "--limit", "2")
	if err != nil || strings.Contains(out, "anchors next") || !strings.Contains(out, "✗") || !strings.Contains(out, "tests-green: 1 blocking") ||
		!strings.Contains(out, "[s1]") || !strings.Contains(out, "cursor "+ids[2]) {
		t.Errorf("the two newest, the failure with its gate, the cursor: %v\n%s", err, out)
	}
	err, out = runCmd(t, newJournalCmd(), "--root", root, "--json", "--since", ids[0], "--limit", "1")
	var l journal.List
	if err != nil || json.Unmarshal([]byte(out), &l) != nil || l.Protocol != journal.ListProtocol || len(l.Runs) != 1 || l.Runs[0].ID != ids[1] || l.Cursor != ids[1] {
		t.Errorf("after the first, one run, its cursor: %v %+v", err, l)
	}
	if err, out := runCmd(t, newJournalCmd(), "--root", root, "--where"); err != nil || strings.TrimSpace(out) != dir {
		t.Errorf("only the folder: %v %q", err, out)
	}
	t.Setenv(journal.DirEnv, t.TempDir())
	if _, out := runCmd(t, newJournalCmd(), "--root", root); !strings.Contains(out, "no run in the journal yet") {
		t.Errorf("an empty journal says so:\n%s", out)
	}
}

func TestJournalCmd_unreadableRun(t *testing.T) {
	t.Run("JRNLE-E01: A run file that cannot be read fails the listing", func(t *testing.T) {})
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file modes do not bar reading here")
	}
	dir, ids := journalWith(t)
	f := filepath.Join(dir, ids[1]+".json")
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(f, 0o644) })
	if err, _ := runCmd(t, newJournalCmd(), "--root", t.TempDir()); err == nil {
		t.Error("a run file that cannot be read fails the listing")
	}
}
