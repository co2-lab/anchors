// @anchors
//   code: CPCCN
//   ref: CNPRC

package gate

import (
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// version-tested: every version an operation promises is tested.
//
// The contract promises its current version and the older ones it still serves
// (`x-anchors-serves`). A client is tested against the version it declares, and the backend
// against each it serves: a test that calls the operation at a version marks it
// (`@operationId: id@1.1.0`), and each version the contract promises needs one.
func checkVersionTested(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	type promise struct{ id, version string }
	var promises []promise
	for key, it := range n.Items {
		id, ok := strings.CutPrefix(key, "operation:")
		if !ok || it.Version == "" {
			continue
		}
		promises = append(promises, promise{id, it.Version})
		for _, v := range it.Serves {
			promises = append(promises, promise{id, v})
		}
	}
	if len(promises) == 0 {
		return Skip, i18n.T("gate.version_tested.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	tested := map[string]bool{}
	for _, t := range g.Nodes {
		if t.Kind != mapx.KindTest {
			continue
		}
		for _, use := range t.ContractUses {
			if call, ok := strings.CutPrefix(use, "client:"); ok {
				tested[call] = true
			}
		}
	}
	var untested []string
	for _, p := range promises {
		if !tested[p.id+"@"+p.version] {
			untested = append(untested, p.id+"@"+p.version)
		}
	}
	sort.Strings(untested)
	if len(untested) > 0 {
		return Fail, i18n.T("gate.version_tested.untested", strings.Join(untested, ", "))
	}
	return Pass, i18n.T("gate.version_tested.ok", len(promises))
}

// workflow-of-scenario: an API workflow proves a scenario a spec declares.
//
// An Arazzo workflow tagged with a scenario (`x-anchors-scenario: CODE-B03`, read as its item's
// code) is the API-level twin of a feature scenario: it runs the operations the scenario walks
// through. A workflow naming a scenario no spec declares proves nothing.
func checkWorkflowOfScenario(_ string, n mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var workflows []string
	for key, it := range n.Items {
		if strings.HasPrefix(key, "workflow:") && it.Code != "" {
			workflows = append(workflows, key)
		}
	}
	if len(workflows) == 0 {
		return Skip, i18n.T("gate.workflow_scenario.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	sort.Strings(workflows)
	var unknown []string
	for _, key := range workflows {
		code := n.Items[key].Code
		scenario, _, _ := strings.Cut(code, "#")
		unit := mapx.RuleRoot(scenario)
		declared := false
		for _, sp := range g.Nodes {
			if sp.Kind != mapx.KindSpec || sp.Code != unit {
				continue
			}
			content, err := readFile(root, sp.ID)
			if err == nil && strings.Contains(string(content), scenario) {
				declared = true
			}
			break
		}
		if !declared {
			unknown = append(unknown, strings.TrimPrefix(key, "workflow:")+" → "+code)
		}
	}
	if len(unknown) > 0 {
		return Fail, i18n.T("gate.workflow_scenario.unknown", strings.Join(unknown, ", "))
	}
	return Pass, i18n.T("gate.workflow_scenario.ok", len(workflows))
}
