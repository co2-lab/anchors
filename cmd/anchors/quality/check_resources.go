// @anchors
//   code: CRCCH
//   ref: CGPCH

package quality

import (
	"fmt"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/machine"
	"github.com/co2-lab/anchors/internal/runs"
)

// resourceLines are the limits the project declared that its disk or its processes are past,
// one line each: the disk from the saved measure and the free space read now, the watched
// processes past their age. Nothing is measured here.
func resourceLines(root string, cfg *config.Config) []string {
	if cfg == nil {
		return nil
	}
	var out []string
	if vol, err := disk.Free(root); err == nil {
		snap, _ := disk.Load(root)
		for _, w := range disk.Warnings(snap, vol, cfg.Disk, time.Now()) {
			out = append(out, i18n.T("check.resource_disk", w.Subject+": "+w.Detail))
		}
	}
	if cfg.Processes != nil {
		rows, _ := runs.ReadProcRows(root, cfg, machine.This())
		for _, r := range rows {
			if r.PastAge {
				out = append(out, i18n.T("check.resource_process", fmt.Sprintf("%s pid %d, alive %s", r.Watch, r.PID, disk.Age(r.Age))))
			}
		}
	}
	return out
}
