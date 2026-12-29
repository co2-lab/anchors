// @anchors
//   code: PRINC
//   ref: MNTRS

package runs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
)

// ProcCloseGrace is how long a process asked to end has before it is ended by force.
const ProcCloseGrace = 10 * time.Second

// procSeen is what the monitor keeps of a watched process between ticks: its CPU seconds and
// when they were read — the next tick's rate comes from them —, since when it is over a memory
// or CPU limit, what was said of it, and when it was asked to end.
type procSeen struct {
	CPU       float64   `json:"cpu"`
	At        time.Time `json:"at"`
	OverSince time.Time `json:"over_since,omitempty"`
	Said      string    `json:"said,omitempty"`
	AskedAt   time.Time `json:"asked_at,omitempty"`
	Watch     string    `json:"watch,omitempty"`
}

// ProcFinding is one watched process past a limit, and what is done about it.
type ProcFinding struct {
	Watch  string
	PID    int
	Cmd    string
	Reason string
	// Close says the project lets Anchors close it (`clear: auto`, the default) and it can be
	// closed here; false only says.
	Close bool
	// Why is why it is not closed, when it is not.
	Why string
}

// Closed is one process the monitor ended, as recorded.
type Closed struct {
	At     time.Time `json:"at"`
	Watch  string    `json:"watch"`
	PID    int       `json:"pid"`
	Cmd    string    `json:"cmd"`
	Reason string    `json:"reason"`
	Forced bool      `json:"forced,omitempty"`
}

// ClosedFile is where each process the monitor ended is recorded.
// @no-rule: the path of the closed processes' record, read by the report
func ClosedFile(root string) string { return filepath.Join(root, ".anchors", "procs-closed.jsonl") }

// WatchProcs finds the watched processes past a limit: a process of the project — its folder
// under the root or one of its worktrees, read from the system — whose own command line
// (ownCommand) a declared pattern matches, that lived past `max_age`, or stayed over `max_memory` or `max_cpu` for the
// whole `sustained` window. The monitor itself and what it runs under are never watched, nor a
// process whose folder the system does not say: it cannot be told to be the project's. The
// limits are read for this machine (Limit).
func WatchProcs(st *State, p *config.Processes, procs []Proc, stats map[int]ProcStat, dirs []string, m config.Machine, self int, now time.Time) []ProcFinding {
	if p == nil || len(p.Watch) == 0 {
		return nil
	}
	if st.Procs == nil {
		st.Procs = map[int]*procSeen{}
	}
	above := ancestors(procs, self)
	var out []ProcFinding
	alive := map[int]bool{}
	for _, pr := range procs {
		if pr.PID <= 1 || pr.PID == self || above[pr.PID] || !underAny(pr.Cwd, dirs) {
			continue
		}
		w, ok := matchWatch(p.Watch, pr.Cmd)
		if !ok {
			continue
		}
		alive[pr.PID] = true
		seen := st.Procs[pr.PID]
		if seen == nil {
			seen = &procSeen{CPU: pr.CPU, At: now, Watch: w.Name}
			st.Procs[pr.PID] = seen
		}
		rate := -1.0
		if dt := now.Sub(seen.At).Seconds(); dt > 0 && pr.CPU >= seen.CPU {
			rate = (pr.CPU - seen.CPU) / dt
		}
		seen.CPU, seen.At = pr.CPU, now
		stat := stats[pr.PID]
		reason := ""
		if max := w.MaxAgeFor(); max > 0 && stat.Age >= max {
			reason = fmt.Sprintf("alive %s, past max_age %s", disk.Age(stat.Age), disk.Age(max))
		}
		over := ""
		if lim, tier, ok := w.MaxMemory.Bytes(m, m.Memory); ok && stat.Memory > lim {
			over = fmt.Sprintf("holds %s, over max_memory %s (%s)", disk.Size(stat.Memory), disk.Size(lim), tier)
		}
		if lim, tier, ok := w.MaxCPU.Count(m, m.CPUs); ok && rate > lim {
			over = fmt.Sprintf("keeps %.1f CPU busy, over max_cpu %.1f (%s)", rate, lim, tier)
		}
		if over == "" {
			seen.OverSince = time.Time{}
		} else if seen.OverSince.IsZero() {
			seen.OverSince = now
		} else if now.Sub(seen.OverSince) >= w.SustainedFor() && reason == "" {
			reason = over + " for " + disk.Age(now.Sub(seen.OverSince))
		}
		if reason == "" {
			continue
		}
		f := ProcFinding{Watch: w.Name, PID: pr.PID, Cmd: pr.Cmd, Reason: reason, Close: w.AutoClose()}
		if !w.AutoClose() {
			f.Why = "clear: never — only said"
		} else if runtime.GOOS == "windows" {
			f.Close, f.Why = false, "the processes' folders cannot be read on Windows — only said"
		}
		out = append(out, f)
	}
	for pid := range st.Procs {
		if !alive[pid] {
			delete(st.Procs, pid)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].PID < out[b].PID })
	return out
}

