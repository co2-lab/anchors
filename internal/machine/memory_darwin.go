// @anchors
//   code: MDAMM
//   ref: MCHNA

//go:build darwin

package machine

import (
	"os/exec"

	"golang.org/x/sys/unix"
)

// totalMemory is the machine's physical memory in bytes; 0 when it cannot be read.
func totalMemory() int64 {
	n, _ := unix.SysctlUint64("hw.memsize") // 0 when it cannot be read
	return int64(n)
}

// freeMemory is the memory the system can give without swapping — free, inactive and
// speculative pages —, in bytes; 0 when it cannot be read.
func freeMemory() int64 {
	out, err := exec.Command("vm_stat").Output()
	if err != nil {
		return 0
	}
	return parseVMStat(string(out))
}
