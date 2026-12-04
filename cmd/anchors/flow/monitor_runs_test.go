// @anchors
//   code: MRNTS
//   ref: MRNJN

package flow

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/runs"
)

var runsNow = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

func ago(d time.Duration) time.Time { return runsNow.Add(-d) }

func endedAt(d time.Duration) *time.Time { t := ago(d); return &t }

func exitOf(c int) *int { return &c }

func fakeProbe(records []runs.Run, alive map[int]bool, found map[string]int) (runsProbe, *map[int]bool) {
	var offered map[int]bool
	return runsProbe{
		stallAfter: func(cmd string) time.Duration {
			if strings.HasPrefix(cmd, "slow") {
				return 9 * time.Minute
			}
			return 5 * time.Minute
		},
		alive: func(pid int) bool { return alive[pid] },
		modTime: func(path string) (time.Time, bool) {
			if path == "out.log" {
				return ago(30 * time.Second), true
			}
			return time.Time{}, false
		},
		readRuns: func(string) []runs.Run { return records },
		locate: func(_ string, commands map[string]string, claimed map[int]bool) map[string]int {
			offered = claimed
			out := map[string]int{}
			for id := range commands {
				if pid, ok := found[id]; ok {
					out[id] = pid
				}
			}
			return out
		},
	}, &offered
}

func ids(r RunsReport) string {
	var out []string
	for _, it := range r.Runs {
		out = append(out, it.ID)
	}
	return strings.Join(out, ",")
}

func TestRunsReport_Window(t *testing.T) {
	t.Run("MRNJN-B01: The report lists what runs, what ended lately and the latest end of each kind", func(t *testing.T) {})
	recs := []runs.Run{
		{ID: "old-test", Kind: "test", Started: ago(72 * time.Hour), Ended: endedAt(71 * time.Hour), Exit: exitOf(0)},
		{ID: "older-test", Kind: "test", Started: ago(96 * time.Hour), Ended: endedAt(95 * time.Hour), Exit: exitOf(0)},
		{ID: "stale", Kind: "build", PID: 7, Started: ago(48 * time.Hour)},
		{ID: "recent", Kind: "check", Started: ago(10 * time.Minute), Ended: endedAt(time.Minute), Exit: exitOf(0)},
		{ID: "going", Kind: "test", PID: 9, Started: ago(5 * time.Minute)},
	}
	p, _ := fakeProbe(recs, map[int]bool{9: true}, nil)
	r := runsReport("/p", p, time.Hour, runsNow)
	if r.Protocol != "anchors.runs/v1" || r.Since != "1h0m0s" || r.GeneratedAt != "2026-12-04T12:00:00Z" {
		t.Errorf("the envelope: %+v", r)
	}
	if got := ids(r); got != "old-test,recent,going" {
		t.Errorf("listed: %s", got)
	}
}

func TestRunsReport_Fields(t *testing.T) {
	t.Run("MRNJN-B02: Each run carries its record and the stall its command gets", func(t *testing.T) {})
	recs := []runs.Run{{ID: "a", Name: "suite", Command: "slowtool run", By: runs.ByAgent, Session: "s1", Agent: "sub",
		PID: 3, Output: "out.log", Started: ago(time.Minute)}}
	p, _ := fakeProbe(recs, map[int]bool{3: true}, nil)
	it := runsReport("/p", p, time.Hour, runsNow).Runs[0]
	if it.Kind != "other" || it.Session != "s1" || it.Agent != "sub" || it.By != "agent" || it.StallAfterSeconds != 540 ||
		it.LastOutputAt != "2026-12-04T11:59:30Z" || it.StartedAt != "2026-12-04T11:59:00Z" {
		t.Errorf("the run: %+v", it)
	}
}

func TestRunsReport_States(t *testing.T) {
	t.Run("MRNJN-B03: The state is closed and the outcome normalized", func(t *testing.T) {})
	recs := []runs.Run{
		{ID: "pass", Started: ago(9 * time.Minute), Ended: endedAt(time.Minute), Exit: exitOf(0)},
		{ID: "fail", Started: ago(8 * time.Minute), Ended: endedAt(time.Minute), Exit: exitOf(1)},
		{ID: "kill", Started: ago(7 * time.Minute), Ended: endedAt(time.Minute), Exit: exitOf(-1)},
		{ID: "none", Started: ago(6 * time.Minute), Ended: endedAt(time.Minute), State: runs.StateFinished},
		{ID: "mondied", Started: ago(5 * time.Minute), Ended: endedAt(time.Minute), State: runs.StateDied},
		{ID: "stalled", PID: 4, Started: ago(4 * time.Minute), State: runs.StateStalled},
		{ID: "gone", PID: 5, Started: ago(3 * time.Minute), State: runs.StateRunning},
	}
	p, _ := fakeProbe(recs, map[int]bool{4: true}, nil)
	var got []string
	for _, it := range runsReport("/p", p, time.Hour, runsNow).Runs {
		got = append(got, it.ID+"="+it.State+"/"+it.Outcome+"/"+map[bool]string{true: "alive", false: "-"}[it.Alive])
	}
	want := "pass=ended/passed/-,fail=ended/failed/-,kill=ended/killed/-,none=ended/unknown/-,mondied=died/unknown/-,stalled=stalled//alive,gone=died/unknown/-"
	if strings.Join(got, ",") != want {
		t.Errorf("states:\n got %s\nwant %s", strings.Join(got, ","), want)
	}
}

func TestRunsReport_Locate(t *testing.T) {
	t.Run("MRNJN-B04: A run recorded with no process is looked for before its state is said", func(t *testing.T) {})
	recs := []runs.Run{
		{ID: "held", PID: 8, Started: ago(3 * time.Minute)},
		{ID: "found", Started: ago(2 * time.Minute)},
		{ID: "lost", Started: ago(time.Minute)},
	}
	p, offered := fakeProbe(recs, map[int]bool{8: true, 11: true}, map[string]int{"found": 11})
	r := runsReport("/p", p, time.Hour, runsNow)
	if f := r.Runs[1]; f.PID != 11 || f.State != "running" || !f.Alive {
		t.Errorf("the found run: %+v", f)
	}
	if l := r.Runs[2]; l.State != "ended" || l.Outcome != "unknown" || l.Alive {
		t.Errorf("the lost run: %+v", l)
	}
	if !(*offered)[8] {
		t.Errorf("the processes other runs hold are offered as taken: %v", *offered)
	}
}

func TestMonitorRunsCommand(t *testing.T) {
	t.Run("MRNJN-B05: monitor runs --json writes the report alone", func(t *testing.T) {})
	t.Run("MRNJN-E01: --since that is not a duration is refused", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		cmd := newMonitorRunsCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"--root", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("--json")
	var r RunsReport
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Protocol != "anchors.runs/v1" || r.Runs == nil || len(r.Runs) != 0 {
		t.Errorf("an empty report alone on stdout: %v %s", err, out)
	}
	if out, _ := run(); !strings.Contains(out, "no run going") {
		t.Errorf("the text says none ran: %s", out)
	}
	if _, err := run("--since", "soon"); err == nil {
		t.Error("a --since that is not a duration is refused")
	}
	txt := runsText(RunsReport{Since: "1h0m0s", Runs: []RunItem{{State: "ended", Name: "t", Command: "go test", StartedAt: "x", Outcome: "passed"}}})
	if !strings.Contains(txt, "ended") || !strings.Contains(txt, "passed") {
		t.Errorf("one line a run: %s", txt)
	}
}