// ProcLines says each finding once, and closes what may be closed: asked to end first, ended
// by force after ProcCloseGrace if it is still there. Each process closed is recorded.
func ProcLines(st *State, root string, found []ProcFinding, now time.Time, terminate, kill func(int) error) []string {
	var lines []string
	for _, f := range found {
		seen := st.Procs[f.PID]
		if seen == nil {
			continue
		}
		if !f.Close {
			if seen.Said == "" {
				lines = append(lines, fmt.Sprintf("⚠ process %s pid %d %s — %s", f.Watch, f.PID, f.Reason, f.Why))
				seen.Said = f.Reason
			}
			continue
		}
		switch {
		case seen.AskedAt.IsZero():
			seen.AskedAt = now
			seen.Said = f.Reason
			if err := terminate(f.PID); err != nil {
				lines = append(lines, fmt.Sprintf("⚠ process %s pid %d %s — could not be asked to end: %v", f.Watch, f.PID, f.Reason, err))
				continue
			}
			lines = append(lines, fmt.Sprintf("✗ process %s pid %d %s — asked to end (clear: auto)", f.Watch, f.PID, f.Reason))
			_ = recordClosed(root, Closed{At: now, Watch: f.Watch, PID: f.PID, Cmd: f.Cmd, Reason: f.Reason})
		case now.Sub(seen.AskedAt) >= ProcCloseGrace:
			if err := kill(f.PID); err == nil {
				lines = append(lines, fmt.Sprintf("✗ process %s pid %d did not end when asked — ended by force", f.Watch, f.PID))
				_ = recordClosed(root, Closed{At: now, Watch: f.Watch, PID: f.PID, Cmd: f.Cmd, Reason: f.Reason, Forced: true})
			}
			seen.AskedAt = now.Add(time.Hour) // not forced again each tick
		}
	}
	return lines
}

