// @anchors
//   code: LMCNL
//   ref: LMTSI

package config

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Machine is what a limit is read against: the machine's CPUs and memory, and — for a disk
// limit — the volume's size.
type Machine struct {
	CPUs   float64
	Memory int64
}

// Limit is a threshold that may depend on the machine it runs on: one value (`2`, `4GB`), a
// share of the machine (`50%`), or tiers by the machine's capacity, the first that matches
// winning and one with no `when` the default. A project runs on a laptop of 2 CPUs and on a
// server of 32; one number fits neither (the user, 2026-12-10):
//
//	max_cpu:
//	  - when: {cpus: "<=2"}
//	    value: 1
//	  - when: {cpus: ">6"}
//	    value: 4
//	  - value: 2
type Limit struct {
	Tiers []LimitTier
}

// LimitTier is one value of a limit and the machines it is for.
type LimitTier struct {
	When  *LimitWhen `yaml:"when,omitempty"`
	Value string     `yaml:"value"`
}

// LimitWhen is the capacity a tier is for: a comparison on the CPUs (`<=2`, `>6`) and on the
// memory (`>=32GB`); both must hold when both are written.
type LimitWhen struct {
	CPUs   string `yaml:"cpus,omitempty"`
	Memory string `yaml:"memory,omitempty"`
}

// UnmarshalYAML reads a limit as one value or as a list of tiers.
func (l *Limit) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		l.Tiers = []LimitTier{{Value: n.Value}}
		return nil
	case yaml.SequenceNode:
		var tiers []LimitTier
		if err := n.Decode(&tiers); err != nil {
			return err
		}
		l.Tiers = tiers
		return nil
	}
	return fmt.Errorf("line %d: a limit is a value (2, 4GB, 50%%) or a list of tiers (- when: {cpus: \"<=2\"} value: 1)", n.Line)
}

// MarshalYAML writes a limit back as it was written: one value, or the tiers.
func (l Limit) MarshalYAML() (any, error) {
	if len(l.Tiers) == 1 && l.Tiers[0].When == nil {
		return l.Tiers[0].Value, nil
	}
	return l.Tiers, nil
}

// IsSet says whether the project wrote the limit.
func (l Limit) IsSet() bool { return len(l.Tiers) > 0 }

// Single is a limit of one value, as written.
func Single(v string) Limit { return Limit{Tiers: []LimitTier{{Value: v}}} }

// Pick is the tier for a machine — the first whose `when` holds, or the first with none — and
// a description of it ("cpus <=2", "default"); false when none is for this machine.
func (l Limit) Pick(m Machine) (LimitTier, string, bool) {
	for _, t := range l.Tiers {
		if t.When == nil {
			return t, "default", true
		}
		ok, _ := t.When.holds(m)
		if ok {
			return t, t.When.String(), true
		}
	}
	return LimitTier{}, "", false
}

// Count is the limit as a number for a machine — a plain number, or a share of `whole` (`50%`) —,
// with the tier it came from; false when it is not set or no tier is for this machine.
func (l Limit) Count(m Machine, whole float64) (float64, string, bool) {
	t, why, ok := l.Pick(m)
	if !ok {
		return 0, "", false
	}
	v, err := countValue(t.Value, whole)
	if err != nil {
		return 0, "", false
	}
	return v, why, true
}

// Bytes is the limit as a size for a machine — a size, or a share of `whole` (`25%`) —, with the
// tier it came from; false when it is not set or no tier is for this machine.
func (l Limit) Bytes(m Machine, whole int64) (int64, string, bool) {
	t, why, ok := l.Pick(m)
	if !ok {
		return 0, "", false
	}
	v, err := bytesValue(t.Value, whole)
	if err != nil {
		return 0, "", false
	}
	return v, why, true
}

func countValue(v string, whole float64) (float64, error) {
	v = strings.TrimSpace(v)
	if p, ok := strings.CutSuffix(v, "%"); ok {
		n, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("%q is not a share (50%%)", v)
		}
		return whole * n / 100, nil
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%q is not a number nor a share (2, 50%%)", v)
	}
	return n, nil
}

func bytesValue(v string, whole int64) (int64, error) {
	v = strings.TrimSpace(v)
	if p, ok := strings.CutSuffix(v, "%"); ok {
		n, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("%q is not a share (25%%)", v)
		}
		return int64(float64(whole) * n / 100), nil
	}
	b, err := ParseBytes(v)
	if err != nil {
		return 0, fmt.Errorf("%q is not a size nor a share (4GB, 25%%)", v)
	}
	return b, nil
}

// holds says whether the machine meets the condition.
func (w LimitWhen) holds(m Machine) (bool, error) {
	if w.CPUs != "" {
		op, rest := splitOp(w.CPUs)
		n, err := strconv.ParseFloat(rest, 64)
		if err != nil {
			return false, fmt.Errorf("cpus %q: write a comparison and a number (<=2, >6)", w.CPUs)
		}
		if !compare(m.CPUs, op, n) {
			return false, nil
		}
	}
	if w.Memory != "" {
		op, rest := splitOp(w.Memory)
		b, err := ParseBytes(rest)
		if err != nil {
			return false, fmt.Errorf("memory %q: write a comparison and a size (>=32GB)", w.Memory)
		}
		if !compare(float64(m.Memory), op, float64(b)) {
			return false, nil
		}
	}
	return true, nil
}

func (w LimitWhen) String() string {
	var parts []string
	if w.CPUs != "" {
		parts = append(parts, "cpus "+w.CPUs)
	}
	if w.Memory != "" {
		parts = append(parts, "memory "+w.Memory)
	}
	return strings.Join(parts, ", ")
}

func splitOp(s string) (string, string) {
	s = strings.TrimSpace(s)
	for _, op := range []string{"<=", ">=", "==", "<", ">", "="} {
		if rest, ok := strings.CutPrefix(s, op); ok {
			return op, strings.TrimSpace(rest)
		}
	}
	return "==", s
}

func compare(a float64, op string, b float64) bool {
	switch op {
	case "<=":
		return a <= b
	case ">=":
		return a >= b
	case "<":
		return a < b
	case ">":
		return a > b
	}
	return a == b
}

// validateLimit refuses a limit whose values do not read as the kind asked — `count` (a number
// or a share) or `bytes` (a size or a share) —, whose conditions do not read, or that has a tier
// with no value or a condition with nothing in it.
func validateLimit(field string, l Limit, kind string) error {
	for i, t := range l.Tiers {
		where := field
		if len(l.Tiers) > 1 {
			where = fmt.Sprintf("%s[%d]", field, i)
		}
		if strings.TrimSpace(t.Value) == "" {
			return fmt.Errorf("%s: value is empty", where)
		}
		var err error
		if kind == "bytes" {
			_, err = bytesValue(t.Value, 0)
		} else {
			_, err = countValue(t.Value, 0)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		if t.When != nil {
			if t.When.CPUs == "" && t.When.Memory == "" {
				return fmt.Errorf("%s.when: say cpus, memory or both — a tier for every machine has no when", where)
			}
			if _, err := t.When.holds(Machine{}); err != nil {
				return fmt.Errorf("%s.when: %w", where, err)
			}
		}
	}
	return nil
}

// IsZero lets an unwritten limit be left out when the configuration is written back.
func (l Limit) IsZero() bool { return len(l.Tiers) == 0 }
