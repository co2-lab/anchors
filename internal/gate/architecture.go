// @anchors
//   code: ARGTA
//   ref: ARGTR

package gate

import (
	"sort"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// The architecture specs (ARSPR) say what the system is, level by level, in C4's words; these
// gates confront them with one another and with the code: the tree they form, the layers each
// container holds, the dependencies the relationships allow, the specs the components are, the
// operations the HTTP relationships carry, and who owns each store.

// c4Elements is the element each level details.
var c4Elements = map[string]string{"1": "software-system", "2": "software-system", "3": "container", "4": "component"}

// architecture-tree: each architecture spec sits where its level and its parent say.
func checkArchitectureTree(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	a := n.Architecture
	if a == nil {
		return Skip, i18n.T("gate.architecture.skip_none")
	}
	var problems []string
	low, high, ok := levelRange(a.Level)
	if !ok {
		return Fail, i18n.T("gate.architecture.bad_level", a.Level)
	}
	if want := c4Elements[strconv.Itoa(low)]; low >= 1 && a.Element != "" && a.Element != want && high == low {
		problems = append(problems, i18n.T("gate.architecture.element_level", a.Element, a.Level, want))
	}
	if n.Parent != "" {
		if g == nil {
			return pendingNoMap()
		}
		parent := specByCode(g, n.Parent)
		if parent == nil || parent.Architecture == nil {
			problems = append(problems, i18n.T("gate.architecture.parent_not_architecture", n.Parent))
		} else {
			_, pHigh, _ := levelRange(parent.Architecture.Level)
			if low != pHigh+1 && low != pHigh {
				problems = append(problems, i18n.T("gate.architecture.parent_level", n.Parent, parent.Architecture.Level, a.Level))
			}
			if a.Details == "" {
				problems = append(problems, i18n.T("gate.architecture.no_details", n.Parent))
			} else if !detailsIn(parent.Architecture, a.Element, a.Details) {
				problems = append(problems, i18n.T("gate.architecture.details_unknown", a.Details, n.Parent))
			}
		}
		for _, other := range g.Nodes {
			if other.ID != n.ID && other.Architecture != nil && other.Parent == n.Parent && other.Architecture.Details == a.Details && a.Details != "" {
				problems = append(problems, i18n.T("gate.architecture.details_twice", a.Details, other.ID))
			}
		}
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	return Pass, i18n.T("gate.architecture.tree_ok", a.Level)
}

// layer-in-container: every layer of the project is held by exactly one container.
func checkLayerInContainer(_ string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Architecture == nil || len(n.Architecture.Containers) == 0 {
		return Skip, i18n.T("gate.architecture.skip_no_containers")
	}
	if cfg == nil || g == nil {
		return pendingNoMap()
	}
	holders := map[string][]string{}
	for _, c := range allContainers(g) {
		for _, l := range c.Layers {
			holders[l] = append(holders[l], c.Name)
		}
	}
	var orphans, twice []string
	for name, l := range cfg.Layers {
		if l.Kind != "code" {
			continue
		}
		switch len(holders[name]) {
		case 0:
			orphans = append(orphans, name)
		case 1:
		default:
			twice = append(twice, name+" ("+strings.Join(holders[name], ", ")+")")
		}
	}
	var unknown []string
	for layer := range holders {
		if _, ok := cfg.Layers[layer]; !ok {
			unknown = append(unknown, layer)
		}
	}
	sort.Strings(orphans)
	sort.Strings(twice)
	sort.Strings(unknown)
	var problems []string
	if len(twice) > 0 {
		problems = append(problems, i18n.T("gate.architecture.layer_twice", strings.Join(twice, ", ")))
	}
	if len(unknown) > 0 {
		problems = append(problems, i18n.T("gate.architecture.layer_unknown", strings.Join(unknown, ", ")))
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	if len(orphans) > 0 {
		return Diverge, i18n.T("gate.architecture.layer_orphan", strings.Join(orphans, ", "))
	}
	return Pass, i18n.T("gate.architecture.layers_ok")
}

// relationship-honored: code in one container depends on another only along a relationship.
func checkRelationshipHonored(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if n.Architecture == nil || len(n.Architecture.Containers) == 0 {
		return Skip, i18n.T("gate.architecture.skip_no_containers")
	}
	if g == nil {
		return pendingNoMap()
	}
	containerOf := map[string]string{}
	allowed := map[string]bool{}
	for _, c := range allContainers(g) {
		for _, l := range c.Layers {
			containerOf[l] = c.Name
		}
	}
	for _, sp := range g.Nodes {
		if sp.Architecture == nil {
			continue
		}
		for _, r := range sp.Architecture.Relations {
			allowed[r.From+"→"+r.To] = true
		}
	}
	layerOf := map[string]string{}
	for _, node := range g.Nodes {
		layerOf[node.ID] = node.Layer
	}
	crossings := map[string]string{}
	for _, e := range g.Edges {
		if e.Type != mapx.EdgeDependsOn {
			continue
		}
		from, to := containerOf[layerOf[e.From]], containerOf[layerOf[e.To]]
		if from == "" || to == "" || from == to || allowed[from+"→"+to] {
			continue
		}
		if _, seen := crossings[from+"→"+to]; !seen {
			crossings[from+"→"+to] = e.From + " → " + e.To
		}
	}
	if len(crossings) == 0 {
		return Pass, i18n.T("gate.architecture.relations_ok")
	}
	keys := make([]string, 0, len(crossings))
	for k := range crossings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var problems []string
	for _, k := range keys {
		problems = append(problems, i18n.T("gate.architecture.undeclared_dependency", k, crossings[k]))
	}
	return Fail, strings.Join(problems, "; ")
}

// component-specified: a component's spec is a spec of the map.
func checkComponentSpecified(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if n.Architecture == nil || len(n.Architecture.Components) == 0 {
		return Skip, i18n.T("gate.architecture.skip_no_components")
	}
	if g == nil {
		return pendingNoMap()
	}
	var missing []string
	for _, c := range n.Architecture.Components {
		if c.Spec == "" || specByCode(g, c.Spec) == nil {
			missing = append(missing, c.Name+" ("+c.Spec+")")
		}
	}
	if len(missing) > 0 {
		return Fail, i18n.T("gate.architecture.component_unspecified", strings.Join(missing, ", "))
	}
	return Pass, i18n.T("gate.architecture.components_ok", len(n.Architecture.Components))
}

// api-on-relationship: an HTTP relationship names an operation the contract has.
func checkAPIOnRelationship(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if n.Architecture == nil || len(n.Architecture.Relations) == 0 {
		return Skip, i18n.T("gate.architecture.skip_no_relations")
	}
	if g == nil {
		return pendingNoMap()
	}
	ops := contractOperations(g)
	var unnamed, unknown []string
	checked := 0
	for _, r := range n.Architecture.Relations {
		if !strings.HasPrefix(strings.ToLower(r.Protocol), "http") {
			continue
		}
		checked++
		for _, op := range list(r.Operation) {
			if !ops[op] {
				unknown = append(unknown, r.From+" → "+r.To+": "+op)
			}
		}
		if strings.TrimSpace(r.Operation) == "" {
			unnamed = append(unnamed, r.From+" → "+r.To)
		}
	}
	if checked == 0 {
		return Skip, i18n.T("gate.architecture.skip_no_relations")
	}
	if len(unknown) > 0 {
		return Fail, i18n.T("gate.architecture.operation_unknown", strings.Join(unknown, ", "))
	}
	if len(unnamed) > 0 {
		return Diverge, i18n.T("gate.architecture.operation_unnamed", strings.Join(unnamed, ", "))
	}
	return Pass, i18n.T("gate.architecture.operations_ok", checked)
}

// data-ownership: every store is owned by one container.
func checkDataOwnership(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if n.Architecture == nil || len(n.Architecture.Containers) == 0 {
		return Skip, i18n.T("gate.architecture.skip_no_containers")
	}
	if g == nil {
		return pendingNoMap()
	}
	owners := map[string][]string{}
	for _, c := range allContainers(g) {
		for _, d := range c.Data {
			owners[d] = append(owners[d], c.Name)
		}
	}
	var shared []string
	for store, by := range owners {
		if len(by) > 1 {
			shared = append(shared, store+" ("+strings.Join(by, ", ")+")")
		}
	}
	sort.Strings(shared)
	if len(shared) > 0 {
		return Fail, i18n.T("gate.architecture.store_shared", strings.Join(shared, ", "))
	}
	return Pass, i18n.T("gate.architecture.stores_ok", len(owners))
}

// containers-agree: the architecture's sources agree on its containers.
//
// In `none` mode the architecture specs and `containers:` both describe the containers, and in
// `dsl` mode a Structurizr workspace does, read as a layer's items of kind `container`: each
// name one source has, the other has too, and in `none` mode with the same layers.
func checkContainersAgree(_ string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if n.Architecture == nil || len(n.Architecture.Containers) == 0 || cfg == nil {
		return Skip, i18n.T("gate.architecture.skip_no_containers")
	}
	if cfg.ArchitectureMode != "none" && cfg.ArchitectureMode != "dsl" {
		return Skip, i18n.T("gate.architecture.skip_mode", cfg.ArchitectureMode)
	}
	if g == nil {
		return pendingNoMap()
	}
	specs := map[string][]string{}
	for _, c := range allContainers(g) {
		specs[c.Name] = c.Layers
	}
	other := map[string][]string{}
	source := "containers:"
	if cfg.ArchitectureMode == "dsl" {
		source = "the workspace"
		for _, node := range g.Nodes {
			for key := range node.Items {
				if name, ok := strings.CutPrefix(key, "container:"); ok {
					other[name] = nil
				}
			}
		}
	} else {
		for _, c := range cfg.Containers() {
			other[c.Name] = c.Layers
		}
	}
	var problems []string
	for name, layers := range specs {
		theirs, ok := other[name]
		switch {
		case !ok:
			problems = append(problems, i18n.T("gate.architecture.container_only_in", name, "the specs", source))
		case cfg.ArchitectureMode == "none":
			if missing, extra := difference(theirs, layers); len(missing) > 0 || len(extra) > 0 {
				problems = append(problems, i18n.T("gate.architecture.container_layers_differ", name, strings.Join(layers, ", "), source, strings.Join(theirs, ", ")))
			}
		}
	}
	for name := range other {
		if _, ok := specs[name]; !ok {
			problems = append(problems, i18n.T("gate.architecture.container_only_in", name, source, "the specs"))
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	return Pass, i18n.T("gate.architecture.containers_agree", len(specs), source)
}

// allContainers are the containers every architecture spec of the map declares, once by name.
func allContainers(g *mapx.Graph) []scan.ArchContainer {
	seen := map[string]bool{}
	var out []scan.ArchContainer
	for _, n := range g.Nodes {
		if n.Architecture == nil {
			continue
		}
		for _, c := range n.Architecture.Containers {
			if !seen[c.Name] {
				seen[c.Name] = true
				out = append(out, c)
			}
		}
	}
	return out
}

func specByCode(g *mapx.Graph, code string) *mapx.Node {
	for i := range g.Nodes {
		if g.Nodes[i].Kind == mapx.KindSpec && g.Nodes[i].Code == code {
			return &g.Nodes[i]
		}
	}
	return nil
}

// detailsIn says whether the parent's tables have a row of the element's kind by that name.
func detailsIn(parent *scan.Architecture, element, name string) bool {
	switch element {
	case "container":
		for _, c := range parent.Containers {
			if c.Name == name {
				return true
			}
		}
	case "component":
		for _, c := range parent.Components {
			if c.Name == name {
				return true
			}
		}
	default:
		for _, c := range parent.Containers {
			if c.Name == name {
				return true
			}
		}
		for _, c := range parent.Components {
			if c.Name == name {
				return true
			}
		}
	}
	return false
}

// levelRange reads a level — `2`, or a range `1-3`; the supplementary diagrams read as 0.
func levelRange(level string) (low, high int, ok bool) {
	switch level {
	case "landscape", "deployment", "dynamic":
		return 0, 0, true
	}
	a, b, isRange := strings.Cut(level, "-")
	lo, err := strconv.Atoi(a)
	if err != nil || lo < 1 || lo > 4 {
		return 0, 0, false
	}
	if !isRange {
		return lo, lo, true
	}
	hi, err := strconv.Atoi(b)
	if err != nil || hi < lo || hi > 4 {
		return 0, 0, false
	}
	return lo, hi, true
}

// list splits a cell by commas.
func list(cell string) []string {
	var out []string
	for _, f := range strings.Split(cell, ",") {
		if f = strings.TrimSpace(f); f != "" && f != "—" && f != "-" {
			out = append(out, f)
		}
	}
	return out
}
