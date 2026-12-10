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
	WarnFree string `yaml:"warn_free,omitempty"`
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
	Max string `yaml:"max,omitempty"`
	// Idle is how long a path stays untouched before it is counted as idle (`3d`, `12h`).
	Idle string `yaml:"idle,omitempty"`
}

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

// WarnFreeBytes is the free space below which the project is warned.
func (d *DiskWatch) WarnFreeBytes() int64 {
	v := DefaultWarnFree
	if d != nil && d.WarnFree != "" {
		v = d.WarnFree
	}
	b, _ := ParseBytes(v)
	return b
}

// MaxBytes is the size above which the item warns; 0 for none.
func (it DiskItem) MaxBytes() int64 {
	b, _ := ParseBytes(it.Max)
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
	if d.WarnFree != "" {
		if _, err := ParseBytes(d.WarnFree); err != nil {
			return fmt.Errorf("disk.warn_free: %w", err)
		}
	}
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
		if it.Max != "" {
			if _, err := ParseBytes(it.Max); err != nil {
				return fmt.Errorf("%s.max: %w", where, err)
			}
		}
		if _, err := parseWindow(it.Idle); err != nil {
			return fmt.Errorf("%s.idle: %w", where, err)
		}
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
