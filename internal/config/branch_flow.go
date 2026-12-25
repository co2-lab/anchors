// @anchors
//   code: BRFLB
//   ref: BFSBR

package config

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// BranchFlow is the project's branch flow: which branches a branch may receive a merge from,
// and which branches take no commit of their own. A release flow run backwards — commits on
// the production branch, the review branch aligned from it — went unnoticed: nothing said
// which way the work goes (reported from a project, 2026-10-23).
type BranchFlow struct {
	// Merges names, for each base branch, the head branches a pull request may merge into it.
	// A base no entry names takes a merge from anywhere.
	Merges map[string][]string `yaml:"merges,omitempty"`
	// Protected are the branches that take no commit of their own, only merges.
	Protected []string `yaml:"protected,omitempty"`
	// Transitions label the merges from one branch into another in the project's own words —
	// a promotion, a back-merge, a hotfix, work. Anchors gives a label no meaning: it repeats
	// it to whoever reads the flow (`anchors branch flow --json`, `branch check --json`), which
	// turns it into the pull request's label.
	Transitions []BranchTransition `yaml:"transitions,omitempty"`
	// Propagate names, for a branch or a pattern of branches, the branches every commit of it
	// must reach — a hotfix on the production branch goes back to review and to develop. A
	// release whose branch received thirty hotfixes nobody carried back met them all at once,
	// as hundreds of conflicts (reported from a project). Each entry is the list of
	// destinations, or `{to, mode, within}`: `mode: warn` informs until the work comes back
	// and never refuses; `required` (the list's meaning) refuses past the window. A pattern
	// (`hotfix/*`, `re:…`) names the branches it matches, and says its mode: most branches of
	// a repository are named by a pattern, and few of them must come back.
	Propagate map[string]PropagateTargets `yaml:"propagate,omitempty"`
	// PropagateWithin is how long a commit may wait to reach a branch it must propagate to
	// before work into that branch is refused — `1d`, `12h`; empty, it must have arrived before
	// any. An entry's own `within` overrides it.
	PropagateWithin string `yaml:"propagate_within,omitempty"`
}

// The modes of a propagation: required refuses past the window, warn only informs.
const (
	PropagateRequired = "required"
	PropagateWarn     = "warn"
)

// PropagateTargets is a propagate entry: the branches the source reaches, its mode and its own
// window. Written as a list, it is the destinations alone, required.
type PropagateTargets struct {
	To     []string `yaml:"to"`
	Mode   string   `yaml:"mode,omitempty"`
	Within string   `yaml:"within,omitempty"`
}

// UnmarshalYAML reads the list form and the mapping form, refusing a key the mapping does not
// know: the configuration is strict, and a decode inside a custom reader is not.
func (t *PropagateTargets) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.SequenceNode:
		return n.Decode(&t.To)
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			switch k := n.Content[i].Value; k {
			case "to", "mode", "within":
			default:
				return fmt.Errorf("line %d: branch_flow: propagate: field %s not found (to, mode, within)", n.Content[i].Line, k)
			}
		}
		type plain PropagateTargets
		var p plain
		if err := n.Decode(&p); err != nil {
			return err
		}
		*t = PropagateTargets(p)
		return nil
	}
	return fmt.Errorf("line %d: branch_flow: propagate: a list of branches or {to, mode, within}", n.Line)
}

// MarshalYAML writes the list form when the entry says nothing else.
func (t PropagateTargets) MarshalYAML() (any, error) {
	if t.Mode == "" && t.Within == "" {
		return t.To, nil
	}
	type plain PropagateTargets
	return plain(t), nil
}

// IsBranchPattern says whether a name is a pattern — a glob or `re:` — and not a branch.
func IsBranchPattern(s string) bool {
	return strings.HasPrefix(s, "re:") || strings.ContainsAny(s, "*?[")
}

