// @anchors
//   code: FTOTF
//   ref: RNSUX

//go:build !darwin && !linux

package runs

// footprint: this system says only the resident memory (Stats).
func footprint(int) (int64, bool) { return 0, false }
