// @anchors
//   code: PCCPR
//   ref: LDCML

package flow

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/roadmap"
	"github.com/spf13/cobra"
)

// `anchors progress` is the only writer of anchors.progress.md:
// each subcommand is one change, made under the file's lock, so agents working in parallel
// never lose each other's, and the file keeps the shape Anchors reads back.

func newProgressTrackCmd() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "progress",
		Short: "Track the project's demands, stages and weighted tasks in anchors.progress.md",
		Long: `Keeps anchors.progress.md, the project's progress: its demands (a plan in development, or any
other piece of work), their optional stages, and their tasks, each with a weight — an estimate
of its effort in the unit anchors.yaml names (progress.unit, default points). Progress is the
done weight over the weight not cancelled. A demand whose plan a freeze covers is left out of
every total — the file's, the roadmap's, the board's —; the file says the weight it leaves out
beside its total: "# Progress — 79% (376/471 points · 58 frozen)". A percentage is floored.

Each item is named by the codes the project already uses, its kind in the id's shape:
  CHKOP       a demand — its plan's code (a demand of no plan gets one, as a file does)
  CHKOP-W01   a stage — the plan's phase
  CHKOP-K12   a task, under its demand's code
  G-01        a group
An id of the old format (D13, D13.S1, D13.T310) is still accepted, said with its new one. A file
of the old format is read with the codes and written back as it was; 'anchors migrate' converts
it, and anchors.renames.yaml keeps the way from each old id.

  anchors progress add demand "Checkout" --plan plans/0012-checkout.md
  anchors progress add stage CHKOP "Payment"
  anchors progress add task CHKOP-W01 "refund rules" --weight 5
  anchors progress start CHKOP-K04      (held by you; --take to take another agent's — kept on
                                        this machine, in .anchors/: the file changes at done;
                                        every worktree of the repository here sees it)
  anchors progress done CHKOP-K04 [--spent 6]   the effort it took, beside its weight
  anchors progress spent CHKOP-K04 6    record or correct it later
  anchors progress reopen CHKOP-K04 | cancel CHKOP-K04 --reason "…" | weigh CHKOP-K04 8
  anchors progress rename CHKOP-W02 "Payment"  a new title; the id and the history stay

Work the plan does not list, done for it, is recorded before it is done — where it arises,
marked so it is seen:
  anchors progress add task CHKOP-W02 "fix the date parser" --weight 2 --unplanned
  anchors progress unplanned CHKOP-K31 [--undo]  mark a task already added
  anchors progress move CHKOP-K31 CHKOP-W02     take a task to the stage it arose in
  anchors progress drop CHKOP-W08               remove a stage left with no task
  anchors progress drop CHKOP                   remove a demand with no task — born by mistake
  anchors progress replan CHKOP plans/x.md      point a demand at another plan (one plan, one demand)
  anchors progress --json               the whole progress as anchors.progress/v1: the total, the
                                        groups as a tree, the demands with their stages
                                        and, as own, their tasks outside the stages
  anchors progress summary              the demands and their stages, with their progress
  anchors progress show [CHKOP] [--json]  every task
Both warn of a demand whose plan is gone or developed by another demand, with the way out.

The judgments the gates ask are counted too, one line per demand, not one per judgment:
  - [ ] CHKOP-K13 — judgments · 0.5 each · 3 open · 12 answered
'anchors check' and 'anchors judge' keep it: a judgment counts in the demand of the task that
was in progress when it was first asked, else in the demand whose plan seeds its unit, else in
the "Unplanned work" demand. Each weighs progress.weights.judgment in anchors.yaml (0 when
not declared: counted, not weighed); the answered ones are done. The line moves with the
count, never by hand: 'anchors judge' answers them; the queue holds each one.
The findings in issues/ are counted the same way, by their target, in a line of findings
(findings · 1 each · 2 open · 5 answered): to do or doing are open, done are answered, future/
waits; each weighs progress.weights.finding.

Groups are views the project organizes its work in — a product of a monorepo, a version,
anything, at any level. A group sits in one group; a demand, a stage or a task is put in as
many groups as it serves. Each group counts the tasks that fall in it, each once; no sum runs
across groups, and the project's total is still its demands'.
  anchors progress add group "Reseller portal" [--in G-01]
  anchors progress put G-02 CHKOP CHKOP-W02 BLLNG-K07   put work in a group (a group: moved inside)
  anchors progress take G-02 BLLNG-K07                  take it out; the work stays in its plan
  anchors progress groups [G-01] [--json]   each group with its progress, and each demand in it
                                            with its local progress beside its global one
  anchors progress rename G-02 "…" | drop G-02  (its groups go up a level; its work stays)

Flags are labels to filter the work by — admin, site —, lighter than a group: no tree, no
release. A flag is put on a demand, a stage or a task, and a task carries its own flags and
those of its stage and demand. The file lists every flag with its description, as an OpenAPI
document lists its tags, so a view offers the list to choose from.
  anchors progress flag admin --describe "the admin panel"   list a flag, or describe it
  anchors progress flag admin CHKOP-W02 BLLNG-K07            put it on work (listed if new)
  anchors progress add task CHKOP-W01 "…" --weight 3 --flag admin,site
  anchors progress unflag admin BLLNG-K07 | drop admin       take it off, or remove it
  anchors progress flags [admin] [--json]   each flag with its progress; with one, its tasks

What a project needs of each change, for the views its progress feeds (the roadmap, the
board), it requires in anchors.yaml — a change missing it is refused, saying what to add:
  progress:
    require:
      add_task: [weight, group]   # a real --weight, not --estimate; --group <G-nn>
      done: [spent]               # --spent <n>
      add_demand: [plan_dates]    # a --plan whose header declares @start: and @target:
  anchors progress missing [--json]   the items older than the requirement, each with its fix

Only these commands write the file: it is never edited by hand, and a hand edit is refused.
Each change takes the file's lock, so agents working at once lose nothing.`,
	}
	cmd.PersistentFlags().StringVar(&root, "root", ".", "project root")
	rootOf := func() (string, string, error) {
		abs, err := config.AbsRoot(root)
		if err != nil {
			return "", "", err
		}
		cfg, err := common.LoadConfig(abs)
		if err != nil {
			return "", "", err
		}
		return abs, cfg.ProgressUnit(), nil
	}
	// cfgOf is the project's configuration, for what it requires of each change.
	cfgOf := func() *config.Config {
		abs, err := config.AbsRoot(root)
		if err != nil {
			return nil
		}
		cfg, _ := common.LoadConfig(abs)
		return cfg
	}
	// refuse says what a requirement of progress.require asks that the change does not carry.
	refuse := func(key, what string) error {
		return fmt.Errorf("%s here (progress.require.%s in anchors.yaml)", what, key)
	}
	// change makes one change under the file's lock. An id of the old format among the args is
	// replaced by the one it names now, and said.
	change := func(c *cobra.Command, args []string, fn func(*progress.File) (string, error)) error {
		abs, unit, err := rootOf()
		if err != nil {
			return err
		}
		var said string
		if err := progress.Update(abs, unit, func(f *progress.File) error {
			resolveArgs(c, f, abs, args)
			var e error
			said, e = fn(f)
			return e
		}); err != nil {
			return err
		}
		fmt.Fprintln(c.OutOrStdout(), said)
		return nil
	}

	add := &cobra.Command{Use: "add", Short: "Add a demand, a stage or a task"}
	var plan string
	addDemand := &cobra.Command{
		Use: "demand [title] [--plan <plan>]", Short: "Add a demand — a plan in development, or any piece of work", Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			title := ""
			if len(args) == 1 {
				title = args[0]
			}
			needDates := cfgOf().Requires("add_demand", "plan_dates")
			if plan == "" && needDates {
				return refuse("add_demand", "a demand needs --plan <plan>, whose header declares @start: and @target:,")
			}
			if plan == "" {
				if title == "" {
					return fmt.Errorf("a demand needs a title, or --plan for the plan it develops")
				}
				return change(c, args, func(f *progress.File) (string, error) {
					id, err := f.AddDemand(title, "")
					return "✓ demand " + id + " — " + title, err
				})
			}
			// A plan becomes a demand titled as the plan, one stage per phase it declares.
			abs, _, err := rootOf()
			if err != nil {
				return err
			}
			rel := common.RelTo(abs, plan)
			content, err := os.ReadFile(filepath.Join(abs, filepath.FromSlash(rel)))
			if err != nil {
				return fmt.Errorf("read the plan: %w", err)
			}
			if needDates {
				if m, _ := roadmap.PlanMarks(string(content)); m.Start == "" || m.Target == "" {
					return refuse("add_demand", "the plan "+rel+" needs `@start: <date>` and `@target: <date>` before its first phase")
				}
			}
			return change(c, args, func(f *progress.File) (string, error) {
				id, err := f.PlanDemand(rel, string(content), title)
				return "✓ demand " + id + " — the plan " + rel, err
			})
		},
	}
	addDemand.Flags().StringVar(&plan, "plan", "", "the plan the demand develops: its phases become stages")
	addStage := &cobra.Command{
		Use: "stage <demand> <title>", Short: "Add a stage to a demand", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				id, err := f.AddStage(args[0], args[1])
				return "✓ stage " + id + " — " + args[1], err
			})
		},
	}
	var weight float64
	var estimate, unplanned bool
	var taskGroup string
	var taskFlags []string
	addTask := &cobra.Command{
		Use: "task <demand|stage> <title> --weight <n> [--group <G-nn>]", Short: "Add a task, with its weight", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			cfg := cfgOf()
			if estimate && cfg.Requires("add_task", "weight") {
				return refuse("add_task", "a task needs its real --weight, not --estimate,")
			}
			if taskGroup == "" && cfg.Requires("add_task", "group") {
				return refuse("add_task", "a task needs --group <G-nn>, the group (a release) it serves — `anchors progress groups` lists them —")
			}
			return change(c, args, func(f *progress.File) (string, error) {
				id, err := f.AddTask(args[0], args[1], weight, estimate)
				if err == nil && unplanned {
					err = f.MarkUnplanned(id, true)
				}
				said := "✓ task " + id + " — " + args[1]
				if err == nil && taskGroup != "" {
					_, err = f.Put(taskGroup, id)
					said += " (in " + taskGroup + ")"
				}
				for _, fl := range taskFlags {
					if err == nil {
						_, err = f.FlagItems(fl, id)
						said += " ⚑ " + fl
					}
				}
				return said, err
			})
		},
	}
	addTask.Flags().StringSliceVar(&taskFlags, "flag", nil, "a flag the task carries (admin, site), listed in the file if new; repeat it or separate by commas")
	addTask.Flags().StringVar(&taskGroup, "group", "", "the group the task serves — a release, a product —, put in as it is born")
	addTask.Flags().Float64Var(&weight, "weight", 0, "the task's weight — an estimate of its effort (required)")
	addTask.Flags().BoolVar(&estimate, "estimate", false, "the weight is a placeholder still to be estimated")
	addTask.Flags().BoolVar(&unplanned, "unplanned", false, "work the plan did not list, found on the way: kept where it arose, marked so it is seen")
	var in, groupRelease string
	addGroup := &cobra.Command{
		Use: "group <title> [--in <group>] [--release <name>]", Short: "Add a group — a view the project organizes its work in, at any level", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			if err := declaredRelease(cfgOf(), groupRelease); err != nil {
				return err
			}
			return change(c, args, func(f *progress.File) (string, error) {
				id, err := f.AddGroup(args[0], in)
				where := ""
				if in != "" {
					where = " (in " + in + ")"
				}
				if err == nil && groupRelease != "" {
					err = f.SetRelease(id, groupRelease)
					where += " · release " + groupRelease
				}
				return "✓ group " + id + " — " + args[0] + where, err
			})
		},
	}
	addGroup.Flags().StringVar(&in, "in", "", "the group it sits in")
	addGroup.Flags().StringVar(&groupRelease, "release", "", "the release of roadmap.releases the group's work ships in")
	releaseCmd := &cobra.Command{
		Use: "release <group> <release|->", Short: "Tie a group to the release its work ships in (- unties it)", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			rel := args[1]
			if rel == "-" {
				rel = ""
			}
			if err := declaredRelease(cfgOf(), rel); err != nil {
				return err
			}
			return change(c, args[:1], func(f *progress.File) (string, error) {
				if rel == "" {
					return "✓ " + args[0] + " tied to no release", f.SetRelease(args[0], "")
				}
				return "✓ " + args[0] + " ships in " + rel, f.SetRelease(args[0], rel)
			})
		},
	}
	add.AddCommand(addDemand, addStage, addTask, addGroup)

	var by string
	var take bool
	who := func() string {
		if by != "" {
			return by
		}
		return agentID()
	}
	start := &cobra.Command{
		Use: "start <task>", Short: "Mark a task in progress, held by you (kept on this machine, not in the file)", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				return "~ " + args[0] + " in progress, held by " + who(), f.Start(args[0], who(), time.Now().Format(progress.StartedAt), take)
			})
		},
	}
	start.Flags().BoolVar(&take, "take", false, "take over a task another agent holds")
	var spent float64
	done := &cobra.Command{
		Use: "done <task> [--spent <n>]", Short: "Mark a task done, with the effort it took", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			if spent <= 0 && cfgOf().Requires("done", "spent") {
				return refuse("done", "a task is done with --spent <n>, the effort it took in progress.unit,")
			}
			return change(c, args, func(f *progress.File) (string, error) {
				said := "✓ " + args[0] + " done by " + who()
				if spent > 0 {
					said += " · spent " + num(spent) + " " + f.Unit
				}
				return said, f.Done(args[0], who(), gitmeta.Today(), spent)
			})
		},
	}
	done.Flags().Float64Var(&spent, "spent", 0, "the effort it took, in progress.unit — beside its weight, the estimate")
	spentCmd := &cobra.Command{
		Use: "spent <task> <n>", Short: "Record or correct the effort a done task took, in progress.unit", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			n, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				return fmt.Errorf("the effort spent %q is not a number", args[1])
			}
			return change(c, args[:1], func(f *progress.File) (string, error) {
				return "✓ " + args[0] + " spent " + num(n) + " " + f.Unit, f.SetSpent(args[0], n)
			})
		},
	}
	for _, c := range []*cobra.Command{start, done} {
		c.Flags().StringVar(&by, "by", "", "who (default: this agent's identity)")
	}
	reopen := &cobra.Command{
		Use: "reopen <task>", Short: "Put a task back to do", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				return "↺ " + args[0] + " reopened", f.Reopen(args[0])
			})
		},
	}
	var reason string
	cancel := &cobra.Command{
		Use: "cancel <task> --reason <why>", Short: "Take a task out of the count, with the reason", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				return "− " + args[0] + " cancelled", f.Cancel(args[0], reason)
			})
		},
	}
	cancel.Flags().StringVar(&reason, "reason", "", "why the task leaves the count (required)")
	var weighFile string
	weigh := &cobra.Command{
		Use: "weigh <task> <weight> | --from-file <csv>", Short: "Set a task's weight, or many at once from a file", Args: cobra.RangeArgs(0, 2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			if weighFile != "" {
				if len(args) > 0 {
					return fmt.Errorf("--from-file takes no task: the file lists them")
				}
				rows, err := readWeighFile(weighFile)
				if err != nil {
					return err
				}
				return change(c, nil, func(f *progress.File) (string, error) {
					spent := 0
					for _, r := range rows {
						if err := f.Weigh(r.id, r.weight); err != nil {
							return "", fmt.Errorf("%s line %d: %w — nothing was written", weighFile, r.line, err)
						}
						if r.spent > 0 {
							if err := f.SetSpent(r.id, r.spent); err != nil {
								return "", fmt.Errorf("%s line %d: %w — nothing was written", weighFile, r.line, err)
							}
							spent++
						}
					}
					return fmt.Sprintf("⚖ %d task(s) weighed, %d with the effort spent", len(rows), spent), nil
				})
			}
			if len(args) != 2 {
				return fmt.Errorf("weigh takes a task and its weight, or --from-file <csv>")
			}
			w, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				return fmt.Errorf("the weight %q is not a number", args[1])
			}
			return change(c, args, func(f *progress.File) (string, error) {
				return "⚖ " + args[0] + " weighs " + args[1], f.Weigh(args[0], w)
			})
		},
	}

	weigh.Flags().StringVar(&weighFile, "from-file", "", "a CSV of task,weight[,spent] — one task a line, `#` a comment —, applied at once or not at all")

	rename := &cobra.Command{
		Use: "rename <demand|stage|task|group> <title>", Short: "Give a demand, a stage, a task or a group a new title; its id and history stay", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				return "✎ " + args[0] + " — " + args[1], f.Rename(args[0], args[1])
			})
		},
	}

	replan := &cobra.Command{
		Use: "replan <demand> <plan>", Short: "Point a demand at another plan — a moved one, or a new one; its stages and tasks stay", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			abs, _, err := rootOf()
			if err != nil {
				return err
			}
			rel := common.RelTo(abs, args[1])
			if st, err := os.Stat(filepath.Join(abs, filepath.FromSlash(rel))); err != nil || st.IsDir() {
				return fmt.Errorf("no plan file %s", args[1])
			}
			return change(c, args, func(f *progress.File) (string, error) {
				return "📎 " + args[0] + " plan: " + rel, f.Replan(args[0], rel)
			})
		},
	}

	move := &cobra.Command{
		Use: "move <task> <demand|stage>", Short: "Take a task to another stage of its demand; its id and history stay", Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				return "→ " + args[0] + " now in " + args[1], f.Relocate(args[0], args[1])
			})
		},
	}
	drop := &cobra.Command{
		Use: "drop <demand|stage|group|flag>", Short: "Remove a demand or a stage left with no task — a demand born by mistake, a plan tracked twice or deleted —, a group, or a flag", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				if progress.IsFlagName(args[0]) {
					return "✗ flag " + args[0] + " removed — off every item, the work stays", f.DropFlag(args[0])
				}
				switch progress.Kind(args[0]) {
				case progress.KindGroup:
					return "✗ group " + args[0] + " removed — its groups went up a level, its work stays", f.DropGroup(args[0])
				case progress.KindStage:
					return "✗ stage " + args[0] + " removed", f.DropStage(args[0])
				}
				return "✗ demand " + args[0] + " removed", f.DropDemand(args[0])
			})
		},
	}
	put := &cobra.Command{
		Use: "put <group> <demand|stage|task|group>...", Short: "Put work in a group — as many groups as it serves; a group put in moves inside", Args: cobra.MinimumNArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				changed, err := f.Put(args[0], args[1:]...)
				if len(changed) == 0 && err == nil {
					return "· nothing to put: already in " + args[0], nil
				}
				return "⊕ " + strings.Join(changed, ", ") + " in " + args[0], err
			})
		},
	}
	takeOut := &cobra.Command{
		Use: "take <group> <demand|stage|task|group>...", Short: "Take work out of a group; the work stays in its plan, a group goes up a level", Args: cobra.MinimumNArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				changed, err := f.Take(args[0], args[1:]...)
				return "⊖ " + strings.Join(changed, ", ") + " out of " + args[0], err
			})
		},
	}

	var undo bool
	markUnplanned := &cobra.Command{
		Use: "unplanned <task> [--undo]", Short: "Mark a task as work the plan did not list (--undo takes the mark off)", Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			return change(c, args, func(f *progress.File) (string, error) {
				said := "◇ " + args[0] + " unplanned"
				if undo {
					said = "◇ " + args[0] + " planned"
				}
				return said, f.MarkUnplanned(args[0], !undo)
			})
		},
	}
	markUnplanned.Flags().BoolVar(&undo, "undo", false, "take the mark off")

	var asJSON bool
	read := func() (*progress.File, error) {
		abs, _, err := rootOf()
		if err != nil {
			return nil, err
		}
		return progress.Load(abs)
	}
	summary := &cobra.Command{
		Use: "summary", Short: "What is in progress: each demand and its stages, with their progress — never the tasks; a settled demand (all done, or none started) is one line",
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			f, err := read()
			if err != nil {
				return err
			}
			if err := printSummary(c.OutOrStdout(), f, asJSON); err != nil {
				return err
			}
			if !asJSON && len(f.Groups) > 0 {
				fmt.Fprintln(c.OutOrStdout(), "\nGroups:")
				if err := printGroups(c.OutOrStdout(), f, "", false); err != nil {
					return err
				}
			}
			if !asJSON {
				sayLoose(c, f, root)
			}
			return nil
		},
	}
	groups := &cobra.Command{
		Use: "groups [group]", Short: "Each group with its progress, and each demand in it with its local progress beside its global one", Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			f, err := read()
			if err != nil {
				return err
			}
			only := ""
			if len(args) == 1 {
				only = resolveArg(c, f, root, args[0])
				if f.Group(only) == nil {
					return fmt.Errorf("no group %s", only)
				}
			}
			return printGroups(c.OutOrStdout(), f, only, asJSON)
		},
	}
	show := &cobra.Command{
		Use: "show [demand]", Short: "Every task of the file, or of one demand", Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			f, err := read()
			if err != nil {
				return err
			}
			if len(args) == 1 {
				args[0] = resolveArg(c, f, root, args[0])
				d := f.Demand(args[0])
				if d == nil {
					return fmt.Errorf("no demand %s", args[0])
				}
				f = &progress.File{Unit: f.Unit, Demands: []*progress.Demand{d}}
			}
			if asJSON {
				return writeJSON(c.OutOrStdout(), f)
			}
			// Every demand in detail when one is asked for; of the whole file, a settled one
			// is its own line alone.
			body := progressBody(f)
			if len(args) == 0 {
				body = withoutSettledDetail(body, f)
			}
			fmt.Fprint(c.OutOrStdout(), strings.TrimSuffix(body, "\n")+"\n")
			sayLoose(c, f, root)
			return nil
		},
	}
	for _, c := range []*cobra.Command{summary, show, groups} {
		c.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	}
	var missingJSON bool
	missing := &cobra.Command{
		Use: "missing [--json]", Short: "The items that lack what progress.require asks of new ones, each with the command that fills it", Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			c.SilenceUsage = true
			abs, _, err := rootOf()
			if err != nil {
				return err
			}
			f, err := progress.Load(abs)
			if err != nil {
				return err
			}
			items := progress.Missing(f, cfgOf().Requires, func(plan string) bool { return planDated(abs, plan) })
			if missingJSON {
				if items == nil {
					items = []progress.MissingItem{}
				}
				return writeJSON(c.OutOrStdout(), items)
			}
			if len(items) == 0 {
				fmt.Fprintln(c.OutOrStdout(), "✓ nothing lacks what progress.require asks")
				return nil
			}
			fmt.Fprintf(c.OutOrStdout(), "%d item(s) lack what progress.require asks:\n", len(items))
			for _, it := range items {
				fmt.Fprintf(c.OutOrStdout(), "  %-12s %-22s %s\n", it.ID, it.Need, it.Fix)
			}
			return nil
		},
	}
	missing.Flags().BoolVar(&missingJSON, "json", false, "print JSON")
	cmd.AddCommand(spentCmd, missing, releaseCmd)
	cmd.AddCommand(add, start, done, reopen, cancel, weigh, rename, replan, move, drop, put, takeOut, markUnplanned, summary, show, groups)
	cmd.AddCommand(progressFlagCmds(change, read)...)
	// The whole progress as one versioned answer, for a reader that checks the protocol.
	var tree bool
	cmd.Flags().BoolVar(&tree, "json", false, "print the whole progress as anchors.progress/v1: the total, the groups as a tree, the demands with their stages and their tasks outside the stages (own, in each group part too)")
	cmd.Args = cobra.NoArgs
	cmd.RunE = func(c *cobra.Command, args []string) error {
		if !tree {
			return c.Help()
		}
		c.SilenceUsage = true
		f, err := read()
		if err != nil {
			return err
		}
		return writeJSON(c.OutOrStdout(), progress.Tree(f))
	}
	return cmd
}

