// @anchors
//   code: RRCRA
//   ref: RPRTS

package quality

import (
	"fmt"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/machine"
	"github.com/co2-lab/anchors/internal/runs"
)

// renderResources is what the project holds of the machine: its disk — the volume, the outputs
// it declares, its worktrees, from the saved measure — and its watched processes and the
// machine's limits, read now; each limit past said beside it.
func renderResources(ctx reportCtx) string {
	var b strings.Builder
	b.WriteString(reportHeader("Resources report", ctx.when))
	if ctx.cfg == nil {
		b.WriteString("_anchors.yaml not found._ Run `anchors init`.\n")
		b.WriteString(reportFooter())
		return b.String()
	}
	now := time.Now()
	m := machine.This()
	fmt.Fprintf(&b, "## Machine\n\n%.0f CPU, %s of memory", m.CPUs, disk.Size(m.Memory))
	if free, ok := machine.FreeMemory(); ok {
		fmt.Fprintf(&b, ", %s free", disk.Size(free))
	}
	b.WriteString(".\n\n## Disk\n\n")
	vol, err := disk.Free(ctx.root)
	if err != nil {
		fmt.Fprintf(&b, "_The volume could not be read: %v._\n\n", err)
	} else {
		snap, _ := disk.Load(ctx.root)
		b.WriteString("```text\n")
		for _, l := range disk.Lines(snap, vol, ctx.cfg.Disk, now) {
			b.WriteString(l + "\n")
		}
		b.WriteString("```\n\n")
		if ctx.cfg.Disk == nil {
			b.WriteString("_The project declares no `disk:` — only the free space is watched (`anchors guide disk`)._\n\n")
		}
		if ws := disk.Warnings(snap, vol, ctx.cfg.Disk, now); len(ws) > 0 {
			b.WriteString("### Past a limit\n\n")
			for _, w := range ws {
				fmt.Fprintf(&b, "- **%s**: %s\n", w.Subject, w.Detail)
				for _, s := range w.Suggest {
					fmt.Fprintf(&b, "  - `%s`\n", s)
				}
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("## Processes\n\n")
	if ctx.cfg.Processes == nil {
		b.WriteString("_The project declares no `processes:` (`anchors guide processes`)._\n")
		b.WriteString(reportFooter())
		return b.String()
	}
	b.WriteString("| kind | pattern | limits on this machine |\n|---|---|---|\n")
	for _, w := range ctx.cfg.Processes.Watch {
		fmt.Fprintf(&b, "| %s | `%s` | %s |\n", w.Name, w.Pattern, runs.LimitsFor(w, m))
	}
	rows, ok := runs.ReadProcRows(ctx.root, ctx.cfg, m)
	switch {
	case !ok:
		b.WriteString("\n_The process table could not be read._\n")
	case len(rows) == 0:
		b.WriteString("\n_No watched process of the project is running._\n")
	default:
		b.WriteString("\n| kind | pid | age | memory | past max_age |\n|---|---|---|---|---|\n")
		for _, r := range rows {
			fmt.Fprintf(&b, "| %s | %d | %s | %s | %v |\n", r.Watch, r.PID, disk.Age(r.Age), disk.Size(r.Memory), r.PastAge)
		}
	}
	if mach := ctx.cfg.Processes.Machine; mach != nil {
		b.WriteString("\n### Machine limits\n\n")
		if v, tier, ok := mach.WarnFreeMemory.Bytes(m, m.Memory); ok {
			fmt.Fprintf(&b, "- warned below %s of free memory (%s)\n", disk.Size(v), tier)
		}
		if v, tier, ok := mach.WarnLoad.Count(m, m.CPUs); ok {
			fmt.Fprintf(&b, "- warned past a load of %.1f (%s)\n", v, tier)
		}
	}
	b.WriteString(reportFooter())
	return b.String()
}
