// @anchors
//   code: JRGTJ
//   ref: JRNYO

package gate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// A journey decides the combinations: when an outcome depends on the state of several actors
// and on where one comes in, each combination is decided by a rule of some unit, or said to
// be impossible. It lives in the product doctrine, which is already where a rule crossing
// units lives, as a section:
//
//	## Journey: invite acceptance
//
//	Entries: email-link, signup, login
//	Dimensions:
//	- account: none, provisional, confirmed
//	- seat: individual, family @critical
//
//	| Code | When | Decided by |
//	| --- | --- | --- |
//	| `PRDCT-J01` | account=confirmed, seat=family | `SEATS-B04` |
//	| `PRDCT-J02` | entry=login, account=none | impossible: login asks an account |
//
// A row's When names some dimensions; the others hold any value. The entries are one more
// dimension, `entry`. Every pair of values of two dimensions must fall in a decided row —
// pairwise, the coverage that finds most interaction defects at a fraction of the product —,
// and the dimensions marked `@critical` are covered whole among themselves.

// journeyHeadingRE opens a journey section.
var journeyHeadingRE = regexp.MustCompile(`(?i)^(#{2,3})[^\S\n]+(?:journey|jornada)\b[^\S\n]*:?[^\S\n]*(.*)$`)

// journeyEntriesRE and journeyDimensionsRE are the section's declarations.
var (
	journeyEntriesRE    = regexp.MustCompile(`(?i)^\s*(?:entries|entradas)\s*:\s*(.+)$`)
	journeyDimensionsRE = regexp.MustCompile(`(?i)^\s*(?:dimensions|dimensões|dimensoes)\s*:\s*$`)
	journeyDimensionRE  = regexp.MustCompile(`^\s*[-*]\s+([A-Za-z0-9_.-]+)\s*:\s*(.+)$`)
	journeyImpossibleRE = regexp.MustCompile(`(?i)^(?:impossible|impossível|impossivel)\s*:\s*(\S.*)$`)
	journeyCriticalRE   = regexp.MustCompile(`@critical\b`)
)

// JourneyDimension is a dimension of a journey and its values.
type JourneyDimension struct {
	Name     string
	Values   []string
	Critical bool
}

// JourneyRow is a decided (or undecided) combination: what it fixes, and who decides it.
type JourneyRow struct {
	Code       string
	Line       int
	When       map[string]string
	DecidedBy  []string // the rule codes that decide it
	Impossible string   // why it cannot happen, when it cannot
	Errors     []string // dimensions or values the journey does not declare
}

// Journey is one journey section.
type Journey struct {
	Name       string
	Line       int
	Dimensions []JourneyDimension
	Rows       []JourneyRow
}

// ParseJourneys reads the journey sections of a document.
func ParseJourneys(content string) []Journey {
	var out []Journey
	var cur *Journey
	level := 0
	inDims := false
	codeRE := regexp.MustCompile(`\b[A-Z0-9]` + config.CodeLengthPattern() + `-[A-Z]{1,2}` + config.RuleNumber + `(?:#\d{2})?\b`)
	rowRE := regexp.MustCompile("^\\s*\\|\\s*`?([A-Z0-9]" + config.CodeLengthPattern() + "-J" + config.RuleNumber + ")`?\\s*\\|([^|]*)\\|([^|]*)\\|")
	for i, line := range strings.Split(content, "\n") {
		if m := headingRE.FindStringSubmatch(line); m != nil {
			if jm := journeyHeadingRE.FindStringSubmatch(line); jm != nil {
				out = append(out, Journey{Name: strings.TrimSpace(jm[2]), Line: i + 1})
				cur, level, inDims = &out[len(out)-1], len(jm[1]), false
				continue
			}
			if cur != nil && len(m[1]) <= level {
				cur = nil
			}
			continue
		}
		if cur == nil {
			continue
		}
		if m := journeyEntriesRE.FindStringSubmatch(line); m != nil {
			cur.Dimensions = append(cur.Dimensions, JourneyDimension{Name: "entry", Values: splitValues(m[1])})
			inDims = false
			continue
		}
		if journeyDimensionsRE.MatchString(line) {
			inDims = true
			continue
		}
		if inDims {
			if m := journeyDimensionRE.FindStringSubmatch(line); m != nil {
				vals := m[2]
				critical := journeyCriticalRE.MatchString(vals)
				vals = journeyCriticalRE.ReplaceAllString(vals, "")
				cur.Dimensions = append(cur.Dimensions, JourneyDimension{Name: m[1], Values: splitValues(vals), Critical: critical})
				continue
			}
			if strings.TrimSpace(line) != "" {
				inDims = false
			}
		}
		if m := rowRE.FindStringSubmatch(line); m != nil {
			row := JourneyRow{Code: m[1], Line: i + 1, When: map[string]string{}}
			for _, part := range strings.Split(m[2], ",") {
				part = strings.Trim(strings.TrimSpace(part), "`")
				if part == "" || part == "*" || part == "—" || part == "-" {
					continue
				}
				k, v, ok := strings.Cut(part, "=")
				if !ok {
					row.Errors = append(row.Errors, part)
					continue
				}
				row.When[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
			decided := strings.TrimSpace(m[3])
			if im := journeyImpossibleRE.FindStringSubmatch(decided); im != nil {
				row.Impossible = strings.TrimSpace(im[1])
			} else {
				row.DecidedBy = codeRE.FindAllString(decided, -1)
			}
			cur.Rows = append(cur.Rows, row)
		}
	}
	for j := range out {
		validateRows(&out[j])
	}
	return out
}

func splitValues(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.Trim(strings.TrimSpace(v), "`"); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// validateRows names, on each row, a dimension or a value the journey does not declare.
func validateRows(j *Journey) {
	dims := map[string]map[string]bool{}
	for _, d := range j.Dimensions {
		dims[d.Name] = map[string]bool{}
		for _, v := range d.Values {
			dims[d.Name][v] = true
		}
	}
	for i := range j.Rows {
		for k, v := range j.Rows[i].When {
			vals, ok := dims[k]
			if !ok || !vals[v] {
				j.Rows[i].Errors = append(j.Rows[i].Errors, k+"="+v)
			}
		}
		sort.Strings(j.Rows[i].Errors)
	}
}

// Decided says the row has an answer: rules that decide it, or why it cannot happen.
func (r JourneyRow) Decided() bool { return len(r.DecidedBy) > 0 || r.Impossible != "" }

// covers says the row decides the given dimension values: a row decided by rules holds each
// one it fixes and every one of a dimension it leaves free; an impossible row decides only
// what it fixes — that those values cannot meet —, never the dimensions it leaves free, which
// still meet in combinations that can happen.
func (r JourneyRow) covers(fixed map[string]string) bool {
	for k, v := range fixed {
		w, ok := r.When[k]
		if ok && w != v || !ok && r.Impossible != "" {
			return false
		}
	}
	return true
}

// Combination is a set of dimension values a journey must decide.
type Combination map[string]string

func (c Combination) String() string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+c[k])
	}
	return strings.Join(parts, ", ")
}

