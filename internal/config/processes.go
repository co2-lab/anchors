// @anchors
//   code: PRCNP
//   ref: PRCSS

package config

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"strings"
	"time"
)

// Processes are the processes the project starts and may forget — a test runner's workers, a
// dev server, a watcher —, each with the limits past which it is stuck or runaway, and the
// limits of the machine the project warns about. The patterns are the project's: Anchors knows
// no tool's process by itself.
type Processes struct {
	Watch []ProcessWatch `yaml:"watch,omitempty"`
	// Machine are limits on the whole machine, which only warn.
	Machine *MachineLimits `yaml:"machine,omitempty"`
}

// ProcessWatch is one kind of process: how it is recognized and the limits it may not pass.
type ProcessWatch struct {
	Name string `yaml:"name"`
	// Pattern is a regular expression on the process's command line; the text a shell takes after
	// `-c` is not read.
	Pattern string `yaml:"pattern"`
	// MaxAge is how long the process may live (`2h`, `1d`).
	MaxAge string `yaml:"max_age,omitempty"`
	// MaxMemory is the memory it may hold (`4GB`, `25%` of the machine, or tiers).
	MaxMemory Limit `yaml:"max_memory,omitempty"`
	// MaxCPU is the CPUs it may keep busy (`2`, `50%` of the machine's CPUs, or tiers).
	MaxCPU Limit `yaml:"max_cpu,omitempty"`
	// Sustained is how long it must stay over MaxMemory or MaxCPU before it counts: a burst of a
	// build is no runaway. Empty: DefaultSustained.
	Sustained string `yaml:"sustained,omitempty"`
	// Clear is `auto` — the default — when Anchors closes a process past a limit, `never` when
	// it only warns.
	Clear string `yaml:"clear,omitempty"`
}

// MachineLimits are the machine's limits the project is warned about.
type MachineLimits struct {
	// WarnFreeMemory is the free memory below which the project is warned (`4GB`, `10%`, tiers).
	WarnFreeMemory Limit `yaml:"warn_free_memory,omitempty"`
	// WarnLoad is the load past which the project is warned, in CPUs (`8`, `100%` of the CPUs,
	// tiers).
	WarnLoad Limit `yaml:"warn_load,omitempty"`
}

// DefaultSustained is how long a process must stay over a memory or CPU limit to count.
const DefaultSustained = 5 * time.Minute

// AutoClose says whether Anchors closes the process once it is past a limit: by default it
// does; `clear: never` only warns.
func (p ProcessWatch) AutoClose() bool { return p.Clear != "never" }

// SustainedFor is how long the process must stay over a memory or CPU limit to count.
func (p ProcessWatch) SustainedFor() time.Duration {
	if d, err := parseWindow(p.Sustained); err == nil && d > 0 {
		return d
	}
	return DefaultSustained
}

// MaxAgeFor is how long the process may live; 0 for no limit.
func (p ProcessWatch) MaxAgeFor() time.Duration {
	d, _ := parseWindow(p.MaxAge)
	return d
}

// Regexp is the compiled pattern; nil when it does not compile, which the load refuses.
func (p ProcessWatch) Regexp() *regexp.Regexp {
	re, _ := regexp.Compile(p.Pattern)
	return re
}

// Anchored says whether every way the pattern matches starts at the command line's beginning
// (`^`). One that does not matches a command that only cites the name — a prompt, a log's path.
func (p ProcessWatch) Anchored() bool {
	re, err := syntax.Parse(p.Pattern, syntax.Perl)
	return err == nil && startsAnchored(re)
}

func startsAnchored(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpBeginText, syntax.OpBeginLine:
		return true
	case syntax.OpCapture, syntax.OpConcat:
		return len(re.Sub) > 0 && startsAnchored(re.Sub[0])
	case syntax.OpAlternate:
		for _, s := range re.Sub {
			if !startsAnchored(s) {
				return false
			}
		}
		return true
	}
	return false
}

// validateProcesses refuses a kind with no name, a name twice, no pattern or one that does not
// compile, no limit at all, a window or a limit that does not read, and a clear that is neither
// auto nor never.
func validateProcesses(p *Processes) error {
	if p == nil {
		return nil
	}
	seen := map[string]bool{}
	for i, w := range p.Watch {
		where := fmt.Sprintf("processes.watch[%d]", i)
		if strings.TrimSpace(w.Name) == "" {
			return fmt.Errorf("%s: name is empty — say what the process is (test workers, dev server)", where)
		}
		where = "processes.watch." + w.Name
		if seen[w.Name] {
			return fmt.Errorf("%s: the name is declared twice", where)
		}
		seen[w.Name] = true
		if strings.TrimSpace(w.Pattern) == "" {
			return fmt.Errorf("%s.pattern is empty — a regular expression on the process's command line", where)
		}
		if _, err := regexp.Compile(w.Pattern); err != nil {
			return fmt.Errorf("%s.pattern: %q is no regular expression: %v", where, w.Pattern, err)
		}
		if w.MaxAge == "" && !w.MaxMemory.IsSet() && !w.MaxCPU.IsSet() {
			return fmt.Errorf("%s: no limit — say max_age, max_memory or max_cpu", where)
		}
		for _, f := range []struct{ name, v string }{{"max_age", w.MaxAge}, {"sustained", w.Sustained}} {
			if _, err := parseWindow(f.v); err != nil {
				return fmt.Errorf("%s.%s: %w", where, f.name, err)
			}
		}
		if err := validateLimit(where+".max_memory", w.MaxMemory, "bytes"); err != nil {
			return err
		}
		if err := validateLimit(where+".max_cpu", w.MaxCPU, "count"); err != nil {
			return err
		}
		switch w.Clear {
		case "", "auto", "never":
		default:
			return fmt.Errorf("%s.clear: %q — write auto or never", where, w.Clear)
		}
	}
	if m := p.Machine; m != nil {
		if err := validateLimit("processes.machine.warn_free_memory", m.WarnFreeMemory, "bytes"); err != nil {
			return err
		}
		if err := validateLimit("processes.machine.warn_load", m.WarnLoad, "count"); err != nil {
			return err
		}
	}
	return nil
}
