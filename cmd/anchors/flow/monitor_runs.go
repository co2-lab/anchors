// @anchors
//   code: MRCMN
//   ref: MNRNM

package flow

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/runs"
	"github.com/spf13/cobra"
)

// RunsProtocol is the long runs as one versioned document, in the envelope the board's
// protocol uses (BRDPS): what runs now on this machine for the project, and what ended
// lately. One read of the records and the process table — no monitor loop needs to run.
const RunsProtocol = "anchors.runs/v1"

// RunsReport is `anchors monitor runs --json`.
type RunsReport struct {
	Protocol    string `json:"protocol"`
	GeneratedAt string `json:"generatedAt"`
	// Since is how far back an ended run is still listed, as a Go duration; the latest
	// ended run of each kind is listed even when older.
	Since string    `json:"since"`
	Runs  []RunItem `json:"runs"`
}

// RunItem is one run. Progress and target are not known yet and are left out, never guessed.
type RunItem struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Command string `json:"command"`
	// By is who wrote the record: anchors, agent, run or os.
	By      string `json:"by"`
	Session string `json:"session,omitempty"`
	Agent   string `json:"agent,omitempty"`
	PID     int    `json:"pid,omitempty"`
	// Alive says the process is in the process table now; false for an ended run. A run
	// recorded with no process is looked for in the process table, as the monitor does.
	Alive     bool   `json:"alive"`
	StartedAt string `json:"startedAt"`
	EndedAt   string `json:"endedAt,omitempty"`
	Exit      *int   `json:"exit,omitempty"`
	// Outcome is passed (exit 0), failed (another exit), killed (ended by a signal) or
	// unknown (ended with no exit known); "" while it runs.
	Outcome string `json:"outcome"`
	Summary string `json:"summary,omitempty"`
	// LastOutputAt is when the run's output last changed, "" when it has no output file.
	LastOutputAt string `json:"lastOutputAt,omitempty"`
	// State is running, stalled, died or ended: the monitor's last reading, with what this
	// read sees over it — a process gone without an end recorded died.
	State string `json:"state"`
	// StallAfterSeconds is how long the run may stay quiet before the monitor says it stalled.
	StallAfterSeconds int `json:"stallAfterSeconds"`
}

// runsProbe is what the report reads of the machine; tests replace it.
type runsProbe struct {
	stallAfter func(command string) time.Duration
	alive      func(pid int) bool
	modTime    func(path string) (time.Time, bool)
	readRuns   func(root string) []runs.Run
	// locate finds the processes of runs recorded with none, by run id.
	locate func(root string, commands map[string]string, claimed map[int]bool) map[string]int
}

func liveProbe(cfg *config.Config) (runsProbe, error) {
	set, err := runs.Configure(cfg)
	if err != nil {
		return runsProbe{}, err
	}
	return runsProbe{
		stallAfter: func(command string) time.Duration { return runs.StallAfter(set.Runners, set.Timing, command) },
		alive:      runs.Alive,
		modTime: func(path string) (time.Time, bool) {
			st, err := os.Stat(path)
			if err != nil {
				return time.Time{}, false
			}
			return st.ModTime(), true
		},
		readRuns: runs.List,
		locate: func(root string, commands map[string]string, claimed map[int]bool) map[string]int {
			return runs.Locate(root, set.Runners, commands, claimed)
		},
	}, nil
}