// resolveArgs replaces each id of the old format among the args by the one it names now, and
// says so.
func resolveArgs(c *cobra.Command, f *progress.File, root string, args []string) {
	for i, a := range args {
		if to, ok := f.Resolve(root, a); ok {
			fmt.Fprintf(c.ErrOrStderr(), "· %s is now %s\n", a, to)
			args[i] = to
		}
	}
}

// resolveArg is one id as it is named now.
func resolveArg(c *cobra.Command, f *progress.File, root, id string) string {
	abs, err := config.AbsRoot(root)
	if err != nil {
		return id
	}
	args := []string{id}
	resolveArgs(c, f, abs, args)
	return args[0]
}

// printGroups prints the groups in tree order: each with its progress — the tasks that fall in
// it, each once —, and under it each demand its own members fall in, local beside global.
func printGroups(w io.Writer, f *progress.File, only string, asJSON bool) error {
	rows := progress.GroupView(f, only)
	if asJSON {
		if rows == nil {
			rows = []progress.GroupRow{}
		}
		return writeJSON(w, rows)
	}
	if len(rows) == 0 {
		fmt.Fprintln(w, "no group — `anchors progress add group \"<title>\"` makes one, `anchors progress put <group> <item>` fills it")
		return nil
	}
	for _, r := range rows {
		indent := strings.Repeat("  ", r.Depth)
		extra := fmt.Sprintf("%d open", r.Open)
		if r.Doing > 0 {
			extra += fmt.Sprintf(", %d in progress", r.Doing)
		}
		if r.Unplanned > 0 {
			extra += fmt.Sprintf(" · %s of %s %s unplanned", num(r.Unplanned), num(r.Total), f.Unit)
		}
		extra += spentText(r.Spent, r.SpentEstimate, f.Unit)
		fmt.Fprintf(w, "%s%s %s — %s (%s/%s) · %s\n", indent, r.ID, r.Title, r.Percent, num(r.Done), num(r.Total), extra)
		for _, d := range r.Demands {
			frozen := ""
			if d.Frozen != "" {
				frozen = " · ❄ frozen"
			}
			fmt.Fprintf(w, "%s    %s %s — here %s (%s/%s) · whole %s (%s/%s)%s\n", indent, d.ID, d.Title,
				d.Percent, num(d.Done), num(d.Total), d.GlobalPercent, num(d.GlobalDone), num(d.GlobalTotal), frozen)
		}
	}
	return nil
}

