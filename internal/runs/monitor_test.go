// @anchors
//   code: MNTRT
//   ref: MNTRS

package runs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
)

// The process ids of the synthetic tables are high, so no real process shares one.
const (
	pidAgent = 900001
	pidSelf  = 900002
	pidNpx   = 900010
	pidNode  = 900011
	pidOther = 900020
	pidWrap  = 900030
	pidKid   = 900040
)

var root = filepath.Join(string(filepath.Separator), "work", "proj")

func tick(st *State, now time.Time, procs []Proc, recs []Run, out map[string]OutputInfo) ([]Event, []Run) {
	snap := Snapshot{Now: now, Root: root, Procs: procs, Self: pidSelf, Records: recs, CPUs: 4,
		Output: func(p string) OutputInfo { return out[p] }}
	return Tick(st, snap, examples, DefaultTiming())
}

func lines(evs []Event) string {
	var b []string
	for _, e := range evs {
		b = append(b, e.Line)
	}
	return strings.Join(b, "\n")
}

func kinds(evs []Event, kind string) int {
	n := 0
	for _, e := range evs {
		if e.Kind == kind {
			n++
		}
	}
	return n
}

func agentAndSelf() []Proc {
	return []Proc{{PID: pidAgent, PPID: 1, Cmd: "claude", Cwd: root}, {PID: pidSelf, PPID: pidAgent, Cmd: "anchors monitor", Cwd: root}}
}

func TestTick_findsRunnersUnderTheProject(t *testing.T) {
	t.Run("MNTRS-B01: A runner under the project that no record accounts for is a run found running", func(t *testing.T) {})
	procs := append(agentAndSelf(),
		Proc{PID: pidNpx, PPID: pidAgent, Cmd: "npm exec jest --ci", Cwd: root},
		Proc{PID: pidNode, PPID: pidNpx, Cmd: "node node_modules/.bin/jest --ci", Cwd: root},
		Proc{PID: pidOther, PPID: 1, Cmd: "node jest", Cwd: root + "-other"},
		Proc{PID: pidWrap, PPID: pidAgent, Cmd: "anchors monitor run -- ./bin/jest", Cwd: root},
		// A shell the agent typed `anchors check` in, and the check, which records its own run.
		Proc{PID: pidKid, PPID: pidAgent, Cmd: "/bin/zsh -c anchors check --changed a.go", Cwd: root},
		Proc{PID: pidKid + 1, PPID: pidKid, Cmd: "anchors check --changed a.go", Cwd: root},
	)
	st := &State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	check := Run{ID: "check", Name: "anchors check", Command: "anchors check --changed a.go", PID: pidKid + 1, By: ByAnchors, Started: t0}
	st.Runs["check"] = &Seen{PID: pidKid + 1, LastMove: t0}
	evs, writes := tick(st, t0, procs, []Run{check}, nil)
	if kinds(evs, "started") != 1 || len(writes) != 1 || writes[0].PID != pidNpx || writes[0].By != ByOS || writes[0].Name != "jest" {
		t.Errorf("one run, the topmost npx jest, by the process table:\n%s\n%+v", lines(evs), writes)
	}
}

func TestTick_stalledThenMoving(t *testing.T) {
	t.Run("MNTRS-B02: A quiet run is stalled once, and moving again is said", func(t *testing.T) {})
	st := &State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	rec := Run{ID: "r", Name: "jest", Command: "npx jest", PID: pidNpx, By: ByRun, Started: t0}
	base := append(agentAndSelf(), Proc{PID: pidNpx, PPID: pidAgent, CPU: 5, Cmd: "npx jest", Cwd: root})
	withKid := append(append([]Proc{}, base...), Proc{PID: pidKid, PPID: pidNpx, Cmd: "sleep 1", Cwd: root})
	tick(st, t0, withKid, []Run{rec}, nil)
	// The child ends meanwhile: no sign of life.
	evs, _ := tick(st, t0.Add(11*time.Minute), base, []Run{rec}, nil)
	if kinds(evs, "stalled") != 1 {
		t.Fatalf("stalled past jest's 10 minutes, a child ending is no life:\n%s", lines(evs))
	}
	if evs, _ := tick(st, t0.Add(12*time.Minute), base, []Run{rec}, nil); kinds(evs, "stalled") != 0 {
		t.Errorf("said once:\n%s", lines(evs))
	}
	moved := append(append([]Proc{}, base...), Proc{PID: pidKid + 1, PPID: pidNpx, Cmd: "node worker", Cwd: root})
	if evs, _ := tick(st, t0.Add(13*time.Minute), moved, []Run{rec}, nil); kinds(evs, "resumed") != 1 {
		t.Errorf("a new process under it is life:\n%s", lines(evs))
	}
}

