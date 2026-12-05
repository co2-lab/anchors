// @anchors
//   code: RKGTR
//   ref: RSKIX

package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// The risk module confronts a project's records of risk — its risks, its threats, its
// vulnerabilities — with their own numbers, with the roles and decisions they name, with the code
// that carries their controls, and with the deadlines their severity gives. Each one reads the
// row's fields under the headers the layer's `columns:` name: Anchors proposes no table shape.

// riskNow is the time a deadline is confronted with; a test sets it.
var riskNow = time.Now

// riskNumber is a cell as a number: written as one, or a word of the layer's scale.
func riskNumber(cell string, l config.Layer) (float64, bool) {
	v := strings.ToLower(strings.Trim(strings.TrimSpace(cell), "*_` "))
	if f, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64); err == nil {
		return f, true
	}
	for word, n := range l.Scale {
		if strings.ToLower(strings.TrimSpace(word)) == v {
			return n, true
		}
	}
	return 0, false
}

// isOpen says whether a risk or a vulnerability is open: so written, or with no status.
func isOpen(r scan.Record) bool { return r.Status == "" || r.Status == "open" }

// fieldsDeclared says whether the layer names a column for each field.
func fieldsDeclared(l config.Layer, fields ...string) bool {
	for _, f := range fields {
		if strings.TrimSpace(l.Columns[f]) == "" {
			return false
		}
	}
	return true
}

// riskLayer is the layer of the node, or none when there is no configuration.
func riskLayer(cfg *config.Config, n mapx.Node) config.Layer {
	if cfg == nil {
		return config.Layer{}
	}
	return cfg.Layers[n.Layer]
}

func formatNumber(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// risk-exposure-computed: each risk's exposure is its probability times its impact.
func checkRiskExposureComputed(_ string, n mapx.Node, _ string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	l := riskLayer(cfg, n)
	if len(n.Records) == 0 || !fieldsDeclared(l, "probability", "impact", "exposure") {
		return Skip, i18n.T("gate.risk.skip_columns", "probability, impact, exposure")
	}
	var wrong []string
	for _, r := range n.Records {
		p, okP := riskNumber(r.Fields["probability"], l)
		im, okI := riskNumber(r.Fields["impact"], l)
		e, okE := riskNumber(r.Fields["exposure"], l)
		switch {
		case !okP || !okI || !okE:
			wrong = append(wrong, i18n.T("gate.risk.unreadable", r.Code))
		case p*im != e:
			wrong = append(wrong, i18n.T("gate.risk.exposure_wrong", r.Code, formatNumber(e), formatNumber(p), formatNumber(im), formatNumber(p*im)))
		}
	}
	if len(wrong) > 0 {
		return Fail, strings.Join(wrong, "; ")
	}
	return Pass, i18n.T("gate.risk.exposure_ok", len(n.Records))
}

// risk-owned: each risk names an owner among the roles the layer declares.
func checkRiskOwned(_ string, n mapx.Node, _ string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	l := riskLayer(cfg, n)
	if len(n.Records) == 0 || !fieldsDeclared(l, "owner") {
		return Skip, i18n.T("gate.risk.skip_columns", "owner")
	}
	var none, unknown []string
	for _, r := range n.Records {
		owner := strings.TrimSpace(r.Fields["owner"])
		switch {
		case owner == "":
			none = append(none, r.Code)
		case len(l.Owners) > 0 && !slices.ContainsFunc(l.Owners, func(o string) bool { return strings.EqualFold(strings.TrimSpace(o), owner) }):
			unknown = append(unknown, r.Code+" ("+owner+")")
		}
	}
	if len(none) > 0 || len(unknown) > 0 {
		var why []string
		if len(none) > 0 {
			why = append(why, i18n.T("gate.risk.no_owner", strings.Join(none, ", ")))
		}
		if len(unknown) > 0 {
			why = append(why, i18n.T("gate.risk.unknown_owner", strings.Join(unknown, ", ")))
		}
		return Fail, strings.Join(why, "; ")
	}
	if len(l.Owners) == 0 {
		return Pending, i18n.T("gate.risk.owners_undeclared")
	}
	return Pass, i18n.T("gate.risk.owned_ok", len(n.Records))
}

var markdownLinkRE = regexp.MustCompile(`\]\(([^)#\s]+)`)

// risk-responded: each open risk at or above the layer's `respond_at` names its response — a
// record that exists, or a file it links to.
func checkRiskResponded(_ string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	l := riskLayer(cfg, n)
	if len(n.Records) == 0 || l.RespondAt == nil || !fieldsDeclared(l, "exposure", "response") {
		return Skip, i18n.T("gate.risk.skip_respond")
	}
	if g == nil {
		return pendingNoMap()
	}
	records := recordsOf(g)
	var bare []string
	due := 0
	for _, r := range n.Records {
		e, ok := riskNumber(r.Fields["exposure"], l)
		if !ok || e < *l.RespondAt || !isOpen(r) {
			continue
		}
		due++
		if !responseNamed(r.Fields["response"], n.ID, root, records, cfg) {
			bare = append(bare, r.Code)
		}
	}
	if len(bare) > 0 {
		return Fail, i18n.T("gate.risk.unresponded", strings.Join(bare, ", "), formatNumber(*l.RespondAt))
	}
	return Pass, i18n.T("gate.risk.responded_ok", due, formatNumber(*l.RespondAt))
}

// responseNamed says whether a response cell names a record of the map or links to a file that
// exists.
func responseNamed(cell, own, root string, records map[string]scan.Record, cfg *config.Config) bool {
	for _, c := range scan.CitesIn(cell, cfg) {
		if _, ok := records[c]; ok {
			return true
		}
	}
	for _, m := range markdownLinkRE.FindAllStringSubmatch(cell, -1) {
		if strings.Contains(m[1], "://") {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.Dir(own), filepath.FromSlash(m[1]))); err == nil {
			return true
		}
	}
	return false
}