// Required are the combinations the journey must decide: every pair of values of two
// dimensions, and every combination of the critical dimensions among themselves; a journey of
// one dimension decides each value.
func (j Journey) Required() []Combination {
	var out []Combination
	seen := map[string]bool{}
	add := func(c Combination) {
		if k := c.String(); !seen[k] {
			seen[k] = true
			out = append(out, c)
		}
	}
	if len(j.Dimensions) == 1 {
		for _, v := range j.Dimensions[0].Values {
			add(Combination{j.Dimensions[0].Name: v})
		}
	}
	for a := 0; a < len(j.Dimensions); a++ {
		for b := a + 1; b < len(j.Dimensions); b++ {
			for _, va := range j.Dimensions[a].Values {
				for _, vb := range j.Dimensions[b].Values {
					add(Combination{j.Dimensions[a].Name: va, j.Dimensions[b].Name: vb})
				}
			}
		}
	}
	var critical []JourneyDimension
	for _, d := range j.Dimensions {
		if d.Critical {
			critical = append(critical, d)
		}
	}
	if len(critical) > 2 {
		var walk func(i int, c Combination)
		walk = func(i int, c Combination) {
			if i == len(critical) {
				cp := Combination{}
				for k, v := range c {
					cp[k] = v
				}
				add(cp)
				return
			}
			for _, v := range critical[i].Values {
				c[critical[i].Name] = v
				walk(i+1, c)
			}
			delete(c, critical[i].Name)
		}
		walk(0, Combination{})
	}
	return out
}

// Uncovered are the required combinations no decided row holds.
func (j Journey) Uncovered() []Combination {
	var out []Combination
	for _, c := range j.Required() {
		covered := false
		for _, r := range j.Rows {
			if r.Decided() && len(r.Errors) == 0 && r.covers(c) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, c)
		}
	}
	return out
}

// definedRules are the rules the map's specs and doctrines define — not their journey rows or flow legs.
func definedRules(root string, g *mapx.Graph) map[string]bool {
	out := map[string]bool{}
	if g == nil {
		return out
	}
	for _, x := range g.Nodes {
		// A doctrine's own rules decide too: a flow turns, a combination falls, where the
		// doctrine says (reported from a project: a leg naming its doctrine's invariant read
		// as a rule nobody defines).
		if x.Kind != mapx.KindSpec && x.Kind != mapx.KindProduct {
			continue
		}
		b, err := readFile(root, x.ID)
		if err != nil {
			continue
		}
		for _, c := range definedRequirements(string(b)) {
			if !isCombinationCode(c) {
				out[c] = true
			}
		}
	}
	return out
}

