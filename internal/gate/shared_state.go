// @anchors
//   code: SSGSH
//   ref: SHSTS

package gate

import (
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// Shared state: what two units write, and what one keeps a copy of.
//
// When units of different modules write the same data, each is right on its own and nothing
// says how their writes meet — one accepts a seat while another renews a subscription over it.
// The rule reconciling them lives above both, in the product doctrine, and names the data
// (`@data: OrgSeat` on its line); each writing unit realizes it (`@realizes`). That is
// `shared-write-decided`.
//
// A file that keeps a copy of a data (`caches: Invoice` in its header) shows what may already
// be gone: another unit removed it between the read and the action. The rule acting on it
// says what happens then, naming the data and its variants — `@variants: present, gone` —,
// and `variants-proven` asks a scenario of each. That is `cache-gone-decided`.

// dataRuleRE is a doctrine rule's `@data:` mark: the data it governs, by comma.
var dataRuleRE = regexp.MustCompile(`@data[^\S\n]*:[^\S\n]*([^|\n]+)`)

// goneVariantRE is a rule line's `@variants:` naming the case of the item already gone.
var goneVariantRE = regexp.MustCompile(`(?i)@variants[^\S\n]*:[^|\n]*\bgone\b`)

// sharedIndex is what one run reads of the map once: who writes each data, and which doctrine
// rules govern it.
type sharedIndex struct {
	writers map[string]map[string][]string // data → unit → the files of the unit writing it
	rules   map[string][]string            // data → doctrine rules naming it with `@data:`
}

var sharedIndexes sync.Map // *mapx.Graph → *sharedIndex

func sharedIndexOf(root string, g *mapx.Graph, cfg *config.Config) *sharedIndex {
	if v, ok := sharedIndexes.Load(g); ok {
		return v.(*sharedIndex)
	}
	ix := &sharedIndex{writers: map[string]map[string][]string{}, rules: map[string][]string{}}
	ruleRE := doctrineRuleRE()
	for _, x := range g.Nodes {
		switch x.Kind {
		case mapx.KindCode:
			if x.Code == "" {
				continue
			}
			b, err := readFile(root, x.ID)
			if err != nil {
				continue
			}
			writes, _ := scan.HeaderData(b, cfg.CommentsFor(x.ID))
			for _, d := range writes {
				if ix.writers[d] == nil {
					ix.writers[d] = map[string][]string{}
				}
				ix.writers[d][x.Code] = append(ix.writers[d][x.Code], x.ID)
			}
		case mapx.KindProduct:
			b, err := readFile(root, x.ID)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(b), "\n") {
				r := ruleRE.FindStringSubmatch(line)
				m := dataRuleRE.FindStringSubmatch(line)
				if r == nil || m == nil {
					continue
				}
				for _, d := range splitValues(m[1]) {
					ix.rules[d] = append(ix.rules[d], r[1])
				}
			}
		}
	}
	actual, _ := sharedIndexes.LoadOrStore(g, ix)
	return actual.(*sharedIndex)
}

// shared-write-decided: does each data this file writes, written by other units too, answer
// to a product rule this file's unit realizes?
func checkSharedWriteDecided(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindCode {
		return Skip, i18n.T("gate.shared_write.skip_not_code")
	}
	cs := cfg.CommentsFor(n.ID)
	if cs == nil {
		return commentsUndeclared(n.ID)
	}
	writes, _ := scan.HeaderData([]byte(content), cs)
	if len(writes) == 0 {
		return Skip, i18n.T("gate.shared_write.writes_nothing")
	}
	if g == nil {
		return pendingNoMap()
	}
	if n.Code == "" {
		return Skip, i18n.T("gate.shared_write.no_unit")
	}
	ix := sharedIndexOf(root, g, cfg)
	spec := ""
	for _, x := range g.Nodes {
		if x.Kind == mapx.KindSpec && x.Code == n.Code {
			spec = x.ID
		}
	}
	var specText string
	if spec != "" {
		if b, err := readFile(root, spec); err == nil {
			specText = string(b)
		}
	}
	var findings []string
	for _, d := range writes {
		units := ix.writers[d]
		if len(units) < 2 {
			continue
		}
		var others []string
		for u := range units {
			if u != n.Code {
				others = append(others, u)
			}
		}
		sort.Strings(others)
		rules := ix.rules[d]
		if len(rules) == 0 {
			findings = append(findings, i18n.T("gate.shared_write.no_rule", d, strings.Join(others, ", ")))
			continue
		}
		var unrealized []string
		for _, r := range rules {
			if !realizesRule(specText, r) {
				unrealized = append(unrealized, "`"+r+"`")
			}
		}
		if len(unrealized) > 0 {
			findings = append(findings, i18n.T("gate.shared_write.unrealized", d, strings.Join(others, ", "), n.Code, strings.Join(unrealized, ", ")))
		}
	}
	if len(findings) == 0 {
		return Pass, ""
	}
	return Fail, strings.Join(findings, "\n") + "\n" + i18n.T("gate.shared_write.ways_out")
}

// realizesRule says a spec realizes a doctrine rule: a line of it carries `@realizes` and the
// rule's code.
func realizesRule(spec, rule string) bool {
	for _, line := range strings.Split(spec, "\n") {
		if strings.Contains(line, "@realizes") && strings.Contains(line, rule) {
			return true
		}
	}
	return false
}

// cache-gone-decided: does the spec say, for each data its code keeps a copy of, what happens
// when the item is already gone?
func checkCacheGoneDecided(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindSpec {
		return Skip, i18n.T("gate.cache_gone.skip_not_spec")
	}
	if g == nil {
		return pendingNoMap()
	}
	cached := map[string]bool{}
	for _, e := range g.Neighbors(n.ID).Out {
		if e.Type != mapx.EdgeSpecifies {
			continue
		}
		b, err := readFile(root, e.To)
		if err != nil {
			continue
		}
		for _, d := range scan.HeaderCaches(b, cfg.CommentsFor(e.To)) {
			cached[d] = true
		}
	}
	if len(cached) == 0 {
		return Skip, i18n.T("gate.cache_gone.caches_nothing")
	}
	re := defineRuleCaptureRE()
	var open []string
	for d := range cached {
		decided := false
		for _, line := range strings.Split(content, "\n") {
			if re.MatchString(line) && strings.Contains(line, d) && goneVariantRE.MatchString(line) {
				decided = true
				break
			}
		}
		if !decided {
			open = append(open, "`"+d+"`")
		}
	}
	if len(open) == 0 {
		return Pass, ""
	}
	sort.Strings(open)
	return Fail, i18n.T("gate.cache_gone.open", strings.Join(open, ", "))
}
