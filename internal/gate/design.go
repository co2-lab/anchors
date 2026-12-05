// @anchors
//   code: DSGTA
//   ref: DSGTD

package gate

import (
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// The design lives in the repository as files, whatever tool drew it: design tokens in the W3C
// format (a layer of kind `design` whose items are its tokens, `select: "**"`, `leaf: "$value"`),
// an inventory of components with the spec code in each, and a frame per state of a spec
// (`<CODE>-S02.png`). These gates confront them with the code and the specs.

// token-defined: every design token the code uses exists in the tokens.
func checkTokenDefined(content string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if cfg == nil {
		return Skip, i18n.T("gate.design.skip_no_tokens")
	}
	var patterns []*regexp.Regexp
	for _, l := range cfg.Layers {
		if p := strings.TrimSpace(l.TokenPattern); p != "" {
			patterns = append(patterns, regexp.MustCompile(p))
		}
	}
	if len(patterns) == 0 {
		return Skip, i18n.T("gate.design.skip_no_tokens")
	}
	if g == nil {
		return pendingNoMap()
	}
	tokens := map[string]bool{}
	for _, node := range g.Nodes {
		for key := range node.Items {
			if name, ok := strings.CutPrefix(key, "token:"); ok {
				tokens[name] = true
			}
		}
	}
	used := map[string]bool{}
	var unknown []string
	for _, re := range patterns {
		for _, m := range re.FindAllStringSubmatch(content, -1) {
			if len(m) < 2 || used[m[1]] {
				continue
			}
			used[m[1]] = true
			if !tokens[m[1]] {
				unknown = append(unknown, m[1])
			}
		}
	}
	if len(used) == 0 {
		return Skip, i18n.T("gate.design.skip_no_use")
	}
	sort.Strings(unknown)
	if len(unknown) > 0 {
		return Fail, i18n.T("gate.design.token_unknown", strings.Join(unknown, ", "))
	}
	return Pass, i18n.T("gate.design.tokens_ok", len(used))
}

// states-designed: every state a spec registers has its frame in the design.
func checkStatesDesigned(content string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Code == "" {
		return Skip, i18n.T("gate.design.skip_no_states")
	}
	states := registeredStates(content, n.Code, stateLetter(cfg))
	if len(states) == 0 {
		return Skip, i18n.T("gate.design.skip_no_states")
	}
	if g == nil {
		return pendingNoMap()
	}
	frames := map[string]bool{}
	anyFrame := false
	for _, node := range g.Nodes {
		if node.Kind != "design" {
			continue
		}
		switch strings.ToLower(path.Ext(node.ID)) {
		case ".png", ".svg", ".jpg", ".jpeg", ".webp":
			anyFrame = true
			frames[strings.TrimSuffix(path.Base(node.ID), path.Ext(node.ID))] = true
		}
	}
	if !anyFrame {
		return Skip, i18n.T("gate.design.skip_no_frames")
	}
	var missing []string
	for _, s := range states {
		want := n.Code + "-" + s
		found := false
		for f := range frames {
			if f == want || strings.HasSuffix(f, "."+want) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return Fail, i18n.T("gate.design.state_undesigned", strings.Join(missing, ", "))
	}
	return Pass, i18n.T("gate.design.states_ok", len(states))
}

// inventory-specified: every component of the design inventory names a spec.
func checkInventorySpecified(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var components []string
	for key := range n.Items {
		if strings.HasPrefix(key, "component:") {
			components = append(components, key)
		}
	}
	if len(components) == 0 {
		return Skip, i18n.T("gate.design.skip_no_components")
	}
	if g == nil {
		return pendingNoMap()
	}
	sort.Strings(components)
	var unspecified []string
	for _, key := range components {
		code := n.Items[key].Code
		if code == "" || specByCode(g, code) == nil {
			unspecified = append(unspecified, strings.TrimPrefix(key, "component:")+" ("+code+")")
		}
	}
	if len(unspecified) > 0 {
		return Fail, i18n.T("gate.design.component_unspecified", strings.Join(unspecified, ", "))
	}
	return Pass, i18n.T("gate.design.components_ok", len(components))
}
