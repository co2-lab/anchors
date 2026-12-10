// @anchors
//   code: DSCND
//   ref: DSWTD

package config

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
)

// DiskWatch is what the project produces on disk and asks Anchors to watch: the outputs its
// stack writes — dependencies, builds, caches —, the worktrees it creates, and the free space
// below which it is warned. The stack is the project's: Anchors knows no `node_modules` or
// `target` of its own (reported from a project: 113 worktrees of 4 GB each filled a disk, with
// nothing saying so until the system did).
type DiskWatch struct {
	// WarnFree is the free space on the project's volume below which the project is warned.
	// Empty: DefaultWarnFree.
	WarnFree Limit `yaml:"warn_free,omitempty"`
	// ClearBelow is the free space below which the monitor clears, on its own, the items the
	// project allows (`clear: auto`), until the volume is back above WarnFree. Required when an
	// item allows it: a project decides when its disk is too full to wait for a person.
	ClearBelow Limit `yaml:"clear_below,omitempty"`
	// Watch are the outputs the project writes, each with its importance.
	Watch []DiskItem `yaml:"watch,omitempty"`
	// Worktrees are where the project's worktrees live, beyond `git worktree list`.
	Worktrees *DiskWorktrees `yaml:"worktrees,omitempty"`
}

// DiskItem is one kind of output the project writes: where it lies, how important it is, and
// how it is made again.
type DiskItem struct {
	Name string `yaml:"name"`
	// Paths are globs relative to the project's root — and to each worktree's.
	Paths []string `yaml:"paths" path:"glob"`
	// Level is the item's importance on DiskLevels; empty is `record`.
	Level string `yaml:"level,omitempty"`
	// Regenerate is the command that makes it again, said beside each suggestion to remove it.
	Regenerate string `yaml:"regenerate,omitempty"`
	// Max is the size above which the project is warned; empty warns on nothing.
	Max Limit `yaml:"max,omitempty"`
	// Idle is how long a path stays untouched before it is counted as idle (`3d`, `12h`).
	Idle string `yaml:"idle,omitempty"`
	// Clear is `auto` when Anchors may remove the item's idle places on its own once the volume
	// falls below ClearBelow; empty or `never` it only says. Only a `cache` or a `build` may.
	Clear string `yaml:"clear,omitempty"`
}

// AutoClear says whether Anchors may remove the item's idle places on its own.
func (it DiskItem) AutoClear() bool { return it.Clear == "auto" }

// ClearBelowBytes is the free space below which the monitor clears, for this machine and a
// volume of `volume` bytes (a share is of the volume); 0 when none is declared or none is for
// this machine.
func (d *DiskWatch) ClearBelowBytes(m Machine, volume int64) int64 {
	if d == nil {
		return 0
	}
	b, _, _ := d.ClearBelow.Bytes(m, volume)
	return b
}

// Clearable says whether a level may be cleared at all: what remakes itself or is remade by a
// command. A record or work is never removed by Anchors.
func Clearable(level string) bool { return level == "cache" || level == "build" }

// DiskWorktrees are the folders where the project keeps worktrees, and the limits on them.
type DiskWorktrees struct {
	// Paths are globs relative to the project's root (`../wt/*`): folders made outside git's
	// own list — a copy, an output — are measured too.
	Paths []string `yaml:"paths,omitempty" path:"glob"`
	// Stale is how long a worktree stays untouched before it is listed as stale. Empty: 3d.
	Stale string `yaml:"stale,omitempty"`
	// MaxCount is the number of worktrees above which the project is warned; 0 warns on none.
	MaxCount int `yaml:"max_count,omitempty"`
}

// DiskLevels is the ruler of importance, least important first: a cache remakes itself, a
// build is remade by a command, a record is evidence someone may read, and work may hold what
// exists nowhere else.
var DiskLevels = []string{"cache", "build", "record", "work"}

// DefaultWarnFree is the free space below which the project is warned when it says none.
const DefaultWarnFree = "20GB"

// DefaultDiskIdle and DefaultWorktreeStale are the idle windows when the project says none.
const (
	DefaultDiskIdle      = "3d"
	DefaultWorktreeStale = "3d"
)

// DiskLevel is the item's level, `record` when it declares none: what nobody classified is
// kept and warned about, never taken for disposable.
func (it DiskItem) DiskLevel() string {
	if it.Level == "" {
		return "record"
	}
	return it.Level
}

// DiskLevelRank is a level's place on the ruler, 0 the least important; -1 for no level.
func DiskLevelRank(level string) int {
	for i, l := range DiskLevels {
		if l == level {
			return i
		}
	}
	return -1
}

// WarnFreeBytes is the free space below which the project is warned, for this machine and a
// volume of `volume` bytes (a share is of the volume); DefaultWarnFree when unsaid.
func (d *DiskWatch) WarnFreeBytes(m Machine, volume int64) int64 {
	if d != nil {
		if b, _, ok := d.WarnFree.Bytes(m, volume); ok {
			return b
		}
	}
	b, _ := ParseBytes(DefaultWarnFree)
	return b
}

