// @anchors
//   code: PCGPL
//   ref: PLCNP

package gate

import (
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

// plan-concerns: an open plan answers every concern the project declares (`concerns:`) — the
// spec, doctrine or risk that carries it, or why it does not apply.
//
// A plan that never weighed security or performance closes as well as one that did: its
// objective, phases and definition of done are all well formed, and nothing says the subject
// was left out. The specs it seeds inherit the silence, and the code inherits it from them.
//
// The answer is a line, `@concern <name>: <answer>`, so it reads the same in any language and
// a grep finds every answer of the project. A closed plan is history and is not charged: the
// work it did is revised by a new plan, not by rewriting the old one.

// concernLineRE reads one answer: the marker at the start of a line — after list, quote or
// emphasis marks —, the concern's name, a colon and the answer.
var concernLineRE = regexp.MustCompile(`(?m)^[\s>*_-]*@concern[^\S\n]+([A-Za-z0-9_-]+)[^\S\n]*:[^\S\n]*(.*)$`)

// ConcernAnswers are the answers a plan writes, by concern name. A name answered twice keeps
// its first answer.
func ConcernAnswers(content string) map[string]string {
	out := map[string]string{}
	for _, m := range concernLineRE.FindAllStringSubmatch(content, -1) {
		name := m[1]
		if _, ok := out[name]; ok {
			continue
		}
		out[name] = strings.TrimSpace(strings.Trim(strings.TrimSpace(m[2]), "*_"))
	}
	return out
}

// unanswered says an answer still holds nothing: empty, or the template's TODO.
func unanswered(a string) bool {
	return a == "" || strings.HasPrefix(strings.ToUpper(a), "TODO")
}

func checkPlanConcerns(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindPlan {
		return Skip, i18n.T("gate.plan_concerns.skip_not_plan")
	}
	names := cfg.ConcernNames()
	if len(names) == 0 {
		return Skip, i18n.T("gate.plan_concerns.skip_none_declared")
	}
	if root != "" {
		if f, err := progress.Load(root); err == nil && f.PlanClosed(n.ID) {
			return Skip, i18n.T("gate.plan_concerns.skip_closed")
		}
	}
	answers := ConcernAnswers(content)
	declared := map[string]bool{}
	var parts []string
	for _, name := range names {
		declared[name] = true
		a, ok := answers[name]
		if ok && !unanswered(a) {
			continue
		}
		item := name
		if ask := cfg.ConcernAsk(name); ask != "" {
			item += " — " + ask
		}
		if ok {
			parts = append(parts, i18n.T("gate.plan_concerns.item_todo", item))
		} else {
			parts = append(parts, i18n.T("gate.plan_concerns.item_missing", item))
		}
	}
	var unknown []string
	for name := range answers {
		if !declared[name] {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	for _, name := range unknown {
		parts = append(parts, i18n.T("gate.plan_concerns.item_unknown", name, strings.Join(names, ", ")))
	}
	if len(parts) == 0 {
		return Pass, i18n.T("gate.plan_concerns.pass", len(names))
	}
	return Fail, i18n.T("gate.plan_concerns.fail", strings.Join(parts, "\n      "))
}
