// @anchors
//   code: MTGTA
//   ref: MTGTM

package gate

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// A decision compared on criteria (DCMTD) is a comparison, not an opinion, only on a floor
// Anchors always checks: enough criteria and options to compare, a weight on every criterion, a
// score inside the scale with its evidence on every option, the result computed, a vetoed option
// that does not win, and a choice other than the winner that says why. The method the scores
// follow is the project's guide, which keeps a shape it cannot shed.

// matrix-floor: the ADR's radar keeps the floor.
func checkMatrixFloor(content string, _ mapx.Node, _ string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	r, why := scan.ExtractRadar([]byte(content))
	if why != "" {
		return Fail, why
	}
	if r == nil {
		return Skip, i18n.T("gate.matrix.skip_none")
	}
	var problems []string
	if len(r.Criteria) < 3 || len(r.Options) < 2 {
		problems = append(problems, i18n.T("gate.matrix.too_few", len(r.Criteria), len(r.Options)))
	}
	if r.Scale.Max <= r.Scale.Min {
		problems = append(problems, i18n.T("gate.matrix.no_scale"))
	}
	for _, c := range r.Criteria {
		if c.Weight <= 0 {
			problems = append(problems, i18n.T("gate.matrix.no_weight", c.Name))
		}
	}
	for _, o := range r.Options {
		for _, c := range r.Criteria {
			s, scored := o.Scores[c.Name]
			switch {
			case !scored:
				problems = append(problems, i18n.T("gate.matrix.no_score", o.Name, c.Name))
			case s < r.Scale.Min || s > r.Scale.Max:
				problems = append(problems, i18n.T("gate.matrix.out_of_scale", o.Name, c.Name, s, r.Scale.Min, r.Scale.Max))
			case strings.TrimSpace(o.Evidence[c.Name]) == "":
				problems = append(problems, i18n.T("gate.matrix.no_evidence", o.Name, c.Name))
			}
		}
	}
	winner := r.Winner()
	chosenVetoed := false
	for _, o := range r.Options {
		if o.Name == r.Chosen && o.Veto != "" {
			chosenVetoed = true
		}
	}
	switch {
	case r.Chosen == "":
		problems = append(problems, i18n.T("gate.matrix.no_choice"))
	case chosenVetoed:
		problems = append(problems, i18n.T("gate.matrix.chosen_vetoed", r.Chosen))
	case r.Chosen != winner && !adjusted(r, r.Chosen):
		problems = append(problems, i18n.T("gate.matrix.not_winner", r.Chosen, winner))
	}
	if len(problems) > 0 {
		return Fail, strings.Join(problems, "; ")
	}
	return Pass, i18n.T("gate.matrix.ok", winner, r.Chosen)
}

// adjusted says whether a recorded adjustment, with its reason, explains choosing the option.
func adjusted(r *scan.Radar, option string) bool {
	for _, a := range r.Adjustments {
		if a.Option == option && strings.TrimSpace(a.Reason) != "" {
			return true
		}
	}
	return false
}

// radar-rendered: the table and the chart a reader sees are the ones the radar's data computes.
func checkRadarRendered(content string, n mapx.Node, root string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	r, why := scan.ExtractRadar([]byte(content))
	if why != "" || r == nil {
		return Skip, i18n.T("gate.matrix.skip_none")
	}
	table, ok := scan.RenderedRadar([]byte(content))
	if !ok {
		return Fail, i18n.T("gate.matrix.no_markers")
	}
	labels := scan.Labels()
	if strings.TrimSpace(table) != strings.TrimSpace(r.Table(labels)) {
		return Fail, i18n.T("gate.matrix.stale_table")
	}
	if r.SVG != "" {
		path := RadarSVGPath(n.ID, r.SVG)
		code := ADRCode(n)
		drawn, err := ReadFile(root, path)
		if err != nil || string(drawn) != r.SVGChart(code, scan.ADRTitle([]byte(content), code), labels) {
			return Fail, i18n.T("gate.matrix.stale_svg", path)
		}
	}
	return Pass, i18n.T("gate.matrix.rendered")
}

// RadarSVGPath is where an ADR's chart is, its svg field read from the ADR's folder.
func RadarSVGPath(adr, svg string) string {
	return path.Clean(path.Join(path.Dir(adr), svg))
}

