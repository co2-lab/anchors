// @anchors
//   code: FTLNF
//   ref: RNSUX

//go:build linux

package runs

import (
	"os"
	"strconv"
)

// footprint is the memory the process answers for: what is resident and what was swapped out.
// False when the system does not say.
func footprint(pid int) (int64, bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		return 0, false
	}
	return parseProcStatus(string(b))
}