// runsReport lists the runs still going, those ended within since, and the latest ended run
// of each kind however old, by start time.
func runsReport(root string, p runsProbe, since time.Duration, now time.Time) RunsReport {
	rep := RunsReport{Protocol: RunsProtocol, GeneratedAt: now.UTC().Format(time.RFC3339), Since: since.String(), Runs: []RunItem{}}
	all := p.readRuns(root)
	pidless, claimed := map[string]string{}, map[int]bool{}
	for _, r := range all {
		switch {
		case r.Done():
		case r.PID == 0 && now.Sub(lastSign(r, p)) <= since:
			pidless[r.ID] = r.Command
		case r.PID > 0:
			claimed[r.PID] = true
		}
	}
	found := p.locate(root, pidless, claimed)
	for i := range all {
		if pid, ok := found[all[i].ID]; ok {
			all[i].PID = pid
		}
	}
	latest := map[string]string{}
	for _, r := range all {
		if r.Done() {
			if id, ok := latest[r.Kind]; !ok || endedOf(all, id).Before(*r.Ended) {
				latest[r.Kind] = r.ID
			}
		}
	}
	for _, r := range all {
		if r.Done() && now.Sub(*r.Ended) > since && latest[r.Kind] != r.ID {
			continue
		}
		// A run with no end recorded and no live process to show for it — its process gone,
		// or never found — is listed while its last sign of life is within since: a record
		// left behind by a process killed mid-run would otherwise run forever.
		if !r.Done() && (r.PID == 0 || !p.alive(r.PID)) && now.Sub(lastSign(r, p)) > since {
			continue
		}
		kind := r.Kind
		if kind == "" {
			kind = "other"
		}
		it := RunItem{ID: r.ID, Kind: kind, Name: r.Name, Command: r.Command, By: r.By, Session: r.Session,
			Agent: r.Agent, PID: r.PID, StartedAt: r.Started.UTC().Format(time.RFC3339), Exit: r.Exit, Summary: r.Summary,
			StallAfterSeconds: int(p.stallAfter(r.Command).Seconds())}
		if r.Output != "" {
			if mt, ok := p.modTime(r.Output); ok {
				it.LastOutputAt = mt.UTC().Format(time.RFC3339)
			}
		}
		switch {
		case r.Done():
			it.EndedAt = r.Ended.UTC().Format(time.RFC3339)
			it.State = runs.StateEnded
			if r.State == runs.StateDied {
				it.State = runs.StateDied
			}
			it.Outcome = outcomeOf(r.Exit)
		case r.PID == 0:
			// Recorded with no process, and none found now: it ran and is gone, how unknown.
			it.State, it.Outcome = runs.StateEnded, "unknown"
		case !p.alive(r.PID):
			it.State, it.Outcome = runs.StateDied, "unknown"
		default:
			it.Alive = true
			it.State = runs.StateRunning
			if r.State == runs.StateStalled {
				it.State = runs.StateStalled
			}
		}
		rep.Runs = append(rep.Runs, it)
	}
	return rep
}

// lastSign is the latest of a run's start and its output's last change.
func lastSign(r runs.Run, p runsProbe) time.Time {
	last := r.Started
	if r.Output != "" {
		if mt, ok := p.modTime(r.Output); ok && mt.After(last) {
			last = mt
		}
	}
	return last
}

func endedOf(all []runs.Run, id string) time.Time {
	for _, r := range all {
		if r.ID == id && r.Ended != nil {
			return *r.Ended
		}
	}
	return time.Time{}
}

// outcomeOf normalizes an ended run's exit: -1 is how a process ended by a signal reports.
func outcomeOf(exit *int) string {
	switch {
	case exit == nil:
		return "unknown"
	case *exit == 0:
		return "passed"
	case *exit < 0:
		return "killed"
	}
	return "failed"
}

func newMonitorRunsCmd() *cobra.Command {
	var root, since string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "runs",
		Short: "List the long runs going now and those ended lately, in one read",
		Long: `Lists the project's long runs recorded in .anchors/runs/ — test suites, mutation runs,
builds, Anchors' own long commands —: those still going, those ended within --since, and the
latest ended run of each kind however old. It
reads once: whether a process is alive comes from the process table now, and a stall is the
monitor's last reading, so a stall is only said while "anchors monitor" runs.

With --json, writes anchors.runs/v1.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			w, err := time.ParseDuration(since)
			if err != nil || w < 0 {
				return fmt.Errorf("--since %q is not a duration (e.g. 1h, 30m)", since)
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			probe, err := liveProbe(cfg)
			if err != nil {
				return err
			}
			rep := runsReport(absRoot, probe, w, time.Now())
			if asJSON {
				return writeRunsJSON(cmd.OutOrStdout(), rep)
			}
			fmt.Fprint(cmd.OutOrStdout(), runsText(rep))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&since, "since", "1h", "how far back an ended run is still listed")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the runs as anchors.runs/v1")
	return cmd
}

func writeRunsJSON(w io.Writer, rep RunsReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// runsText is the report for a person: one line a run.
func runsText(rep RunsReport) string {
	if len(rep.Runs) == 0 {
		return fmt.Sprintf("no run going, and none ended in the last %s\n", rep.Since)
	}
	out := ""
	for _, r := range rep.Runs {
		line := fmt.Sprintf("%-9s %s — %s (since %s)", r.State, r.Name, runs.Brief(r.Command), r.StartedAt)
		if r.Outcome != "" {
			line += " " + r.Outcome
		}
		out += line + "\n"
	}
	return out
}
