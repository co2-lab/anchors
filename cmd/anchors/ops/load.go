// @anchors
//   code: LDCMV
//   ref: LDCMS

package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/load"
	"github.com/spf13/cobra"
)

// A run that waits looks like a hang unless something says what it waits for. `anchors load`
// shows the machine's capacity, the runs holding it and the runs waiting, from every worktree
// and project on the machine.

func newLoadCmd() *cobra.Command {
	var asJSON, showDisk, measure bool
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
doctor and the check read the saved measure. ` + "`anchors guide disk`" + ` says how to declare.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if showDisk || measure {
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
