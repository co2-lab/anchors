// @anchors
//   code: MOAMM
//   ref: MCHNA

//go:build !darwin && !linux && !windows

package machine

// totalMemory cannot be read on this system: memory does not bound the queue.
func totalMemory() int64 { return 0 }

// freeMemory cannot be read on this system.
func freeMemory() int64 { return 0 }
