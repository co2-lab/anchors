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
// `| <CODE>-L<NN> | <step> | <when> | <next step, or end: <outcome>> | <the rules that decide it> |`.
// A step is a screen, by its name, route or code, or any unit by its code (a service).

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
	Next      string // the next step; empty when the leg ends the flow
	End       string // the outcome, when the leg ends the flow
	DecidedBy []string
}

var (
	flowHeadingRE = regexp.MustCompile(`(?i)^##\s+(?:flow|fluxo|flujo):\s*(.+?)\s*$`)
	flowEntryRE   = regexp.MustCompile(`(?i)^\s*(?:entry|entrada):\s*(.+?)\s*$`)
	flowOutRE     = regexp.MustCompile(`(?i)^\s*(?:out of flow|fora do fluxo|fuera del flujo):\s*(.+?)\s*$`)
	flowEndRE     = regexp.MustCompile(`(?i)^(?:end|fim|fin):\s*(.*)$`)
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
		if m := flowEndRE.FindStringSubmatch(next); m != nil {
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
			if l.Next == "" {
				continue
			}
			to, okTo := resolve(l.Next)
			if okFrom && okTo && from.Screen != nil && to.Screen != nil && !edges[from.Spec][to.Spec] {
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
	var open []string
	for _, f := range flows {
		for _, l := range f.Legs {
			if !tagged[l.Code] {
				open = append(open, "`"+l.Code+"`")
			}
		}
	}
	if len(open) == 0 {
		return Pass, ""
	}
	return Fail, i18n.T("gate.product_flow.unproven", len(open), strings.Join(open, ", "))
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
	When       string // the Out row's action
	End        bool
	Rules      []string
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
