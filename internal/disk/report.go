// @anchors
//   code: RPAPR
//   ref: DSKIX

package disk

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/machine"
)

// Size says bytes in the unit that reads best.
// @no-rule: a size written for a person to read
func Size(b int64) string {
	switch {
	case b >= 1<<40:
		return fmt.Sprintf("%.1f TB", float64(b)/(1<<40))
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0f MB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(b)/(1<<10))
	}
	return fmt.Sprintf("%d B", b)
}

// Age says how long ago, in the unit that reads best.
// @no-rule: an age written for a person to read
func Age(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d >= time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d >= time.Minute:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%ds", int(d.Seconds()))
}

// Warning is one thing past a limit the project declared.
type Warning struct {
	// Kind is `low-free`, `item-over`, `worktrees-over` or `worktrees-stale`.
	Kind    string
	Subject string
	// Detail says what was measured against what was declared, in plain numbers.
	Detail string
	// Suggest is a command for each place that can go, with how it is made again.
	Suggest []string
}

// Warnings are the limits the project declared that the volume or the measure is past.
func Warnings(s *Snapshot, vol Volume, d *config.DiskWatch, now time.Time) []Warning {
	var out []Warning
	if warn := d.WarnFreeBytes(machine.This(), vol.Total); vol.Total > 0 && vol.Free < warn {
		out = append(out, Warning{Kind: "low-free", Subject: "volume",
			Detail: fmt.Sprintf("%s free of %s, below %s", Size(vol.Free), Size(vol.Total), Size(warn))})
	}
	if s == nil || d == nil {
		return out
	}
	for _, it := range s.Items {
		if it.Max > 0 && it.Bytes > it.Max {
			w := Warning{Kind: "item-over", Subject: it.Name,
				Detail: fmt.Sprintf("%s (%s), over %s — %s idle in %d place(s)", Size(it.Bytes), it.Level, Size(it.Max), Size(it.IdleBytes), len(it.Places))}
			for _, p := range firstPlaces(it.Places, 5) {
				w.Suggest = append(w.Suggest, removal(p.Path, p.Bytes, it.Regenerate))
			}
			out = append(out, w)
		}
	}
	wt := d.Worktrees
	if wt != nil && wt.MaxCount > 0 && len(s.Worktrees) > wt.MaxCount {
		var total int64
		for _, w := range s.Worktrees {
			total += w.Bytes
		}
		out = append(out, Warning{Kind: "worktrees-over", Subject: "worktrees",
			Detail: fmt.Sprintf("%d worktrees (%s), over %d", len(s.Worktrees), Size(total), wt.MaxCount)})
	}
	window := wt.StaleFor()
	var stale []Worktree
	var staleBytes int64
	held := 0
	for _, w := range s.Worktrees {
		if !w.Stale(now, window) {
			continue
		}
		stale = append(stale, w)
		staleBytes += w.Bytes
		if len(w.Pending) > 0 {
			held++
		}
	}
	if len(stale) > 0 {
		sort.Slice(stale, func(a, b int) bool { return stale[a].Bytes > stale[b].Bytes })
		w := Warning{Kind: "worktrees-stale", Subject: "worktrees",
			Detail: fmt.Sprintf("%d untouched for %s or more (%s), %d of them with work that exists nowhere else", len(stale), Age(window), Size(staleBytes), held)}
		for _, st := range stale {
			if len(w.Suggest) == 5 {
				break
			}
			if len(st.Pending) > 0 {
				continue // work that exists nowhere else is never suggested for removal
			}
			if st.Git {
				w.Suggest = append(w.Suggest, fmt.Sprintf("git worktree remove %s   # %s, %s, idle %s", st.Path, Size(st.Bytes), st.Branch, Age(now.Sub(st.Newest))))
			} else {
				w.Suggest = append(w.Suggest, fmt.Sprintf("rm -rf %s   # %s, no repository, idle %s", st.Path, Size(st.Bytes), Age(now.Sub(st.Newest))))
			}
		}
		out = append(out, w)
	}
	return out
}

func firstPlaces(ps []Place, n int) []Place {
	if len(ps) > n {
		return ps[:n]
	}
	return ps
}

func removal(p string, b int64, regenerate string) string {
	s := fmt.Sprintf("rm -rf %s   # %s", p, Size(b))
	if regenerate != "" {
		s += ", made again with `" + regenerate + "`"
	}
	return s
}

// Lines are the measure as `anchors load --disk` says it.
func Lines(s *Snapshot, vol Volume, d *config.DiskWatch, now time.Time) []string {
	var out []string
	out = append(out, fmt.Sprintf("volume     %s free of %s (warned below %s)", Size(vol.Free), Size(vol.Total), Size(d.WarnFreeBytes(machine.This(), vol.Total))))
	if s == nil {
		return append(out, "measured   never — `anchors load --disk --measure` walks the project and its worktrees")
	}
	out = append(out, fmt.Sprintf("measured   %s (%s ago) — `--measure` measures again", s.MeasuredAt.Format("2006-01-02 15:04"), Age(now.Sub(s.MeasuredAt))))
	out = append(out, fmt.Sprintf("project    %s in %s", Size(s.Bytes), filepath.Base(s.Root)))
	if d == nil || len(d.Watch) == 0 {
		out = append(out, "watch      — the project declares no output to watch (`disk.watch` in anchors.yaml)")
	}
	for _, it := range s.Items {
		over := ""
		if it.Max > 0 && it.Bytes > it.Max {
			over = fmt.Sprintf(" ⚠ over %s", Size(it.Max))
		}
		out = append(out, fmt.Sprintf("watch      %s (%s): %s in %d place(s), %s idle%s", it.Name, it.Level, Size(it.Bytes), len(it.Places), Size(it.IdleBytes), over))
	}
	var total int64
	for _, w := range s.Worktrees {
		total += w.Bytes
	}
	var wt *config.DiskWorktrees
	if d != nil {
		wt = d.Worktrees
	}
	over := ""
	if wt != nil && wt.MaxCount > 0 && len(s.Worktrees) > wt.MaxCount {
		over = fmt.Sprintf(" ⚠ over %d", wt.MaxCount)
	}
	out = append(out, fmt.Sprintf("worktrees  %d, %s%s", len(s.Worktrees), Size(total), over))
	for i, w := range s.Worktrees {
		if i == 10 {
			out = append(out, fmt.Sprintf("           … and %d more", len(s.Worktrees)-10))
			break
		}
		state := "idle " + Age(now.Sub(w.Newest))
		if w.Newest.IsZero() {
			state = "never touched"
		}
		if len(w.Pending) > 0 {
			state += ", pending: " + strings.Join(w.Pending, ", ")
		}
		if !w.Git {
			state += ", no repository"
		}
		out = append(out, fmt.Sprintf("           %s  %s  %s  %s", w.Path, Size(w.Bytes), w.Branch, state))
	}
	return out
}
