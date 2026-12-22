// @anchors
//   code: JRNLD
//   ref: JRNLE

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/journal"
	"github.com/spf13/cobra"
)

func newJournalCmd() *cobra.Command {
	var root, since string
	var limit int
	var asJSON, where bool
	cmd := &cobra.Command{
		Use:   "journal",
		Short: "The runs of Anchors' commands here, one event each: command, step, files, result, session",
		Long: `Each Anchors command run in this project leaves one event: the command, the process
steps it is the work of, the files it was given, the flags by name (never their values),
the branch and commit, the exit and result, what each gate found, the waivers, when it
started and how long it took, and the session — ANCHORS_SESSION, the hosting session's
id from the variable journal.session_env names (else ANCHORS_EXTERNAL_SESSION), and the machine.

The journal lives in git's common folder (every worktree writes to the same one, and
none of it is in the tree), one file per run, and keeps the newest 2000 runs of the
last 30 days (journal.keep, journal.max_age). Whoever shows the work keeps its own
history: it reads with --since the cursor the last answer gave, and a cursor older than
the oldest run kept answers gap: true.

--json prints anchors.journal/v1 (protocols/anchors.journal.v1.schema.json), each run an
anchors.run/v1. journal: {enabled: false} in anchors.yaml keeps no journal.`,
		Example: `  anchors journal                       the latest runs, newest last
  anchors journal --json --since <cursor> the runs after the cursor, for a reader
  anchors journal --where               the folder the journal lives in`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			dir := journal.Dir(absRoot)
			if where {
				fmt.Println(dir)
				return nil
			}
			l, err := journal.Read(dir, since, 0)
			if err != nil {
				return err
			}
			if limit > 0 && len(l.Runs) > limit {
				if asJSON {
					l.Runs = l.Runs[:limit]
					l.Cursor = l.Runs[len(l.Runs)-1].ID
				} else {
					l.Runs = l.Runs[len(l.Runs)-limit:]
				}
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(l)
			}
			if l.Gap {
				fmt.Println("⚠ runs after the cursor were trimmed before this read")
			}
			if len(l.Runs) == 0 {
				fmt.Println("no run in the journal yet —", dir)
				return nil
			}
			for _, r := range l.Runs {
				mark := "✓"
				if r.Result != "ok" {
					mark = "✗"
				}
				line := fmt.Sprintf("%s %s  %-28s %6dms", mark, r.StartedAt.Local().Format("01-02 15:04:05"), r.Command, r.DurationMs)
				if len(r.Steps) > 0 {
					line += "  " + strings.Join(r.Steps, ",")
				}
				if r.Session.Anchors != "" || r.Session.External != "" {
					line += "  [" + strings.Trim(r.Session.Anchors+" "+r.Session.External, " ") + "]"
				}
				fmt.Println(line)
				for _, f := range r.Findings {
					if f.Blocking > 0 {
						fmt.Printf("      %s: %d blocking\n", f.Gate, f.Blocking)
					}
				}
			}
			fmt.Printf("\ncursor %s\n", l.Cursor)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&since, "since", "", "only the runs after this cursor (the id of a run)")
	cmd.Flags().IntVar(&limit, "limit", 20, "at most this many runs (0 for all): the newest in text, the oldest after the cursor in --json")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print anchors.journal/v1, for a reader that keeps the history")
	cmd.Flags().BoolVar(&where, "where", false, "print the folder the journal lives in")
	return cmd
}
