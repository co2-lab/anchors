// @anchors
//   code: RGCRC
//   ref: RCGTR

package gate

import (
	"slices"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// The records of the project's decisions (DCRCD) are confronted with one another and with the
// files that cite them: each code declared once, each record with a status the vocabulary
// knows, each citation of a record that exists and is not superseded, no record erased from
// its log, and each accepted decision realised by something — or saying it is a process one.

// record-code-unique: no two records share a code.
func checkRecordCodeUnique(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if len(n.Records) == 0 {
		return Skip, i18n.T("gate.records.skip_none")
	}
	if g == nil {
		return pendingNoMap()
	}
	where := map[string][]string{}
	for _, node := range g.Nodes {
		for _, r := range node.Records {
			where[r.Code] = append(where[r.Code], node.ID)
		}
	}
	var twice []string
	for _, r := range n.Records {
		if len(where[r.Code]) > 1 {
			twice = append(twice, r.Code+" ("+strings.Join(where[r.Code], ", ")+")")
		}
	}
	if len(twice) > 0 {
		return Fail, i18n.T("gate.records.code_twice", strings.Join(twice, ", "))
	}
	return Pass, i18n.T("gate.records.ok", len(n.Records))
}

// record-shape: each record has a status the vocabulary knows, and a superseded one its
// successor.
func checkRecordShape(_ string, n mapx.Node, _ string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	if len(n.Records) == 0 {
		return Skip, i18n.T("gate.records.skip_none")
	}
	var problems []string
	for _, r := range n.Records {
		switch {
		case r.Status == "" && (r.Kind == "risk" || r.Kind == "vulnerability"):
			// A risk or a vulnerability with no status is open.
		case r.Status == "":
			problems = append(problems, i18n.T("gate.records.no_status", r.Code, r.Line))
		case !slices.Contains(scan.StatusesOf(r.Kind), r.Status):
			problems = append(problems, i18n.T("gate.records.unknown_status", r.Code, r.Status))
		case r.Status == "superseded" && r.Successor == "":
			problems = append(problems, i18n.T("gate.records.no_successor", r.Code))
		}
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	return Pass, i18n.T("gate.records.ok", len(n.Records))
}

// record-cited-exists: every record a file cites is declared.
func checkRecordCitedExists(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if len(n.RecordCites) == 0 {
		return Skip, i18n.T("gate.records.skip_no_cites")
	}
	if g == nil {
		return pendingNoMap()
	}
	records := recordsOf(g)
	var missing []string
	for _, c := range n.RecordCites {
		if _, ok := records[c]; !ok {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		return Fail, i18n.T("gate.records.cited_missing", strings.Join(missing, ", "))
	}
	return Pass, i18n.T("gate.records.cites_ok", len(n.RecordCites))
}

// record-cited-superseded: a file cites no superseded record, but its successor. A record's own
// file may cite the one it supersedes.
func checkRecordCitedSuperseded(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	if len(n.RecordCites) == 0 || len(n.Records) > 0 {
		return Skip, i18n.T("gate.records.skip_no_cites")
	}
	if g == nil {
		return pendingNoMap()
	}
	records := recordsOf(g)
	var stale []string
	for _, c := range n.RecordCites {
		if r, ok := records[c]; ok && r.Status == "superseded" {
			stale = append(stale, i18n.T("gate.records.superseded_item", c, r.Successor))
		}
	}
	if len(stale) > 0 {
		return Fail, i18n.T("gate.records.cites_superseded", strings.Join(stale, ", "))
	}
	return Pass, i18n.T("gate.records.cites_ok", len(n.RecordCites))
}

// record-history-kept: no record the file had at the base is gone from it; a decision is
// revised or superseded, never erased.
func checkRecordHistoryKept(_ string, n mapx.Node, root string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if len(n.Records) == 0 || cfg == nil {
		return Skip, i18n.T("gate.records.skip_none")
	}
	base := contractBase(root)
	before, ok := gitmeta.AtCommit(root, base, n.ID)
	if !ok {
		return Skip, i18n.T("gate.records.skip_new", base)
	}
	now := map[string]bool{}
	for _, r := range n.Records {
		now[r.Code] = true
	}
	var gone []string
	for _, r := range scan.ExtractRecords(before, cfg.Layers[n.Layer]) {
		if !now[r.Code] {
			gone = append(gone, r.Code)
		}
	}
	if len(gone) > 0 {
		return Fail, i18n.T("gate.records.erased", strings.Join(gone, ", "), base)
	}
	return Pass, i18n.T("gate.records.history_ok", base)
}

// decision-realised: every accepted decision is realised by something that cites it, or says it
// is a process one (`@no-code: why`).
func checkDecisionRealised(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var accepted []scan.Record
	for _, r := range n.Records {
		if r.Status == "accepted" && (r.Kind == "adr" || r.Kind == "decision") {
			accepted = append(accepted, r)
		}
	}
	if len(accepted) == 0 {
		return Skip, i18n.T("gate.records.skip_no_decision")
	}
	if g == nil {
		return pendingNoMap()
	}
	cited := map[string]bool{}
	for _, node := range g.Nodes {
		if len(node.Records) > 0 {
			continue
		}
		for _, c := range node.RecordCites {
			cited[c] = true
		}
	}
	var unrealised []string
	for _, r := range accepted {
		if r.NoCode == "" && !cited[r.Code] {
			unrealised = append(unrealised, r.Code)
		}
	}
	if len(unrealised) > 0 {
		return Pending, i18n.T("gate.records.unrealised", strings.Join(unrealised, ", "))
	}
	return Pass, i18n.T("gate.records.realised", len(accepted))
}

// recordsOf are the map's records, by code.
func recordsOf(g *mapx.Graph) map[string]scan.Record {
	out := map[string]scan.Record{}
	for _, n := range g.Nodes {
		for _, r := range n.Records {
			out[r.Code] = r
		}
	}
	return out
}
