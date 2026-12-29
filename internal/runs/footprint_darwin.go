// @anchors
//   code: FTDRF
//   ref: RNSUX

//go:build darwin

package runs

import (
	"encoding/binary"
	"syscall"
	"unsafe"
)

// The call behind `proc_pid_rusage`, and where its first answer keeps the physical footprint:
// after a 16-byte id and seven 64-bit counters.
const (
	sysProcInfo     = 336
	procInfoRusage  = 9
	rusageV0Size    = 96
	rusageFootprint = 72
)

// footprint is the memory the process answers for as Activity Monitor and `top` say it: what is
// resident and its own, and what the system compressed or swapped out. False when the system
// does not say — a process of another user.
func footprint(pid int) (int64, bool) {
	var info [rusageV0Size]byte
	_, _, errno := syscall.Syscall6(sysProcInfo, procInfoRusage, uintptr(pid), 0, 0, uintptr(unsafe.Pointer(&info[0])), 0)
	if errno != 0 {
		return 0, false
	}
	n := int64(binary.LittleEndian.Uint64(info[rusageFootprint:]))
	return n, n > 0
}
