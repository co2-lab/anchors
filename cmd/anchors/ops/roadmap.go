// @anchors
//   code: RDCMD
//   ref: RDCMR

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/roadmap"
	"github.com/spf13/cobra"
)

func newRoadmapCmd() *cobra.Command {
	var root, baseline string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "roadmap",
		Short: "Print the roadmap: plans, phases and tasks with planned, baseline and actual dates, and a forecast",
		Long: `The roadmap of the project, in the perspective anchors.roadmap/v1: the plans, phases and
tasks with their planned, baseline and actual dates and the slip between them, the
dependencies, the releases and milestones, the working calendar and a forecast.

Where each date comes from:
  · planned — the plan: ` + "`@start:`" + `, ` + "`@target:`" + ` and ` + "`@release:`" + ` before its first phase, or under a
    phase's heading. A date is a day (2027-03-15), a month (2027-03), a quarter (2027-Q1), a
    half (2027-H1) or a year (2027) — as precise as it is known;
  · baseline — git: what the plan said when it first declared the date, or at --baseline <ref>;
  · actual — anchors.progress.md: the first task started or done, the last one done.

Releases, milestones, the calendar (working weekdays, blocked windows) and the forecast's window
are declared in ` + "`roadmap:`" + ` of anchors.yaml. The forecast is linear on the velocity of the
window, labelled by its method, and never replaces a planned date; its inputs go out with it for
a reader that runs its own. --json writes the document; ` + "`anchors guide plan`" + ` explains the marks.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			g, err := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
			if err != nil {
				return fmt.Errorf("load map: %w (run `anchors map build`)", err)
			}
			d, err := roadmap.Build(absRoot, cfg, g, roadmap.Options{Baseline: baseline, Now: time.Now()})
			if err != nil {
				return err
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(d)
			}
			printRoadmap(d)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&baseline, "baseline", "", "read the baseline at this git revision (a tag, a branch, a commit) instead of each date's first declaration")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the roadmap in the protocol anchors.roadmap/v1")
	return cmd
}

// printRoadmap is the roadmap as a person reads it: each plan with its dates, slip and work,
// the releases, the forecast and the warnings.
func printRoadmap(d *roadmap.Document) {
	fmt.Println(i18n.T("roadmap.header", d.Today, len(d.Plans), len(d.Tasks)))
	for _, p := range d.Plans {
		fmt.Printf("\n  %s  %s\n", p.Path, p.Title)
		if line := datesLine(p.Dates, d.Unit); line != "" {
			fmt.Println("      " + line)
		}
	}
	for _, r := range d.Releases {
		fmt.Printf("\n  %s\n", i18n.T("roadmap.release", r.Name, orDash(r.Target), orDash(r.Shipped), len(r.Plans)))
	}
	if f := d.Forecast; f != nil {
		if f.Expected != "" {
			fmt.Printf("\n  %s\n", i18n.T("roadmap.forecast", f.Remaining, f.Unit, f.Velocity, f.WindowWeeks, f.Expected, orDash(f.Optimistic), orDash(f.Pessimistic)))
		} else {
			fmt.Printf("\n  %s\n", i18n.T("roadmap.no_forecast", f.Remaining, f.Unit, f.WindowWeeks))
		}
	}
	for _, w := range d.Warnings {
		fmt.Printf("  ⚠ %s\n", w)
	}
}

func datesLine(dt boardproto.Dates, unit string) string {
	var parts []string
	if dt.Start != "" || dt.Target != "" {
		parts = append(parts, i18n.T("roadmap.planned", orDash(dt.Start), orDash(dt.Target)))
	}
	if dt.Baseline != nil {
		parts = append(parts, i18n.T("roadmap.baseline", orDash(dt.Baseline.Target), dt.Baseline.Ref))
	}
	if dt.SlipDays != nil {
		parts = append(parts, i18n.T("roadmap.slip", *dt.SlipDays))
	}
	if dt.Actual != nil {
		parts = append(parts, i18n.T("roadmap.actual", orDash(dt.Actual.Start), orDash(dt.Actual.End)))
	}
	if dt.Work != nil {
		parts = append(parts, i18n.T("roadmap.work", dt.Work.Done, dt.Work.Total, unit))
	}
	if dt.Release != "" {
		parts = append(parts, "release "+dt.Release)
	}
	return strings.Join(parts, " · ")
}
