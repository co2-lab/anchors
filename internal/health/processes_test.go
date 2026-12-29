// @anchors
//   code: PRTSI
//   ref: PRHLP

package health

import (
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/runs"
)

func withRows(t *testing.T, rows []runs.ProcRow, ok bool) {
	t.Helper()
	was := readProcRows
	readProcRows = func(string, *config.Config, config.Machine) ([]runs.ProcRow, bool) { return rows, ok }
	t.Cleanup(func() { readProcRows = was })
}

func TestProcesses_undeclared(t *testing.T) {
	t.Run("PRHLP-B01: A project that declares no processes is told how", func(t *testing.T) {})
	f := checkProcesses(&config.Config{}, t.TempDir())
	if len(f) != 1 || f[0].Check != "processes-undeclared" || f[0].Severity != Info || !strings.Contains(f[0].Detail, "guide processes") {
		t.Errorf("an observation naming the guide: %+v", f)
	}
}

func TestProcesses_pastAge(t *testing.T) {
	t.Run("PRHLP-B02: A watched process past its age is warned", func(t *testing.T) {})
	withRows(t, []runs.ProcRow{
		{Watch: "workers", PID: 7, Cmd: "node jest-worker", Age: 3 * time.Hour, PastAge: true, Limits: "max_age 2h"},
		{Watch: "workers", PID: 8, Cmd: "node jest-worker", Age: time.Minute},
	}, true)
	f := checkProcesses(&config.Config{Processes: &config.Processes{}}, t.TempDir())
	if len(f) != 1 || f[0].Severity != Warn || !strings.Contains(f[0].Subject, "pid 7") || !strings.Contains(f[0].Detail, "kill 7") || !strings.Contains(f[0].Detail, "max_age 2h") {
		t.Errorf("the old one, with its limits and how to end it: %+v", f)
	}
}

func TestProcesses_unreadable(t *testing.T) {
	t.Run("PRHLP-E01: A process table that cannot be read says nothing of the processes", func(t *testing.T) {})
	withRows(t, nil, false)
	if f := checkProcesses(&config.Config{Processes: &config.Processes{}}, t.TempDir()); len(f) != 0 {
		t.Errorf("nothing said: %+v", f)
	}
}

func TestProcesses_loosePattern(t *testing.T) {
	t.Run("PRHLP-B03: A loose pattern of a kind the monitor closes is observed", func(t *testing.T) {})
	withRows(t, nil, true)
	f := checkProcesses(&config.Config{Processes: &config.Processes{Watch: []config.ProcessWatch{
		{Name: "loose", Pattern: "jest-worker"},
		{Name: "said", Pattern: "jest-worker", Clear: "never"},
		{Name: "tight", Pattern: `^\S*node \S*/jest-worker/`},
	}}}, t.TempDir())
	if len(f) != 1 || f[0].Subject != "loose" || f[0].Severity != Info || !strings.Contains(f[0].Detail, `^\S*node`) {
		t.Errorf("only the loose one the monitor closes: %+v", f)
	}
}
