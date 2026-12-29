// @anchors
//   code: PRINB
//   ref: PRHLP

package health

import (
	"fmt"
	"runtime"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/machine"
	"github.com/co2-lab/anchors/internal/runs"
)

// readProcRows reads the project's watched processes; a variable so the diagnosis can be proven
// without the machine's processes.
var readProcRows = runs.ReadProcRows

// checkProcesses says the project's watched processes past their age, from one reading of the
// system — whether one stays over a memory or CPU limit takes the monitor's ticks, and it is the
// monitor that closes. A project that declares no `processes:` is told once how to; its
// forgotten processes are otherwise nobody's to find. A pattern not anchored at the program, of a
// kind the monitor closes, is observed: it also matches a command that only cites the name.
func checkProcesses(cfg *config.Config, root string) []Finding {
	if cfg == nil || root == "" {
		return nil
	}
	if cfg.Processes == nil {
		return []Finding{{"processes-undeclared", Info, "processes", i18n.T("health.processes_undeclared")}}
	}
	var out []Finding
	for _, w := range cfg.Processes.Watch {
		if w.AutoClose() && !w.Anchored() {
			out = append(out, Finding{"process-pattern-loose", Info, w.Name, i18n.T("health.process_pattern_loose", w.Pattern)})
		}
	}
	m := config.Machine{CPUs: float64(runtime.NumCPU()), Memory: machine.TotalMemory()}
	rows, ok := readProcRows(root, cfg, m)
	if !ok {
		return out
	}
	for _, r := range rows {
		if !r.PastAge {
			continue
		}
		out = append(out, Finding{"process-past-age", Warn, fmt.Sprintf("%s pid %d", r.Watch, r.PID),
			i18n.T("health.process_past_age", disk.Age(r.Age), r.Limits, r.Cmd, r.PID)})
	}
	return out
}
