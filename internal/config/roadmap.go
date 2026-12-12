// @anchors
//   code: RDCNA
//   ref: RDCNR

package config

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Roadmap is what a project declares for its roadmap beyond its plans: the releases plans are
// grouped into, the milestones and markers of the timeline, the working calendar and the window
// the forecast reads. Every field is optional; a project with none still has a roadmap, made of
// its plans, phases and progress (`anchors roadmap`).
type Roadmap struct {
	Releases   []RoadmapRelease   `yaml:"releases,omitempty"`
	Milestones []RoadmapMilestone `yaml:"milestones,omitempty"`
	Calendar   *RoadmapCalendar   `yaml:"calendar,omitempty"`
	// ForecastWeeks is how many weeks of done work the forecast's velocity reads (default 6).
	ForecastWeeks int `yaml:"forecast_weeks,omitempty"`
}

// RoadmapRelease is a version plans are grouped into: a plan names it with `@release: <name>`.
type RoadmapRelease struct {
	Name   string `yaml:"name"`
	Start  string `yaml:"start,omitempty"`
	Target string `yaml:"target,omitempty"`
	// Shipped is the date the release went out; empty while it has not.
	Shipped string `yaml:"shipped,omitempty"`
}

// RoadmapMilestone is a point of the timeline: a date with a name, of a release or of none.
type RoadmapMilestone struct {
	Name    string `yaml:"name"`
	Date    string `yaml:"date"`
	Release string `yaml:"release,omitempty"`
	// Kind is the project's word for it (marker, deadline, demo…); Anchors reads none.
	Kind string `yaml:"kind,omitempty"`
}

// RoadmapCalendar is when work happens: the working weekdays and the windows no work is
// planned in — a holiday, a freeze, a window kept for heavy runs.
type RoadmapCalendar struct {
	// Workdays are the working weekdays, as mon … sun (default mon to fri).
	Workdays []string        `yaml:"workdays,omitempty"`
	Blocked  []RoadmapWindow `yaml:"blocked,omitempty"`
}

// RoadmapWindow is a span of days, both ends included.
type RoadmapWindow struct {
	From  string `yaml:"from"`
	To    string `yaml:"to"`
	Label string `yaml:"label,omitempty"`
	Kind  string `yaml:"kind,omitempty"`
}

// DefaultForecastWeeks is the forecast's window when the project declares none.
const DefaultForecastWeeks = 6

// ForecastWindow is how many weeks of done work the forecast reads.
func (c *Config) ForecastWindow() int {
	if c == nil || c.Roadmap == nil || c.Roadmap.ForecastWeeks <= 0 {
		return DefaultForecastWeeks
	}
	return c.Roadmap.ForecastWeeks
}

var (
	dayRE     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	monthRE   = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	quarterRE = regexp.MustCompile(`^\d{4}-Q[1-4]$`)
	halfRE    = regexp.MustCompile(`^\d{4}-H[12]$`)
	yearRE    = regexp.MustCompile(`^\d{4}$`)
)

// DatePrecision is the precision of a roadmap date — day (2027-03-15), month (2027-03),
// quarter (2027-Q1), half (2027-H1) or year (2027) —, empty when the text is none of them. A
// date as precise as it is known keeps a plan from claiming a day nobody chose.
func DatePrecision(s string) string {
	switch s = strings.TrimSpace(s); {
	case dayRE.MatchString(s):
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return ""
		}
		return "day"
	case monthRE.MatchString(s):
		return "month"
	case quarterRE.MatchString(s):
		return "quarter"
	case halfRE.MatchString(s):
		return "half"
	case yearRE.MatchString(s):
		return "year"
	}
	return ""
}

// DateEnd is the last day a roadmap date covers: the day itself, the last day of its month,
// quarter, half or year. ok is false for a text that is no roadmap date.
func DateEnd(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	var y, n int
	switch DatePrecision(s) {
	case "day":
		t, _ := time.Parse(time.DateOnly, s)
		return t, true
	case "month":
		t, _ := time.Parse("2006-01", s)
		return t.AddDate(0, 1, -1), true
	case "quarter":
		fmt.Sscanf(s, "%d-Q%d", &y, &n)
		return time.Date(y, time.Month(n*3)+1, 0, 0, 0, 0, 0, time.UTC), true
	case "half":
		fmt.Sscanf(s, "%d-H%d", &y, &n)
		return time.Date(y, time.Month(n*6)+1, 0, 0, 0, 0, 0, time.UTC), true
	case "year":
		fmt.Sscanf(s, "%d", &y)
		return time.Date(y, 12, 31, 0, 0, 0, 0, time.UTC), true
	}
	return time.Time{}, false
}

var weekdays = map[string]bool{"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true}

// validateRoadmap refuses a roadmap a reader could not draw: a date of none of the precisions,
// a window that ends before it starts, a weekday that is none, a release or milestone with no
// name, or a release named twice.
func validateRoadmap(r *Roadmap) error {
	if r == nil {
		return nil
	}
	date := func(where, s string, required bool) error {
		if s == "" && !required {
			return nil
		}
		if DatePrecision(s) == "" {
			return fmt.Errorf("roadmap: %s %q is no date — write a day (2027-03-15), a month (2027-03), a quarter (2027-Q1), a half (2027-H1) or a year (2027)", where, s)
		}
		return nil
	}
	seen := map[string]bool{}
	for i, rel := range r.Releases {
		if strings.TrimSpace(rel.Name) == "" {
			return fmt.Errorf("roadmap.releases[%d]: a release needs a name — a plan joins it with `@release: <name>`", i)
		}
		if seen[rel.Name] {
			return fmt.Errorf("roadmap.releases: %q is declared twice", rel.Name)
		}
		seen[rel.Name] = true
		for _, f := range [][2]string{{"start", rel.Start}, {"target", rel.Target}, {"shipped", rel.Shipped}} {
			if err := date(fmt.Sprintf("releases[%d].%s", i, f[0]), f[1], false); err != nil {
				return err
			}
		}
	}
	for i, m := range r.Milestones {
		if strings.TrimSpace(m.Name) == "" {
			return fmt.Errorf("roadmap.milestones[%d]: a milestone needs a name", i)
		}
		if err := date(fmt.Sprintf("milestones[%d].date", i), m.Date, true); err != nil {
			return err
		}
	}
	if c := r.Calendar; c != nil {
		for _, d := range c.Workdays {
			if !weekdays[d] {
				return fmt.Errorf("roadmap.calendar.workdays: %q is no weekday — mon, tue, wed, thu, fri, sat, sun", d)
			}
		}
		for i, w := range c.Blocked {
			for _, f := range [][2]string{{"from", w.From}, {"to", w.To}} {
				if DatePrecision(f[1]) != "day" {
					return fmt.Errorf("roadmap.calendar.blocked[%d].%s %q must be a day (2027-03-15)", i, f[0], f[1])
				}
			}
			if w.To < w.From {
				return fmt.Errorf("roadmap.calendar.blocked[%d]: ends (%s) before it starts (%s)", i, w.To, w.From)
			}
		}
	}
	return nil
}
