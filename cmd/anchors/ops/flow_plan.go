// @anchors
//   code: FLPLA
//   ref: FLPLF

package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/spf13/cobra"
)

func newProductFlowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "flow",
		Short: "Work with the product flows of a doctrine: the way through, every branch decided",
		Long: `A product flow, in a product doctrine (` + "`## Flow: <name>`" + `), says the way through: from where
the person comes in, step by step, through every branch, to where each way ends, and which
rule decides each turn. The flow-linked, flow-decided, flow-complete and flow-proven gates
confront it. ` + "`anchors guide product`" + ` explains how to write one.

The process flows — how the work goes — are ` + "`anchors process`" + `.`,
	}
	cmd.AddCommand(newFlowPlanCmd(), newFlowTreeCmd())
	return cmd
}

func newFlowTreeCmd() *cobra.Command {
	var root, only string
	cmd := &cobra.Command{
		Use:   "tree <doctrine file>",
		Short: "Draw the product flows of a doctrine as the tree of their possibilities",
		Long: `Draws each product flow of the doctrine (or the one --flow names) from its entry: every leg out
of every step, the exceptions — legs an error decides — marked '!', each way to its end
('■'). A leg that goes on in another flow ('flow: <name>') opens that flow there, from its
entry, whatever doctrine holds it. A step already on the way is a cycle ('↺'), one already
drawn is pointed at ('↑').`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			if _, err := config.Load(filepath.Join(absRoot, config.DefaultFile)); err != nil {
				return fmt.Errorf("load %s: %w%s", config.DefaultFile, err, config.InitHint(err))
			}
			g, err := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
			if err != nil {
				return fmt.Errorf("load the map (`anchors map build` writes it): %w", err)
			}
			p := args[0]
			if !filepath.IsAbs(p) {
				p = filepath.Join(absRoot, p)
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(absRoot, p)
			out, err := gate.FlowTree(string(b), filepath.ToSlash(rel), absRoot, g, only)
			if err != nil {
				return err
			}
			fmt.Print(out)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&only, "flow", "", "draw only the flow of this name")
	return cmd
}

func newFlowPlanCmd() *cobra.Command {
	var root, entry, name string
	var stops []string
	cmd := &cobra.Command{
		Use:   "plan <doctrine file>",
		Short: "Draft a product flow from the app's navigation, from an entry screen",
		Long: `Walks the app's navigation — the screens' Out tables and the code's navigation flags — from
the entry screen, and prints the flow section to write: one leg for every navigation out of
every screen it reaches, with the Out rule that makes the move, and an end where a screen
leads nowhere or where --stop says the way finishes. The doctrine's rules each step realizes
are listed under the table: where each turns the flow is the author's to say, in the legs it
decides. Legs the doctrine's flow of the same name already has are not proposed again.
Nothing is written, and nothing is invented: the steps, the moves and the rules are the
project's.

  anchors flow plan product/checkout.doctrine.md --entry CartScreen --stop ReceiptScreen

Without --entry, the first of ` + "`navigation.entry`" + ` in anchors.yaml.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load %s: %w%s", config.DefaultFile, err, config.InitHint(err))
			}
			g, err := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
			if err != nil {
				return fmt.Errorf("load the map (`anchors map build` writes it): %w", err)
			}
			p := args[0]
			if !filepath.IsAbs(p) {
				p = filepath.Join(absRoot, p)
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(absRoot, p)
			rel = filepath.ToSlash(rel)
			if entry == "" && cfg.Navigation != nil && len(cfg.Navigation.Entry) > 0 {
				entry = cfg.Navigation.Entry[0]
			}
			if entry == "" {
				return fmt.Errorf("say where the flow starts: --entry <screen>, or `navigation.entry` in anchors.yaml")
			}
			plan, err := gate.PlanProductFlow(string(b), rel, absRoot, g, cfg, entry, name, stops)
			if err != nil {
				return err
			}
			if name == "" {
				name = plan.Entry
			}
			fmt.Print(flowPlanText(string(b), name, plan))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&entry, "entry", "", "the screen the flow starts at (name, route or code)")
	cmd.Flags().StringVar(&name, "name", "", "the flow's name (default: the entry's); legs its flow already has are left out")
	cmd.Flags().StringSliceVar(&stops, "stop", nil, "screens where the way ends: the walk does not go past them (repeatable or comma-separated)")
	return cmd
}

// flowPlanText is the flow section to write, its legs numbered after the doctrine's last `-L`.
func flowPlanText(content, name string, plan gate.FlowPlan) string {
	unit := "<CODE>"
	if m := regexp.MustCompile(`(?m)^\s*(?:<!--\s*)?code:\s*([A-Z0-9]+)`).FindStringSubmatch(content); m != nil {
		unit = m[1]
	}
	next := 0
	for _, m := range regexp.MustCompile(`-L(\d{2,3})\b`).FindAllStringSubmatch(content, -1) {
		if v, err := strconv.Atoi(m[1]); err == nil && v > next {
			next = v
		}
	}
	if len(plan.Legs) == 0 {
		return fmt.Sprintf("flow %s: every navigation from %s is already a leg\n", name, plan.Entry)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## Flow: %s\n\nEntry: %s\nOut of flow: <the screens these can reach that the flow leaves aside>\n\n", name, plan.Entry)
	b.WriteString("| Leg | Step | When | Next | Decided by |\n| --- | --- | --- | --- | --- |\n")
	for _, l := range plan.Legs {
		next++
		to := l.Next
		if l.End {
			to = "end: <outcome>"
		}
		if l.Error {
			to = "<a step, the same again, end: <outcome>, or flow: <name>>"
		}
		rules := "<the rules that decide it>"
		if len(l.Rules) > 0 {
			rules = "`" + strings.Join(l.Rules, "`, `") + "`"
		}
		when := l.When
		if when == "" {
			when = "<when>"
		}
		fmt.Fprintf(&b, "| `%s-L%02d` | %s | %s | %s | %s |\n", unit, next, l.Step, when, to, rules)
	}
	if len(plan.Realized) > 0 {
		b.WriteString("\nRules of this doctrine the steps realize — name each in the legs where it turns the flow:\n\n")
		for _, s := range sortedNames(plan.Realized) {
			fmt.Fprintf(&b, "- %s: `%s`\n", s, strings.Join(plan.Realized[s], "`, `"))
		}
	}
	return b.String()
}

func sortedNames(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
