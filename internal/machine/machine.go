// @anchors
//   code: MCAPM
//   ref: MCHNA

package machine

import (
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// FreeMemory is the memory the machine has free for new work, in bytes; false when the system
// does not say.
func FreeMemory() (int64, bool) {
	b := freeMemory()
	return b, b > 0
}

// TotalMemory is the machine's physical memory, in bytes; 0 when it cannot be read.
func TotalMemory() int64 { return totalMemory() }

var vmPageSizeRE = regexp.MustCompile(`page size of (\d+) bytes`)

// parseVMStat reads `vm_stat`: the free, inactive and speculative pages, times the page size.
func parseVMStat(out string) int64 {
	size := int64(4096)
	if m := vmPageSizeRE.FindStringSubmatch(out); m != nil {
		size, _ = strconv.ParseInt(m[1], 10, 64)
	}
	var pages int64
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "Pages free", "Pages inactive", "Pages speculative":
			n, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(v), "."), 10, 64)
			pages += n
		}
	}
	return pages * size
}

// parseMeminfo reads /proc/meminfo's MemAvailable, in bytes.
func parseMeminfo(out string) int64 {
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(line, "MemAvailable:"); ok {
			f := strings.Fields(v)
			if len(f) > 0 {
				n, _ := strconv.ParseInt(f[0], 10, 64)
				return n * 1024
			}
		}
	}
	return 0
}

// This is the machine a limit is read against: its CPUs and its physical memory.
func This() config.Machine {
	return config.Machine{CPUs: float64(runtime.NumCPU()), Memory: totalMemory()}
}
