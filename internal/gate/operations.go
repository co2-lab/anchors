// @anchors
//   code: OPGTA
//   ref: PRTNS

package gate

import (
	"sort"
	"strings"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// What happens in production comes back to the repository as markdown: a runbook for each
// failure the specs declare and the project wants answered by hand, and an incident record that
// names what was seen and the rules added because of it. Both are layers of their kind
// (`kind: runbook`, `kind: incident`), with the sections a project requires of them.

// runbook-for-failure: every failure a spec declares has a runbook that names it.
func checkRunbookForFailure(content string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if g == nil {
		return pendingNoMap()
	}
	covered, any := runbookCodes(g, root)
	if !any {
		return Skip, i18n.T("gate.runbook.skip_no_layer")
	}
	var failures []string
	seen := map[string]bool{}
	for _, c := range scan.ScenarioCodeRE().FindAllString(content, -1) {
		root, rest, ok := strings.Cut(c, "-")
		if !ok || root != n.Code || !strings.HasPrefix(rest, "E") || seen[c] {
			continue
		}
		seen[c] = true
		failures = append(failures, c)
	}
	if len(failures) == 0 {
		return Skip, i18n.T("gate.runbook.skip_no_failure")
	}
	sort.Strings(failures)
	var missing []string
	for _, f := range failures {
		if !covered[f] {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		return Fail, i18n.T("gate.runbook.missing", strings.Join(missing, ", "))
	}
	return Pass, i18n.T("gate.runbook.ok", len(failures))
}

// incident-closed: an incident record names a rule of a spec that exists — the rule or the test
// added because of it.
func checkIncidentClosed(content string, _ mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if g == nil {
		return pendingNoMap()
	}
	units := map[string]bool{}
	for _, node := range g.Nodes {
		if node.Kind == mapx.KindSpec && node.Code != "" {
			units[node.Code] = true
		}
	}
	var named []string
	for _, c := range scan.ScenarioCodeRE().FindAllString(content, -1) {
		if unit, _, ok := strings.Cut(c, "-"); ok && units[unit] {
			named = append(named, c)
		}
	}
	if len(named) == 0 {
		return Fail, i18n.T("gate.incident.open")
	}
	return Pass, i18n.T("gate.incident.closed", strings.Join(dedupe(named), ", "))
}

// runbookCodes are the failure codes the map's runbooks name, read once per map, and whether
// the project has a runbook at all.
var runbookIndexes sync.Map // *mapx.Graph → map[string]bool

func runbookCodes(g *mapx.Graph, root string) (map[string]bool, bool) {
	if v, ok := runbookIndexes.Load(g); ok {
		m := v.(map[string]bool)
		return m, m["\x00any"]
	}
	out := map[string]bool{}
	for _, node := range g.Nodes {
		if node.Kind != "runbook" {
			continue
		}
		out["\x00any"] = true
		b, err := readFile(root, node.ID)
		if err != nil {
			continue
		}
		for _, c := range scan.ScenarioCodeRE().FindAllString(string(b), -1) {
			out[c] = true
		}
	}
	runbookIndexes.Store(g, out)
	return out, out["\x00any"]
}
