// @anchors
//   code: FRINF
//   ref: RDMPO

package roadmap

import (
	"math"
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
)

// ForecastMethod labels the forecast Anchors computes: linear on the velocity of the window.
const ForecastMethod = "linear-velocity"

// forecast is the inputs of a forecast — each day's done weight, the weight that remains — and
// the linear one: the remaining weight at the velocity of the last `weeks` weeks, walked over the
// calendar's working days and around its blocked windows. The fastest and the slowest week of
// the window give the optimistic and the pessimistic day. With nothing done in the window there
// is no day to give, and only the inputs go out.
func forecast(d *Document, weeks int, now time.Time) *boardproto.Forecast {
	fc := &boardproto.Forecast{Method: ForecastMethod, WindowWeeks: weeks, AsOf: d.Today, Unit: d.Unit, Done: []boardproto.DoneDay{}}
	frozen := d.frozen
	byDay := map[string]float64{}
	var total, done float64
	for _, t := range d.Tasks {
		if frozen[t.Demand] || t.State == "cancelled" {
			continue
		}
		total += t.Weight
		if t.State == "done" {
			done += t.Weight
			if t.DoneAt != "" {
				byDay[t.DoneAt] += t.Weight
			}
		}
	}
	days := make([]string, 0, len(byDay))
	for day := range byDay {
		days = append(days, day)
	}
	sort.Strings(days)
	for _, day := range days {
		fc.Done = append(fc.Done, boardproto.DoneDay{Date: day, Weight: byDay[day]})
	}
	fc.Remaining = total - done

	today, _ := time.Parse(time.DateOnly, d.Today)
	weekly := make([]float64, weeks)
	for day, w := range byDay {
		t, err := time.Parse(time.DateOnly, day)
		if err != nil || t.After(today) {
			continue
		}
		if back := int(today.Sub(t).Hours()/24) / 7; back < weeks {
			weekly[back] += w
		}
	}
	var sum float64
	fc.VelocityLow, fc.VelocityHigh = math.MaxFloat64, 0
	for _, w := range weekly {
		sum += w
		fc.VelocityLow = math.Min(fc.VelocityLow, w)
		fc.VelocityHigh = math.Max(fc.VelocityHigh, w)
	}
	fc.Velocity = round2(sum / float64(weeks))
	fc.VelocityLow, fc.VelocityHigh = round2(fc.VelocityLow), round2(fc.VelocityHigh)
	if fc.Velocity == 0 || fc.Remaining <= 0 {
		return fc
	}
	fc.Expected = finish(today, fc.Remaining, fc.Velocity, d.Calendar)
	fc.Optimistic = finish(today, fc.Remaining, fc.VelocityHigh, d.Calendar)
	if fc.VelocityLow > 0 {
		fc.Pessimistic = finish(today, fc.Remaining, fc.VelocityLow, d.Calendar)
	}
	return fc
}

// finish is the day `remaining` weight ends at `perWeek`, counted over the calendar's working
// days after `from`, skipping its blocked windows.
func finish(from time.Time, remaining, perWeek float64, cal boardproto.Calendar) string {
	work := map[time.Weekday]bool{}
	names := map[string]time.Weekday{"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday,
		"thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday}
	for _, w := range cal.Workdays {
		work[names[w]] = true
	}
	if len(work) == 0 {
		return ""
	}
	perDay := perWeek / float64(len(work))
	day := from
	for left, guard := remaining, 0; left > 1e-9 && guard < 3660; guard++ {
		day = day.AddDate(0, 0, 1)
		if !work[day.Weekday()] || blocked(day, cal.Blocked) {
			continue
		}
		left -= perDay
	}
	return day.Format(time.DateOnly)
}

func blocked(day time.Time, ws []boardproto.Window) bool {
	s := day.Format(time.DateOnly)
	for _, w := range ws {
		if s >= w.From && s <= w.To {
			return true
		}
	}
	return false
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
