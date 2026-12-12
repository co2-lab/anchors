// @anchors
//   code: RDTSC
//   ref: RDCNR

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoadmapDates(t *testing.T) {
	t.Run("RDCNR-B01: A roadmap date has a precision and a last day", func(t *testing.T) {})
	for s, want := range map[string][2]string{
		"2027-03-15": {"day", "2027-03-15"}, "2027-02": {"month", "2027-02-28"}, "2027-Q1": {"quarter", "2027-03-31"},
		"2027-H2": {"half", "2027-12-31"}, "2027": {"year", "2027-12-31"},
	} {
		end, ok := DateEnd(s)
		if DatePrecision(s) != want[0] || !ok || end.Format("2006-01-02") != want[1] {
			t.Errorf("%s: %s %s", s, DatePrecision(s), end.Format("2006-01-02"))
		}
	}
	for _, bad := range []string{"soon", "2027-13", "2027-02-30", "2027-Q5"} {
		if _, ok := DateEnd(bad); ok || DatePrecision(bad) != "" {
			t.Errorf("%s is no date", bad)
		}
	}
}

func TestForecastWindow(t *testing.T) {
	t.Run("RDCNR-B02: The forecast's window", func(t *testing.T) {})
	var none *Config
	if (&Config{Roadmap: &Roadmap{ForecastWeeks: 4}}).ForecastWindow() != 4 || none.ForecastWindow() != 6 || (&Config{}).ForecastWindow() != 6 {
		t.Error("4 when declared, 6 when not")
	}
}

func TestRoadmapRefused(t *testing.T) {
	t.Run("RDCNR-B03: A roadmap a reader could not draw is refused", func(t *testing.T) {})
	for body, want := range map[string]string{
		"roadmap:\n  releases:\n    - target: 2027-Q1\n":                                          "needs a name",
		"roadmap:\n  releases:\n    - name: v2\n    - name: v2\n":                                 "declared twice",
		"roadmap:\n  milestones:\n    - name: beta\n":                                             "milestones[0].date",
		"roadmap:\n  calendar:\n    workdays: [monday]\n":                                         "no weekday",
		"roadmap:\n  calendar:\n    blocked:\n      - from: 2027-01-10\n        to: 2027-01-02\n": "before it starts",
		"roadmap:\n  releases:\n    - name: v2\n      target: soon\n":                             "is no date",
	} {
		p := filepath.Join(t.TempDir(), DefaultFile)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q refused with %q: %v", body, want, err)
		}
	}
}
