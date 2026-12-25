// @anchors
//   code: PRFLM
//   ref: CLMNC

package main

import (
	"os"
	"runtime"
	"runtime/pprof"
)

// startProfile writes a CPU profile to $ANCHORS_CPUPROFILE and, when it stops, a heap
// profile to $ANCHORS_MEMPROFILE: what a slow or heavy command spends, measured on the
// project where it is slow (`go tool pprof <binary> <file>`). It returns the stop.
func startProfile() func() {
	cpu := os.Getenv("ANCHORS_CPUPROFILE")
	var f *os.File
	if cpu != "" {
		if c, err := os.Create(cpu); err == nil {
			if pprof.StartCPUProfile(c) == nil {
				f = c
			} else {
				_ = c.Close()
			}
		}
	}
	return func() {
		if f != nil {
			pprof.StopCPUProfile()
			_ = f.Close()
		}
		if mem := os.Getenv("ANCHORS_MEMPROFILE"); mem != "" {
			if m, err := os.Create(mem); err == nil {
				runtime.GC()
				_ = pprof.Lookup("allocs").WriteTo(m, 0)
				_ = m.Close()
			}
		}
	}
}
