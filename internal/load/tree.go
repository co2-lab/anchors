// @anchors
//   code: TREAP
//   ref: LDQUS

package load

import (
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// treeUsage is what a process and every process under it use: CPU in percent of one core and
// resident memory in bytes, as `ps` says. Where `ps` does not run — Windows — it says nothing,
// and an `auto` class turns heavy by its time alone.
func treeUsage(pid int) (cpu float64, memory int64, ok bool) {
	if runtime.GOOS == "windows" {
		return 0, 0, false
	}
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,pcpu=,rss=").Output()
	if err != nil {
		return 0, 0, false
	}
	cpu, memory = sumTree(string(out), pid)
	return cpu, memory, true
}

// sumTree adds, over `ps`'s `pid ppid pcpu rss` lines, the process and its descendants; rss is
// in KiB.
func sumTree(out string, root int) (float64, int64) {
	type proc struct {
		ppid int
		cpu  float64
		rss  int64
	}
	procs := map[int]proc{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		c, err3 := strconv.ParseFloat(strings.ReplaceAll(f[2], ",", "."), 64)
		rss, err4 := strconv.ParseInt(f[3], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			continue
		}
		procs[pid] = proc{ppid, c, rss * 1024}
	}
	in := func(pid int) bool {
		for seen := 0; pid > 1 && seen < 64; seen++ {
			if pid == root {
				return true
			}
			pid = procs[pid].ppid
		}
		return pid == root
	}
	var cpu float64
	var mem int64
	for pid, p := range procs {
		if in(pid) {
			cpu += p.cpu
			mem += p.rss
		}
	}
	return cpu, mem
}
