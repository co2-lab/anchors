// @anchors
//   code: DSIND
//   ref: DSHLD

package health

import (
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/i18n"
)

// checkDisk says what the project holds on disk past the limits it declared, from the saved
// measure — walking every file of a project with a hundred worktrees takes minutes, and the
// doctor is run often. The free space of the volume is read live.
//
// A project that declares no `disk:` is told once, with how to declare it: the outputs its stack
// writes are the project's to name, and a project that names none is watched for nothing but
// its free space (reported from a project: 113 worktrees of 4 GB each filled a disk, with
// nothing saying so until the system did).
func checkDisk(cfg *config.Config, root string) []Finding {
	return diskFindings(cfg, root, time.Now())
}

func diskFindings(cfg *config.Config, root string, now time.Time) []Finding {
	if cfg == nil || root == "" {
		return nil
	}
	var out []Finding
	d := cfg.Disk
	if d == nil {
		out = append(out, Finding{"disk-undeclared", Info, "disk", i18n.T("health.disk_undeclared")})
	}
	vol, err := disk.Free(root)
	if err != nil {
		return out
	}
	snap, _ := disk.Load(root)
	if snap == nil && d != nil {
		out = append(out, Finding{"disk-unmeasured", Info, "disk", i18n.T("health.disk_unmeasured")})
	}
	for _, w := range disk.Warnings(snap, vol, d, now) {
		detail := w.Detail
		if len(w.Suggest) > 0 {
			detail += "\n      " + strings.Join(w.Suggest, "\n      ")
		}
		if snap != nil && w.Kind != "low-free" {
			detail += "\n      " + i18n.T("health.disk_measured_at", disk.Age(now.Sub(snap.MeasuredAt)))
		}
		out = append(out, Finding{"disk-" + w.Kind, Warn, w.Subject, detail})
	}
	return out
}