// ADRCode is the code of the ADR a node holds — its record's —, else its file's name.
func ADRCode(n mapx.Node) string {
	if len(n.Records) > 0 {
		return n.Records[0].Code
	}
	return strings.TrimSuffix(path.Base(n.ID), path.Ext(n.ID))
}

// matrix-fragile: the winner holds with every criterion weighed the same, and without the
// decisive criterion. Informative: a decision whose winner hangs on one weight is to be seen,
// not refused.
func checkMatrixFragile(content string, _ mapx.Node, _ string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	r, why := scan.ExtractRadar([]byte(content))
	if why != "" || r == nil {
		return Skip, i18n.T("gate.matrix.skip_none")
	}
	winner := r.Winner()
	var moves []string
	if eq := r.EqualWinner(); eq != winner {
		moves = append(moves, i18n.T("gate.matrix.fragile_equal", eq))
	}
	if r.Decisive != "" {
		if without := r.WinnerWithout(r.Decisive); without != "" && without != winner {
			moves = append(moves, i18n.T("gate.matrix.fragile_without", r.Decisive, without))
		}
	}
	if len(moves) > 0 {
		return Diverge, i18n.T("gate.matrix.fragile", winner, strings.Join(moves, "; "))
	}
	return Pass, i18n.T("gate.matrix.robust", winner)
}

// matrix-history: an accepted decision whose weights or scores changed since the base carries
// a new revision row, with its date and why — history is not rewritten.
func checkMatrixHistory(content string, n mapx.Node, root string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	r, why := scan.ExtractRadar([]byte(content))
	if why != "" || r == nil {
		return Skip, i18n.T("gate.matrix.skip_none")
	}
	accepted := false
	for _, rec := range n.Records {
		accepted = accepted || rec.Status == "accepted"
	}
	if !accepted {
		return Skip, i18n.T("gate.matrix.skip_not_accepted")
	}
	base := contractBase(root)
	before, ok := gitmeta.AtCommit(root, base, n.ID)
	if !ok {
		return Skip, i18n.T("gate.matrix.skip_new", base)
	}
	old, _ := scan.ExtractRadar(before)
	if old == nil || old.Weighed() == r.Weighed() {
		return Pass, i18n.T("gate.matrix.history_kept")
	}
	if len(r.Revisions) <= len(old.Revisions) {
		return Fail, i18n.T("gate.matrix.no_revision", base)
	}
	last := r.Revisions[len(r.Revisions)-1]
	if strings.TrimSpace(last.Date) == "" || strings.TrimSpace(last.Why) == "" {
		return Fail, i18n.T("gate.matrix.revision_incomplete")
	}
	return Pass, i18n.T("gate.matrix.revised", last.Date)
}

// guideSections are the sections a method guide keeps, each by its names.
var guideSections = map[string][]string{
	"scale":    {"scale", "escala"},
	"criteria": {"criteria", "critérios", "criterios"},
	"weights":  {"weights", "pesos"},
	"vetoes":   {"vetoes", "vetos", "vetos e eliminação"},
}

// matrix-guide-shape: a module's method guide keeps its scale, criteria, weights and vetoes.
func checkMatrixGuideShape(content string, n mapx.Node, _ string, _ *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if cfg == nil {
		return Skip, i18n.T("gate.matrix.skip_not_guide")
	}
	isGuide := false
	for _, m := range cfg.Modules {
		if m.Method != "" && filepath.ToSlash(filepath.Clean(m.Method)) == filepath.ToSlash(filepath.Clean(n.ID)) {
			isGuide = true
		}
	}
	if !isGuide {
		return Skip, i18n.T("gate.matrix.skip_not_guide")
	}
	headings := map[string]bool{}
	for _, line := range strings.Split(content, "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "#") {
			headings[strings.ToLower(strings.TrimSpace(strings.TrimLeft(t, "#")))] = true
		}
	}
	var missing []string
	for _, key := range []string{"scale", "criteria", "weights", "vetoes"} {
		found := false
		for _, name := range guideSections[key] {
			for h := range headings {
				if h == name || strings.HasPrefix(h, name+" ") {
					found = true
				}
			}
		}
		if !found {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return Fail, i18n.T("gate.matrix.guide_missing", strings.Join(missing, ", "))
	}
	return Pass, i18n.T("gate.matrix.guide_ok")
}
