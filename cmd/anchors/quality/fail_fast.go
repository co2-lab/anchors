// @anchors
//   code: FLFST
//   ref: CGPCH

package quality

import (
	"fmt"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/i18n"
)

// --- a check that stops at the first group that blocks ---
//
// A commit barred by a header waited for the typecheck, the inventory and the mutation run to
// learn it: the verdict came at the end, and each try cost the whole run. With --fail-fast the
// gates run in groups, cheapest first — Anchors' own checks, the tools of no declared cost,
// the tools declared `cost: slow` —, and a group with a failure that blocks ends the run.

// gateGroups are the gates in the order fail-fast confronts them; an empty group is left out.
func gateGroups(gates []config.Gate) [][]config.Gate {
	var own, tools, slow []config.Gate
	for _, g := range gates {
		switch {
		case g.IsSlow():
			slow = append(slow, g)
		case g.Run != "":
			tools = append(tools, g)
		default:
			own = append(own, g)
		}
	}
	var out [][]config.Gate
	for _, grp := range [][]config.Gate{own, tools, slow} {
		if len(grp) > 0 {
			out = append(out, grp)
		}
	}
	return out
}

// blocks says whether a result bars: a failure, or any verdict its gate's severity blocks.
func blocks(r gate.Result) bool {
	return r.Action == config.ActionBlock && r.Verdict != gate.Pass && r.Verdict != gate.Skip
}

// runGates confronts the gates — all at once, or with failFast group by group, stopping at
// the first group with a result that blocks and saying how many gates it left unrun.
func runGates(gates []config.Gate, failFast bool, run func([]config.Gate) []gate.Result) []gate.Result {
	if !failFast {
		return run(gates)
	}
	groups := gateGroups(gates)
	var results []gate.Result
	for i, grp := range groups {
		rs := run(grp)
		results = append(results, rs...)
		for _, r := range rs {
			if !blocks(r) {
				continue
			}
			left := 0
			for _, rest := range groups[i+1:] {
				left += len(rest)
			}
			if left > 0 {
				fmt.Println(i18n.T("check.fail_fast_stopped", left))
				fmt.Println()
			}
			return results
		}
	}
	return results
}
