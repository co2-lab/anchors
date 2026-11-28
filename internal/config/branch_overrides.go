// @anchors
//   code: BOCBR
//   ref: BROVB

package config

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// A project whose agents push to feature branches all day asked the push to run only what is
// cheap there — a secret leaked, the types — and every gate where the work lands. One
// configuration for every branch could not say both. `branch_overrides:` changes, on the
// branches a pattern matches, the push's demands and the gates: which run, and what any of
// their fields says.

// BranchOverride is what a branch pattern changes on the branches it matches.
type BranchOverride struct {
	// PushReview are fields of `push_review:` that replace the project's on these branches.
	PushReview yaml.Node `yaml:"push_review,omitempty"`
	// OnlyGates, when given, are the only gates that run on these branches, by name.
	OnlyGates []string `yaml:"only_gates,omitempty"`
	// Gates are, by gate name, fields that replace the gate's own on these branches.
	Gates map[string]yaml.Node `yaml:"gates,omitempty"`
}

// AppliedOverride says which override a run took: the branch, the pattern, and how many of
// the declared gates still run.
type AppliedOverride struct {
	Branch, Pattern string
	Ran, Of         int
}

// validateBranchOverrides refuses an override no branch could take honestly: a pattern that is
// none, one matching a protected branch — the branches only merges reach are where the work
// lands, and loosening them would let it land unconfronted —, a gate the project does not
// declare, and a field a gate or `push_review:` does not have.
func (c *Config) validateBranchOverrides() error {
	for _, p := range c.branchPatterns() {
		o := c.BranchOverrides[p]
		if err := validBranchPattern(p); err != nil {
			return fmt.Errorf("branch_overrides: %w", err)
		}
		if c.BranchFlow != nil {
			for _, b := range c.BranchFlow.Protected {
				if BranchMatches(p, b) || p == b {
					return fmt.Errorf("branch_overrides.%s: %s is protected — what lands there is confronted whole, and no override loosens it", p, b)
				}
			}
		}
		for _, name := range o.OnlyGates {
			if c.gateNamed(name) < 0 {
				return fmt.Errorf("branch_overrides.%s.only_gates: %s is no gate of the project", p, name)
			}
		}
		for name, n := range o.Gates {
			i := c.gateNamed(name)
			if i < 0 {
				return fmt.Errorf("branch_overrides.%s.gates: %s is no gate of the project", p, name)
			}
			g := c.Gates[i]
			if err := overlayGate(&n, &g); err != nil {
				return fmt.Errorf("branch_overrides.%s.gates.%s: %w", p, name, err)
			}
			if g.Name != name {
				return fmt.Errorf("branch_overrides.%s.gates.%s: a gate's name is what the override finds it by, and is not overridden", p, name)
			}
			if err := g.checkSeverity(); err != nil {
				return fmt.Errorf("branch_overrides.%s: %w", p, err)
			}
		}
		if o.PushReview.Kind != 0 {
			pr := PushReview{}
			if c.PushReview != nil {
				pr = *c.PushReview
			}
			if err := overlay(&o.PushReview, &pr); err != nil {
				return fmt.Errorf("branch_overrides.%s.push_review: %w", p, err)
			}
			if err := validatePushReview(&pr); err != nil {
				return fmt.Errorf("branch_overrides.%s: %w", p, err)
			}
		}
	}
	return nil
}

// ApplyBranch changes the configuration as the override of the branch says, and says which it
// took; nil when no pattern matches the branch, or it is unknown. A branch two patterns match
// is refused: which one wins would be the order of the file.
func (c *Config) ApplyBranch(branch string) (*AppliedOverride, error) {
	if branch == "" || len(c.BranchOverrides) == 0 {
		return nil, nil
	}
	var matched []string
	for _, p := range c.branchPatterns() {
		if BranchMatches(p, branch) {
			matched = append(matched, p)
		}
	}
	switch len(matched) {
	case 0:
		return nil, nil
	case 1:
	default:
		return nil, fmt.Errorf("branch_overrides: %s matches %s — keep one pattern per branch", branch, strings.Join(matched, " and "))
	}
	p := matched[0]
	o := c.BranchOverrides[p]
	of := len(c.Gates)
	gates := make([]Gate, 0, len(c.Gates))
	only := map[string]bool{}
	for _, name := range o.OnlyGates {
		only[name] = true
	}
	for _, g := range c.Gates {
		if len(only) > 0 && !only[g.Name] {
			continue
		}
		if n, ok := o.Gates[g.Name]; ok {
			if err := overlayGate(&n, &g); err != nil {
				return nil, fmt.Errorf("branch_overrides.%s.gates.%s: %w", p, g.Name, err)
			}
		}
		gates = append(gates, g)
	}
	c.Gates = gates
	if o.PushReview.Kind != 0 {
		pr := PushReview{}
		if c.PushReview != nil {
			pr = *c.PushReview
		}
		if err := overlay(&o.PushReview, &pr); err != nil {
			return nil, fmt.Errorf("branch_overrides.%s.push_review: %w", p, err)
		}
		c.PushReview = &pr
	}
	return &AppliedOverride{Branch: branch, Pattern: p, Ran: len(gates), Of: of}, nil
}

func (c *Config) branchPatterns() []string {
	out := make([]string, 0, len(c.BranchOverrides))
	for p := range c.BranchOverrides {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (c *Config) gateNamed(name string) int {
	for i, g := range c.Gates {
		if g.Name == name {
			return i
		}
	}
	return -1
}

// overlayGate is overlay on a gate. An override that turns `blocking` and says no `severity`
// drops the gate's: the levels a blocking gate declared — a pending that blocks — would make
// the gate it turned informative block still, or refuse it.
func overlayGate(n *yaml.Node, g *Gate) error {
	if err := overlay(n, g); err != nil {
		return err
	}
	var keys map[string]yaml.Node
	if n.Decode(&keys) == nil {
		_, blocking := keys["blocking"]
		_, severity := keys["severity"]
		if blocking && !severity {
			g.Severity = nil
		}
	}
	return nil
}

// overlay decodes the fields a node gives onto v, leaving the others as they are, and refuses
// a field v does not have, as the configuration's load does. v is copied first, through its
// YAML: decoded in place, a pointer or a map v shares with the declared value — a gate's
// severity, its floors — would change it too.
func overlay[T any](n *yaml.Node, v *T) error {
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	var fresh T
	if err := yaml.Unmarshal(b, &fresh); err != nil {
		return err
	}
	b, err = yaml.Marshal(n)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&fresh); err != nil {
		return err
	}
	*v = fresh
	return nil
}
