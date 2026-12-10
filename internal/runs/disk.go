// @anchors
//   code: DSINA
//   ref: MNTRS

package runs

import (
	"fmt"
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/machine"
)

// DiskTick is what one tick of the monitor says about the project's disk: each declared limit
// the volume or the saved measure went past, once, until it is back within — then said again,
// back —, and whether the measure is old enough to be taken again. A measure walks every file
// for minutes, so it is started apart and the next ticks read what it saved; one started and
// not yet saved is not started again before DiskEvery, so a measure that dies is retried, not
// stacked.
func DiskTick(st *State, set Settings, vol disk.Volume, hasVol bool, saved *disk.Snapshot, now time.Time) (lines []string, measure bool) {
	lines, measure, _ = DiskTickClearing(st, set, vol, hasVol, saved, nil, now)
	return lines, measure
}

// DiskClearAgain is how long the monitor waits before starting another clearing while the
// volume stays below `clear_below`: a clearing that freed too little is not repeated each tick.
const DiskClearAgain = 30 * time.Minute

// DiskTickClearing is DiskTick with the clearing: each removal recorded since the last tick is
// said, with how the place is made again, and a clearing is started — apart, as the measure —
// when the volume is below `clear_below` and the project allows an item `clear: auto`, at most
// once per DiskClearAgain.
func DiskTickClearing(st *State, set Settings, vol disk.Volume, hasVol bool, saved *disk.Snapshot, cleared []disk.Cleared, now time.Time) (lines []string, measure, clear bool) {
	for _, c := range cleared {
		l := fmt.Sprintf("🧹 disk cleared %s — %s of %s (%s)", c.Path, disk.Size(c.Bytes), c.Item, c.Level)
		if c.Regenerate != "" {
			l += ", made again with `" + c.Regenerate + "`"
		}
		lines = append(lines, l)
		if c.At.After(st.DiskClearedSeen) {
			st.DiskClearedSeen = c.At
		}
	}
	if hasVol && set.Disk != nil && autoClears(set.Disk) {
		if below := set.Disk.ClearBelowBytes(machine.This(), vol.Total); below > 0 && vol.Free < below &&
			(st.DiskClearing.IsZero() || now.Sub(st.DiskClearing) >= DiskClearAgain) {
			st.DiskClearing = now
			clear = true
		}
	}
	if hasVol {
		current := map[string]string{}
		for _, w := range disk.Warnings(saved, vol, set.Disk, now) {
			current[w.Kind+" "+w.Subject] = w.Subject + ": " + w.Detail
		}
		keys := make([]string, 0, len(current))
		for k := range current {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if _, said := st.DiskSaid[k]; !said {
				lines = append(lines, "⚠ disk "+current[k]+" — `anchors load --disk` says where")
			}
		}
		was := make([]string, 0, len(st.DiskSaid))
		for k := range st.DiskSaid {
			if _, still := current[k]; !still {
				was = append(was, k)
			}
		}
		sort.Strings(was)
		for _, k := range was {
			lines = append(lines, fmt.Sprintf("✓ disk %s — back within its limit", st.DiskSaid[k]))
		}
		st.DiskSaid = current
		if len(st.DiskSaid) == 0 {
			st.DiskSaid = nil
		}
	}
	if set.Disk == nil || set.DiskEvery <= 0 {
		return lines, false, clear
	}
	stale := saved == nil || now.Sub(saved.MeasuredAt) >= set.DiskEvery
	started := !st.DiskMeasuring.IsZero() && now.Sub(st.DiskMeasuring) < set.DiskEvery &&
		(saved == nil || st.DiskMeasuring.After(saved.MeasuredAt))
	if stale && !started {
		st.DiskMeasuring = now
		return lines, true, clear
	}
	return lines, false, clear
}

func autoClears(d *config.DiskWatch) bool {
	for _, it := range d.Watch {
		if it.AutoClear() {
			return true
		}
	}
	return false
}
