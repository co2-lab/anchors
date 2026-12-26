// @anchors
//   code: MCQUC
//   ref: MCQUM

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/co2-lab/anchors/internal/load"
	"github.com/spf13/cobra"
)

func newMachineCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "machine",
		Short: "What this machine — not a project — says of its runs: the queue of its heavy commands",
	}
	cmd.AddCommand(newMachineQueueCmd())
	return cmd
}

func newMachineQueueCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "queue",
		Short: "Show the machine's queue of heavy commands: each class's rule, who holds its slots and who waits",
		Long: `Agents and sessions of many projects run their heavy commands on one machine. The machine's
queue spaces them out by class, whatever project runs them:

  check      anchors check           map-build  anchors map build
  test       anchors test            mutation   anchors mutation
  verify     anchors verify          board      anchors board, anchors panel (one slot each run)
  tool       a gate's external tool (semgrep, osv-scanner, a typecheck…), inside a check

Each class has a mode, kept in ~/.anchors/machine.yaml ($ANCHORS_LOAD_DIR's parent):
  never    (the default) it does not queue
  always   it takes one of its slots before it starts; with them all taken it waits, saying
           every 30 seconds who holds the class — project, command, since when, pid
  auto     it starts at once, and takes its slot once it turns heavy: past --after, its process
           tree above --cpu (percent of one core) or above --memory. The next commands of the
           class then wait behind it.

  anchors machine queue                                   the rules, the slots held, who waits
  anchors machine queue --json                            the same, as anchors.queue/v1
  anchors machine queue set check --mode auto --after 2m --cpu 400% --memory 4GB
  anchors machine queue set map-build --mode always --slots 1
  anchors machine queue clear check                       back to never

A command meets a full class as --queue says (or $ANCHORS_LOAD):
  wait     (the default) it waits for a slot
  try      it leaves at once, exit 75, with one JSON line on stderr naming the class, the run
           holding it and how many wait — for a loop that tries again next round
  off      it runs at once, holding its slot all the same. The commit hook's commands run so: a
           commit never waits, and the others wait for it.
A command another holds the class for — close running test, verify running a tool — does not
wait for its own parent. A slot whose process died is given back. The project's own
` + "`load:`" + ` (CPU and memory per run) still applies inside the slot.`,
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			mc, err := load.LoadMachine()
			if err != nil {
				return err
			}
			st, err := load.Read()
			if err != nil {
				return err
			}
			st = load.Sorted(st)
			if asJSON {
				return json.NewEncoder(os.Stdout).Encode(queueView(mc, st))
			}
			printQueue(mc, st)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the queue as anchors.queue/v1")
	cmd.AddCommand(newMachineQueueSetCmd(), newMachineQueueClearCmd())
	return cmd
}

func newMachineQueueSetCmd() *cobra.Command {
	var r load.ClassRule
	cmd := &cobra.Command{
		Use:   "set <class>",
		Short: "Set a class's rule on this machine: its mode, its slots, and when an auto run turns heavy",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			mc, err := load.LoadMachine()
			if err != nil {
				return err
			}
			if mc.Queue.Classes == nil {
				mc.Queue.Classes = map[string]load.ClassRule{}
			}
			cur := mc.Queue.Classes[args[0]]
			for _, f := range []struct {
				name string
				dst  *string
				v    string
			}{{"mode", &cur.Mode, r.Mode}, {"after", &cur.After, r.After}, {"cpu", &cur.CPU, r.CPU}, {"memory", &cur.Memory, r.Memory}} {
				if c.Flags().Changed(f.name) {
					*f.dst = f.v
				}
			}
			if c.Flags().Changed("slots") {
				cur.Slots = r.Slots
			}
			mc.Queue.Classes[args[0]] = cur
			if err := load.SaveMachine(mc); err != nil {
				return err
			}
			fmt.Printf("✓ %s: %s — written to %s\n", args[0], ruleText(mc.Rule(args[0])), load.MachineFile())
			return nil
		},
	}
	cmd.Flags().StringVar(&r.Mode, "mode", "", "always, auto or never")
	cmd.Flags().IntVar(&r.Slots, "slots", 0, "how many of the class run at once (default 1)")
	cmd.Flags().StringVar(&r.After, "after", "", "auto: turns heavy after this long (90s, 2m)")
	cmd.Flags().StringVar(&r.CPU, "cpu", "", "auto: turns heavy above this CPU of its process tree, in percent of one core (400%)")
	cmd.Flags().StringVar(&r.Memory, "memory", "", "auto: turns heavy above this memory of its process tree (4GB)")
	return cmd
}

func newMachineQueueClearCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clear <class>",
		Short: "Take a class's rule off this machine: it does not queue again",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			mc, err := load.LoadMachine()
			if err != nil {
				return err
			}
			delete(mc.Queue.Classes, args[0])
			if err := load.SaveMachine(mc); err != nil {
				return err
			}
			fmt.Printf("✓ %s: never — it does not queue\n", args[0])
			return nil
		},
	}
}

func ruleText(r load.ClassRule) string {
	s := fmt.Sprintf("%s, %d slot(s)", r.Mode, r.Slots)
	if r.Mode == load.ModeAuto {
		for _, p := range [][2]string{{"after", r.After}, {"cpu", r.CPU}, {"memory", r.Memory}} {
			if p[1] != "" {
				s += fmt.Sprintf(", %s %s", p[0], p[1])
			}
		}
	}
	return s
}

// queueClass is one class of the queue as anchors.queue/v1 writes it.
type queueClass struct {
	Class   string         `json:"class"`
	Rule    load.ClassRule `json:"rule"`
	Holders []load.Holder  `json:"holders"`
	Running []queueRun     `json:"running"`
	Waiting []queueRun     `json:"waiting"`
}

type queueRun struct {
	load.Holder
	Heavy bool `json:"heavy"`
}

type queueDoc struct {
	Protocol string       `json:"protocol"`
	File     string       `json:"file"`
	Classes  []queueClass `json:"classes"`
}

func queueView(mc load.MachineConfig, st load.State) queueDoc {
	doc := queueDoc{Protocol: "anchors.queue/v1", File: load.MachineFile()}
	for _, class := range load.Classes {
		qc := queueClass{Class: class, Rule: mc.Rule(class), Holders: []load.Holder{}, Running: []queueRun{}, Waiting: []queueRun{}}
		for _, l := range st.Leases {
			if l.Class != class {
				continue
			}
			h := load.Holder{Project: l.Project, Command: l.Task, PID: l.PID, Since: l.Since}
			qc.Running = append(qc.Running, queueRun{h, l.Heavy})
			if l.Heavy {
				qc.Holders = append(qc.Holders, h)
			}
		}
		for _, w := range st.Waiters {
			if w.Class == class {
				qc.Waiting = append(qc.Waiting, queueRun{Holder: load.Holder{Project: w.Project, Command: w.Task, PID: w.PID, Since: w.Since}})
			}
		}
		doc.Classes = append(doc.Classes, qc)
	}
	return doc
}

func printQueue(mc load.MachineConfig, st load.State) {
	doc := queueView(mc, st)
	fmt.Printf("machine queue — %s\n", doc.File)
	now := time.Now()
	for _, qc := range doc.Classes {
		fmt.Printf("  %-10s %s · %d of %d slot(s) held\n", qc.Class, ruleText(qc.Rule), len(qc.Holders), qc.Rule.Slots)
		for _, r := range qc.Running {
			state := "light"
			if r.Heavy {
				state = "holds a slot"
			}
			fmt.Printf("      ▸ %s `%s` · %s · %s (pid %d)\n", filepath.Base(r.Project), r.Command, state, now.Sub(r.Since).Round(time.Second), r.PID)
		}
		for _, w := range qc.Waiting {
			fmt.Printf("      … %s `%s` waits · %s (pid %d)\n", filepath.Base(w.Project), w.Command, now.Sub(w.Since).Round(time.Second), w.PID)
		}
	}
}
