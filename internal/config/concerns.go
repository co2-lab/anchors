// @anchors
//   code: CNCCN
//   ref: CNCRN

package config

import (
	"fmt"
	"regexp"
	"strings"
)

// Concern is a subject that cuts across every target — security, performance, privacy, what
// the project names — and that every open plan answers: the spec, doctrine or risk that
// carries it, or why it does not apply. The project chooses the list; Anchors only asks that
// no plan stays silent on one (`plan-concerns`).
//
// A plan that never weighed a subject closes as well as one that did: nothing in its
// objective, phases or definition of done says the subject was left out, and the specs it
// seeds inherit the silence.
type Concern struct {
	// Name is how a plan cites the concern: `@concern <name>: <answer>`.
	Name string `yaml:"name"`
	// Ask is the question the answer settles, shown in the plan's template and in the gate's
	// message (`who may do what, and which data leaves the system`).
	Ask string `yaml:"ask,omitempty"`
}

// concernNameRE is a concern's name: lower case, a letter first, words joined by hyphens.
var concernNameRE = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// ConcernNames are the names of the declared concerns, in the declared order.
func (c *Config) ConcernNames() []string {
	if c == nil {
		return nil
	}
	out := make([]string, 0, len(c.Concerns))
	for _, k := range c.Concerns {
		out = append(out, k.Name)
	}
	return out
}

// ConcernAsk is the question of a declared concern, empty when it has none or is not declared.
func (c *Config) ConcernAsk(name string) string {
	if c == nil {
		return ""
	}
	for _, k := range c.Concerns {
		if k.Name == name {
			return strings.TrimSpace(k.Ask)
		}
	}
	return ""
}

// validateConcerns refuses a concern a plan could not cite: a name outside the marker's
// grammar, or the same name twice.
func validateConcerns(cs []Concern) error {
	seen := map[string]bool{}
	for i, k := range cs {
		if !concernNameRE.MatchString(k.Name) {
			return fmt.Errorf("concerns[%d]: name %q must be lower case, a letter first, words joined by hyphens (security, data-retention): a plan cites it as `@concern <name>: <answer>`", i, k.Name)
		}
		if seen[k.Name] {
			return fmt.Errorf("concerns[%d]: %q is declared twice", i, k.Name)
		}
		seen[k.Name] = true
	}
	return nil
}
