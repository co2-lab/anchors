// @anchors
//   code: FOGFL
//   ref: FLOTF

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

// failure-outcomes-answered: does a unit answer each failure its providers declare? A
// provider — a unit whose file this unit's code imports (`@dep:`) — declares the outcomes it
// returns, its `-E` rules. The consumer answers each on a line of its spec:
//
//	`@answers: PROVR-E03, PROVR-E04`  — those outcomes, each handled as this line says;
//	`@answers: PROVR-*: <why>`        — every outcome not answered by name, handled alike,
//	                                     and why a generic handling holds there.
//
// Without it, a provider's error with a meaning of its own — "invalid invite" — falls into
// the consumer's generic handling of another meaning — "session ended" —, and nobody chose
// it: `failure-handled` sees a handling path and passes. A failure the provider marks
// `@resilient` is absorbed there, and asks no answer.

// answersRE is an `@answers:` mark and what follows it on the line.
var answersRE = regexp.MustCompile(`@answers[^\S\n]*:[^\S\n]*([^\n|]*)`)

// providerOutcome is a provider unit and the failures its spec declares, not absorbed.
type providerOutcome struct {
	unit, spec string
	outcomes   []string
}

func checkFailureOutcomesAnswered(content string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindSpec {
		return Skip, i18n.T("gate.failure_outcomes.skip_not_spec")
	}
	if g == nil {
		return pendingNoMap()
	}
	own := headerCode(content)
	providers := providersOf(n, own, root, g)
	if len(providers) == 0 {
		return Skip, i18n.T("gate.failure_outcomes.no_provider")
	}
	named, generic := readAnswers(content)
	var open, unknown []string
	for _, p := range providers {
		declared := map[string]bool{}
		for _, o := range p.outcomes {
			declared[o] = true
			if !named[o] && !generic[p.unit] {
				open = append(open, fmt.Sprintf("`%s` (%s)", o, p.spec))
			}
		}
		for code := range named {
			if strings.HasPrefix(code, p.unit+"-") && !declared[code] {
				unknown = append(unknown, "`"+code+"`")
			}
		}
	}
	sort.Strings(open)
	sort.Strings(unknown)
	var parts []string
	if len(open) > 0 {
		parts = append(parts, i18n.T("gate.failure_outcomes.open", len(open), strings.Join(open, ", ")))
	}
	if len(unknown) > 0 {
		parts = append(parts, i18n.T("gate.failure_outcomes.unknown", strings.Join(unknown, ", ")))
	}
	if len(parts) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(parts, " ") + " " + i18n.T("gate.failure_outcomes.ways_out")
}

// providersOf are the units whose files the spec's code imports — by its code's `@dep:`
// flags —, each with the failures its spec declares and does not absorb (`@resilient`). The
// spec's own unit is no provider of itself.
func providersOf(n mapx.Node, own, root string, g *mapx.Graph) []providerOutcome {
	from := []string{n.ID}
	for _, e := range g.Neighbors(n.ID).Out {
		if e.Type == mapx.EdgeSpecifies {
			from = append(from, e.To)
		}
	}
	specOf := map[string]string{} // unit code → its spec
	for _, x := range g.Nodes {
		if x.Kind == mapx.KindSpec && x.Code != "" {
			specOf[x.Code] = x.ID
		}
	}
	seen := map[string]bool{}
	var out []providerOutcome
	for _, id := range from {
		for _, e := range g.Neighbors(id).Out {
			if e.Type != mapx.EdgeDependsOn {
				continue
			}
			t := g.Node(e.To)
			if t == nil || t.Code == "" || t.Code == own || seen[t.Code] {
				continue
			}
			seen[t.Code] = true
			spec, ok := specOf[t.Code]
			if !ok || spec == n.ID {
				continue
			}
			b, err := readFile(root, spec)
			if err != nil {
				continue
			}
			all, resilient := declaredFailures(string(b))
			absorbed := map[string]bool{}
			for _, r := range resilient {
				absorbed[r] = true
			}
			p := providerOutcome{unit: t.Code, spec: spec}
			for _, f := range all {
				if !absorbed[f] && strings.HasPrefix(f, t.Code+"-") {
					p.outcomes = append(p.outcomes, f)
				}
			}
			if len(p.outcomes) > 0 {
				out = append(out, p)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].unit < out[j].unit })
	return out
}

// readAnswers reads the spec's `@answers:` marks: the outcomes answered by name, and the
// providers answered generically — `PROVR-*:` with a written reason.
func readAnswers(content string) (named, generic map[string]bool) {
	named, generic = map[string]bool{}, map[string]bool{}
	codeRE := regexp.MustCompile(`\b([A-Z0-9]` + config.CodeLengthPattern() + `)-(?:([A-Z]{1,2}` + config.RuleNumber + `)\b|\*[^\S\n]*:[^\S\n]*(\S)?)`)
	for _, m := range answersRE.FindAllStringSubmatch(content, -1) {
		for _, c := range codeRE.FindAllStringSubmatch(m[1], -1) {
			switch {
			case c[2] != "":
				named[c[1]+"-"+c[2]] = true
			case c[3] != "":
				generic[c[1]] = true
			}
		}
	}
	return named, generic
}
