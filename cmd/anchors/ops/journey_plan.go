// @anchors
//   code: JPCJR
//   ref: JRPLJ

package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/spf13/cobra"
)

func newJourneyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "journey",
		Short: "Work with the journeys of the product doctrine: the combinations each rule decides",
		Long: `A journey, in a product doctrine, declares the dimensions an outcome depends on — the state
of each actor, where one comes in — and decides each combination with the rules that decide
it, or says it cannot happen. The journey-decided gate asks every pair of values, and every
combination of the critical dimensions, to be decided; journey-proven asks a scenario for
each decided row. ` + "`anchors guide journey`" + ` explains how to write one.`,
	}
	cmd.AddCommand(newJourneyPlanCmd())
	return cmd
}

func newJourneyPlanCmd() *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   "plan <doctrine file>",
		Short: "Propose the rows that decide what each journey of a doctrine leaves open",
		Long: `Reads the journeys of a product doctrine and prints, for each, the rows to write so that
every pair of values — and every combination of the critical dimensions — falls in a decided
row: few rows, each fixing a value of every dimension, numbered after the doctrine's last
combination. The last column is left for whoever decides: the rules that decide the row, or
` + "`impossible: <why>`" + `. Nothing is written.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			if _, err := config.Load(filepath.Join(absRoot, config.DefaultFile)); err != nil {
				return fmt.Errorf("load %s: %w%s", config.DefaultFile, err, config.InitHint(err))
			}
			p := args[0]
			if !filepath.IsAbs(p) {
				p = filepath.Join(absRoot, p)
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			fmt.Print(journeyPlanText(string(b)))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	return cmd
}

// journeyPlanText is the plan of each journey of a doctrine: its open combinations and the
// rows that decide them, numbered after the doctrine's last `-J`.
func journeyPlanText(content string) string {
	journeys := gate.ParseJourneys(content)
	if len(journeys) == 0 {
		return "no journey in this document — `anchors guide journey` explains how to write one\n"
	}
	unit := ""
	if m := regexp.MustCompile(`(?m)^\s*(?:<!--\s*)?code:\s*([A-Z0-9]+)`).FindStringSubmatch(content); m != nil {
		unit = m[1]
	}
	next := 0
	for _, j := range journeys {
		for _, r := range j.Rows {
			if _, n, ok := strings.Cut(r.Code, "-J"); ok {
				if v, err := strconv.Atoi(n); err == nil && v > next {
					next = v
				}
			}
		}
	}
	var b strings.Builder
	for _, j := range journeys {
		name := j.Name
		if name == "" {
			name = fmt.Sprintf("line %d", j.Line)
		}
		open := j.Uncovered()
		if len(open) == 0 {
			fmt.Fprintf(&b, "journey %s: every combination is decided\n", name)
			continue
		}
		rows := gate.PlanJourney(j)
		fmt.Fprintf(&b, "journey %s: %d combination(s) open, decided by %d row(s):\n\n", name, len(open), len(rows))
		for _, r := range rows {
			next++
			code := fmt.Sprintf("%s-J%02d", unit, next)
			if unit == "" {
				code = fmt.Sprintf("<CODE>-J%02d", next)
			}
			var parts []string
			for _, d := range j.Dimensions {
				if v, ok := r[d.Name]; ok {
					parts = append(parts, d.Name+"="+v)
				}
			}
			fmt.Fprintf(&b, "| `%s` | %s | <the rules that decide it, or impossible: why> |\n", code, strings.Join(parts, ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}
