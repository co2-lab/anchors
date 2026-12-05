// @anchors
//   code: MSTSA
//   ref: MSRSE

package scan

import (
	"strings"
	"testing"
)

func TestExtractMeasures(t *testing.T) {
	t.Run("MSRSE-B01: A measure and a trigger read their record, report, field or pattern and comparison; a judged and a never trigger read as such", func(t *testing.T) {
		content := "| RNF-02 | 50 req/s | <!-- @measure: RNF-02 report=load/k6.json field=metrics.rate >= 50 --> |\n" +
			"@trigger: D-18 report=lag.txt pattern=\"lag: ([0-9.]+)\" > 60\n@trigger: ADR-0003 judged\n@trigger: P-01 never\n"
		ms := ExtractMeasures([]byte(content))
		if len(ms) != 4 {
			t.Fatalf("%+v", ms)
		}
		if m := ms[0]; m.Code != "RNF-02" || m.Kind != "measure" || m.Report != "load/k6.json" || m.Field != "metrics.rate" || m.Op != ">=" || m.Target != 50 || m.Problem != "" || m.Line != 1 {
			t.Errorf("%+v", m)
		}
		if m := ms[1]; m.Kind != "trigger" || m.Pattern != "lag: ([0-9.]+)" || m.Op != ">" || m.Target != 60 || m.Problem != "" {
			t.Errorf("%+v", m)
		}
		if !ms[2].Judged || !ms[3].Never {
			t.Errorf("%+v %+v", ms[2], ms[3])
		}
	})
	t.Run("MSRSE-B02: The value is read from the report by its dotted path or its pattern, and confronted with the target", func(t *testing.T) {
		m := Measure{Report: "r.json", Field: "metrics.http.1.rate", Op: ">=", Target: 50}
		v, err := m.Value([]byte(`{"metrics":{"http":[{"rate":1},{"rate":"52.5"}]}}`))
		if err != nil || v != 52.5 || !m.Holds(v) || m.Holds(49) {
			t.Errorf("%v %v", v, err)
		}
		p := Measure{Report: "lag.txt", Pattern: `lag: ([0-9,]+)`, Op: "<", Target: 60}
		if v, err := p.Value([]byte("lag: 12,5 s")); err != nil || v != 12.5 || !p.Holds(v) {
			t.Errorf("%v %v", v, err)
		}
	})
	t.Run("MSRSE-E01: An annotation with no report, both or neither of field and pattern, no comparison, or a target that is no number names its problem; a report with no such field or no number fails the read", func(t *testing.T) {
		for body, says := range map[string]string{
			"@measure: RNF-02 field=a >= 1":                      "report=",
			"@measure: RNF-02 report=r field=a pattern=(x) >= 1": "one of field= or pattern=",
			"@measure: RNF-02 report=r field=a":                  "no comparison",
			"@measure: RNF-02 report=r field=a >= many":          "not a number",
			"@measure: RNF-02 report=r pattern=nogroup >= 1":     "a group for the value",
		} {
			if ms := ExtractMeasures([]byte(body)); len(ms) != 1 || !strings.Contains(ms[0].Problem, says) {
				t.Errorf("%q: %+v", body, ms)
			}
		}
		m := Measure{Report: "r.json", Field: "a.b", Op: ">", Target: 1}
		for _, report := range []string{`{"a":{}}`, `{"a":{"b":true}}`, `not json`} {
			if _, err := m.Value([]byte(report)); err == nil {
				t.Errorf("%s reads", report)
			}
		}
	})
}

func TestExtractParams(t *testing.T) {
	t.Run("MSRSE-B03: A decision's value the code marks is read with its line, and a value is found in a text only as a whole token", func(t *testing.T) {
		ps := ExtractParams([]byte("const x = 1\n// @param: D-14=100\nconst batch = 100\n"))
		if len(ps) != 1 || ps[0].Code != "D-14" || ps[0].Value != "100" || ps[0].Line != 2 {
			t.Errorf("%+v", ps)
		}
		if !HasValue("Lote de 100 eventos", "100") || HasValue("Lote de 1000", "100") || HasValue("v1.100", "100") {
			t.Error("a whole token")
		}
	})
}

func TestMeasureHeadroom(t *testing.T) {
	t.Run("MSRSE-B04: A limit's headroom is read, and a misplaced one is a problem", func(t *testing.T) {
		ms := ExtractMeasures([]byte("@measure: RNF-07 report=env.json field=bytes <= 4096 warn_at=80% fail_at=90\n" +
			"@measure: RNF-02 report=k6.json field=rate >= 50 warn_at=80%\n" +
			"@measure: RNF-08 report=x.json field=v <= 10 warn_at=95% fail_at=90%\n" +
			"@trigger: D-18 report=lag.json field=lag > 60 warn_at=80%\n"))
		if len(ms) != 4 {
			t.Fatalf("%+v", ms)
		}
		if m := ms[0]; m.Problem != "" || m.WarnAt != 80 || m.FailAt != 90 || m.Used(3686.4) != 90 {
			t.Errorf("%+v", m)
		}
		for _, m := range ms[1:] {
			if m.Problem == "" {
				t.Errorf("a misplaced headroom is a problem: %+v", m)
			}
		}
	})
}