// MaxBytes is the size above which the item warns; 0 for none.
func (it DiskItem) MaxBytes(m Machine, volume int64) int64 {
	b, _, _ := it.Max.Bytes(m, volume)
	return b
}

// IdleFor is how long a path of the item stays untouched before it counts as idle.
func (it DiskItem) IdleFor() time.Duration {
	return windowOr(it.Idle, DefaultDiskIdle)
}

// StaleFor is how long a worktree stays untouched before it is listed as stale.
func (w *DiskWorktrees) StaleFor() time.Duration {
	if w == nil {
		return windowOr("", DefaultWorktreeStale)
	}
	return windowOr(w.Stale, DefaultWorktreeStale)
}

func windowOr(v, def string) time.Duration {
	if d, err := parseWindow(v); err == nil && d > 0 {
		return d
	}
	d, _ := parseWindow(def)
	return d
}

// validateDisk refuses an item with no name, a name twice, no path or a path that is no glob,
// a level off the ruler, a size or a window that does not read, and a worktree folder that is
// no glob.
func validateDisk(d *DiskWatch) error {
	if d == nil {
		return nil
	}
	if err := validateLimit("disk.warn_free", d.WarnFree, "bytes"); err != nil {
		return err
	}
	if err := validateLimit("disk.clear_below", d.ClearBelow, "bytes"); err != nil {
		return err
	}
	// Both as one value each, the clearing must start below the warning; tiers and shares are
	// confronted on the machine, where the monitor reads them.
	if len(d.ClearBelow.Tiers) == 1 && d.ClearBelow.Tiers[0].When == nil {
		warn := d.WarnFree
		if !warn.IsSet() {
			warn = Single(DefaultWarnFree)
		}
		cb, cerr := ParseBytes(d.ClearBelow.Tiers[0].Value)
		if len(warn.Tiers) == 1 && warn.Tiers[0].When == nil {
			if wb, werr := ParseBytes(warn.Tiers[0].Value); cerr == nil && werr == nil && cb > wb {
				return fmt.Errorf("disk.clear_below: %s is above warn_free — the clearing starts below the warning", d.ClearBelow.Tiers[0].Value)
			}
		}
	}
	auto := false
	seen := map[string]bool{}
	for i, it := range d.Watch {
		where := fmt.Sprintf("disk.watch[%d]", i)
		if strings.TrimSpace(it.Name) == "" {
			return fmt.Errorf("%s: name is empty — say what the item is (dependencies, build, cache)", where)
		}
		where = "disk.watch." + it.Name
		if seen[it.Name] {
			return fmt.Errorf("%s: the name is declared twice", where)
		}
		seen[it.Name] = true
		if len(it.Paths) == 0 {
			return fmt.Errorf("%s: paths is empty — say where the item lies (**/node_modules, target)", where)
		}
		for _, p := range it.Paths {
			if err := diskGlob(p); err != nil {
				return fmt.Errorf("%s.paths: %w", where, err)
			}
		}
		if it.Level != "" && DiskLevelRank(it.Level) < 0 {
			return fmt.Errorf("%s.level: %q is not on the ruler — %s, least important first", where, it.Level, strings.Join(DiskLevels, ", "))
		}
		if err := validateLimit(where+".max", it.Max, "bytes"); err != nil {
			return err
		}
		if _, err := parseWindow(it.Idle); err != nil {
			return fmt.Errorf("%s.idle: %w", where, err)
		}
		switch it.Clear {
		case "", "never":
		case "auto":
			if !Clearable(it.DiskLevel()) {
				return fmt.Errorf("%s.clear: auto is for a cache or a build — a %s may hold what cannot be made again", where, it.DiskLevel())
			}
			auto = true
		default:
			return fmt.Errorf("%s.clear: %q — write auto or never", where, it.Clear)
		}
	}
	if auto && !d.ClearBelow.IsSet() {
		return fmt.Errorf("disk.clear_below is not declared — an item allows clear: auto, and the project says below how much free space it starts")
	}
	if w := d.Worktrees; w != nil {
		for _, p := range w.Paths {
			if strings.TrimSpace(p) == "" || !doublestar.ValidatePattern(path.Clean(p)) {
				return fmt.Errorf("disk.worktrees.paths: %q is not a folder pattern", p)
			}
		}
		if _, err := parseWindow(w.Stale); err != nil {
			return fmt.Errorf("disk.worktrees.stale: %w", err)
		}
		if w.MaxCount < 0 {
			return fmt.Errorf("disk.worktrees.max_count: %d is not a count", w.MaxCount)
		}
	}
	return nil
}

// diskGlob refuses a path that is no glob or leaves the project: an item is something the
// project writes inside itself.
func diskGlob(p string) error {
	c := path.Clean(strings.TrimSpace(p))
	if c == "." || c == "" || !doublestar.ValidatePattern(c) {
		return fmt.Errorf("%q is not a path pattern", p)
	}
	if path.IsAbs(c) || c == ".." || strings.HasPrefix(c, "../") {
		return fmt.Errorf("%q leaves the project: an item is something the project writes inside itself", p)
	}
	return nil
}