// journey-decided: is each combination of each journey decided by an existing rule, or said
// to be impossible?
func checkJourneyDecided(content string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	journeys := ParseJourneys(content)
	if len(journeys) == 0 {
		return Skip, i18n.T("gate.journey.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	rules := definedRules(root, g)
	// A row may name a product flow's leg: the combination is decided where the flow turns.
	for c := range flowLegCodes(root, g) {
		rules[c] = true
	}
	var findings []string
	for _, j := range journeys {
		name := j.Name
		if name == "" {
			name = fmt.Sprintf("%d", j.Line)
		}
		if len(j.Dimensions) == 0 {
			findings = append(findings, i18n.T("gate.journey.no_dimensions", name))
			continue
		}
		for _, r := range j.Rows {
			switch {
			case len(r.Errors) > 0:
				findings = append(findings, i18n.T("gate.journey.row_undeclared", r.Code, r.Line, strings.Join(r.Errors, ", ")))
			case !r.Decided():
				findings = append(findings, i18n.T("gate.journey.row_undecided", r.Code, r.Line))
			}
			var missing []string
			for _, c := range r.DecidedBy {
				if !rules[strings.SplitN(c, "#", 2)[0]] {
					missing = append(missing, "`"+c+"`")
				}
			}
			if len(missing) > 0 {
				findings = append(findings, i18n.T("gate.journey.rule_missing", r.Code, strings.Join(missing, ", ")))
			}
		}
		if open := j.Uncovered(); len(open) > 0 {
			shown := open
			if len(shown) > 8 {
				shown = shown[:8]
			}
			parts := make([]string, 0, len(shown))
			for _, c := range shown {
				parts = append(parts, "("+c.String()+")")
			}
			more := ""
			if len(open) > len(shown) {
				more = i18n.T("gate.journey.more", len(open)-len(shown))
			}
			findings = append(findings, i18n.T("gate.journey.uncovered", name, len(open), strings.Join(parts, "; ")+more))
		}
	}
	if len(findings) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(findings, "\n") + "\n" + i18n.T("gate.journey.ways_out")
}

// journey-proven: does each decided combination that can happen have a scenario?
func checkJourneyProven(content string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	journeys := ParseJourneys(content)
	if len(journeys) == 0 {
		return Skip, i18n.T("gate.journey.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	tagged := map[string]bool{}
	tagRE := regexp.MustCompile(`@([A-Z0-9]` + config.CodeLengthPattern() + `-J` + config.RuleNumber + `)(?:#\d{2})?\b`)
	for _, x := range g.Nodes {
		if x.Kind != mapx.KindFeature {
			continue
		}
		b, err := readFile(root, x.ID)
		if err != nil {
			continue
		}
		for _, m := range tagRE.FindAllStringSubmatch(string(b), -1) {
			tagged[m[1]] = true
		}
	}
	var open []string
	for _, j := range journeys {
		for _, r := range j.Rows {
			if len(r.DecidedBy) > 0 && !tagged[r.Code] {
				open = append(open, "`"+r.Code+"`")
			}
		}
	}
	if len(open) == 0 {
		return Pass, ""
	}
	return Fail, i18n.T("gate.journey.unproven", len(open), strings.Join(open, ", "))
}

// isJourneyCode says a code is a journey's combination (`-J`): it is decided by the rules it
// names, and realizes no doctrine by itself.
func isJourneyCode(code string) bool {
	_, rest, ok := strings.Cut(code, "-")
	return ok && strings.HasPrefix(rest, "J")
}

// PlanJourney proposes the combinations to decide, as rows to write: each fixes values of
// every dimension so that, together, they hold every required combination no decided row
// holds yet. It is greedy — not the fewest rows possible, but few, and the same for the same
// journey: a pair still open is fixed first, and each other dimension takes the value that
// holds the most open pairs with what is fixed.
func PlanJourney(j Journey) []Combination {
	open := map[string]Combination{}
	var order []string
	for _, c := range j.Uncovered() {
		k := c.String()
		open[k] = c
		order = append(order, k)
	}
	holds := func(row, c Combination) bool {
		for k, v := range c {
			if row[k] != v {
				return false
			}
		}
		return true
	}
	// A row never falls in a combination a row of the journey says cannot happen.
	forbidden := func(row Combination) bool {
		for _, r := range j.Rows {
			if r.Impossible == "" || len(r.When) == 0 {
				continue
			}
			all := true
			for k, v := range r.When {
				if row[k] != v {
					all = false
					break
				}
			}
			if all {
				return true
			}
		}
		return false
	}
	var out []Combination
	for _, k := range order {
		seed, ok := open[k]
		if !ok {
			continue
		}
		row := Combination{}
		for d, v := range seed {
			row[d] = v
		}
		for _, d := range j.Dimensions {
			if _, fixed := row[d.Name]; fixed {
				continue
			}
			best, bestN := d.Values[0], -1
			for _, v := range d.Values {
				row[d.Name] = v
				if forbidden(row) {
					continue
				}
				n := 0
				for _, c := range open {
					if holds(row, c) {
						n++
					}
				}
				if n > bestN {
					best, bestN = v, n
				}
			}
			row[d.Name] = best
		}
		for ck, c := range open {
			if holds(row, c) {
				delete(open, ck)
			}
		}
		out = append(out, row)
	}
	return out
}