func recordClosed(root string, c Closed) error {
	if err := os.MkdirAll(filepath.Dir(ClosedFile(root)), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(ClosedFile(root), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.Marshal(c)
	_, err = f.Write(append(b, '\n'))
	return err
}

// WatchedPIDs are the processes a declared pattern matches, of any project: the ones whose
// folder and memory are worth asking the system for.
func WatchedPIDs(p *config.Processes, procs []Proc) []int {
	if p == nil {
		return nil
	}
	var pids []int
	for _, pr := range procs {
		if _, ok := matchWatch(p.Watch, pr.Cmd); ok {
			pids = append(pids, pr.PID)
		}
	}
	return pids
}

// commandShells are the shells that take a script as text, after `-c`.
var commandShells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true, "fish": true}

// ownCommand is the part of a command line that says what the process itself is: of a shell
// given its script as text (`zsh -c '…'`), the shell and its options, without the text. What the
// text names is run by the shell's children, each a process of its own; the shell may be an
// agent's, only citing the name. A shell running a script file keeps its whole line.
func ownCommand(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 || !commandShells[strings.TrimPrefix(filepath.Base(f[0]), "-")] {
		return cmd
	}
	for i := 1; i < len(f); i++ {
		o := f[i]
		switch {
		case len(o) < 2 || o[0] != '-' && o[0] != '+':
			return cmd // the script file
		case strings.HasPrefix(o, "--"):
			if o == "--rcfile" || o == "--init-file" {
				i++ // its file
			}
		case o[0] == '-' && strings.Contains(o, "c"):
			return strings.Join(f[:i+1], " ")
		case strings.HasSuffix(o, "o") || strings.HasSuffix(o, "O"):
			i++ // the option's name: -o pipefail
		}
	}
	return cmd
}

func matchWatch(ws []config.ProcessWatch, cmd string) (config.ProcessWatch, bool) {
	cmd = ownCommand(cmd)
	for _, w := range ws {
		if re := w.Regexp(); re != nil && re.MatchString(cmd) {
			return w, true
		}
	}
	return config.ProcessWatch{}, false
}

// ancestors are the processes above self: the shell and the agent the monitor runs under.
func ancestors(procs []Proc, self int) map[int]bool {
	parent := map[int]int{}
	for _, p := range procs {
		parent[p.PID] = p.PPID
	}
	out := map[int]bool{}
	for pid := parent[self]; pid > 1 && !out[pid]; pid = parent[pid] {
		out[pid] = true
	}
	return out
}

func underAny(cwd string, dirs []string) bool {
	if cwd == "" {
		return false
	}
	c := filepath.Clean(cwd)
	for _, d := range dirs {
		d = filepath.Clean(d)
		if c == d || len(c) > len(d) && c[:len(d)+1] == d+string(filepath.Separator) {
			return true
		}
	}
	return false
}

// MachineTick says each machine limit the project declared that is past — the free memory
// below `warn_free_memory`, the load past `warn_load` — once, while it lasts, and again when it
// is back within.
func MachineTick(st *State, p *config.Processes, m config.Machine, free int64, hasFree bool, load float64, hasLoad bool) []string {
	if p == nil || p.Machine == nil {
		return nil
	}
	now := map[string]string{}
	if lim, tier, ok := p.Machine.WarnFreeMemory.Bytes(m, m.Memory); ok && hasFree && free < lim {
		now["memory"] = fmt.Sprintf("memory %s free, below warn_free_memory %s (%s)", disk.Size(free), disk.Size(lim), tier)
	}
	if lim, tier, ok := p.Machine.WarnLoad.Count(m, m.CPUs); ok && hasLoad && load > lim {
		now["load"] = fmt.Sprintf("load %.1f, past warn_load %.1f (%s)", load, lim, tier)
	}
	var lines []string
	for _, k := range []string{"memory", "load"} {
		_, was := st.MachineSaid[k]
		cur, is := now[k]
		switch {
		case is && !was:
			lines = append(lines, "⚠ machine "+cur)
		case was && !is:
			lines = append(lines, "✓ machine "+st.MachineSaid[k]+" — back within")
		}
	}
	st.MachineSaid = now
	if len(now) == 0 {
		st.MachineSaid = nil
	}
	return lines
}

// ProcRow is a watched process as `anchors load --procs` and the doctor say it.
type ProcRow struct {
	Watch string
	PID   int
	Cmd   string
	Age   time.Duration
	// Memory is what it answers for: resident, compressed and swapped out.
	Memory int64
	// PastAge says it lived past its max_age; Limits says the limits read for this machine.
	PastAge bool
	Limits  string
}

// ProcRows are the project's processes a declared pattern matches, with their age, memory and
// limits for this machine — what a single reading can say; whether one stays over a memory or
// CPU limit takes the monitor's ticks.
func ProcRows(p *config.Processes, procs []Proc, stats map[int]ProcStat, dirs []string, m config.Machine, self int) []ProcRow {
	if p == nil {
		return nil
	}
	above := ancestors(procs, self)
	var out []ProcRow
	for _, pr := range procs {
		if pr.PID <= 1 || pr.PID == self || above[pr.PID] || !underAny(pr.Cwd, dirs) {
			continue
		}
		w, ok := matchWatch(p.Watch, pr.Cmd)
		if !ok {
			continue
		}
		st := stats[pr.PID]
		out = append(out, ProcRow{Watch: w.Name, PID: pr.PID, Cmd: pr.Cmd, Age: st.Age, Memory: st.Memory,
			PastAge: w.MaxAgeFor() > 0 && st.Age >= w.MaxAgeFor(), Limits: LimitsFor(w, m)})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Age > out[b].Age })
	return out
}

// LimitsFor says a watched kind's limits as they read on this machine, each with the tier it
// came from.
func LimitsFor(w config.ProcessWatch, m config.Machine) string {
	var parts []string
	if d := w.MaxAgeFor(); d > 0 {
		parts = append(parts, "max_age "+disk.Age(d))
	}
	if b, tier, ok := w.MaxMemory.Bytes(m, m.Memory); ok {
		parts = append(parts, fmt.Sprintf("max_memory %s (%s)", disk.Size(b), tier))
	}
	if c, tier, ok := w.MaxCPU.Count(m, m.CPUs); ok {
		parts = append(parts, fmt.Sprintf("max_cpu %.1f (%s)", c, tier))
	}
	if !w.AutoClose() {
		parts = append(parts, "clear: never")
	}
	return strings.Join(parts, ", ")
}

// ReadProcRows reads the system now and says the project's watched processes (ProcRows), the
// machine they were read on, and false when the process table cannot be read.
func ReadProcRows(root string, cfg *config.Config, machine config.Machine) ([]ProcRow, bool) {
	if cfg == nil || cfg.Processes == nil {
		return nil, true
	}
	procs, err := ListProcs()
	if err != nil {
		return nil, false
	}
	pids := WatchedPIDs(cfg.Processes, procs)
	cwds := Cwds(pids)
	for i := range procs {
		if c, ok := cwds[procs[i].PID]; ok {
			procs[i].Cwd = c
		}
	}
	var wt *config.DiskWorktrees
	if cfg.Disk != nil {
		wt = cfg.Disk.Worktrees
	}
	return ProcRows(cfg.Processes, procs, WithFootprint(Stats(), pids), disk.WorktreeDirs(root, wt), machine, os.Getpid()), true
}
