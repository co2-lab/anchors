// @anchors
//   code: DRCMD
//   ref: DRFTC

package quality

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/spf13/cobra"
)

// `anchors drift` lists the work done under a directive that changed since: the targets a
// judgment gate judged against an older guide, or before the guide's revision was recorded;
// the specs that realize a product doctrine that changed after them; the closed plans silent
// on a concern the project declares now. It is how a new directive reaches the work already
// done — as planned work, a batch at a time, not as a wall of red.

// driftItem is one piece of work done under an older directive.
type driftItem struct {
	Kind   string // older-ruler | unrecorded-ruler | doctrine | concern
	Source string // the gate, the doctrine or the concern
	Target string
}

func newDriftCmd() *cobra.Command {
	var root, mapPath string
	var markdown bool
	cmd := &cobra.Command{
		Use:   "drift [gate | guide | doctrine | concerns]",
		Short: "List the work done under a directive that changed since",
		Long: `Lists the work done under a directive that changed since, so the new directive reaches
it as planned work:

  · targets a judgment gate judged against an older ruler — its guide, its question or an
    Anchors guide the question names changed —, or before rulers were recorded;
  · specs that realize a product doctrine that changed after they were confronted with it;
  · closed plans silent on a concern the project declares in ` + "`concerns:`" + `.

With no argument it lists everything; a judgment gate's name, a guide's path, a doctrine's
path or ` + "`concerns`" + ` narrows it. --markdown prints the list as the phases of a revision
plan, ` + "`judgment_batch`" + ` targets per phase, to paste into a plan made with ` + "`anchors new plan`" + `.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			if mapPath == "" {
				mapPath = filepath.Join(absRoot, mapx.DefaultPath)
			}
			g, err := mapx.Load(mapPath)
			if err != nil {
				return fmt.Errorf("load map: %w (run `anchors map build`)", err)
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			subject := ""
			if len(args) == 1 {
				subject = filepath.ToSlash(args[0])
			}
			items, err := driftItems(absRoot, g, cfg, subject)
			if err != nil {
				return err
			}
			if markdown {
				fmt.Print(driftPhases(items, cfg.JudgmentBatchSize()))
				return nil
			}
			printDriftItems(items)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&mapPath, "map", "", "map path (default: <root>/anchors.graph.yaml)")
	cmd.Flags().BoolVar(&markdown, "markdown", false, "print the list as the phases of a revision plan, judgment_batch targets per phase")
	return cmd
}

// driftItems gathers the work done under a changed directive, narrowed to the subject: a
// judgment gate's name, a guide's path, a doctrine's path, `concerns`, or "" for all.
func driftItems(root string, g *mapx.Graph, cfg *config.Config, subject string) ([]driftItem, error) {
	var gates []config.Gate
	doctrine, concerns := "", false
	switch {
	case subject == "":
		for _, gt := range cfg.Gates {
			if gt.IsJudgment() {
				gates = append(gates, gt)
			}
		}
		concerns = true
		doctrine = "*"
	case subject == "concerns":
		concerns = true
	default:
		for _, gt := range cfg.Gates {
			if gt.IsJudgment() && (gt.Name == subject || gt.Guide == subject) {
				gates = append(gates, gt)
			}
		}
		if len(gates) == 0 {
			if n := g.Node(subject); n != nil && n.Kind == mapx.KindProduct {
				doctrine = subject
			} else {
				return nil, fmt.Errorf("%s", i18n.T("drift.unknown_subject", subject))
			}
		}
	}
	var out []driftItem
	for _, gt := range gates {
		ruler := gate.RulerRev(gt, root)
		for _, id := range g.JudgedTargets(gt.Name) {
			n := g.Node(id)
			if n == nil || (len(gt.On) > 0 && !slices.Contains(gt.On, string(n.Kind))) {
				continue
			}
			switch {
			case g.RulerMoved(id, gt.Name, gt.StaleOnConfig, ruler):
				out = append(out, driftItem{"older-ruler", gt.Name, id})
			case ruler != "":
				// "\x00" matches no recorded ruler: a judgment that still holds against it was
				// recorded with none.
				if _, ok := g.JudgedAgainst(id, gt.Name, gt.StaleOnConfig, "\x00"); ok {
					out = append(out, driftItem{"unrecorded-ruler", gt.Name, id})
				}
			}
		}
	}
	if doctrine != "" {
		for _, e := range g.Edges {
			if e.Type != mapx.EdgeRealizes || e.Stamp == nil || (doctrine != "*" && e.To != doctrine) {
				continue
			}
			if d := g.Node(e.To); d != nil && d.Rev != e.Stamp.ValidatedToRev {
				out = append(out, driftItem{"doctrine", e.To, e.From})
			}
		}
	}
	if concerns && len(cfg.ConcernNames()) > 0 {
		f, _ := progress.Load(root)
		for _, n := range g.Nodes {
			if n.Kind != mapx.KindPlan || !f.PlanClosed(n.ID) {
				continue
			}
			body, err := gate.ReadFile(root, n.ID)
			if err != nil {
				continue
			}
			answers := gate.ConcernAnswers(string(body))
			for _, c := range cfg.ConcernNames() {
				if a, ok := answers[c]; !ok || strings.TrimSpace(a) == "" {
					out = append(out, driftItem{"concern", c, n.ID})
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		return a.Target < b.Target
	})
	return out, nil
}

// printDriftItems says what was done under a changed directive, grouped by kind and source.
func printDriftItems(items []driftItem) {
	if len(items) == 0 {
		fmt.Println(i18n.T("drift.none"))
		return
	}
	fmt.Println(i18n.T("drift.header", len(items)))
	last := ""
	for _, it := range items {
		if key := it.Kind + "\x00" + it.Source; key != last {
			fmt.Printf("\n  %s\n", i18n.T("drift.group."+it.Kind, it.Source))
			last = key
		}
		fmt.Printf("    %s\n", it.Target)
	}
	fmt.Println("\n" + i18n.T("drift.next"))
}

// driftPhases is the list as the phases of a revision plan: per source, the targets in
// batches of `batch` (all in one phase at 0).
func driftPhases(items []driftItem, batch int) string {
	var b strings.Builder
	b.WriteString("## " + i18n.T("drift.md.phases") + "\n\n")
	phase := 0
	for i := 0; i < len(items); {
		j := i
		for j < len(items) && items[j].Kind == items[i].Kind && items[j].Source == items[i].Source {
			j++
		}
		group := items[i:j]
		for k := 0; k < len(group); {
			end := len(group)
			if batch > 0 && k+batch < end {
				end = k + batch
			}
			phase++
			fmt.Fprintf(&b, "### {id}-W%02d — %s\n\n", phase, i18n.T("drift.group."+group[k].Kind, group[k].Source))
			for _, it := range group[k:end] {
				fmt.Fprintf(&b, "- `%s`\n", it.Target)
			}
			b.WriteString("\n")
			k = end
		}
		i = j
	}
	return b.String()
}
