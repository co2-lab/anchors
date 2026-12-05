// @anchors
//   code: MSSCM
//   ref: MSRSE

package scan

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A record says how it is measured and when it is revisited, and the code says where the value a
// decision fixed lives, each by an annotation carrying the record's code — Anchors reads no
// syntax of the language and no format of the report beyond the path or the pattern given:
//
//	@measure: RNF-02 report=load/k6.json field=metrics.http_reqs.values.rate >= 50
//	@trigger: D-18 report=load/lag.json field=lag_seconds > 60
//	@trigger: ADR-0003 judged
//	@trigger: P-01 never
//	@param: D-14=100
//
// A measure is a target the evidence must meet; a measurable trigger a condition that, holding,
// sends the record to be revisited; a judged trigger a question for the judge; `never` says the
// record is not to be revisited, so an empty trigger is told from a forgotten one.

// Measure is a measure or a trigger a record file declares.
type Measure struct {
	Code string
	// Kind is measure or trigger.
	Kind string
	// Report is the report's path, from the project's root; Field a dotted path into its JSON,
	// or Pattern a regular expression whose first group is the value, over its text.
	Report, Field, Pattern string
	// Op and Target are the comparison: the value Op Target.
	Op     string
	Target float64
	// Judged and Never are a trigger's other forms.
	Judged, Never bool
	Line          int
	// Problem is why the annotation does not read.
	Problem string
}

// Param is a value of a decision the code holds: the line it is marked on, and the value.
type Param struct {
	Code, Value string
	Line        int
}

var (
	measureRE = regexp.MustCompile(`@(measure|trigger):\s*(.+?)\s*(?:-->|\*/|$)`)
	paramRE   = regexp.MustCompile(`@param:\s*([A-Za-z][A-Za-z0-9_.-]*)=(\S+)`)
	opRE      = regexp.MustCompile(`^(>=|<=|==|!=|>|<)$`)
)

// ExtractMeasures reads the measures and triggers a file declares.
func ExtractMeasures(content []byte) []Measure {
	var out []Measure
	for i, line := range strings.Split(string(content), "\n") {
		for _, m := range measureRE.FindAllStringSubmatch(line, -1) {
			ms := parseMeasure(m[1], m[2])
			ms.Line = i + 1
			out = append(out, ms)
		}
	}
	return out
}

func parseMeasure(kind, rest string) Measure {
	m := Measure{Kind: kind}
	words := splitWords(strings.TrimRight(strings.TrimSpace(rest), "|"))
	if len(words) == 0 {
		m.Problem = "names no record"
		return m
	}
	m.Code, words = words[0], words[1:]
	if kind == "trigger" && len(words) == 1 && (words[0] == "judged" || words[0] == "never") {
		m.Judged, m.Never = words[0] == "judged", words[0] == "never"
		return m
	}
	for i := 0; i < len(words); i++ {
		w := words[i]
		switch {
		case opRE.MatchString(w):
			m.Op = w
			if i+1 >= len(words) {
				m.Problem = "a comparison with no target"
				return m
			}
			t, err := strconv.ParseFloat(strings.ReplaceAll(words[i+1], ",", "."), 64)
			if err != nil {
				m.Problem = fmt.Sprintf("the target %q is not a number", words[i+1])
				return m
			}
			m.Target = t
			i++
		case strings.HasPrefix(w, "report="):
			m.Report = strings.TrimPrefix(w, "report=")
		case strings.HasPrefix(w, "field="):
			m.Field = strings.TrimPrefix(w, "field=")
		case strings.HasPrefix(w, "pattern="):
			m.Pattern = strings.TrimPrefix(w, "pattern=")
		default:
			m.Problem = fmt.Sprintf("%q is not report=, field=, pattern= or a comparison", w)
			return m
		}
	}
	switch {
	case m.Report == "":
		m.Problem = "names no report="
	case (m.Field == "") == (m.Pattern == ""):
		m.Problem = "names one of field= or pattern="
	case m.Op == "":
		m.Problem = "has no comparison (>=, <=, >, <, ==, !=) and target"
	}
	if m.Pattern != "" && m.Problem == "" {
		if re, err := regexp.Compile(m.Pattern); err != nil || re.NumSubexp() < 1 {
			m.Problem = "pattern= is not a regular expression with a group for the value"
		}
	}
	return m
}

// splitWords splits on spaces, keeping a quoted value (`pattern="a b"`) as one word.
func splitWords(s string) []string {
	var out []string
	var b strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case r == ' ' && !quoted:
			if b.Len() > 0 {
				out = append(out, b.String())
				b.Reset()
			}
		default:
			b.WriteRune(r)
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

// Value is the value the measure reads from the report's content.
func (m Measure) Value(report []byte) (float64, error) {
	if m.Pattern != "" {
		g := regexp.MustCompile(m.Pattern).FindSubmatch(report)
		if len(g) < 2 {
			return 0, fmt.Errorf("pattern %q matches nothing in %s", m.Pattern, m.Report)
		}
		return strconv.ParseFloat(strings.ReplaceAll(string(g[1]), ",", "."), 64)
	}
	var doc any
	if err := json.Unmarshal(report, &doc); err != nil {
		return 0, fmt.Errorf("%s is not JSON: %v", m.Report, err)
	}
	cur := doc
	for _, key := range strings.Split(m.Field, ".") {
		switch v := cur.(type) {
		case map[string]any:
			next, ok := v[key]
			if !ok {
				return 0, fmt.Errorf("%s has no %s", m.Report, m.Field)
			}
			cur = next
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(v) {
				return 0, fmt.Errorf("%s has no %s", m.Report, m.Field)
			}
			cur = v[i]
		default:
			return 0, fmt.Errorf("%s has no %s", m.Report, m.Field)
		}
	}
	switch v := cur.(type) {
	case float64:
		return v, nil
	case string:
		return strconv.ParseFloat(v, 64)
	}
	return 0, fmt.Errorf("%s's %s is not a number", m.Report, m.Field)
}

// Holds says whether the value meets the comparison.
func (m Measure) Holds(v float64) bool {
	switch m.Op {
	case ">=":
		return v >= m.Target
	case "<=":
		return v <= m.Target
	case ">":
		return v > m.Target
	case "<":
		return v < m.Target
	case "==":
		return v == m.Target
	case "!=":
		return v != m.Target
	}
	return false
}

// ExtractParams reads the values of decisions a file marks.
func ExtractParams(content []byte) []Param {
	var out []Param
	for i, line := range strings.Split(string(content), "\n") {
		for _, m := range paramRE.FindAllStringSubmatch(line, -1) {
			out = append(out, Param{Code: m[1], Value: strings.TrimRight(m[2], ".,;"), Line: i + 1})
		}
	}
	return out
}

// HasValue says whether a text holds the value as a whole token — 100 in "batch of 100", not
// in "1000".
func HasValue(text, value string) bool {
	re := regexp.MustCompile(`(^|[^0-9A-Za-z_.])` + regexp.QuoteMeta(value) + `($|[^0-9A-Za-z_])`)
	return re.MatchString(text)
}
