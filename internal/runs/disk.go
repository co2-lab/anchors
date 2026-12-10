// @anchors
//   code: DSINA
//   ref: MNTRS

package runs

import (
	"fmt"
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/disk"
)

// DiskTick is what one tick of the monitor says about the project's disk: each declared limit
// the volume or the saved measure went past, once, until it is back within — then said again,
// back —, and whether the measure is old enough to be taken again. A measure walks every file
// for minutes, so it is started apart and the next ticks read what it saved; one started and
// not yet saved is not started again before DiskEvery, so a measure that dies is retried, not
// stacked.
func DiskTick(st *State, set Settings, vol disk.Volume, hasVol bool, saved *disk.Snapshot, now time.Time) (lines []string, measure bool) {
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
		return lines, false
	}
	stale := saved == nil || now.Sub(saved.MeasuredAt) >= set.DiskEvery
	started := !st.DiskMeasuring.IsZero() && now.Sub(st.DiskMeasuring) < set.DiskEvery &&
		(saved == nil || st.DiskMeasuring.After(saved.MeasuredAt))
	if stale && !started {
		st.DiskMeasuring = now
		return lines, true
	}
	return lines, false
}