// sayLoose warns of each demand whose plan does not hold — gone, or developed by another
// demand —, with the way out; it never fails the command.
func sayLoose(c *cobra.Command, f *progress.File, root string) {
	abs, err := config.AbsRoot(root)
	if err != nil {
		return
	}
	for _, l := range progress.LooseDemands(f, abs) {
		fmt.Fprintln(c.ErrOrStderr(), "⚠ "+l.String())
	}
}

// progressBody is the file as Anchors renders it, without its first and last lines — the
// header that says who writes it, and the sum.
func progressBody(f *progress.File) string {
	lines := strings.Split(strings.TrimRight(progress.Render(f), "\n"), "\n")
	return strings.Join(lines[1:len(lines)-1], "\n") + "\n"
}

// withoutSettledDetail drops, from the rendered body, the stages and tasks of each settled
// demand: its heading line stays, with its progress.
func withoutSettledDetail(body string, f *progress.File) string {
	settled := map[string]bool{}
	for _, d := range f.Demands {
		if d.Settled() {
			settled[d.ID] = true
		}
	}
	var out []string
	skipping := false
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, "## ") {
			id, _, _ := strings.Cut(strings.TrimPrefix(l, "## "), " ")
			skipping = settled[id]
			out = append(out, l)
			continue
		}
		if skipping && strings.TrimSpace(l) != "" {
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// printSummary prints one line per demand and per stage, with the progress and what is
// open; the tasks are left out, and so are the stages of a settled demand.
func printSummary(w io.Writer, f *progress.File, asJSON bool) error {
	rows := progress.Summary(f)
	if asJSON {
		if rows == nil {
			rows = []progress.Row{}
		}
		return writeJSON(w, rows)
	}
	unit := f.Unit
	done, total := progress.Totals(f.CountedTasks())
	if len(rows) == 0 {
		fmt.Fprintln(w, "nothing in progress — `anchors progress add demand \"<title>\"` starts one")
		return nil
	}
	fmt.Fprintf(w, "Progress — %s (%s/%s %s)\n", progress.Percent(done, total), num(done), num(total), unit)
	// A demand settled — all done, or none started, nothing in progress — is one line: its
	// stages have nothing to say that its own line does not.
	settled := false
	for _, r := range rows {
		if !r.Stage {
			settled = r.Settled()
		} else if settled {
			continue
		}
		indent, plan := "  ", ""
		if r.Stage {
			indent = "      "
		}
		if r.Plan != "" {
			plan = " (" + r.Plan + ")"
		}
		extra := fmt.Sprintf("%d open", r.Open)
		if r.Doing > 0 {
			extra += fmt.Sprintf(", %d in progress", r.Doing)
		}
		if r.Estimate > 0 {
			extra += fmt.Sprintf(", %d weight(s) still estimates", r.Estimate)
		}
		if r.Unplanned > 0 {
			extra += fmt.Sprintf(" · %s of %s %s unplanned", num(r.Unplanned), num(r.Total), unit)
		}
		if r.Frozen != "" && !r.Stage {
			extra += " · ❄ frozen (" + r.Frozen + "), out of the total"
		}
		extra += spentText(r.Spent, r.SpentEstimate, unit)
		fmt.Fprintf(w, "%s%s %s%s — %s (%s/%s) · %s\n", indent, r.ID, r.Title, plan, r.Percent, num(r.Done), num(r.Total), extra)
	}
	return nil
}

// weighRow is a line of a weigh file: the task, its weight and, when given, the effort spent.
type weighRow struct {
	line          int
	id            string
	weight, spent float64
}

// readWeighFile reads a CSV of task,weight[,spent]: a blank line, a `#` comment and a header
// row (`task,…` or `id,…`) are skipped; any other line that does not read is refused with its
// number, before the file is touched.
func readWeighFile(name string) ([]weighRow, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var rows []weighRow
	for i, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		cols := strings.Split(l, ",")
		for j := range cols {
			cols[j] = strings.TrimSpace(cols[j])
		}
		if len(rows) == 0 && (cols[0] == "task" || cols[0] == "id") {
			continue
		}
		if len(cols) < 2 || len(cols) > 3 {
			return nil, fmt.Errorf("%s line %d: a line is task,weight[,spent]", name, i+1)
		}
		r := weighRow{line: i + 1, id: cols[0]}
		if r.weight, err = strconv.ParseFloat(cols[1], 64); err != nil {
			return nil, fmt.Errorf("%s line %d: the weight %q is not a number", name, i+1, cols[1])
		}
		if len(cols) == 3 && cols[2] != "" {
			if r.spent, err = strconv.ParseFloat(cols[2], 64); err != nil {
				return nil, fmt.Errorf("%s line %d: the effort spent %q is not a number", name, i+1, cols[2])
			}
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s lists no task", name)
	}
	return rows, nil
}

// declaredRelease refuses a release roadmap.releases of anchors.yaml does not declare: the
// roadmap reads its dates there.
func declaredRelease(cfg *config.Config, rel string) error {
	if rel == "" {
		return nil
	}
	var names []string
	if cfg != nil && cfg.Roadmap != nil {
		for _, r := range cfg.Roadmap.Releases {
			if r.Name == rel {
				return nil
			}
			names = append(names, r.Name)
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("release %s is not declared: roadmap.releases of anchors.yaml declares none — add it there (name, start, target)", rel)
	}
	return fmt.Errorf("release %s is not declared in roadmap.releases (declared: %s)", rel, strings.Join(names, ", "))
}

// planDated says whether a plan's header declares both its start and its target.
func planDated(root, plan string) bool {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plan)))
	if err != nil {
		return false
	}
	m, _ := roadmap.PlanMarks(string(b))
	return m.Start != "" && m.Target != ""
}

// spentText is estimate against spent, when the done tasks recorded what they took.
func spentText(spent, estimated float64, unit string) string {
	if spent <= 0 {
		return ""
	}
	return fmt.Sprintf(" · spent %s %s on work estimated at %s", num(spent), unit, num(estimated))
}

// num is a weight for a person: a sum of decimal weights carries the float's error
// (`473.95000000000005`, measured on a project's summary), rounded off here.
func num(v float64) string { return strconv.FormatFloat(math.Round(v*1e6)/1e6, 'f', -1, 64) }

func writeJSON(w io.Writer, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, string(b))
	return nil
}
