// @anchors
//   code: BRFLB
//   ref: BFSBR

package config

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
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
