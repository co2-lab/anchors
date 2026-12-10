// @anchors
//   code: MLAMM
//   ref: MCHNA

//go:build linux

package machine

import (
	"os"

	"golang.org/x/sys/unix"
)

// totalMemory is the machine's physical memory in bytes; 0 when it cannot be read.
func totalMemory() int64 {
	var info unix.Sysinfo_t
	if unix.Sysinfo(&info) != nil {
		return 0
	}
	return int64(info.Totalram) * int64(info.Unit)
}

// freeMemory is the memory available for new work (MemAvailable), in bytes; 0 when it cannot
// be read.
func freeMemory() int64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMeminfo(string(b))
}