func TestTick_endings(t *testing.T) {
	t.Run("MNTRS-B03: A run that ended is said once, by its exit, its summary, or nothing", func(t *testing.T) {})
	exit1 := 1
	end := t0.Add(time.Minute)
	recs := []Run{
		{ID: "exit", Name: "go test", Command: "go test ./...", By: ByRun, Started: t0, Ended: &end, Exit: &exit1},
		{ID: "sum", Name: "jest", Command: "npx jest", PID: pidNpx, By: ByRun, Started: t0, Output: "sum.out"},
		{ID: "cut", Name: "jest", Command: "npx jest", PID: pidNpx + 1, By: ByRun, Started: t0, Output: "cut.out"},
		{ID: "silent", Name: "anchors test", Command: "anchors test", PID: pidNpx + 2, By: ByAnchors, Started: t0},
		{ID: "os", Name: "jest", Command: "node jest", PID: pidNpx + 3, By: ByOS, Started: t0},
	}
	alive := append(agentAndSelf(),
		Proc{PID: pidNpx, PPID: 1, Cmd: "npx jest"}, Proc{PID: pidNpx + 1, PPID: 1, Cmd: "npx jest"},
		Proc{PID: pidNpx + 2, PPID: 1, Cmd: "anchors test"}, Proc{PID: pidNpx + 3, PPID: 1, Cmd: "node jest"})
	out := map[string]OutputInfo{
		"sum.out": {OK: true, Size: 10, Tail: "PASS a\nTests:       1 failed, 3 passed, 4 total\n"},
		"cut.out": {OK: true, Size: 10, Tail: "PASS a\nPASS b\n"},
	}
	st := &State{Cursor: t0.Add(-time.Hour), Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	recs[0].Ended = nil
	tick(st, t0, alive, recs[:5], out)
	recs[0].Ended = &end
	evs, _ := tick(st, t0.Add(2*time.Minute), agentAndSelf(), recs, out)
	got := lines(evs)
	for _, want := range []string{"✗ go test ended (exit 1", "✗ jest ended (2m0s) — Tests:       1 failed", "☠ jest gone without a summary", "PASS a ⏎ PASS b",
		"☠ anchors test gone without recording how it ended", "⏹ jest ended (2m0s) — exit unknown"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestTick_agentRecordTakesItsProcess(t *testing.T) {
	t.Run("MNTRS-B04: A command of the agent takes the process that runs its program", func(t *testing.T) {})
	st := &State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	rec := Run{ID: "agent-1", Command: "cd app && npx jest --ci", By: ByAgent, Started: t0}
	procs := append(agentAndSelf(), Proc{PID: pidNpx, PPID: pidAgent, Cmd: "npm exec jest --ci", Cwd: filepath.Join(root, "app")},
		Proc{PID: pidNode, PPID: pidNpx, Cmd: "node jest", Cwd: filepath.Join(root, "app")})
	evs, writes := tick(st, t0, procs, []Run{rec}, nil)
	if kinds(evs, "started") != 1 || len(writes) == 0 || writes[0].PID != pidNpx {
		t.Fatalf("the record takes the npx jest, and no run is found apart:\n%s\n%+v", lines(evs), writes)
	}
	// A command no process runs: it ends once its output stops growing.
	quiet := Run{ID: "agent-2", Command: "./scripts/seed.sh", By: ByAgent, Started: t0, Output: "seed.out"}
	out := map[string]OutputInfo{"seed.out": {OK: true, Size: 5, Tail: "seeding\n"}}
	tick(st, t0, agentAndSelf(), []Run{quiet}, out)
	out["seed.out"] = OutputInfo{OK: true, Size: 9, Tail: "seeding\ndone\n"}
	if evs, _ := tick(st, t0.Add(30*time.Second), agentAndSelf(), []Run{quiet}, out); kinds(evs, "died")+kinds(evs, "finished")+kinds(evs, "ended") != 0 {
		t.Errorf("still writing, still running:\n%s", lines(evs))
	}
	if evs, _ := tick(st, t0.Add(time.Minute), agentAndSelf(), []Run{quiet}, out); kinds(evs, "died") != 1 {
		t.Errorf("no process and its output stopped: it ended, without a summary:\n%s", lines(evs))
	}
}

func TestTick_reports(t *testing.T) {
	t.Run("MNTRS-B05: A report that landed is said with its failures", func(t *testing.T) {})
	st := &State{Cursor: t0, Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	snap := Snapshot{Now: t0.Add(time.Minute), Root: root, Self: pidSelf, Reports: []Report{
		{Path: "old.xml", Modified: t0.Add(-time.Hour), Tests: 3},
		{Path: "new.xml", Modified: t0.Add(30 * time.Second), Tests: 4, Failures: 1, First: "AuthScreen-A01"},
	}}
	snap.Reports = append(snap.Reports, Report{Path: "vr.xml", Modified: t0.Add(40 * time.Second)})
	evs, _ := Tick(st, snap, examples, Timing{})
	if kinds(evs, "report") != 1 || !strings.Contains(lines(evs), "✗ report new.xml: 4 test(s), 1 failure(s) — AuthScreen-A01") {
		t.Errorf("only the new report, not the emptied one:\n%s", lines(evs))
	}
	snap.Now = t0.Add(2 * time.Minute)
	snap.Reports = []Report{{Path: "vr.xml", Modified: t0.Add(90 * time.Second), Tests: 3}}
	if evs, _ := Tick(st, snap, examples, Timing{}); kinds(evs, "report") != 1 || !strings.Contains(lines(evs), "✓ report vr.xml: 3 test(s)") {
		t.Errorf("the emptied report, once it holds tests:\n%s", lines(evs))
	}
}

func TestTick_heartbeat(t *testing.T) {
	t.Run("MNTRS-B06: The heartbeat says what runs, what ended, and the load", func(t *testing.T) {})
	end := t0.Add(2 * time.Minute)
	st := &State{LastHeartbeat: t0, Runs: map[string]*Seen{
		"a": {PID: pidNpx, LastMove: t0.Add(5 * time.Minute)}, "b": {PID: pidNpx + 1, Stalled: true, LastMove: t0}, "c": {Done: true},
	}, Reports: map[string]time.Time{}}
	recs := []Run{
		{ID: "a", Name: "jest", Command: "npx jest", PID: pidNpx, By: ByRun, Started: t0},
		{ID: "b", Name: "maestro", Command: "maestro test", PID: pidNpx + 1, By: ByRun, Started: t0},
		{ID: "c", Name: "go test", Command: "go test", By: ByRun, Started: t0, Ended: &end},
	}
	procs := append(agentAndSelf(), Proc{PID: pidNpx, PPID: 1, Cmd: "npx jest"}, Proc{PID: pidNpx + 1, PPID: 1, Cmd: "maestro test"})
	snap := Snapshot{Now: t0.Add(6 * time.Minute), Root: root, Self: pidSelf, Procs: procs, Records: recs, Load: 9, HasLoad: true, CPUs: 4, Busy: 95, HasBusy: true}
	evs, _ := Tick(st, snap, examples, DefaultTiming())
	got := lines(evs)
	if !strings.Contains(got, "running=[jest 1, maestro (stalled) 1]") || !strings.Contains(got, "1 run(s) ended since") || !strings.Contains(got, "load=9.0/4 cpu=95% (HIGH") {
		t.Errorf("names, ended, load and cpu:\n%s", got)
	}
	st2 := &State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	evs, _ = Tick(st2, Snapshot{Now: t0, Root: root, Self: pidSelf}, examples, DefaultTiming())
	if !strings.Contains(lines(evs), "running=[NOTHING]") {
		t.Errorf("nothing running is said:\n%s", lines(evs))
	}
}

func TestTick_rearmed(t *testing.T) {
	t.Run("MNTRS-B07: A re-armed monitor says what happened meanwhile, once", func(t *testing.T) {})
	dir := t.TempDir()
	rec := Run{ID: "r", Name: "jest", Command: "npx jest", PID: pidNpx, By: ByRun, Started: t0}
	st := LoadState(dir, "")
	tick(st, t0, append(agentAndSelf(), Proc{PID: pidNpx, PPID: 1, Cmd: "npx jest"}), []Run{rec}, nil)
	if err := SaveState(dir, "", st); err != nil {
		t.Fatal(err)
	}
	again := LoadState(dir, "")
	evs, _ := tick(again, t0.Add(10*time.Minute), agentAndSelf(), []Run{rec}, nil)
	if kinds(evs, "died") != 1 || kinds(evs, "started") != 0 {
		t.Fatalf("the death meanwhile is said, the start not again:\n%s", lines(evs))
	}
	if evs, _ := tick(again, t0.Add(11*time.Minute), agentAndSelf(), []Run{rec}, nil); kinds(evs, "died") != 0 {
		t.Errorf("said once:\n%s", lines(evs))
	}
	old := t0.Add(-2 * time.Hour)
	fresh := &State{Cursor: t0, Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	if evs, _ := tick(fresh, t0.Add(time.Minute), agentAndSelf(), []Run{{ID: "o", Command: "x", Started: old, Ended: &old}}, nil); len(evs) != 1 || evs[0].Kind != "heartbeat" {
		t.Errorf("a run ended before the memory began is old news:\n%s", lines(evs))
	}
}

func TestTick_progressIsSparse(t *testing.T) {
	t.Run("MNTRS-B08: Progress is sparse", func(t *testing.T) {})
	st := &State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	rec := Run{ID: "r", Name: "jest", Command: "npx jest", PID: pidNpx, By: ByRun, Started: t0, Output: "o"}
	procs := append(agentAndSelf(), Proc{PID: pidNpx, PPID: 1, Cmd: "npx jest"})
	out := map[string]OutputInfo{"o": {OK: true, Size: 1, Tail: "PASS a\nFAIL b\n"}}
	tick(st, t0, procs, []Run{rec}, out)
	out["o"] = OutputInfo{OK: true, Size: 2, Tail: "PASS a\nFAIL b\nPASS c\n"}
	if evs, _ := tick(st, t0.Add(time.Minute), procs, []Run{rec}, out); kinds(evs, "progress") != 0 {
		t.Errorf("within the interval, no progress line:\n%s", lines(evs))
	}
	evs, _ := tick(st, t0.Add(6*time.Minute), procs, []Run{rec}, out)
	if kinds(evs, "progress") != 1 || !strings.Contains(lines(evs), "jest: 3 done") {
		t.Errorf("past it, one line counting the marks:\n%s", lines(evs))
	}
}

func TestConfigure(t *testing.T) {
	t.Run("MNTRS-B09: The settings are the defaults, then the project's block", func(t *testing.T) {})
	s, err := Configure(nil)
	if err != nil || s.Timing != DefaultTiming() || s.Keep != 50 || s.MaxAge != 7*24*time.Hour || len(s.Runners) != len(OwnRunners()) {
		t.Fatalf("the defaults: %+v %v", s, err)
	}
	cfg := &config.Config{Tests: []config.Suite{{JUnit: "out/junit.xml"}}, Monitor: &config.Monitor{
		Every: "10s", Heartbeat: "2m", Summary: true, SummaryEvery: "30m", Level: "action", Idle: "off", Keep: 5, KeepDays: 1, Reports: []string{"e2e/*.xml"},
		Runners: []config.MonitorRunner{{Name: "jest", Kind: "unit", Match: "craco test", Stall: "1m"}, {Name: "seed", Match: "seed\\.sh"}},
	}}
	s, err = Configure(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if s.Timing.Every != 10*time.Second || s.Timing.Heartbeat != 2*time.Minute || s.Timing.Stall != 5*time.Minute || !s.Summary || s.SummaryEvery != 30*time.Minute || s.Level != LevelAction || s.Idle != 0 || s.Keep != 5 || s.MaxAge != 24*time.Hour {
		t.Errorf("the block's timing and bounds: %+v", s)
	}
	if s.Runners[0].Name != "jest" || s.Runners[0].Match.String() != "craco test" || s.Runners[1].Name != "seed" || s.Runners[1].Kind != "other" || len(s.Runners) != len(OwnRunners())+2 {
		t.Errorf("the project's runners, then Anchors' own: %+v", s.Runners)
	}
	if strings.Join(s.Reports, " ") != "out/junit.xml e2e/*.xml" {
		t.Errorf("the suites' reports and the block's: %v", s.Reports)
	}
	for _, bad := range []config.Monitor{{Every: "soon"}, {Level: "loud"}, {SummaryEvery: "later"}, {Idle: "never"}, {Runners: []config.MonitorRunner{{Name: "x", Match: "("}}}, {Runners: []config.MonitorRunner{{Name: "y"}}}} {
		b := bad
		if _, err := Configure(&config.Config{Monitor: &b}); err == nil {
			t.Errorf("%+v does not read", bad)
		}
	}
}

func TestConfigure_badKeyNamed(t *testing.T) {
	t.Run("MNTRS-E01: A monitor value that does not read is an error naming its key", func(t *testing.T) {})
	if _, err := Configure(&config.Config{Monitor: &config.Monitor{Heartbeat: "-1m"}}); err == nil || !strings.Contains(err.Error(), "monitor.heartbeat") {
		t.Errorf("the key is named: %v", err)
	}
}

func TestOutputs(t *testing.T) {
	t.Run("MNTRS-B10: An output's end gives its verdict, its summary and its last lines", func(t *testing.T) {})
	jest, _ := RunnerFor(examples, "npx jest")
	if failed, ok := Verdict(jest, "Tests:       2 failed, 8 passed, 10 total\n"); !failed || !ok {
		t.Error("a failure beside a pass is failed")
	}
	if failed, ok := Verdict(jest, "Tests:       8 passed, 8 total\n"); failed || !ok {
		t.Error("a pass alone is passed")
	}
	if _, ok := Verdict(jest, "PASS a\n"); ok {
		t.Error("neither says nothing")
	}
	if got := SummaryLine(jest, "x\nTests:       8 passed, 8 total\ny\n"); got != "Tests:       8 passed, 8 total" {
		t.Errorf("summary line: %q", got)
	}
	if got := LastLines("a\n\nb\nc\n\n", 2); strings.Join(got, "|") != "b|c" {
		t.Errorf("last lines: %v", got)
	}
	p := filepath.Join(t.TempDir(), "o.log")
	_ = os.WriteFile(p, []byte("hello\n"), 0o644)
	if o := ReadOutput(p); !o.OK || o.Size != 6 || o.Tail != "hello\n" {
		t.Errorf("size and end: %+v", o)
	}
	if o := ReadOutput(""); o.OK {
		t.Error("no path, nothing read")
	}
}

func TestReadReports(t *testing.T) {
	t.Run("MNTRS-B11: Reports are read by their globs", func(t *testing.T) {})
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "out"), 0o755)
	xml := `<testsuites><testsuite name="s"><testcase name="ok"/><testcase name="AuthScreen-A01"><failure message="x"/></testcase></testsuite></testsuites>`
	_ = os.WriteFile(filepath.Join(dir, "out", "junit.xml"), []byte(xml), 0o644)
	reps := ReadReports(dir, []string{"out/*.xml"}, map[string]time.Time{})
	if len(reps) != 1 || reps[0].Path != "out/junit.xml" || reps[0].Tests != 2 || reps[0].Failures != 1 || reps[0].First != "AuthScreen-A01" {
		t.Fatalf("parsed: %+v", reps)
	}
	again := ReadReports(dir, []string{"out/*.xml"}, map[string]time.Time{"out/junit.xml": reps[0].Modified})
	if len(again) != 1 || again[0].Tests != 0 || !again[0].Modified.Equal(reps[0].Modified) {
		t.Errorf("known: its time alone: %+v", again)
	}
}

func TestExampleRunners(t *testing.T) {
	t.Run("MNTRS-B12: Anchors' own commands are known by themselves, and the examples recognize the common runners", func(t *testing.T) {})
	if r, ok := RunnerFor(OwnRunners(), "anchors test --all"); !ok || r.Name != "anchors" {
		t.Errorf("Anchors' own: %q %v", r.Name, ok)
	}
	if _, ok := RunnerFor(OwnRunners(), "npx jest"); ok {
		t.Error("no tool is known by itself")
	}
	examples := examples
	for cmd, want := range map[string]string{
		"node node_modules/.bin/jest --ci": "jest", "npx vitest run": "vitest", "go test ./...": "go test",
		"python -m pytest": "pytest", "maestro test flows/": "maestro", "npx playwright test": "playwright",
		"npx stryker run": "stryker", "gremlins unleash": "gremlins",
	} {
		if r, ok := RunnerFor(examples, cmd); !ok || r.Name != want {
			t.Errorf("%q: %q %v, want %q", cmd, r.Name, ok, want)
		}
	}
	if _, ok := RunnerFor(examples, "vim notes.md"); ok {
		t.Error("an editor is no runner")
	}
}

// examples are the example runners compiled, with Anchors' own: a project declaring them all.
var examples = func() []Runner {
	rs, err := CompileRunners(config.ExampleRunners())
	if err != nil {
		panic(err)
	}
	return append(rs, OwnRunners()...)
}()

func TestTick_everyEndSaidOnce(t *testing.T) {
	t.Run("MNTRS-I01: Every run that ended is said once", func(t *testing.T) {})
	dir := t.TempDir()
	exit0 := 0
	recs := []Run{
		{ID: "a", Command: "go test", PID: pidNpx, By: ByRun, Started: t0},
		{ID: "b", Command: "npx jest", PID: pidNpx + 1, By: ByRun, Started: t0, Output: "b"},
		{ID: "c", Command: "anchors test", PID: pidNpx + 2, By: ByAnchors, Started: t0},
		{ID: "d", Command: "node jest", PID: pidNpx + 3, By: ByOS, Started: t0},
	}
	procs := append(agentAndSelf(), Proc{PID: pidNpx, PPID: 1, Cmd: "go test"}, Proc{PID: pidNpx + 1, PPID: 1, Cmd: "npx jest"},
		Proc{PID: pidNpx + 2, PPID: 1, Cmd: "anchors test"}, Proc{PID: pidNpx + 3, PPID: 1, Cmd: "node jest"})
	out := map[string]OutputInfo{"b": {OK: true, Size: 1, Tail: "Tests: 1 passed\n"}}
	ends := map[string]int{}
	count := func(evs []Event) {
		for _, e := range evs {
			if e.Kind == "finished" || e.Kind == "died" || e.Kind == "ended" {
				ends[e.Run]++
			}
		}
	}
	st := LoadState(dir, "")
	evs, _ := tick(st, t0, procs, recs, out)
	count(evs)
	end := t0.Add(time.Minute)
	recs[0].Ended, recs[0].Exit = &end, &exit0
	evs, _ = tick(st, t0.Add(time.Minute), procs[:4], recs, out)
	count(evs)
	_ = SaveState(dir, "", st)
	st = LoadState(dir, "")
	for i := 0; i < 3; i++ {
		evs, _ = tick(st, t0.Add(time.Duration(2+i)*time.Minute), agentAndSelf(), recs, out)
		count(evs)
	}
	for _, id := range []string{"a", "b", "c", "d"} {
		if ends[id] != 1 {
			t.Errorf("run %s ended %d time(s): %v", id, ends[id], ends)
		}
	}
}

func TestBrief(t *testing.T) {
	t.Run("MNTRS-B13: A command is recognized and shown by its first line", func(t *testing.T) {})
	edit := "python3 - <<'EOF'\nsrc = open('jest.config.js').read()\nprint(src)\nEOF"
	if _, ok := RunnerFor(examples, FirstLine(edit)); ok {
		t.Error("a file edit that mentions jest is no jest run")
	}
	if got := Brief(edit); got != "python3 - <<'EOF' [+3 lines]" {
		t.Errorf("first line and the lines left out: %q", got)
	}
	long := strings.Repeat("x", 150)
	if got := Brief(long); len([]rune(got)) != briefMax+1 || !strings.HasSuffix(got, "…") {
		t.Errorf("cut at a hundred: %q", got)
	}
}

func TestTick_neverSeenRunning(t *testing.T) {
	t.Run("MNTRS-B03: A run that ended is said once, by its exit, its summary, or nothing", func(t *testing.T) {})
	t.Run("MNTRS-B04: A command of the agent takes the process that runs its program", func(t *testing.T) {})
	st := &State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	old := Run{ID: "agent-old", Command: "maestro test flows/BAINB-A05.yaml", By: ByAgent, Started: t0.Add(-2 * time.Hour)}
	tick(st, t0, agentAndSelf(), []Run{old}, nil)
	evs, _ := tick(st, t0.Add(30*time.Second), agentAndSelf(), []Run{old}, nil)
	if !strings.Contains(lines(evs), "ended before the monitor saw it running") {
		t.Errorf("old news, said as such:\n%s", lines(evs))
	}
	// The first line's program is `timeout`; the maestro process its runner recognizes is the
	// run's.
	flow := Run{ID: "agent-flow", Command: "timeout 600 maestro test flows/A.yaml > out.log", By: ByAgent, Started: t0}
	procs := append(agentAndSelf(), Proc{PID: pidNpx, PPID: pidAgent, Cmd: "/bin/bash /home/u/.maestro/bin/maestro test flows/A.yaml", Cwd: root})
	_, writes := tick(&State{Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}, t0, procs, []Run{flow}, nil)
	if len(writes) == 0 || writes[0].PID != pidNpx {
		t.Errorf("the maestro process is the run's: %+v", writes)
	}
}

func TestEndOf_nothingToConfront(t *testing.T) {
	t.Run("MNTRS-B14: A check with nothing to confront is no failure", func(t *testing.T) {})
	three, one := 3, 1
	end := t0.Add(time.Second)
	for _, c := range []struct {
		r    Run
		want string
	}{
		{Run{ID: "a", Name: "anchors check", By: ByAnchors, Started: t0, Ended: &end, Exit: &three}, "· anchors check ended (exit 3, 1s) — nothing to confront"},
		{Run{ID: "b", Name: "anchors check", By: ByAnchors, Started: t0, Ended: &end, Exit: &one}, "✗ anchors check ended (exit 1"},
		{Run{ID: "c", Name: "go test", By: ByRun, Started: t0, Ended: &end, Exit: &three}, "✗ go test ended (exit 3"},
	} {
		ev, _ := endOf(c.r, Runner{}, OutputInfo{}, end, true)
		if !strings.HasPrefix(ev.Line, c.want) {
			t.Errorf("%s: got %q, want prefix %q", c.r.ID, ev.Line, c.want)
		}
	}
}

func TestForAction(t *testing.T) {
	t.Run("MNTRS-B15: The action level keeps what calls for a reaction", func(t *testing.T) {})
	st := &State{}
	own, agent, ran := &Run{By: ByAnchors}, &Run{By: ByAgent}, &Run{By: ByRun}
	for _, c := range []struct {
		e    Event
		r    *Run
		want bool
	}{
		{Event{"died", "x", "☠ jest gone"}, ran, true},
		{Event{"stalled", "x", "⏸ jest stalled"}, ran, true},
		{Event{"resumed", "x", "▶ jest moving again"}, ran, true},
		{Event{"started", "x", "▶ jest started"}, agent, false},
		{Event{"progress", "x", "… jest 40%"}, agent, false},
		{Event{"report", "r", "✓ report a.xml: 3 test(s), 0 failure(s)"}, nil, false},
		{Event{"report", "r", "✗ report a.xml: 3 test(s), 1 failure(s)"}, nil, true},
		{Event{"finished", "x", "✓ anchors check ended (exit 0, 1s)"}, own, false},
		{Event{"finished", "x", "✗ anchors check ended (exit 1, 1s)"}, own, true},
		{Event{"finished", "x", "✓ jest ended (exit 0, 1s)"}, ran, true},
		{Event{"ended", "x", "⏹ npx jest is not in the process table"}, agent, true},
		{Event{"ended", "x", "⏹ npx jest ended before the monitor saw it running (launched 10:00): npx jest"}, agent, false},
	} {
		if got := st.ForAction(c.e, c.r, false, false); got != c.want {
			t.Errorf("%q: got %v, want %v", c.e.Line, got, c.want)
		}
	}
	hb := Event{"heartbeat", "", "10:00 running=[NOTHING]"}
	if st.NoteState(false, false); st.ForAction(hb, nil, false, false) {
		t.Error("a busy heartbeat stays out")
	}
	if st.NoteState(true, false); !st.ForAction(hb, nil, true, false) || st.ForAction(hb, nil, true, false) {
		t.Error("idle goes out once per stretch")
	}
	if st.NoteState(false, true); !st.ForAction(hb, nil, false, true) || st.ForAction(hb, nil, false, true) {
		t.Error("a high load goes out once per stretch")
	}
	st.NoteState(false, false)
	if st.NoteState(true, false); !st.ForAction(hb, nil, true, false) {
		t.Error("idle again, after running, goes out again")
	}
}

func TestTick_subagent(t *testing.T) {
	t.Run("MNTRS-B16: A subagent lives by its transcript and waits on its own commands", func(t *testing.T) {})
	sub := Run{ID: "subagent-a1", Kind: KindAgent, Name: "agent general-purpose", Command: "agent general-purpose", By: ByAgent, Agent: "a1", Started: t0, Output: "a1.jsonl"}
	cmd := Run{ID: "agent-toolu_1", Name: "jest", Command: "npx jest", PID: pidNpx, By: ByAgent, Agent: "a1", Started: t0}
	alive := append(agentAndSelf(), Proc{PID: pidNpx, PPID: 1, Cmd: "npx jest", CPU: 1})
	out := map[string]OutputInfo{"a1.jsonl": {OK: true, Size: 100}}
	st := &State{Cursor: t0.Add(-time.Hour), Runs: map[string]*Seen{}, Reports: map[string]time.Time{}}
	tick(st, t0, alive, []Run{sub, cmd}, out)
	evs, _ := tick(st, t0.Add(11*time.Minute), alive, []Run{sub, cmd}, out)
	if got := lines(evs); strings.Contains(got, "agent general-purpose:") {
		t.Errorf("waiting on its own command, the subagent is not stalled:\n%s", got)
	}
	end := t0.Add(12 * time.Minute)
	cmd.Ended = &end
	evs, _ = tick(st, t0.Add(23*time.Minute), agentAndSelf(), []Run{sub, cmd}, out)
	if got := lines(evs); !strings.Contains(got, "⏸ agent general-purpose: its transcript quiet for 1") {
		t.Errorf("quiet with no command of its own, it is stalled:\n%s", got)
	}
	done := t0.Add(24 * time.Minute)
	sub.Ended, sub.Summary = &done, "bg-probe"
	evs, _ = tick(st, t0.Add(25*time.Minute), agentAndSelf(), []Run{sub, cmd}, out)
	if got := lines(evs); !strings.Contains(got, "⏹ agent general-purpose ended (24m0s) — bg-probe") {
		t.Errorf("its end, with its last message:\n%s", got)
	}
}

func TestOverloaded(t *testing.T) {
	t.Run("MNTRS-B17: The machine is overloaded when the load passes the CPUs and the CPUs are busy", func(t *testing.T) {})
	for _, c := range []struct {
		snap Snapshot
		want bool
	}{
		{Snapshot{Load: 10, HasLoad: true, CPUs: 10, Busy: 65, HasBusy: true}, false}, // the user's: load 10, CPUs 65% busy
		{Snapshot{Load: 12, HasLoad: true, CPUs: 10, Busy: 65, HasBusy: true}, false},
		{Snapshot{Load: 12, HasLoad: true, CPUs: 10, Busy: 95, HasBusy: true}, true},
		{Snapshot{Load: 12, HasLoad: true, CPUs: 10}, true},                          // no CPU reading yet: the load alone
		{Snapshot{Load: 25, HasLoad: true, CPUs: 10, Busy: 40, HasBusy: true}, true}, // past twice the CPUs, whatever the use
		{Snapshot{Load: 8, HasLoad: true, CPUs: 10, Busy: 100, HasBusy: true}, false},
		{Snapshot{Busy: 100, HasBusy: true, CPUs: 10}, false},
	} {
		if got := c.snap.Overloaded(); got != c.want {
			t.Errorf("%+v: got %v, want %v", c.snap, got, c.want)
		}
	}
	st := &State{}
	if _, ok := st.MeasureBusy([]Proc{{PID: 1, CPU: 100}, {PID: 2, CPU: 50}}, t0, 4); ok {
		t.Error("the first reading measures nothing")
	}
	busy, ok := st.MeasureBusy([]Proc{{PID: 1, CPU: 120}, {PID: 2, CPU: 70}}, t0.Add(20*time.Second), 4)
	if !ok || busy != 50 {
		t.Errorf("40 CPU seconds over 20s on 4 CPUs is 50%%: %v %v", busy, ok)
	}
	if busy, _ := st.MeasureBusy([]Proc{{PID: 1, CPU: 500}}, t0.Add(21*time.Second), 4); busy != 100 {
		t.Errorf("never past 100: %v", busy)
	}
}

func TestState_perWatcher(t *testing.T) {
	t.Run("MNTRS-B18: Each watcher keeps a memory of its own", func(t *testing.T) {})
	dir := t.TempDir()
	// Watchers at once, each saving tick after tick as its monitor does: one monitor is one
	// writer of its own state.
	var wg sync.WaitGroup
	errs := make(chan error, 400)
	watchers := []string{"agent-a", "agent b/x"}
	for i := 0; i < 18; i++ {
		watchers = append(watchers, fmt.Sprintf("agent-%d", i))
	}
	for _, w := range watchers {
		wg.Add(1)
		go func(w string) {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				errs <- SaveState(dir, w, &State{ProgressSum: w})
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("a watcher's write never fails on another's: %v", err)
		}
	}
	if LoadState(dir, "agent-a").ProgressSum != "agent-a" || LoadState(dir, "agent b/x").ProgressSum != "agent b/x" {
		t.Error("each watcher reads its own state")
	}
	if err := SaveState(dir, "", &State{ProgressSum: "unnamed"}); err != nil || LoadState(dir, "").ProgressSum != "unnamed" {
		t.Errorf("the unnamed watcher keeps monitor.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirOf(dir), "monitor.json")); err != nil {
		t.Errorf("monitor.json: %v", err)
	}
	if got := List(dir); len(got) != 0 {
		t.Errorf("no state is a run: %+v", got)
	}
}

func TestLocateAndStallAfter(t *testing.T) {
	t.Run("MNTRS-B19: One read finds a pid-less run's process, and a command's stall", func(t *testing.T) {})
	rn := []Runner{{Name: "slow", Match: regexp.MustCompile(`slowtool`), Stall: 9 * time.Minute}}
	tm := Timing{Stall: 2 * time.Minute}
	if StallAfter(rn, tm, "slowtool --all") != 9*time.Minute || StallAfter(rn, tm, "other") != 2*time.Minute {
		t.Error("the runner's stall wins over the timing's")
	}
	if len(Locate(t.TempDir(), nil, nil, nil)) != 0 {
		t.Error("no command, nothing located")
	}
	if runtime.GOOS == "windows" {
		return
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "37")
	cmd.Dir = root
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	var got map[string]int
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		if got = Locate(root, nil, map[string]string{"r1": "sleep 37"}, nil); got["r1"] == cmd.Process.Pid {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got["r1"] != cmd.Process.Pid {
		t.Fatalf("the sleep's process is found: %v, want %d (root %s; cwd %v; lsof %s)",
			got, cmd.Process.Pid, root, Cwds([]int{cmd.Process.Pid}), lsofPath())
	}
	if got := Locate(root, nil, map[string]string{"r1": "sleep 37"}, map[int]bool{cmd.Process.Pid: true}); got["r1"] != 0 {
		t.Errorf("a process another run holds is not located: %v", got)
	}
}

func TestLocate_ancestorOutsideTheProject(t *testing.T) {
	t.Run("MNTRS-B20: An ancestor outside the project naming the program does not hide the run", func(t *testing.T) {
		root := "/work/app"
		tree := NewTree([]Proc{
			{PID: 10, PPID: 1, Cmd: "/bin/zsh -c while busy; do sleep 5; done", Cwd: "/home/me"},
			{PID: 11, PPID: 10, Cmd: "go test ./...", Cwd: "/work/app/pkg"},
			{PID: 12, PPID: 11, Cmd: "sleep 37", Cwd: "/work/app"},
		})
		if got := findProcess(tree, root, "sleep 37", nil, map[int]bool{}, map[int]bool{}); got != 12 {
			t.Errorf("the sleep under the project is found: got %d, want 12", got)
		}
	})
}

func TestHeartbeat_saysTheDiskFree(t *testing.T) {
	t.Run("MNTRS-B21: The heartbeat says the volume's free space", func(t *testing.T) {})
	st := &State{}
	snap := Snapshot{Now: time.Now(), DiskFree: 50 << 30, HasDisk: true, Load: 1, HasLoad: true, CPUs: 4}
	if l := heartbeat(st, nil, nil, snap); !strings.Contains(l, "disk=50.0GB free") || !strings.Contains(l, "load=1.0/4") {
		t.Errorf("the free space beside the load: %s", l)
	}
}

func TestDiskTick_saysOnceAndBack(t *testing.T) {
	t.Run("MNTRS-B22: A disk limit past is said once, and again when it is back", func(t *testing.T) {})
	st := &State{}
	set := Settings{}
	now := time.Now()
	tick := func(free int64) []string {
		l, _ := DiskTick(st, set, disk.Volume{Free: free, Total: 900 << 30}, true, nil, now)
		return l
	}
	if l := tick(10 << 30); len(l) != 1 || !strings.Contains(l[0], "⚠ disk volume") {
		t.Errorf("the limit past, once: %v", l)
	}
	if l := tick(9 << 30); len(l) != 0 {
		t.Errorf("nothing while it lasts: %v", l)
	}
	if l := tick(30 << 30); len(l) != 1 || !strings.Contains(l[0], "back within") {
		t.Errorf("back within: %v", l)
	}
}

func TestDiskTick_measuresWhenOld(t *testing.T) {
	t.Run("MNTRS-B23: The disk is measured again when its measure is old, once per interval", func(t *testing.T) {})
	now := time.Now()
	saved := &disk.Snapshot{MeasuredAt: now.Add(-7 * time.Hour)}
	set := Settings{Disk: &config.DiskWatch{}, DiskEvery: 6 * time.Hour}
	st := &State{}
	vol := disk.Volume{Free: 1 << 40, Total: 2 << 40}
	if _, m := DiskTick(st, set, vol, true, saved, now); !m {
		t.Error("an old measure starts a new one")
	}
	if _, m := DiskTick(st, set, vol, true, saved, now.Add(time.Minute)); m {
		t.Error("one started and not yet saved is not started again")
	}
	set.DiskEvery = 0
	if _, m := DiskTick(&State{}, set, vol, true, saved, now); m {
		t.Error("with the interval off none starts")
	}
	if s, err := Configure(&config.Config{Monitor: &config.Monitor{DiskEvery: "off"}}); err != nil || s.DiskEvery != 0 {
		t.Errorf("monitor.disk_every: off turns it off: %v %v", s.DiskEvery, err)
	}
	if s, _ := Configure(&config.Config{}); s.DiskEvery != DefaultDiskEvery {
		t.Errorf("six hours by default: %v", s.DiskEvery)
	}
	if _, err := Configure(&config.Config{Monitor: &config.Monitor{DiskEvery: "often"}}); err == nil {
		t.Error("a duration that does not read is refused")
	}
}

func TestDiskTick_clearsBelowThreshold(t *testing.T) {
	t.Run("MNTRS-B24: Below the clearing threshold the monitor clears, and says each removal", func(t *testing.T) {})
	now := time.Now()
	d := &config.DiskWatch{ClearBelow: config.Single("10GB"), Watch: []config.DiskItem{{Name: "deps", Level: "build", Clear: "auto"}}}
	set := Settings{Disk: d}
	st := &State{}
	vol := disk.Volume{Free: 5 << 30, Total: 900 << 30}
	rec := []disk.Cleared{{At: now, Path: "../wt/a/node_modules", Bytes: 3 << 30, Item: "deps", Level: "build", Regenerate: "pnpm install"}}
	lines, _, clear := DiskTickClearing(st, set, vol, true, nil, rec, now)
	if !clear || !strings.Contains(strings.Join(lines, "\n"), "🧹 disk cleared ../wt/a/node_modules — 3.0 GB of deps (build), made again with `pnpm install`") {
		t.Errorf("starts a clearing and says the removal: %v %v", clear, lines)
	}
	if _, _, again := DiskTickClearing(st, set, vol, true, nil, nil, now.Add(time.Minute)); again {
		t.Error("not again within the interval")
	}
	set.Disk = &config.DiskWatch{ClearBelow: config.Single("10GB"), Watch: []config.DiskItem{{Name: "deps", Level: "build"}}}
	if _, _, c := DiskTickClearing(&State{}, set, vol, true, nil, nil, now); c {
		t.Error("with no item allowing it, none starts")
	}
}

func procsCfg() *config.Processes {
	return &config.Processes{Watch: []config.ProcessWatch{
		{Name: "workers", Pattern: "jest-worker", MaxAge: "2h", MaxCPU: config.Single("1"), Sustained: "5m"},
		{Name: "server", Pattern: "vite", MaxAge: "1h", Clear: "never"},
	}}
}

func TestWatchProcs_findsPastLimits(t *testing.T) {
	t.Run("MNTRS-B25: A watched process past a limit is found, only the project's", func(t *testing.T) {})
	root := filepath.FromSlash("/p/proj")
	m := config.Machine{CPUs: 8, Memory: 16 << 30}
	now := time.Now()
	procs := []Proc{
		{PID: 10, PPID: 1, Cmd: "zsh", Cwd: root},
		{PID: 11, PPID: 10, Cmd: "anchors monitor", Cwd: root},
		{PID: 20, PPID: 1, Cmd: "node jest-worker old", Cwd: root},
		{PID: 21, PPID: 1, Cmd: "node jest-worker busy", Cwd: root, CPU: 0},
		{PID: 22, PPID: 1, Cmd: "node jest-worker burst", Cwd: root, CPU: 0},
		{PID: 23, PPID: 1, Cmd: "node jest-worker elsewhere", Cwd: filepath.FromSlash("/other"), CPU: 0},
		{PID: 10, PPID: 1, Cmd: "node jest-worker parent", Cwd: root},
	}
	stats := map[int]ProcStat{20: {Age: 3 * time.Hour}, 21: {Age: time.Minute}, 22: {Age: time.Minute}, 23: {Age: 5 * time.Hour}}
	st := &State{}
	dirs := []string{root}
	WatchProcs(st, procsCfg(), procs, stats, dirs, m, 11, now)
	// six minutes of two CPUs busy for 21; 22 busy only in the last minute
	procs[3].CPU = 720
	procs[4].CPU = 0
	WatchProcs(st, procsCfg(), procs, stats, dirs, m, 11, now.Add(time.Minute))
	procs[3].CPU = 1440
	procs[4].CPU = 120
	found := WatchProcs(st, procsCfg(), procs, stats, dirs, m, 11, now.Add(7*time.Minute))
	pids := map[int]bool{}
	for _, f := range found {
		pids[f.PID] = true
	}
	if !pids[20] || !pids[21] || pids[22] || pids[23] || pids[10] || len(found) != 2 {
		t.Errorf("the old and the sustained, none of the others: %+v", found)
	}
}

func TestProcLines_closes(t *testing.T) {
	t.Run("MNTRS-B26: A process past a limit is asked to end, then forced, and recorded", func(t *testing.T) {})
	root := t.TempDir()
	now := time.Now()
	st := &State{Procs: map[int]*procSeen{30: {}, 31: {}}}
	found := []ProcFinding{{Watch: "workers", PID: 30, Cmd: "w", Reason: "old", Close: true},
		{Watch: "server", PID: 31, Cmd: "vite", Reason: "old", Why: "clear: never — only said"}}
	var asked, forced []int
	term := func(p int) error { asked = append(asked, p); return nil }
	kill := func(p int) error { forced = append(forced, p); return nil }
	first := ProcLines(st, root, found, now, term, kill)
	second := ProcLines(st, root, found, now.Add(ProcCloseGrace+time.Second), term, kill)
	if len(asked) != 1 || asked[0] != 30 || len(forced) != 1 || forced[0] != 30 {
		t.Errorf("asked then forced: %v %v", asked, forced)
	}
	all := strings.Join(append(first, second...), "\n")
	if strings.Count(all, "pid 31") != 1 || !strings.Contains(all, "asked to end") || !strings.Contains(all, "ended by force") {
		t.Errorf("the never one said once, the auto one asked and forced:\n%s", all)
	}
	if b, _ := os.ReadFile(ClosedFile(root)); strings.Count(string(b), "\n") != 2 {
		t.Errorf("both steps recorded: %s", b)
	}
}

func TestMachineTick(t *testing.T) {
	t.Run("MNTRS-B27: A machine limit past is said once, and again when it is back", func(t *testing.T) {})
	p := &config.Processes{Machine: &config.MachineLimits{WarnFreeMemory: config.Single("10%")}}
	m := config.Machine{CPUs: 8, Memory: 100 << 30}
	st := &State{}
	if l := MachineTick(st, p, m, 5<<30, true, 0, false); len(l) != 1 || !strings.Contains(l[0], "⚠ machine memory") {
		t.Errorf("said: %v", l)
	}
	if l := MachineTick(st, p, m, 4<<30, true, 0, false); len(l) != 0 {
		t.Errorf("nothing while it lasts: %v", l)
	}
	if l := MachineTick(st, p, m, 20<<30, true, 0, false); len(l) != 1 || !strings.Contains(l[0], "back within") {
		t.Errorf("back within: %v", l)
	}
}

func TestProcRows(t *testing.T) {
	t.Run("MNTRS-B28: The watched processes are said with their limits for this machine", func(t *testing.T) {})
	p := &config.Processes{Watch: []config.ProcessWatch{{Name: "workers", Pattern: "jest-worker", MaxAge: "1h",
		MaxCPU: config.Limit{Tiers: []config.LimitTier{{When: &config.LimitWhen{CPUs: ">6"}, Value: "4"}, {Value: "2"}}}}}}
	root := filepath.FromSlash("/p/proj")
	rows := ProcRows(p, []Proc{{PID: 40, PPID: 1, Cmd: "node jest-worker", Cwd: root}}, map[int]ProcStat{40: {Age: 2 * time.Hour, Memory: 1 << 30}},
		[]string{root}, config.Machine{CPUs: 8, Memory: 16 << 30}, 99)
	if len(rows) != 1 || !rows[0].PastAge || rows[0].Memory != 1<<30 || !strings.Contains(rows[0].Limits, "max_cpu 4.0 (cpus >6)") {
		t.Errorf("the process with its limits for this machine: %+v", rows)
	}
}

func TestWatchedPIDs_shellText(t *testing.T) {
	t.Run("MNTRS-B29: A shell whose script only cites the pattern is not watched", func(t *testing.T) {})
	p := &config.Processes{Watch: []config.ProcessWatch{{Name: "s", Pattern: "sleep 98765", MaxAge: "1s"}}}
	for cmd, want := range map[string]bool{
		"sleep 98765": true,
		"/bin/zsh -c source x && eval 'sleep 98765'": false,
		"-zsh -lic sleep 98765":                      false,
		"bash --norc -eo pipefail -c sleep 98765":    false,
		"bash --rcfile /etc/rc -c sleep 98765":       false,
		"/bin/bash /p/sleep 98765":                   true,
		"bash -x run.sh sleep 98765 -c":              true,
		"timeout 5 sleep 98765":                      true,
		"/opt/zshy -c sleep 98765":                   true,
	} {
		if got := len(WatchedPIDs(p, []Proc{{PID: 50, Cmd: cmd}})) == 1; got != want {
			t.Errorf("%q watched = %v, want %v", cmd, got, want)
		}
	}
	root := filepath.FromSlash("/p/proj")
	procs := []Proc{{PID: 50, PPID: 1, Cmd: "/bin/zsh -c eval 'sleep 98765'", Cwd: root}, {PID: 51, PPID: 50, Cmd: "sleep 98765", Cwd: root}}
	stats := map[int]ProcStat{50: {Age: time.Hour}, 51: {Age: time.Hour}}
	found := WatchProcs(&State{}, p, procs, stats, []string{root}, config.Machine{CPUs: 8, Memory: 16 << 30}, 99, time.Now())
	if len(found) != 1 || found[0].PID != 51 {
		t.Errorf("the sleep, never the shell that launched it: %+v", found)
	}
	if WatchedPIDs(nil, procs) != nil {
		t.Error("with nothing declared, none is watched")
	}
}