// PropagateKeys are the sources propagate declares, sorted.
func (f *BranchFlow) PropagateKeys() []string {
	if f == nil {
		return nil
	}
	keys := make([]string, 0, len(f.Propagate))
	for k := range f.Propagate {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// PropagateModeOf is an entry's mode: what it declares, else required.
func (f *BranchFlow) PropagateModeOf(key string) string {
	if f == nil {
		return PropagateRequired
	}
	if m := f.Propagate[key].Mode; m != "" {
		return m
	}
	return PropagateRequired
}

// PropagateWindowOf is the wait an entry allows, and how it was written: its own `within`,
// else `propagate_within`.
func (f *BranchFlow) PropagateWindowOf(key string) (time.Duration, string) {
	if f == nil {
		return 0, ""
	}
	w := f.PropagateWithin
	if own := f.Propagate[key].Within; own != "" {
		w = own
	}
	d, _ := parseWindow(w)
	return d, w
}

// PropagateWindow is the wait `propagate_within` allows: days (`2d`) or a Go duration
// (`12h`); zero when not declared.
func (f *BranchFlow) PropagateWindow() time.Duration {
	if f == nil {
		return 0
	}
	d, _ := parseWindow(f.PropagateWithin)
	return d
}

// ParseWindow reads a window as the configuration writes it: `Nd` or a Go duration; empty
// is zero.
func ParseWindow(s string) (time.Duration, error) { return parseWindow(s) }

// parseWindow reads `Nd` or a Go duration; empty is zero.
func parseWindow(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(days)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("%q is not a number of days", s)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("%q is not a duration (2d, 12h)", s)
	}
	return d, nil
}

// BranchTransition labels the merges of a `from` (head) pattern into a `to` (base) pattern.
type BranchTransition struct {
	From  string `yaml:"from"`
	To    string `yaml:"to"`
	Label string `yaml:"label"`
}

// TransitionOf is the label of a merge of head into base: the first entry of `transitions`,
// in the order written, whose from matches head and whose to matches base; "" when none does.
func (f *BranchFlow) TransitionOf(head, base string) string {
	if f == nil {
		return ""
	}
	for _, t := range f.Transitions {
		if BranchMatches(t.From, head) && BranchMatches(t.To, base) {
			return t.Label
		}
	}
	return ""
}

// EntryOf is the `merges` entry that rules base: the key naming it exactly, else the first
// pattern key, in sorted order, that matches it; found is false when none does.
func (f *BranchFlow) EntryOf(base string) (key string, heads []string, found bool) {
	if f == nil {
		return "", nil, false
	}
	if heads, ok := f.Merges[base]; ok {
		return base, heads, true
	}
	keys := make([]string, 0, len(f.Merges))
	for k := range f.Merges {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if BranchMatches(k, base) {
			return k, f.Merges[k], true
		}
	}
	return "", nil, false
}

// EntriesTaking are the `merges` keys whose entry takes head, sorted — patterns included,
// unlike BasesOf, which names branches.
func (f *BranchFlow) EntriesTaking(head string) []string {
	if f == nil || head == "" {
		return nil
	}
	var keys []string
	for k, heads := range f.Merges {
		if slicesContainsMatch(heads, head) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// BranchMatches says whether a branch name matches a pattern: a glob whose `*` does not
// cross `/` (`hotfix/*`), or a regular expression after `re:`, matched whole.
func BranchMatches(pattern, branch string) bool {
	if re, ok := strings.CutPrefix(pattern, "re:"); ok {
		r, err := regexp.Compile("^(?:" + re + ")$")
		return err == nil && r.MatchString(branch)
	}
	ok, err := path.Match(pattern, branch)
	return err == nil && ok
}

// MergeAllowed says whether a pull request may merge head into base, and the heads base
// takes. The entry whose pattern names base exactly wins over a pattern that matches it; a
// base no entry matches takes any head, unless it is protected — a protected branch takes
// only what an entry allows.
func (f *BranchFlow) MergeAllowed(head, base string) (bool, []string) {
	if f == nil {
		return true, nil
	}
	// @no-guard: EntryOf guards base, and an empty base is ruled by no entry
	_, heads, found := f.EntryOf(base)
	if !found {
		return !f.IsProtected(base), nil
	}
	for _, h := range heads {
		if BranchMatches(h, head) {
			return true, heads
		}
	}
	return false, heads
}

// BasesOf are the branches a head merges into: each base the flow names by its own name —
// not a pattern, which names no one branch — whose entry takes the head, sorted.
func (f *BranchFlow) BasesOf(head string) []string {
	if f == nil || head == "" {
		return nil
	}
	var bases []string
	for base, heads := range f.Merges {
		if strings.HasPrefix(base, "re:") || strings.ContainsAny(base, "*?[\\") || base == head {
			continue
		}
		if slicesContainsMatch(heads, head) {
			bases = append(bases, base)
		}
	}
	sort.Strings(bases)
	return bases
}

func slicesContainsMatch(patterns []string, branch string) bool {
	for _, p := range patterns {
		if BranchMatches(p, branch) {
			return true
		}
	}
	return false
}

// IsProtected says whether the branch takes no commit of its own.
func (f *BranchFlow) IsProtected(branch string) bool {
	if f == nil || branch == "" {
		return false
	}
	for _, p := range f.Protected {
		if BranchMatches(p, branch) {
			return true
		}
	}
	return false
}

// validateBranchFlow refuses a pattern that is neither a glob nor a regular expression: it
// would match nothing, and the flow it guards would pass unguarded.
func validateBranchFlow(f *BranchFlow) error {
	if f == nil {
		return nil
	}
	var pats []string
	for base, heads := range f.Merges {
		pats = append(pats, base)
		pats = append(pats, heads...)
	}
	pats = append(pats, f.Protected...)
	for i, t := range f.Transitions {
		if t.From == "" || t.To == "" || strings.TrimSpace(t.Label) == "" {
			return fmt.Errorf("branch_flow: transitions[%d] needs from, to and label", i)
		}
		pats = append(pats, t.From, t.To)
	}
	sort.Strings(pats)
	for _, p := range pats {
		if err := validBranchPattern(p); err != nil {
			return fmt.Errorf("branch_flow: %w", err)
		}
	}
	for _, from := range f.PropagateKeys() {
		t := f.Propagate[from]
		if from == "" {
			return fmt.Errorf("branch_flow: propagate: an entry with no source")
		}
		if IsBranchPattern(from) {
			if err := validBranchPattern(from); err != nil {
				return fmt.Errorf("branch_flow: propagate: %w", err)
			}
			if t.Mode == "" {
				return fmt.Errorf("branch_flow: propagate: the pattern %q says its mode — {to: [...], mode: warn} or mode: required", from)
			}
		}
		if len(t.To) == 0 {
			return fmt.Errorf("branch_flow: propagate: %s names no branch to reach", from)
		}
		switch t.Mode {
		case "", PropagateRequired, PropagateWarn:
		default:
			return fmt.Errorf("branch_flow: propagate: %s: mode %q is warn or required", from, t.Mode)
		}
		for _, to := range t.To {
			if to == "" || IsBranchPattern(to) {
				return fmt.Errorf("branch_flow: propagate: %s reaches branches, not patterns: %q", from, to)
			}
			if to == from {
				return fmt.Errorf("branch_flow: propagate: %s propagates to itself", from)
			}
		}
		if _, err := parseWindow(t.Within); err != nil {
			return fmt.Errorf("branch_flow: propagate: %s: within: %w", from, err)
		}
	}
	if _, err := parseWindow(f.PropagateWithin); err != nil {
		return fmt.Errorf("branch_flow: propagate_within: %w", err)
	}
	return nil
}

// validBranchPattern refuses a pattern that is neither a glob nor a regular expression.
func validBranchPattern(p string) error {
	if re, ok := strings.CutPrefix(p, "re:"); ok {
		if _, err := regexp.Compile(re); err != nil {
			return fmt.Errorf("%q is not a regular expression: %v", p, err)
		}
	} else if _, err := path.Match(p, ""); err != nil {
		return fmt.Errorf("%q is not a branch pattern: %v", p, err)
	}
	return nil
}
