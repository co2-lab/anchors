// @anchors
//   code: PRFLB
//   ref: PRFLA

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

// A PRODUCT FLOW — HOW THE DOCTRINE RUNS END TO END.
//
// A doctrine's rules hold for many screens, and each spec says which it realizes; a journey
// decides the combinations no single unit decides. What neither says is the way through:
// from where the person comes in, step by step, through every branch, to where each way
// ends. A screen's Out table says where that screen leads, and nothing tied the screens'
// tables into one path that says which rule decides each turn — a project with four
// doctrines and 140 screens had no flow at all (reported from a project).
//
// A flow is a section of the doctrine, `## Flow: <name>`: its `Entry:`, the screens it leaves
// aside (`Out of flow:`), and a table of LEGS, one per way out of a step —
// `| <CODE>-L<NN> | <step> | <when> | <next step, end: <outcome>, or flow: <name>> | <the rules that decide it> |`.
// A step is a screen, by its name, route or code, or any unit by its code (a service).
//
// A flow is a tree of possibilities, not a happy path: each error the spec of a step declares
// is a leg out of that step — an EXCEPTION, decided by the error's rule —, that goes to a
// screen, back to a step to try again, to an end, or on into another flow (`flow: <name>`),
// where the way continues from that flow's entry: flows splice into one another.

// ProductFlow is one `## Flow:` section of a document.
type ProductFlow struct {
	Name      string
	Line      int
	Entry     string
	OutOfFlow []string
	Legs      []FlowLeg
}

// FlowLeg is one way out of one step.
type FlowLeg struct {
	Code      string
	Line      int
	Step      string
	When      string
	Next      string // the next step; empty when the leg ends the flow or goes on in another
	End       string // the outcome, when the leg ends the flow
	Splice    string // the flow the way goes on in (`flow: <name>`), from its entry
	DecidedBy []string
}

// Exception says the leg is the way an error takes: a rule of the error letter decides it.
func (l FlowLeg) Exception() bool {
	for _, c := range l.DecidedBy {
		if isErrorCode(c) {
			return true
		}
	}
	return false
}

// isErrorCode says a rule code is an error's (`-E`).
func isErrorCode(code string) bool {
	_, rest, ok := strings.Cut(code, "-")
	return ok && strings.HasPrefix(rest, "E")
}

var (
	flowHeadingRE = regexp.MustCompile(`(?i)^##\s+(?:flow|fluxo|flujo):\s*(.+?)\s*$`)
	flowEntryRE   = regexp.MustCompile(`(?i)^\s*(?:entry|entrada):\s*(.+?)\s*$`)
	flowOutRE     = regexp.MustCompile(`(?i)^\s*(?:out of flow|fora do fluxo|fuera del flujo):\s*(.+?)\s*$`)
	flowEndRE     = regexp.MustCompile(`(?i)^(?:end|fim|fin):\s*(.*)$`)
	flowSpliceRE  = regexp.MustCompile(`(?i)^(?:flow|fluxo|flujo):\s*(.+)$`)
)

func flowLegRE() *regexp.Regexp {
	return regexp.MustCompile(`^[A-Z0-9]` + config.CodeLengthPattern() + `-L` + config.RuleNumber + `$`)
}

// ParseProductFlows reads the `## Flow:` sections of a document. A section ends at the next
// heading of its level or above.
func ParseProductFlows(content string) []ProductFlow {
	var out []ProductFlow
	var cur *ProductFlow
	legRE := flowLegRE()
	for i, line := range strings.Split(content, "\n") {
		if m := flowHeadingRE.FindStringSubmatch(line); m != nil {
			out = append(out, ProductFlow{Name: m[1], Line: i + 1})
			cur = &out[len(out)-1]
			continue
		}
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
			cur = nil
			continue
		}
		if cur == nil {
			continue
		}
		if m := flowEntryRE.FindStringSubmatch(line); m != nil {
			cur.Entry = cleanCell(m[1])
			continue
		}
		if m := flowOutRE.FindStringSubmatch(line); m != nil {
			cur.OutOfFlow = append(cur.OutOfFlow, splitCells(m[1])...)
			continue
		}
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(t, "|"), "|")
		if len(cells) < 4 {
			continue
		}
		code := cleanCell(cells[0])
		if !legRE.MatchString(code) {
			continue
		}
		leg := FlowLeg{Code: code, Line: i + 1, Step: cleanCell(cells[1]), When: strings.TrimSpace(cells[2])}
		next := cleanCell(cells[3])
		if m := flowSpliceRE.FindStringSubmatch(next); m != nil {
			leg.Splice = cleanCell(m[1])
		} else if m := flowEndRE.FindStringSubmatch(next); m != nil {
			leg.End = strings.TrimSpace(m[1])
			if leg.End == "" {
				leg.End = "end"
			}
		} else {
			leg.Next = next
		}
		if len(cells) > 4 {
			leg.DecidedBy = splitCells(cells[4])
		}
		cur.Legs = append(cur.Legs, leg)
	}
	return out
}

