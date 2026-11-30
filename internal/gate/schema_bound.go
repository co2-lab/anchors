// @anchors
//   code: SBCSC
//   ref: SCBNS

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

// schema-bound: the objects the code binds to the contract's schemas agree with them.
//
// The app wrote a field the backend had stopped accepting, and no one confronted the two
// sides (reported from a project, at a release). The code marks the objects that are schemas
// of the contract (CNMRC); each block is bounded twice — `properties=N` and `@schema-end` —,
// since Anchors reads no syntax of the language and cannot tell where an object ends by
// itself. Three counts must agree: the one declared, the `@property` marks inside the block,
// and the schema's properties in the contract. An object that binds a subset says `partial`,
// and is confronted only on its names.
func checkSchemaBound(content string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	cs := cfg.CommentsFor(n.ID)
	if cs == nil {
		return Skip, i18n.T("gate.schema_bound.skip_none")
	}
	marks := scan.ExtractContractMarks([]byte(content), cs)
	var problems []string
	var open *scan.ContractMark
	inside := 0
	var bound []scan.ContractMark
	var loose []scan.ContractMark
	for i := range marks {
		m := marks[i]
		switch m.Kind {
		case "schema":
			if open != nil {
				problems = append(problems, i18n.T("gate.schema_bound.nested", m.Line, m.Name, open.Name))
				continue
			}
			open, inside = &marks[i], 0
		case "schema-end":
			if open == nil || open.Name != m.Name {
				problems = append(problems, i18n.T("gate.schema_bound.end_unmatched", m.Line, m.Name))
				continue
			}
			if open.Properties < 0 {
				problems = append(problems, i18n.T("gate.schema_bound.no_count", open.Line, open.Name))
			} else if open.Properties != inside {
				problems = append(problems, i18n.T("gate.schema_bound.count_differs", open.Line, open.Name, open.Properties, inside))
			}
			bound = append(bound, *open)
			open = nil
		case "property":
			if open != nil {
				inside++
				bound = append(bound, scan.ContractMark{Kind: "property", Name: open.Name + "." + m.Name, Line: m.Line})
				continue
			}
			if !strings.Contains(m.Name, ".") {
				problems = append(problems, i18n.T("gate.schema_bound.loose_unqualified", m.Line, m.Name, m.Name))
				continue
			}
			loose = append(loose, m)
		}
	}
	if open != nil {
		problems = append(problems, i18n.T("gate.schema_bound.unclosed", open.Line, open.Name))
	}
	if len(bound) == 0 && len(loose) == 0 && len(problems) == 0 {
		return Skip, i18n.T("gate.schema_bound.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	schemas := contractSchemas(g)
	if len(schemas) == 0 {
		return Pending, i18n.T("gate.schema_bound.no_contract")
	}
	counted := map[string]int{}
	for _, m := range append(bound, loose...) {
		switch m.Kind {
		case "schema":
			it, ok := schemas[m.Name]
			if !ok {
				problems = append(problems, i18n.T("gate.schema_bound.no_schema", m.Line, m.Name))
				continue
			}
			if !m.Partial && m.Properties >= 0 && m.Properties != len(it.Fields) {
				problems = append(problems, i18n.T("gate.schema_bound.contract_count", m.Line, m.Name, m.Properties, len(it.Fields), strings.Join(it.Fields, ", ")))
			}
		case "property":
			schema, prop, _ := strings.Cut(m.Name, ".")
			it, ok := schemas[schema]
			if !ok {
				continue // the schema's own line says it
			}
			counted[schema]++
			if !contains(it.Fields, prop) {
				problems = append(problems, i18n.T("gate.schema_bound.no_property", m.Line, prop, schema, strings.Join(it.Fields, ", ")))
			}
		}
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	return Pass, i18n.T("gate.schema_bound.ok", len(counted))
}

// operation-implemented: every operation of the contract has its handler, and every handler or
// client call names an operation that exists.
//
// On a contract, each operation needs exactly one handler marked `@operationId: <id>` in the
// map: none leaves it unserved, two make the contract ambiguous about who answers. On a file of
// code, each `@operationId` — a handler's, or a client's with the version it accepts — names an
// operation of the contract.
func checkOperationImplemented(content string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if g == nil {
		return pendingNoMap()
	}
	ops := contractOperations(g)
	var problems []string
	if len(n.Items) > 0 {
		handlers := handlersOf(g)
		names := make([]string, 0, len(n.Items))
		for key := range n.Items {
			if id, ok := strings.CutPrefix(key, "operation:"); ok {
				names = append(names, id)
			}
		}
		if len(names) == 0 {
			return Skip, i18n.T("gate.operation_implemented.skip_none")
		}
		sort.Strings(names)
		for _, id := range names {
			switch h := handlers[id]; len(h) {
			case 0:
				problems = append(problems, i18n.T("gate.operation_implemented.unserved", id, id))
			case 1:
			default:
				problems = append(problems, i18n.T("gate.operation_implemented.ambiguous", id, strings.Join(h, ", ")))
			}
		}
		if len(problems) > 0 {
			return Fail, strings.Join(problems, "; ")
		}
		return Pass, i18n.T("gate.operation_implemented.ok", len(names))
	}
	cs := cfg.CommentsFor(n.ID)
	if cs == nil {
		return Skip, i18n.T("gate.operation_implemented.skip_none")
	}
	named := 0
	for _, m := range scan.ExtractContractMarks([]byte(content), cs) {
		if m.Kind != "operation" {
			continue
		}
		named++
		if !ops[m.Name] {
			problems = append(problems, i18n.T("gate.operation_implemented.unknown", m.Line, m.Name))
		}
	}
	if named == 0 {
		return Skip, i18n.T("gate.operation_implemented.skip_none")
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	return Pass, i18n.T("gate.operation_implemented.ok", named)
}

// contractIndex is what the map's contracts hold: their schemas by name, their operations,
// and the files that serve each operation.
type contractIndex struct {
	schemas  map[string]scan.Item
	ops      map[string]bool
	handlers map[string][]string
}

var contractIndexes sync.Map // *mapx.Graph → *contractIndex

func indexOf(g *mapx.Graph) *contractIndex {
	if v, ok := contractIndexes.Load(g); ok {
		return v.(*contractIndex)
	}
	ix := &contractIndex{schemas: map[string]scan.Item{}, ops: map[string]bool{}, handlers: map[string][]string{}}
	for _, n := range g.Nodes {
		for key, it := range n.Items {
			if name, ok := strings.CutPrefix(key, "schema:"); ok {
				ix.schemas[name] = it
			}
			if id, ok := strings.CutPrefix(key, "operation:"); ok {
				ix.ops[id] = true
			}
		}
		for _, use := range n.ContractUses {
			if id, ok := strings.CutPrefix(use, "operation:"); ok {
				ix.handlers[id] = append(ix.handlers[id], n.ID)
			}
		}
	}
	for id := range ix.handlers {
		sort.Strings(ix.handlers[id])
	}
	v, _ := contractIndexes.LoadOrStore(g, ix)
	return v.(*contractIndex)
}

func contractSchemas(g *mapx.Graph) map[string]scan.Item { return indexOf(g).schemas }
func contractOperations(g *mapx.Graph) map[string]bool   { return indexOf(g).ops }
func handlersOf(g *mapx.Graph) map[string][]string       { return indexOf(g).handlers }
