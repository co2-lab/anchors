// @anchors
//   code: MSGTA
//   ref: MSGTR

package gate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// A record's measure (MSRSE) is confronted with its report: the report is there, newer than the
// last change of the files that realise the record, and its value meets the target. A trigger
// that holds sends its record to be revisited. A decision's value the code marks is the value the
// record says, and the one the marked line holds: tuning the number and forgetting the record is
// the drift this catches, with no judge.

// codesMatching are the layer's records whose code the pattern matches.
func codesMatching(n mapx.Node, pattern string) []string {
	if strings.TrimSpace(pattern) == "" {
		return nil
	}
	re, err := regexp.Compile(`^(?:` + pattern + `)$`)
	if err != nil {
		return nil
	}
	var out []string
	for _, r := range n.Records {
		if re.MatchString(r.Code) {
			out = append(out, r.Code)
		}
	}
	return out
}

// citersOf are the files of the map, other than the record's own, that cite its code.
func citersOf(g *mapx.Graph, code, own string) []string {
	if g == nil {
		return nil
	}
	var out []string
	for _, m := range g.Nodes {
		if m.ID == own {
			continue
		}
		for _, c := range m.RecordCites {
			if c == code {
				out = append(out, m.ID)
			}
		}
	}
	sort.Strings(out)
	return out
}

// lastChange is when the files last changed in a commit; zero when git cannot say.
func lastChange(root string, files []string) time.Time {
	if len(files) == 0 {
		return time.Time{}
	}
	out, err := exec.Command("git", append([]string{"-C", root, "log", "-1", "--format=%cI", "--"}, files...)...).Output()
	if err != nil {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
	if err != nil {
		return time.Time{}
	}
	return t
}

// reportTime is when a report was produced: its commit when it is tracked, else when it was
// written.
func reportTime(root, report string, st os.FileInfo) time.Time {
	if t := lastChange(root, []string{report}); !t.IsZero() {
		return t
	}
	return st.ModTime()
}

// confrontMeasure reads the measure's report and says what it found: the verdict and why.
func confrontMeasure(m scan.Measure, root, own string, g *mapx.Graph) (Verdict, string) {
	if m.Problem != "" {
		return Fail, i18n.T("gate.measure.unread", m.Code, m.Line, m.Problem)
	}
	path := filepath.Join(root, filepath.FromSlash(m.Report))
	st, err := os.Stat(path)
	if err != nil {
		return Pending, i18n.T("gate.measure.no_report", m.Code, m.Report)
	}
	if changed := lastChange(root, citersOf(g, m.Code, own)); !changed.IsZero() && reportTime(root, m.Report, st).Before(changed) {
		return Pending, i18n.T("gate.measure.stale", m.Code, m.Report, changed.Format("2006-01-02 15:04"))
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Pending, i18n.T("gate.measure.no_report", m.Code, m.Report)
	}
	v, err := m.Value(b)
	if err != nil {
		return Fail, i18n.T("gate.measure.no_value", m.Code, err.Error())
	}
	if !m.Holds(v) {
		return Fail, i18n.T("gate.measure.missed", m.Code, v, m.Op, m.Target, m.Report)
	}
	// A limit's headroom: within the limit, and already past what the project allows itself.
	if used := m.Used(v); m.FailAt > 0 && used > m.FailAt {
		return Fail, i18n.T("gate.measure.headroom_fail", m.Code, v, used, m.Target, m.FailAt, m.Report)
	} else if m.WarnAt > 0 && used > m.WarnAt {
		return Diverge, i18n.T("gate.measure.headroom_warn", m.Code, v, used, m.Target, m.WarnAt, m.Report)
	}
	return Pass, i18n.T("gate.measure.met", m.Code, v, m.Op, m.Target)
}

// worst is the verdicts' worst: a failure, then a pending, then a divergence, then a pass.
func worst(vs []Verdict) Verdict {
	out := Pass
	for _, v := range vs {
		switch {
		case v == Fail:
			return Fail
		case v == Pending:
			out = Pending
		case v == Diverge && out == Pass:
			out = Diverge
		}
	}
	return out
}

// requirement-evidenced: every record the layer says is measured carries a measure, and each
// measure's report is there, fresh, and meets its target.
func checkRequirementEvidenced(content string, n mapx.Node, root string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	pattern := ""
	if cfg != nil {
		pattern = cfg.Layers[n.Layer].Measured
	}
	var measures []scan.Measure
	declared := map[string]bool{}
	for _, m := range scan.ExtractMeasures([]byte(content)) {
		if m.Kind == "measure" {
			measures = append(measures, m)
			declared[m.Code] = true
		}
	}
	required := codesMatching(n, pattern)
	if len(measures) == 0 && len(required) == 0 {
		return Skip, i18n.T("gate.measure.skip_none")
	}
	var verdicts []Verdict
	var lines []string
	for _, code := range required {
		if !declared[code] {
			verdicts = append(verdicts, Pending)
			lines = append(lines, i18n.T("gate.measure.undeclared", code))
		}
	}
	for _, m := range measures {
		v, why := confrontMeasure(m, root, n.ID, g)
		verdicts = append(verdicts, v)
		if v != Pass {
			lines = append(lines, why)
		}
	}
	verdict := worst(verdicts)
	if verdict == Pass {
		return Pass, i18n.T("gate.measure.all_met", len(measures))
	}
	return verdict, strings.Join(lines, "; ")
}

// requirement-accepted: every record the layer says is accepted by a scenario is cited by a
// feature of the map.
func checkRequirementAccepted(_ string, n mapx.Node, _ string, g *mapx.Graph, cfg *config.Config) (Verdict, string) {
	if cfg == nil {
		return Skip, i18n.T("gate.measure.skip_no_accepted")
	}
	required := codesMatching(n, cfg.Layers[n.Layer].Accepted)
	if len(required) == 0 {
		return Skip, i18n.T("gate.measure.skip_no_accepted")
	}
	var missing []string
	for _, code := range required {
		found := false
		for _, id := range citersOf(g, code, n.ID) {
			if node := g.Node(id); node != nil && node.Kind == mapx.KindFeature {
				found = true
			}
		}
		if !found {
			missing = append(missing, code)
		}
	}
	if len(missing) > 0 {
		return Pending, i18n.T("gate.measure.no_scenario", strings.Join(missing, ", "))
	}
	return Pass, i18n.T("gate.measure.accepted", len(required))
}

// trigger-fired: a measurable trigger whose condition holds sends its record to be revisited.
func checkTriggerFired(content string, _ mapx.Node, root string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	var fired, problems []string
	measurable := 0
	for _, m := range scan.ExtractMeasures([]byte(content)) {
		if m.Kind != "trigger" || m.Judged || m.Never {
			continue
		}
		measurable++
		if m.Problem != "" {
			problems = append(problems, i18n.T("gate.measure.unread", m.Code, m.Line, m.Problem))
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m.Report)))
		if err != nil {
			continue
		}
		v, err := m.Value(b)
		if err != nil {
			problems = append(problems, i18n.T("gate.measure.no_value", m.Code, err.Error()))
			continue
		}
		if m.Holds(v) {
			fired = append(fired, i18n.T("gate.trigger.fired", m.Code, v, m.Op, m.Target))
		}
	}
	switch {
	case measurable == 0:
		return Skip, i18n.T("gate.trigger.skip_none")
	case len(problems) > 0:
		return Fail, strings.Join(append(problems, fired...), "; ")
	case len(fired) > 0:
		return Pending, strings.Join(fired, "; ")
	}
	return Pass, i18n.T("gate.trigger.quiet", measurable)
}