func cleanCell(s string) string { return strings.Trim(strings.TrimSpace(s), "`") }

func splitCells(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = cleanCell(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// flowStep is what a step of a flow names: a screen, or a spec of the map.
type flowStep struct {
	Spec   string
	Screen *Screen
}

// resolveStep finds what a step names, read from the doctrine at `from`.
func resolveStep(name, from string, idx *screenIndex, g *mapx.Graph) (flowStep, bool) {
	if s := idx.screenNamed(name, from); s != nil {
		return flowStep{Spec: s.Spec, Screen: s}, true
	}
	if g != nil {
		for _, n := range g.Nodes {
			if n.Kind == mapx.KindSpec && n.Code != "" && n.Code == name {
				return flowStep{Spec: n.ID}, true
			}
		}
	}
	return flowStep{}, false
}

func flowName(f ProductFlow) string {
	if f.Name != "" {
		return f.Name
	}
	return fmt.Sprintf("%d", f.Line)
}

// flow-linked: does each step name a unit of the map, and does each leg between two screens
// follow a navigation the app has?
func checkFlowLinked(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	flows := ParseProductFlows(content)
	if len(flows) == 0 {
		return Skip, i18n.T("gate.product_flow.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	idx := screensOf(root, g)
	edges := NavEdges(root, g, cfg)
	var findings []string
	for _, f := range flows {
		if len(f.Legs) == 0 {
			findings = append(findings, i18n.T("gate.product_flow.no_legs", flowName(f)))
			continue
		}
		unknown := map[string]bool{}
		resolve := func(name string) (flowStep, bool) {
			s, ok := resolveStep(name, n.ID, idx, g)
			if !ok {
				unknown[name] = true
			}
			return s, ok
		}
		if f.Entry == "" {
			findings = append(findings, i18n.T("gate.product_flow.no_entry", flowName(f)))
		} else {
			resolve(f.Entry)
		}
		for _, l := range f.Legs {
			from, okFrom := resolve(l.Step)
			if l.Splice != "" {
				if _, msg := mapFlows(root, g).find(l.Splice, n.ID); msg != "" {
					findings = append(findings, i18n.T("gate.product_flow.splice_unknown", l.Code, l.Line, l.Splice, msg))
				}
				continue
			}
			if l.Next == "" {
				continue
			}
			to, okTo := resolve(l.Next)
			// A leg back to its own step — trying again after an error — stays on the screen:
			// there is no move to declare (reported from a project).
			if okFrom && okTo && from.Screen != nil && to.Screen != nil && from.Spec != to.Spec && !edges[from.Spec][to.Spec] {
				findings = append(findings, i18n.T("gate.product_flow.no_navigation", l.Code, l.Line, l.Step, l.Next))
			}
		}
		for _, name := range sortedKeys(unknown) {
			findings = append(findings, i18n.T("gate.product_flow.unknown_step", flowName(f), name))
		}
	}
	if len(findings) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(findings, "\n") + "\n" + i18n.T("gate.product_flow.ways_out")
}

// flow-decided: is each leg decided by rules that exist? The rules of this doctrine that a
// step's spec realizes and no leg names are a divergence: the flow passes through them and
// does not say where they turn it.
func checkFlowDecided(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	flows := ParseProductFlows(content)
	if len(flows) == 0 {
		return Skip, i18n.T("gate.product_flow.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	rules := definedRules(root, g)
	idx := screensOf(root, g)
	own := map[string]bool{}
	for _, c := range definedRequirements(content) {
		if !isCombinationCode(c) {
			own[c] = true
		}
	}
	var findings, untouched []string
	for _, f := range flows {
		cited := map[string]bool{}
		steps := map[string]bool{}
		for _, l := range f.Legs {
			steps[l.Step] = true
			if len(l.DecidedBy) == 0 {
				findings = append(findings, i18n.T("gate.product_flow.leg_undecided", l.Code, l.Line))
			}
			var missing []string
			for _, c := range l.DecidedBy {
				c = strings.SplitN(c, "#", 2)[0]
				cited[c] = true
				if !rules[c] {
					missing = append(missing, "`"+c+"`")
				}
			}
			if len(missing) > 0 {
				findings = append(findings, i18n.T("gate.product_flow.rule_missing", l.Code, strings.Join(missing, ", ")))
			}
		}
		touched := map[string]bool{}
		for step := range steps {
			s, ok := resolveStep(step, n.ID, idx, g)
			if !ok {
				continue
			}
			b, err := readFile(root, s.Spec)
			if err != nil {
				continue
			}
			for _, m := range realizesTagRE().FindAllStringSubmatch(string(b), -1) {
				if own[m[1]] && !cited[m[1]] {
					touched[m[1]] = true
				}
			}
		}
		if len(touched) > 0 {
			untouched = append(untouched, i18n.T("gate.product_flow.rules_uncited", flowName(f), "`"+strings.Join(sortedKeys(touched), "`, `")+"`"))
		}
	}
	switch {
	case len(findings) > 0:
		return Fail, strings.Join(append(findings, untouched...), "\n") + "\n" + i18n.T("gate.product_flow.ways_out")
	case len(untouched) > 0:
		return Diverge, strings.Join(untouched, "\n")
	}
	return Pass, ""
}

// flow-complete: does every way of the flow lead somewhere? Every leg's step is reached from
// the entry, every next step has its own legs or the flow ends there, the flow has an end,
// and every navigation out of a screen of the flow is a leg of it or said to be out of it.
func checkFlowComplete(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	flows := ParseProductFlows(content)
	if len(flows) == 0 {
		return Skip, i18n.T("gate.product_flow.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	idx := screensOf(root, g)
	edges := NavEdges(root, g, cfg)
	var findings []string
	for _, f := range flows {
		name := flowName(f)
		key := func(step string) string {
			if s, ok := resolveStep(step, n.ID, idx, g); ok {
				return s.Spec
			}
			return "?" + step
		}
		from := map[string][]FlowLeg{}
		ends := 0
		for _, l := range f.Legs {
			from[key(l.Step)] = append(from[key(l.Step)], l)
			if l.Next == "" {
				ends++
			}
		}
		if ends == 0 && len(f.Legs) > 0 {
			findings = append(findings, i18n.T("gate.product_flow.no_end", name))
		}
		var dead []string
		for _, l := range f.Legs {
			if l.Next != "" && len(from[key(l.Next)]) == 0 {
				dead = append(dead, fmt.Sprintf("`%s` → %s", l.Code, l.Next))
			}
		}
		if len(dead) > 0 {
			findings = append(findings, i18n.T("gate.product_flow.dead_end", name, strings.Join(dead, ", ")))
		}
		if f.Entry != "" {
			seen := map[string]bool{key(f.Entry): true}
			queue := []string{key(f.Entry)}
			for len(queue) > 0 {
				k := queue[0]
				queue = queue[1:]
				for _, l := range from[k] {
					if l.Next != "" && !seen[key(l.Next)] {
						seen[key(l.Next)] = true
						queue = append(queue, key(l.Next))
					}
				}
			}
			var orphan []string
			for _, l := range f.Legs {
				if !seen[key(l.Step)] {
					orphan = append(orphan, "`"+l.Code+"`")
				}
			}
			if len(orphan) > 0 {
				findings = append(findings, i18n.T("gate.product_flow.unreached", name, f.Entry, strings.Join(orphan, ", ")))
			}
		}
		aside := map[string]bool{}
		for _, o := range f.OutOfFlow {
			aside[key(o)] = true
		}
		var open []string
		for k, legs := range from {
			s := idx.bySpec[k]
			if s == nil {
				continue
			}
			taken := map[string]bool{}
			for _, l := range legs {
				if l.Next != "" {
					taken[key(l.Next)] = true
				}
			}
			for _, to := range sortedKeys(edges[k]) {
				if !taken[to] && !aside[to] {
					target := to
					if t := idx.bySpec[to]; t != nil {
						target = t.Name
					}
					open = append(open, s.Name+" → "+target)
				}
			}
		}
		if len(open) > 0 {
			sort.Strings(open)
			findings = append(findings, i18n.T("gate.product_flow.navigation_untaken", name, strings.Join(open, ", ")))
		}
	}
	if len(findings) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(findings, "\n") + "\n" + i18n.T("gate.product_flow.ways_out")
}

// flow-proven: does each leg have a scenario tagged with its code?
func checkFlowProven(content string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	flows := ParseProductFlows(content)
	if len(flows) == 0 {
		return Skip, i18n.T("gate.product_flow.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	tagged := map[string]bool{}
	tagRE := regexp.MustCompile(`@([A-Z0-9]` + config.CodeLengthPattern() + `-L` + config.RuleNumber + `)\b`)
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
	var codes []string
	for _, f := range flows {
		for _, l := range f.Legs {
			codes = append(codes, l.Code)
		}
	}
	return provenVerdict(codes, tagged, n, "gate.product_flow.unproven")
}

// provenVerdict is the verdict of the proven gates of a doctrine, over its legs or journey
// rows: each needs a scenario tagged with its code (WRITTEN), and a run of it ingested into
// the map that passed (GREEN) — a tag on a scenario no one ran proved nothing (reported
// from a project). The doctrine's signal holds what the runs proved. Unwritten fails; written
// and unproven fails when some run was ingested, and is pending when none was.
func provenVerdict(codes []string, tagged map[string]bool, n mapx.Node, unwrittenKey string) (Verdict, string) {
	green := map[string]bool{}
	if n.Signal != nil {
		for _, c := range n.Signal.FreshProven() {
			base, _, _ := strings.Cut(c, "#")
			green[base] = true
		}
	}
	var unwritten, unrun []string
	for _, c := range codes {
		switch {
		case !tagged[c]:
			unwritten = append(unwritten, "`"+c+"`")
		case !green[c]:
			unrun = append(unrun, "`"+c+"`")
		}
	}
	var msgs []string
	if len(unwritten) > 0 {
		msgs = append(msgs, i18n.T(unwrittenKey, len(unwritten), strings.Join(unwritten, ", ")))
	}
	if len(unrun) > 0 {
		msgs = append(msgs, i18n.T("gate.product_flow.unrun", len(unrun), strings.Join(unrun, ", ")))
	}
	switch {
	case len(msgs) == 0:
		return Pass, ""
	case len(unwritten) == 0 && n.Signal == nil:
		return Pending, strings.Join(msgs, "\n")
	}
	return Fail, strings.Join(msgs, "\n")
}

// isCombinationCode says a code is a journey's combination (`-J`) or a flow's leg (`-L`):
// decided by the rules it names, it realizes no doctrine by itself.
func isCombinationCode(code string) bool {
	_, rest, ok := strings.Cut(code, "-")
	return ok && (strings.HasPrefix(rest, "J") || strings.HasPrefix(rest, "L"))
}

// PlannedLeg is a leg the plan proposes: one navigation out of one screen, or the end of a
// way. Rules are the screen's Out rule for the move; the doctrine rules the step realizes are
// the flow's to place, and the plan lists them apart.
type PlannedLeg struct {
	Step, Next string
	When       string // the Out row's action, or the error's condition
	End        bool
	// Error says the leg is an exception: the way the error in Rules takes, where it goes
	// left to whoever writes the flow.
	Error bool
	Rules []string
}

// FlowPlan is what PlanProductFlow proposes for one flow.
type FlowPlan struct {
	Entry string
	Legs  []PlannedLeg
	// Realized are the rules of the doctrine each step's spec realizes, by step: where the
	// flow turns is the author's to say, in the legs they decide.
	Realized map[string][]string
}

// PlanProductFlow walks the app's navigation from the entry screen and proposes a leg for
// every navigation out of every screen it reaches — the Out rows, with their rule, and the
// code's navigation flags —, and an end where a screen leads nowhere or the walk is told to
// stop. A leg the doctrine's flow named `name` already has (the same step and next) is not
// proposed again. It invents nothing: the steps, the moves and the rules are the project's,
// and what each way decides is left to whoever writes the flow.
func PlanProductFlow(content, docPath, root string, g *mapx.Graph, cfg *config.Config, entry, name string, stops []string) (FlowPlan, error) {
	idx := screensOf(root, g)
	start := idx.screenNamed(entry, docPath)
	if start == nil {
		return FlowPlan{}, fmt.Errorf("%q is no screen of the map: the plan walks the navigation from a screen (its name, route or code)", entry)
	}
	stop := map[string]bool{}
	for _, s := range stops {
		if sc := idx.screenNamed(s, docPath); sc != nil {
			stop[sc.Spec] = true
		}
	}
	have := map[[2]string]bool{}
	for _, f := range ParseProductFlows(content) {
		if f.Name != name {
			continue
		}
		for _, l := range f.Legs {
			a, _ := resolveStep(l.Step, docPath, idx, g)
			for _, c := range l.DecidedBy {
				if isErrorCode(c) {
					have[[2]string{a.Spec, "!" + c}] = true
				}
			}
			b := "" // an end: whatever its outcome
			if l.Next != "" {
				if s, ok := resolveStep(l.Next, docPath, idx, g); ok {
					b = s.Spec
				}
			}
			have[[2]string{a.Spec, b}] = true
		}
	}
	own := map[string]bool{}
	for _, c := range definedRequirements(content) {
		if !isCombinationCode(c) {
			own[c] = true
		}
	}
	edges := NavEdges(root, g, cfg)
	plan := FlowPlan{Entry: start.Name, Realized: map[string][]string{}}
	seen := map[string]bool{start.Spec: true}
	queue := []*Screen{start}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		if b, err := readFile(root, s.Spec); err == nil {
			for _, e := range specErrors(string(b)) {
				if !have[[2]string{s.Spec, "!" + e.Code}] {
					plan.Legs = append(plan.Legs, PlannedLeg{Step: s.Name, When: e.When, Error: true, Rules: []string{e.Code}})
				}
			}
			got := map[string]bool{}
			for _, m := range realizesTagRE().FindAllStringSubmatch(string(b), -1) {
				if own[m[1]] && !got[m[1]] {
					got[m[1]] = true
					plan.Realized[s.Name] = append(plan.Realized[s.Name], m[1])
				}
			}
		}
		rules := map[string][]string{}
		when := map[string]string{}
		for _, r := range s.Out {
			t := idx.screenNamed(r.Name, s.Spec)
			if t == nil {
				continue
			}
			if r.Rule != "" {
				rules[t.Spec] = append(rules[t.Spec], cleanCell(r.Rule))
			}
			if when[t.Spec] == "" {
				when[t.Spec] = r.Action
			}
		}
		targets := sortedKeys(edges[s.Spec])
		if len(targets) == 0 {
			if !have[[2]string{s.Spec, ""}] {
				plan.Legs = append(plan.Legs, PlannedLeg{Step: s.Name, End: true})
			}
			continue
		}
		for _, to := range targets {
			t := idx.bySpec[to]
			if t == nil {
				continue
			}
			if !have[[2]string{s.Spec, to}] {
				plan.Legs = append(plan.Legs, PlannedLeg{Step: s.Name, Next: t.Name, When: when[to], Rules: rules[to]})
			}
			if stop[to] {
				// The walk ends here: the way that arrives is the end of the flow.
				if !seen[to] {
					seen[to] = true
					if !have[[2]string{to, ""}] {
						plan.Legs = append(plan.Legs, PlannedLeg{Step: t.Name, End: true})
					}
				}
				continue
			}
			if !seen[to] {
				seen[to] = true
				queue = append(queue, t)
			}
		}
	}
	return plan, nil
}

// flowLegCodes are the legs of every product flow of the map's doctrines.
func flowLegCodes(root string, g *mapx.Graph) map[string]bool {
	out := map[string]bool{}
	if g == nil {
		return out
	}
	for _, x := range g.Nodes {
		if x.Kind != mapx.KindProduct {
			continue
		}
		b, err := readFile(root, x.ID)
		if err != nil {
			continue
		}
		for _, f := range ParseProductFlows(string(b)) {
			for _, l := range f.Legs {
				out[l.Code] = true
			}
		}
	}
	return out
}

// docFlow is a flow and the doctrine that holds it.
type docFlow struct {
	Doc  string
	Flow ProductFlow
}

// flowsIndex is every product flow of the map's doctrines.
type flowsIndex struct{ flows []docFlow }

// mapFlows reads the flows of every doctrine of the map.
func mapFlows(root string, g *mapx.Graph) flowsIndex {
	var idx flowsIndex
	if g == nil {
		return idx
	}
	for _, x := range g.Nodes {
		if x.Kind != mapx.KindProduct {
			continue
		}
		b, err := readFile(root, x.ID)
		if err != nil {
			continue
		}
		for _, f := range ParseProductFlows(string(b)) {
			idx.flows = append(idx.flows, docFlow{x.ID, f})
		}
	}
	return idx
}

// find is the flow a splice names, read from the doctrine at `from`: one of that doctrine
// first, then the one of any doctrine; the message says why none is.
func (x flowsIndex) find(name, from string) (docFlow, string) {
	var here, there []docFlow
	for _, f := range x.flows {
		if !strings.EqualFold(f.Flow.Name, name) {
			continue
		}
		if f.Doc == from {
			here = append(here, f)
		} else {
			there = append(there, f)
		}
	}
	switch {
	case len(here) > 0:
		return here[0], ""
	case len(there) == 1:
		return there[0], ""
	case len(there) > 1:
		var docs []string
		for _, f := range there {
			docs = append(docs, f.Doc)
		}
		return docFlow{}, i18n.T("gate.product_flow.splice_ambiguous", strings.Join(docs, ", "))
	}
	return docFlow{}, i18n.T("gate.product_flow.splice_none")
}

// SpecError is an error a spec declares: its rule and the condition that raises it.
type SpecError struct{ Code, When string }

// specErrors are the errors a spec declares — its defined rules of the error letter (`-E`) —,
// each with its condition when a table says it: the cell under a Condition or When column of
// the row the error opens.
func specErrors(content string) []SpecError {
	errRE := regexp.MustCompile(`^[A-Z0-9]` + config.CodeLengthPattern() + `-E` + config.RuleNumber + `$`)
	when := map[string]string{}
	col := -1
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "|") {
			col = -1
			continue
		}
		cells := strings.Split(strings.Trim(t, "|"), "|")
		if strings.Trim(strings.Join(cells, ""), ":- ") == "" {
			continue
		}
		if col == -1 {
			col = -2 // a header with no condition column
			for i, c := range cells {
				switch strings.ToLower(strings.TrimSpace(c)) {
				case "condition", "condição", "condicao", "condición", "condicion", "when", "quando", "cuando":
					col = i
				}
			}
			continue
		}
		if col < 0 || col >= len(cells) {
			continue
		}
		if m := citedCodeRE.FindStringSubmatch(cells[0]); m != nil && errRE.MatchString(m[1]) && when[m[1]] == "" {
			when[m[1]] = strings.TrimSpace(cells[col])
		}
	}
	var out []SpecError
	for _, c := range definedRequirements(content) {
		if errRE.MatchString(c) {
			out = append(out, SpecError{c, when[c]})
		}
	}
	return out
}

// flow-exceptions: is every error the spec of a step declares a leg out of that step? A flow
// that names only the way things go well says nothing of where the person lands when they
// go wrong.
func checkFlowExceptions(content string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	flows := ParseProductFlows(content)
	if len(flows) == 0 {
		return Skip, i18n.T("gate.product_flow.none")
	}
	if g == nil {
		return pendingNoMap()
	}
	idx := screensOf(root, g)
	var findings []string
	for _, f := range flows {
		cited := map[string]map[string]bool{}
		var steps []string
		for _, l := range f.Legs {
			s, ok := resolveStep(l.Step, n.ID, idx, g)
			if !ok {
				continue
			}
			if cited[s.Spec] == nil {
				cited[s.Spec] = map[string]bool{}
				steps = append(steps, l.Step)
			}
			for _, c := range l.DecidedBy {
				cited[s.Spec][strings.SplitN(c, "#", 2)[0]] = true
			}
		}
		for _, step := range steps {
			s, _ := resolveStep(step, n.ID, idx, g)
			b, err := readFile(root, s.Spec)
			if err != nil {
				continue
			}
			var open []string
			for _, e := range specErrors(string(b)) {
				if !cited[s.Spec][e.Code] {
					open = append(open, "`"+e.Code+"`")
				}
			}
			if len(open) > 0 {
				findings = append(findings, i18n.T("gate.product_flow.exception_missing", flowName(f), step, strings.Join(open, ", ")))
			}
		}
	}
	if len(findings) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(findings, "\n") + "\n" + i18n.T("gate.product_flow.exception_ways_out")
}

// FlowTree draws the flows of a doctrine — or the one named `only` — as the tree of their
// possibilities: from the entry, every leg out of every step, the exceptions marked `!`,
// each way to its end; a leg that goes on in another flow opens that flow there, from its
// entry. A step already on the way is a cycle (`↺`), one already drawn is pointed at (`↑`),
// so the tree ends however the flows loop.
func FlowTree(content, docPath, root string, g *mapx.Graph, only string) (string, error) {
	idx := screensOf(root, g)
	all := mapFlows(root, g)
	var b strings.Builder
	drawn := 0
	for _, f := range ParseProductFlows(content) {
		if only != "" && !strings.EqualFold(f.Name, only) {
			continue
		}
		drawn++
		t := &flowTree{idx: idx, g: g, all: all, b: &b, drawn: map[string]bool{}}
		fmt.Fprintf(&b, "flow %s — entry %s\n", flowName(f), f.Entry)
		t.flow(docFlow{docPath, f}, "", map[string]bool{})
		b.WriteString("\n")
	}
	if drawn == 0 {
		if only != "" {
			return "", fmt.Errorf("no flow %q in this document", only)
		}
		return "", fmt.Errorf("no flow in this document — `anchors guide product` explains how to write one")
	}
	return b.String(), nil
}

type flowTree struct {
	idx   *screenIndex
	g     *mapx.Graph
	all   flowsIndex
	b     *strings.Builder
	drawn map[string]bool // flow name + step, drawn once
}

func (t *flowTree) key(df docFlow, step string) string {
	if s, ok := resolveStep(step, df.Doc, t.idx, t.g); ok {
		return s.Spec
	}
	return "?" + strings.ToLower(step)
}

// flow draws a flow from its entry; open are the flows already open on this way.
func (t *flowTree) flow(df docFlow, indent string, open map[string]bool) {
	open[strings.ToLower(df.Flow.Name)] = true
	defer delete(open, strings.ToLower(df.Flow.Name))
	fmt.Fprintf(t.b, "%s%s\n", indent, df.Flow.Entry)
	t.step(df, df.Flow.Entry, indent, map[string]bool{}, open)
}

// step draws the legs out of a step; path are the steps of this flow on the way here.
func (t *flowTree) step(df docFlow, step, indent string, path, open map[string]bool) {
	k := t.key(df, step)
	path[k] = true
	defer delete(path, k)
	t.drawn[df.Flow.Name+"\x00"+k] = true
	var legs []FlowLeg
	for _, l := range df.Flow.Legs {
		if t.key(df, l.Step) == k {
			legs = append(legs, l)
		}
	}
	for i, l := range legs {
		branch, more := "├─ ", "│  "
		if i == len(legs)-1 {
			branch, more = "└─ ", "   "
		}
		mark := ""
		if l.Exception() {
			mark = "! "
		}
		head := fmt.Sprintf("%s%s%s %s%s →", indent, branch, l.Code, mark, strings.TrimSpace(l.When))
		switch {
		case l.Splice != "":
			next, msg := t.all.find(l.Splice, df.Doc)
			switch {
			case msg != "":
				fmt.Fprintf(t.b, "%s flow %s (?)\n", head, l.Splice)
			case open[strings.ToLower(next.Flow.Name)]:
				fmt.Fprintf(t.b, "%s ↺ flow %s\n", head, next.Flow.Name)
			default:
				fmt.Fprintf(t.b, "%s flow %s\n", head, next.Flow.Name)
				t.flow(next, indent+more, open)
			}
		case l.Next == "":
			fmt.Fprintf(t.b, "%s ■ %s\n", head, l.End)
		case path[t.key(df, l.Next)]:
			fmt.Fprintf(t.b, "%s ↺ %s\n", head, l.Next)
		case t.drawn[df.Flow.Name+"\x00"+t.key(df, l.Next)]:
			fmt.Fprintf(t.b, "%s ↑ %s\n", head, l.Next)
		default:
			fmt.Fprintf(t.b, "%s %s\n", head, l.Next)
			t.step(df, l.Next, indent+more, path, open)
		}
	}
}