// risk-accepted-decided: each accepted risk or vulnerability cites an accepted decision.
func checkRiskAcceptedDecided(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var accepted []scan.Record
	for _, r := range n.Records {
		if r.Status == "accepted" {
			accepted = append(accepted, r)
		}
	}
	if len(accepted) == 0 {
		return Skip, i18n.T("gate.risk.skip_none_accepted")
	}
	if g == nil {
		return pendingNoMap()
	}
	records := recordsOf(g)
	var undecided []string
	for _, r := range accepted {
		decided := slices.ContainsFunc(r.Cites, func(c string) bool {
			d, ok := records[c]
			return ok && d.Status == "accepted" && (d.Kind == "adr" || d.Kind == "decision")
		})
		if !decided {
			undecided = append(undecided, r.Code)
		}
	}
	if len(undecided) > 0 {
		return Fail, i18n.T("gate.risk.undecided", strings.Join(undecided, ", "))
	}
	return Pass, i18n.T("gate.risk.decided_ok", len(accepted))
}

// threat-controlled: each threat whose control is implemented or tested is cited by the code or a
// test that carries it.
func checkThreatControlled(_ string, n mapx.Node, _ string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	var carried []scan.Record
	for _, r := range n.Records {
		if r.Status == "implemented" || r.Status == "tested" {
			carried = append(carried, r)
		}
	}
	if len(carried) == 0 {
		return Skip, i18n.T("gate.risk.skip_no_control")
	}
	if g == nil {
		return pendingNoMap()
	}
	cited := map[string]bool{}
	for _, node := range g.Nodes {
		if node.Kind != mapx.KindCode && node.Kind != mapx.KindTest {
			continue
		}
		for _, c := range node.RecordCites {
			cited[c] = true
		}
	}
	var loose []string
	for _, r := range carried {
		if !cited[r.Code] {
			loose = append(loose, r.Code)
		}
	}
	if len(loose) > 0 {
		return Diverge, i18n.T("gate.risk.control_uncited", strings.Join(loose, ", "))
	}
	return Pass, i18n.T("gate.risk.controlled_ok", len(carried))
}

// severityOf is a vulnerability's severity in its canonical name.
func severityOf(cell string, l config.Layer) string {
	v := strings.ToLower(strings.Trim(strings.TrimSpace(cell), "*_` "))
	for word, sev := range l.Severities {
		if strings.ToLower(strings.TrimSpace(word)) == v {
			return sev
		}
	}
	if slices.Contains(config.SeverityNames, v) {
		return v
	}
	return ""
}

// foundAt is when a vulnerability was found: its `found` column, else the commit that first wrote
// its code into the file.
func foundAt(r scan.Record, file, root string) (time.Time, bool) {
	if f := strings.TrimSpace(r.Fields["found"]); f != "" {
		t, err := time.Parse("2006-01-02", f)
		return t, err == nil
	}
	out, err := exec.Command("git", "-C", root, "log", "--format=%cI", "--reverse", "-S", r.Code, "--", file).Output()
	if err != nil {
		return time.Time{}, false
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	t, err := time.Parse(time.RFC3339, first)
	return t, err == nil
}

// vulnerability-deadline: no open vulnerability is past the deadline its severity gives. A
// critical or high one past it fails; another is pending.
func checkVulnerabilityDeadline(_ string, n mapx.Node, root string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	l := riskLayer(cfg, n)
	if len(n.Records) == 0 || len(l.Deadlines) == 0 || !fieldsDeclared(l, "severity") {
		return Skip, i18n.T("gate.risk.skip_deadlines")
	}
	now := riskNow()
	var late, lateMild, unknown []string
	for _, r := range n.Records {
		if !isOpen(r) {
			continue
		}
		sev := severityOf(r.Fields["severity"], l)
		days, ok := config.DeadlineDays(l.Deadlines[sev])
		if !ok {
			continue
		}
		found, ok := foundAt(r, n.ID, root)
		if !ok {
			unknown = append(unknown, r.Code)
			continue
		}
		due := found.AddDate(0, 0, days)
		if now.After(due) {
			item := i18n.T("gate.risk.late_item", r.Code, sev, due.Format("2006-01-02"))
			if sev == "critical" || sev == "high" {
				late = append(late, item)
			} else {
				lateMild = append(lateMild, item)
			}
		}
	}
	switch {
	case len(late) > 0:
		return Fail, i18n.T("gate.risk.late", strings.Join(append(late, lateMild...), ", "))
	case len(lateMild) > 0:
		return Pending, i18n.T("gate.risk.late", strings.Join(lateMild, ", "))
	case len(unknown) > 0:
		return Pending, i18n.T("gate.risk.found_unknown", strings.Join(unknown, ", "))
	}
	return Pass, i18n.T("gate.risk.deadline_ok")
}