// recordText is what a record says: its row, for a record of a table, else its whole document.
func recordText(root string, holder mapx.Node, r scan.Record) (string, error) {
	b, err := ReadFile(root, holder.ID)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", holder.ID, err)
	}
	lines := strings.Split(string(b), "\n")
	if r.Line >= 1 && r.Line <= len(lines) && strings.HasPrefix(strings.TrimSpace(lines[r.Line-1]), "|") {
		return lines[r.Line-1], nil
	}
	return string(b), nil
}

// decision-parameter: each value the code marks as a decision's is the value the record says,
// and the one the marked line — or the next one — holds.
func checkDecisionParameter(content string, _ mapx.Node, root string, g *mapx.Graph, _ *config.Config) (Verdict, string) {
	params := scan.ExtractParams([]byte(content))
	if len(params) == 0 {
		return Skip, i18n.T("gate.param.skip_none")
	}
	lines := strings.Split(content, "\n")
	var fails, diverges []string
	for _, p := range params {
		holder, rec, ok := findRecord(g, p.Code)
		if !ok {
			fails = append(fails, i18n.T("gate.param.no_record", p.Code, p.Line))
			continue
		}
		text, err := recordText(root, holder, rec)
		if err != nil {
			fails = append(fails, err.Error())
			continue
		}
		if !scan.HasValue(text, p.Value) {
			diverges = append(diverges, i18n.T("gate.param.record_differs", p.Code, p.Value, holder.ID))
		}
		if !markedLineHolds(lines, p) {
			diverges = append(diverges, i18n.T("gate.param.code_differs", p.Line, p.Code, p.Value))
		}
	}
	switch {
	case len(fails) > 0:
		return Fail, strings.Join(append(fails, diverges...), "; ")
	case len(diverges) > 0:
		return Diverge, strings.Join(diverges, "; ")
	}
	return Pass, i18n.T("gate.param.ok", len(params))
}

// markedLineHolds says whether the marked line, its mark left out, or the next line with
// something on it, holds the value.
func markedLineHolds(lines []string, p scan.Param) bool {
	line := lines[p.Line-1]
	if i := strings.Index(line, "@param:"); i >= 0 {
		line = line[:i]
	}
	if scan.HasValue(line, p.Value) {
		return true
	}
	for _, next := range lines[p.Line:] {
		if strings.TrimSpace(next) != "" {
			return scan.HasValue(next, p.Value)
		}
	}
	return false
}

// findRecord is the node that declares the record, and the record.
func findRecord(g *mapx.Graph, code string) (mapx.Node, scan.Record, bool) {
	if g == nil {
		return mapx.Node{}, scan.Record{}, false
	}
	for _, n := range g.Nodes {
		for _, r := range n.Records {
			if r.Code == code {
				return n, r, true
			}
		}
	}
	return mapx.Node{}, scan.Record{}, false
}
