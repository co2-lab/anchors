// @anchors
//   code: GGCGA
//   ref: GVGDG

package governance

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/spf13/cobra"
)

// gatesSite is where each gate has its page.
const gatesSite = "https://anchors.co2lab.io/docs/gates/"

// newGuideGatesCmd explains the gates to an agent: what each one measures, whether it bars
// here, and the ways out of a failure. An agent learned a gate only from its failure, after
// the work; the catalog the site's pages are made from is in the binary, and nothing showed
// it on the terminal.
func newGuideGatesCmd() *cobra.Command {
	var root string
	var all bool
	cmd := &cobra.Command{
		Use:   "gates [gate]",
		Short: "the gates: what each one measures, whether it bars here, and the ways out of a failure",
		Long: `With no gate, lists the gates this project declares in anchors.yaml — what each one
measures, and whether it bars a commit or only informs. With --all, every gate of the catalog.

With a gate's name, explains it: what it measures, what it confronts, whether it bars here,
the question an AI answers for a judgment gate, and the ways out of a failure.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, cerr := common.LoadConfig(absRoot)
			if cerr != nil {
				return cerr
			}
			if len(args) == 1 {
				return explainGate(cmd.OutOrStdout(), cfg, args[0])
			}
			listGates(cmd.OutOrStdout(), cfg, all)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&all, "all", false, "list every gate of the catalog, declared or not")
	return cmd
}

// gateCatalog is every gate of the catalog, by name, as a new project would be given it.
func gateCatalog() map[string]config.Gate {
	chosen := map[string]bool{"spec": true, "feature": true, "test": true, "guide": true, "plan": true, "code": true, "doc": true, "product": true, "flag": true}
	out := map[string]config.Gate{}
	for _, g := range append(initx.DefaultGates(chosen, true), initx.ImplicitCatalog()...) {
		out[g.Name] = g
	}
	return out
}

// declaredGates are the gates the project declares, by name.
func declaredGates(cfg *config.Config) map[string]config.Gate {
	out := map[string]config.Gate{}
	if cfg == nil {
		return out
	}
	for _, g := range cfg.Gates {
		out[g.Name] = g
	}
	return out
}

// describe is what a gate measures: its own description, or the catalog's.
func describe(g config.Gate, catalog map[string]config.Gate) string {
	if d := g.Describe(); d != "" {
		return d
	}
	return catalog[g.Name].Describe()
}

func barsOrInforms(g config.Gate) string {
	if g.IsBlocking() {
		return "bars"
	}
	return "informs"
}

func listGates(w io.Writer, cfg *config.Config, all bool) {
	fmt.Fprint(w, "# Gates guide\n\n")
	catalog, declared := gateCatalog(), declaredGates(cfg)
	names := make([]string, 0, len(declared))
	for name := range declared {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		fmt.Fprintln(w, "This project declares no gate (anchors.yaml, `gates:`).")
	} else {
		fmt.Fprintf(w, "The %d gates this project declares (anchors.yaml) — `bars` fails a commit, `informs` reports:\n\n", len(names))
		for _, name := range names {
			g := declared[name]
			fmt.Fprintf(w, "  %-32s %-8s %s\n", name, barsOrInforms(g), oneLine(describe(g, catalog)))
		}
	}
	if all {
		var rest []string
		for name := range catalog {
			if _, ok := declared[name]; !ok {
				rest = append(rest, name)
			}
		}
		sort.Strings(rest)
		if len(rest) > 0 {
			fmt.Fprintf(w, "\nThe %d gates of the catalog this project does not declare:\n\n", len(rest))
			for _, name := range rest {
				fmt.Fprintf(w, "  %-32s %s\n", name, oneLine(catalog[name].Describe()))
			}
		}
	} else if extra := len(catalog) - len(names); extra > 0 {
		fmt.Fprintf(w, "\n`anchors guide gates --all` lists the catalog's other gates too.\n")
	}
	fmt.Fprintln(w, "\nA gate runs only where anchors.yaml declares it, except the implicit ones (`code-conforms`),")
	fmt.Fprintln(w, "which run undeclared: declare one to change how it bars or what it confronts. `enabled: false`")
	fmt.Fprintln(w, "on a gate's entry switches any gate off.")
	fmt.Fprintln(w, "\nAn incremental check (`--changed`, `--index`, `--base`) runs the gates over the change's impact")
	fmt.Fprintln(w, "radius: what depends on a changed file is confronted too. A gate that judges what a file says of")
	fmt.Fprintln(w, "itself — `code-conforms`, `spec-sections`, `has-code` and the other checks of a file's own text —")
	fmt.Fprintln(w, "judges only the files the change edited, and in them only what the change wrote: what a file")
	fmt.Fprintln(w, "already failed at the base is inherited. `check --all` judges every file whole.")
	fmt.Fprint(w, gatesCostText)
	fmt.Fprintln(w, "\n`anchors guide gates <gate>` explains one: what it measures, and the ways out of a failure.")
}

// gatesCostText is how a project keeps a costly gate from running where it is not needed.
const gatesCostText = `
A costly gate runs only where and when it is needed — each a field of its entry:
  when: [pre-push, ci]   the phases that charge it (pre-commit, pre-push, ci, manual). The hooks
                         ask for their phase; a check with no --phase runs every gate but the
                         manual-only ones, so the CI asks for its own with --phase ci.
                         A gate kept for 'when: [ci]' leaves developers' machines: the CI's
                         'anchors check --publish' posts each gate as a commit status of its
                         own (anchors/<gate>), and 'anchors check --last --ci' reads them back
                         ('publish:' in anchors.yaml says where, else the CI's environment).
                         The read waits 20s for the forge; each result read is kept on this
                         machine (.anchors/cache/), and '--offline' — or a forge that does not
                         answer — gives the kept one, with when it was read (readAt).
  cost: slow             --skip-slow leaves it out of a quick loop.
  skip_on: [change]      it abstains from an incremental check (change) or from --all (all).
  scope: batch|project   one run over all its targets, instead of one per file.
  cache:                 its tool is not run again over the same inputs:
    inputs: [go.sum]     the files the tool reads besides its targets (globs). The verdict is
                         kept in .anchors/cache/tools under a key of the gate, the targets'
                         content and the inputs' content, and replayed while the key holds. A
                         project-scope tool is keyed on every file the gate applies to, not
                         only the change's.
    inputs_only: true    scope project only: the targets stay out of the key — for a tool that
                         reads the inputs alone (an inventory or a license list from the lockfiles).
    per_file: true       scope batch only: each file the tool passed is kept on its own, and the
                         tool is handed only the files with no kept pass — for a tool that judges
                         each file alone (a formatter, a linter); never for one that reads the
                         files together (a typecheck). A failure keeps no file.
    failures: true       a failure is replayed too; by default only a pass is.
    ci: true             the CI uses it too; by default a CI always runs the tool.
  A tool whose verdict depends on something outside the project — a vulnerability database, a
  remote service — declares no cache: its answer changes with the inputs unchanged.
  check --no-cache runs every tool; check --timing says what each gate cost.
  A tool that measured nothing — its own tool missing, an output it could not read — exits 77:
  a skip, never a pass, and kept in no cache.
  check --fail-fast (on for the hooks with verify.fail_fast: true) runs Anchors' own checks,
  then the fast tools, then the slow ones, and stops at the first group that blocks. The
  commit-msg replays the pre-commit's verdict while the index is the same and the message
  waives nothing: a commit is measured once.
`

func explainGate(w io.Writer, cfg *config.Config, name string) error {
	catalog, declared := gateCatalog(), declaredGates(cfg)
	g, isDeclared := declared[name]
	c, inCatalog := catalog[name]
	if !isDeclared && !inCatalog {
		return fmt.Errorf("no gate %q in this project nor in the catalog — `anchors guide gates --all` lists them", name)
	}
	if !isDeclared {
		g = c
	}
	fmt.Fprintf(w, "# Gate: %s\n\n", name)
	if d := strings.TrimSpace(describe(g, catalog)); d != "" {
		fmt.Fprintf(w, "%s%s.\n\n", strings.ToUpper(d[:1]), strings.TrimSuffix(d[1:], "."))
	}
	switch {
	case isDeclared && g.Implicit && g.IsBlocking():
		fmt.Fprintln(w, "In this project: runs without being declared (an implicit gate), and it BARS — a failure stops the commit. Declare it under `gates:` with `blocking: false` to make it inform, or switch it off with `enabled: false`.")
	case isDeclared && g.Implicit:
		fmt.Fprintln(w, "In this project: runs without being declared (an implicit gate), and it INFORMS. Declare it under `gates:` to make it bar, or switch it off with `enabled: false`.")
	case cfg.GateDisabled(name):
		fmt.Fprintln(w, "In this project: switched off (`enabled: false`).")
	case isDeclared && g.IsBlocking():
		fmt.Fprintln(w, "In this project: declared, and it BARS — a failure stops the commit.")
	case isDeclared:
		fmt.Fprintln(w, "In this project: declared, and it INFORMS — a failure is reported, the commit goes on.")
	default:
		fmt.Fprintln(w, "In this project: not declared. It runs once anchors.yaml declares it under `gates:`.")
	}
	switch {
	case g.Measures == config.MeasuresJudgment:
		fmt.Fprintln(w, "Measured by: a judgment — an AI or a person answers the question below, through `anchors judge`.")
	case g.Run != "":
		fmt.Fprintf(w, "Measured by: the command `%s`.\n", g.Run)
	case g.Check != "":
		fmt.Fprintf(w, "Measured by: Anchors' own check `%s`.\n", g.Check)
	}
	if len(g.On) > 0 {
		fmt.Fprintf(w, "Confronts: %s.\n", strings.Join(g.On, ", "))
	}
	if len(g.When) > 0 {
		fmt.Fprintf(w, "Charged in: %s.\n", strings.Join(g.When, ", "))
	}
	if c := g.Cache; c != nil && len(c.Inputs) > 0 {
		key := "its tool's verdict is replayed while the targets' and the inputs' content holds"
		if c.InputsOnly {
			key = "its tool's verdict is replayed while the inputs' content alone holds"
		} else if c.PerFile {
			key = "each file its tool passed is kept, and the tool is handed only the files changed since"
		}
		fmt.Fprintf(w, "Kept: %s (inputs: %s) — `anchors guide gates` says how.\n", key, strings.Join(c.Inputs, ", "))
	} else if g.Run != "" && g.IsSlow() {
		fmt.Fprintln(w, "Costly, and nothing kept: if its tool reads only some files, `cache.inputs` keeps its verdict — `anchors guide gates` says how.")
	}
	if len(g.Presupposes) > 0 {
		fmt.Fprintf(w, "Presupposes: %s — until anchors.yaml declares them, the gate is pending and asks nothing.\n", strings.Join(g.Presupposes, ", "))
	}
	if strings.TrimSpace(g.Ask) != "" {
		fmt.Fprintf(w, "\nThe question:\n\n  %s\n", strings.ReplaceAll(strings.TrimSpace(g.Ask), "\n", "\n  "))
	}
	fmt.Fprintf(w, `
When it fails, the failure's detail names what is missing. The ways out, in order:
  1. Fix what it names, then confront the change again: anchors check --changed <file>
  2. If the failure is right in general but not here, waive it for that unit, with the reason,
     in the commit message: [skip-%s@<CODE>: why] — <CODE> is the unit's code (its spec's,
     the prefix of its rules and scenarios) or the file's own header 'code:'
  3. If the project decides the gate should only inform, that is anchors.yaml's: blocking: false
     — a decision for whoever owns the project, not a way around one failure.

More: %s%s
`, name, gatesSite, name)
	return nil
}

// oneLine is the first line of a text.
func oneLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}
