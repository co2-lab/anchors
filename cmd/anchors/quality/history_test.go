// @anchors
//   code: HSTSH
//   ref: HSTRY

package quality

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/cistatus"
)

func historyRepo(t *testing.T, dir string) (run func(root string, args ...string) string) {
	t.Helper()
	return func(root string, args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
}

func noteJSON(t *testing.T, passed bool, gates []GateCounts, findings []CheckFinding, omitted map[string]int) []byte {
	t.Helper()
	b, err := json.Marshal(LastCheck{CheckReport: CheckReport{Protocol: CheckProtocol, Scope: "all", Passed: passed, Gates: gates, Findings: findings},
		CheckedAt: "2026-12-17T10:00:00Z", Source: "ci", FindingsOmitted: omitted})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReadHistory(t *testing.T) {
	root := t.TempDir()
	run := historyRepo(t, root)
	run(root, "init", "-q")
	var shas []string
	for _, m := range []string{"one", "two", "three"} {
		run(root, "commit", "-q", "--allow-empty", "-m", m)
		shas = append(shas, run(root, "rev-parse", "HEAD"))
	}
	gates := []GateCounts{{Name: "unit", Fail: 1}, {Name: "lint", Diverge: 2}}
	findings := []CheckFinding{{Gate: "unit", Target: "a.go", Verdict: "fail", Detail: "no test\nSECONDLINE"}, {Gate: "lint", Target: "b.go", Verdict: "diverge"}}
	for _, sha := range []string{shas[0], shas[2]} {
		if err := cistatus.WriteNote(root, sha, noteJSON(t, false, gates, findings, map[string]int{"unit": 3})); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("HSTRY-B01: The history is the notes of the branch's commits, newest first", func(t *testing.T) {
		h, err := readHistory(root, "HEAD", "", 10, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Entries) != 2 || h.Entries[0].Commit != shas[2] || h.Entries[1].Commit != shas[0] || len(h.Entries[0].Gates) != 2 || h.Protocol != HistoryProtocol {
			t.Errorf("the last and the first, newest first: %+v", h)
		}
		if h, _ := readHistory(root, "HEAD", "", 1, false); len(h.Entries) != 1 {
			t.Errorf("the limit counts commits: %+v", h)
		}
	})

	t.Run("HSTRY-B02: A gate's history holds its counts and, when asked, its findings", func(t *testing.T) {
		h, _ := readHistory(root, "HEAD", "unit", 10, true)
		e := h.Entries[0]
		if len(e.Gates) != 1 || e.Gates[0].Name != "unit" || len(e.Findings) != 1 || e.Findings[0].Target != "a.go" || e.FindingsOmitted["unit"] != 3 {
			t.Errorf("the gate's counts, findings and omitted alone: %+v", e)
		}
		if h, _ := readHistory(root, "HEAD", "unit", 10, false); len(h.Entries[0].Findings) != 0 {
			t.Error("findings only when asked")
		}
	})

	t.Run("HSTRY-B04: Each commit is a line, and no note says how to keep them", func(t *testing.T) {
		h, _ := readHistory(root, "HEAD", "unit", 10, true)
		out := captureStdout(t, func() { printHistory(h) })
		if !strings.Contains(out, shas[2][:8]) || !strings.Contains(out, "✗1") || !strings.Contains(out, "fail a.go — no test") || strings.Contains(out, "SECONDLINE") || !strings.Contains(out, "3 more") {
			t.Errorf("the commit's line, its finding's first line and what was left out:\n%s", out)
		}
		none := captureStdout(t, func() { printHistory(History{Ref: "main"}) })
		if !strings.Contains(none, "anchors check --publish") || !strings.Contains(none, "ledger:") {
			t.Errorf("no note says how the CI keeps them: %s", none)
		}
	})

	t.Run("HSTRY-E01: A ref that names no commit is refused", func(t *testing.T) {
		if _, err := readHistory(root, "nope", "", 10, false); err == nil || !strings.Contains(err.Error(), "--ref") {
			t.Errorf("refused saying what to give: %v", err)
		}
	})

	t.Run("HSTRY-E03: A note that does not read as a check's result is left out", func(t *testing.T) {
		if err := cistatus.WriteNote(root, shas[1], []byte("not json")); err != nil {
			t.Fatal(err)
		}
		h, err := readHistory(root, "HEAD", "", 10, false)
		if err != nil || len(h.Entries) != 2 || h.Entries[0].Commit != shas[2] || h.Entries[1].Commit != shas[0] {
			t.Errorf("the unreadable note left out, the others listed: %v %+v", err, h)
		}
	})
}

func TestHistoryCmd_badConfig(t *testing.T) {
	t.Run("HSTRY-E02: A configuration that does not load fails the command", func(t *testing.T) {
		root := t.TempDir()
		_ = os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: [\n"), 0o644)
		cmd := newHistoryCmd()
		cmd.SetArgs([]string{"--root", root})
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "load config") {
			t.Errorf("fails naming the configuration: %v", err)
		}
	})
}

func TestHistoryCmd_fetchesTheLedger(t *testing.T) {
	t.Run("HSTRY-B03: The notes are fetched before they are read", func(t *testing.T) {})
	dir := t.TempDir()
	run := historyRepo(t, dir)
	ledger := filepath.Join(dir, "ledger.git")
	run(dir, "init", "-q", "--bare", ledger)
	ci := filepath.Join(dir, "ci")
	run(dir, "init", "-q", ci)
	run(ci, "commit", "-q", "--allow-empty", "-m", "x")
	sha := run(ci, "rev-parse", "HEAD")
	if err := cistatus.WriteNote(ci, sha, noteJSON(t, true, []GateCounts{{Name: "unit", Pass: 1}}, nil, nil)); err != nil {
		t.Fatal(err)
	}
	if err := cistatus.PushNote(ci, cistatus.Remote{URL: ledger}); err != nil {
		t.Fatal(err)
	}
	reader := filepath.Join(dir, "reader")
	run(dir, "clone", "-q", ci, reader)
	_ = os.WriteFile(filepath.Join(reader, "anchors.yaml"), []byte("version: 6\nledger:\n  remote: "+ledger+"\n"), 0o644)
	cmd := newHistoryCmd()
	cmd.SetArgs([]string{"--root", reader, "--json"})
	out := captureStdout(t, func() {
		if err := cmd.Execute(); err != nil {
			t.Error(err)
		}
	})
	var h History
	if err := json.Unmarshal([]byte(out), &h); err != nil || len(h.Entries) != 1 || h.Entries[0].Commit != sha || !h.Entries[0].Passed {
		t.Errorf("the ledger's note of the commit: %v %s", err, out)
	}
}
