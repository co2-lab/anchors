// @anchors
//   code: LDCMV
//   ref: LDCMS

package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/load"
	"github.com/co2-lab/anchors/internal/machine"
	"github.com/co2-lab/anchors/internal/runs"
	"github.com/spf13/cobra"
)

// A run that waits looks like a hang unless something says what it waits for. `anchors load`
// shows the machine's capacity, the runs holding it and the runs waiting, from every worktree
// and project on the machine.

func newLoadCmd() *cobra.Command {
	var asJSON, showDisk, measure, clear, dryRun, auto, showProcs bool
	cmd := &cobra.Command{
		Use:   "load",
		Short: "Show what the machine lends its runs, the runs holding it and the runs waiting (`load:`)",
		Long: `The heavy runs of a project that declares ` + "`load:`" + ` — its test and mutation suites, its
project and batch tools — wait in a queue shared by every worktree and project on the machine:
each states what it costs, in CPUs and memory, and starts when that fits in what the machine
has free. A run that waited past its limit stops the admission of new runs until it fits.
The commit hook jumps the queue, and CI skips it unless ` + "`load.ci`" + ` asks for it.

  capacity   the machine's CPUs and memory, minus a reserve left to whoever uses it
             ($ANCHORS_LOAD_CAPACITY=cpu=8,memory=16GB sets it)
  running    each run holding the machine: project, task, level, cost, since when
  waiting    each run waiting, how long, and whether it waited past its limit

With --disk, what the project holds on disk instead: the free space of its volume, each output
the project declares in ` + "`disk.watch`" + ` (its size, its level on the ruler cache < build < record
< work, how much of it is idle), and its worktrees — size, last activity, and what in each exists
nowhere else. Measuring walks every file, and --measure does it and saves it in .anchors/; the
doctor and the check read the saved measure. ` + "`anchors guide disk`" + ` says how to declare.

With --disk --clear, it removes the idle places of the ` + "`cache`" + ` and ` + "`build`" + ` items, least important
first and the largest first — never a ` + "`record`" + ` or ` + "`work`" + `, never in a worktree with work pending,
never a place a process works in or under which git tracks a file, each confronted again before
it goes and recorded in .anchors/disk-cleared.jsonl. --dry-run says what it would remove and
what it keeps, and why. --auto is the monitor's: only the items with ` + "`clear: auto`" + `, only when the
volume is below ` + "`clear_below`" + `, and only until it is back above ` + "`warn_free`" + `.

With --procs, the processes the project declares in ` + "`processes:`" + ` — each with its age, its memory
and its limits as they read on this machine, the tier a limit came from —, and the machine's free
memory and load against the limits declared for it. The monitor watches them and closes, by
default, a process past a limit; ` + "`anchors guide processes`" + ` says how to declare.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if showProcs {
				return runProcs(cmd)
			}
			if showDisk || measure || clear {
				if clear {
					return runDiskClear(cmd, dryRun, auto)
				}
				return runDisk(cmd, measure)
			}
			st, err := load.Read()
			if err != nil {
				return err
			}
			if asJSON {
				return printLoadJSON(cmd.OutOrStdout(), st, load.MachineCapacity())
			}
			printLoad(cmd.OutOrStdout(), load.Sorted(st), load.MachineCapacity(), time.Now())
			return nil
		},
	}
	cmd.Flags().BoolVar(&showDisk, "disk", false, "say what the project holds on disk: its volume, the outputs `disk.watch` declares, its worktrees")
	cmd.Flags().BoolVar(&showProcs, "procs", false, "say the project's processes `processes:` watches — age, memory, limits for this machine — and the machine's free memory and load against its limits")
	cmd.Flags().BoolVar(&clear, "clear", false, "with --disk, remove the idle places of the cache and build items, guarded (see above)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "with --clear, say what would be removed and what is kept, and why, removing nothing")
	cmd.Flags().BoolVar(&auto, "auto", false, "with --clear, the monitor's clearing: only `clear: auto` items, only below `clear_below`, until above `warn_free`")
	cmd.Flags().BoolVar(&measure, "measure", false, "with --disk, walk the project and its worktrees now and save the measure (minutes on a large project)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the capacity and what the runs hold as JSON — what another machine reads to place a run here")
	return cmd
}

func printLoad(w io.Writer, st load.State, capacity load.Capacity, now time.Time) {
	used := load.Used(st)
	fmt.Fprintf(w, "capacity   %.0f CPU, %s\n", capacity.CPU, load.Size(capacity.Memory))
	fmt.Fprintf(w, "in use     %.0f CPU, %s\n", used.CPU, load.Size(used.Memory))
	if len(st.Leases) == 0 {
		fmt.Fprintln(w, "running    —")
	}
	for i, l := range st.Leases {
		label := "running "
		if i > 0 {
			label = "        "
		}
		fmt.Fprintf(w, "%s   %s %s (%s: %.0f CPU, %s), for %s, pid %d\n", label,
			filepath.Base(l.Project), l.Task, l.Level, l.Cost.CPU, load.Size(l.Cost.Memory), now.Sub(l.Since).Round(time.Second), l.PID)
	}
	if len(st.Waiters) == 0 {
		fmt.Fprintln(w, "waiting    —")
	}
	for i, l := range st.Waiters {
		label := "waiting "
		if i > 0 {
			label = "        "
		}
		waited := now.Sub(l.Since)
		past := ""
		if waited.Seconds() > l.Limit {
			past = " — past its limit: no new run starts until it fits"
		}
		fmt.Fprintf(w, "%s   %s %s (%s: %.0f CPU, %s), for %s, pid %d%s\n", label,
			filepath.Base(l.Project), l.Task, l.Level, l.Cost.CPU, load.Size(l.Cost.Memory), waited.Round(time.Second), l.PID, past)
	}
}

// printLoadJSON is the capacity and what the runs hold, as JSON: what another machine's Anchors
// reads to place a run here (RMRNR).
func printLoadJSON(w io.Writer, st load.State, capacity load.Capacity) error {
	used := load.Used(st)
	return json.NewEncoder(w).Encode(map[string]any{
		"cpu": capacity.CPU, "memory": capacity.Memory, "used_cpu": used.CPU, "used_memory": used.Memory,
		"running": len(st.Leases), "waiting": len(st.Waiters),
	})
}

// runDisk says what the project holds on disk, measuring it first when asked.
func runDisk(cmd *cobra.Command, measure bool) error {
	root := common.ProjectRoot(cmd)
	if root == "" {
		return fmt.Errorf("no anchors.yaml here or above: --disk measures a project")
	}
	cfg, err := common.LoadConfig(root)
	if err != nil {
		return err
	}
	var d *config.DiskWatch
	if cfg != nil {
		d = cfg.Disk
	}
	now := time.Now()
	vol, err := disk.Free(root)
	if err != nil {
		return err
	}
	snap, err := disk.Load(root)
	if err != nil {
		return err
	}
	if measure {
		s := disk.Measure(root, d, now)
		if err := disk.Save(root, s); err != nil {
			return err
		}
		snap = &s
	}
	w := cmd.OutOrStdout()
	for _, l := range disk.Lines(snap, vol, d, now) {
		fmt.Fprintln(w, l)
	}
	for _, warn := range disk.Warnings(snap, vol, d, now) {
		fmt.Fprintf(w, "⚠ %s: %s\n", warn.Subject, warn.Detail)
		for _, sg := range warn.Suggest {
			fmt.Fprintf(w, "    %s\n", sg)
		}
	}
	return nil
}

// runDiskClear removes — or, dry, says it would — the idle places the clearing may take.
func runDiskClear(cmd *cobra.Command, dryRun, auto bool) error {
	root := common.ProjectRoot(cmd)
	if root == "" {
		return fmt.Errorf("no anchors.yaml here or above: --clear clears a project")
	}
	cfg, err := common.LoadConfig(root)
	if err != nil {
		return err
	}
	if cfg == nil || cfg.Disk == nil {
		return fmt.Errorf("the project declares no `disk:` — nothing is clearable until it names its outputs: `anchors guide disk`")
	}
	d := cfg.Disk
	w := cmd.OutOrStdout()
	now := time.Now()
	vol, err := disk.Free(root)
	if err != nil {
		return err
	}
	var need int64
	if auto {
		below := d.ClearBelowBytes(machine.This(), vol.Total)
		if below == 0 || vol.Free >= below {
			fmt.Fprintf(w, "volume %s free, not below clear_below — nothing to clear\n", disk.Size(vol.Free))
			return nil
		}
		need = d.WarnFreeBytes(machine.This(), vol.Total) - vol.Free
	}
	snap, err := disk.Load(root)
	if err != nil {
		return err
	}
	if snap == nil {
		return fmt.Errorf("nothing measured yet: `anchors load --disk --measure` first — the clearing removes only what a measure found")
	}
	plan, kept := disk.Plan(snap, d, root, now, auto, need)
	if dryRun {
		var total int64
		for _, r := range plan {
			total += r.Bytes
			fmt.Fprintf(w, "would remove  %s  %s (%s, %s)%s\n", r.Path, disk.Size(r.Bytes), r.Item, r.Level, again(r.Regenerate))
		}
		for _, k := range kept {
			fmt.Fprintf(w, "keeps         %s — %s\n", k.Path, k.Reason)
		}
		fmt.Fprintf(w, "%d place(s), %s — nothing removed (--dry-run)\n", len(plan), disk.Size(total))
		return nil
	}
	done, left := disk.Clear(plan, root, now, auto, diskGuard())
	disk.Forget(snap, done)
	if len(done) > 0 {
		_ = disk.Save(root, *snap)
	}
	var freed int64
	for _, c := range done {
		freed += c.Bytes
		fmt.Fprintf(w, "removed  %s  %s (%s, %s)%s\n", c.Path, disk.Size(c.Bytes), c.Item, c.Level, again(c.Regenerate))
	}
	for _, k := range append(kept, left...) {
		fmt.Fprintf(w, "kept     %s — %s\n", k.Path, k.Reason)
	}
	fmt.Fprintf(w, "%d place(s) removed, %s freed — recorded in .anchors/disk-cleared.jsonl\n", len(done), disk.Size(freed))
	return nil
}

func again(cmd string) string {
	if cmd == "" {
		return ""
	}
	return " — made again with `" + cmd + "`"
}

// diskGuard says a place is in use when a process works inside it, names it in its command
// line, or — for a place inside a worktree — works anywhere in that worktree. Where the system
// does not say the processes' folders, every place is taken as in use: the clearing cannot
// tell, and it does not guess.
func diskGuard() disk.Guard {
	procs, err := runs.ListProcs()
	pids := make([]int, 0, len(procs))
	for _, p := range procs {
		pids = append(pids, p.PID)
	}
	cwds := runs.Cwds(pids)
	self := os.Getpid()
	return disk.Guard{InUse: func(abs string) (bool, string) {
		if err != nil {
			return true, "the process table could not be read"
		}
		if len(cwds) == 0 && len(procs) > 0 {
			return true, "the processes' folders cannot be read on this system"
		}
		// The system says a process's folder with its links resolved: so is the place.
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = real
		}
		top := worktreeTop(abs)
		for _, p := range procs {
			if p.PID == self {
				continue
			}
			cwd := cwds[p.PID]
			if cwd != "" && (insideDir(cwd, abs) || (top != "" && insideDir(cwd, top))) {
				return true, fmt.Sprintf("process %d works there", p.PID)
			}
			if strings.Contains(p.Cmd, abs) {
				return true, fmt.Sprintf("process %d names it", p.PID)
			}
		}
		return false, ""
	}}
}

// worktreeTop is the top of the worktree a path lies in — a folder holding a `.git` file, as a
// worktree has —; "" for the main checkout, whose `.git` is a folder.
func worktreeTop(p string) string {
	for d := filepath.Dir(p); d != filepath.Dir(d); d = filepath.Dir(d) {
		if info, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			if info.IsDir() {
				return ""
			}
			return d
		}
	}
	return ""
}

func insideDir(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// runProcs says the project's watched processes and the machine against its limits.
func runProcs(cmd *cobra.Command) error {
	root := common.ProjectRoot(cmd)
	if root == "" {
		return fmt.Errorf("no anchors.yaml here or above: --procs reads a project")
	}
	cfg, err := common.LoadConfig(root)
	if err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	m := config.Machine{CPUs: float64(runtime.NumCPU()), Memory: machine.TotalMemory()}
	fmt.Fprintf(w, "machine    %.0f CPU, %s\n", m.CPUs, disk.Size(m.Memory))
	if free, ok := machine.FreeMemory(); ok {
		fmt.Fprintf(w, "free       %s of memory\n", disk.Size(free))
	}
	if cfg == nil || cfg.Processes == nil {
		fmt.Fprintln(w, "processes  — the project declares no `processes:` (`anchors guide processes`)")
		return nil
	}
	if mach := cfg.Processes.Machine; mach != nil {
		if b, tier, ok := mach.WarnFreeMemory.Bytes(m, m.Memory); ok {
			fmt.Fprintf(w, "warned     below %s free memory (%s)\n", disk.Size(b), tier)
		}
		if c, tier, ok := mach.WarnLoad.Count(m, m.CPUs); ok {
			fmt.Fprintf(w, "warned     past a load of %.1f (%s)\n", c, tier)
		}
	}
	for _, pw := range cfg.Processes.Watch {
		fmt.Fprintf(w, "watch      %s /%s/ — %s\n", pw.Name, pw.Pattern, runs.LimitsFor(pw, m))
	}
	rows, ok := runs.ReadProcRows(root, cfg, m)
	if !ok {
		return fmt.Errorf("the process table could not be read")
	}
	if len(rows) == 0 {
		fmt.Fprintln(w, "running    — no watched process of the project")
	}
	for _, r := range rows {
		past := ""
		if r.PastAge {
			past = " ⚠ past max_age"
		}
		fmt.Fprintf(w, "running    %s pid %d, %s old, %s%s — %s\n", r.Watch, r.PID, disk.Age(r.Age), disk.Size(r.Memory), past, clip(r.Cmd))
	}
	return nil
}

func clip(s string) string {
	if r := []rune(s); len(r) > 80 {
		return string(r[:77]) + "..."
	}
	return s
}
