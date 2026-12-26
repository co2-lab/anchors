// @anchors
//   code: FEVCM
//   ref: STPRS

package quality

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// freshEvidence says whether a change's tests may be left unrun: the map is at the staged tree
// — each changed file's revision in the map is its staged content's —, every code file on the
// impact path is reached by a test's recorded evidence, and every such test, and every test on
// the path, holds passing evidence whose closure is the files as they are now. A suite run
// elsewhere — a remote runner — and ingested is what makes that hold. Anything short of it runs
// the tests.
func freshEvidence(g *mapx.Graph, absRoot string, impact, changed []string) (bool, string) {
	rel := func(p string) string {
		if r, err := filepath.Rel(absRoot, p); err == nil && filepath.IsAbs(p) {
			p = r
		}
		return filepath.ToSlash(p)
	}
	for _, c := range changed {
		r := rel(c)
		n := g.Node(r)
		if n == nil {
			continue
		}
		b, ok := stagedContent(absRoot, r)
		if !ok || scan.ShortHash(b) != n.Rev {
			return false, ""
		}
	}
	tests := map[string]bool{}
	var code []string
	for _, p := range impact {
		r := rel(p)
		n := g.Node(r)
		if n == nil {
			return false, ""
		}
		switch n.Kind {
		case mapx.KindTest:
			tests[r] = true
		case mapx.KindCode:
			code = append(code, r)
		}
	}
	for _, c := range code {
		reached := false
		for _, n := range g.Nodes {
			if n.Kind == mapx.KindTest && n.Signal != nil {
				if _, ok := n.Signal.ClosureRev[c]; ok {
					tests[n.ID] = true
					reached = true
				}
			}
		}
		if !reached {
			return false, ""
		}
	}
	if len(tests) == 0 {
		return false, ""
	}
	suites := map[string]bool{}
	for id := range tests {
		n := g.Node(id)
		if n == nil || n.Signal == nil || n.Signal.AtRev != n.Rev || n.Signal.Failed > 0 || n.Signal.Passed == 0 || g.EvidenceStaleFor(id) != nil {
			return false, ""
		}
		for s := range n.Signal.ProvenBySuite {
			suites[s] = true
		}
	}
	names := make([]string, 0, len(suites))
	for s := range suites {
		names = append(names, s)
	}
	sort.Strings(names)
	from := ""
	if len(names) > 0 {
		from = " — ingested from " + strings.Join(names, ", ")
	}
	return true, fmt.Sprintf("the %d test(s) the change can break hold passing evidence at the staged tree%s; the evidence gates still guard the commit", len(tests), from)
}

// stagedContent is a file as the index holds it, or as the tree does when the index does not.
func stagedContent(absRoot, rel string) ([]byte, bool) {
	if out, err := exec.Command("git", "-C", absRoot, "show", ":"+rel).Output(); err == nil {
		return out, true
	}
	b, err := os.ReadFile(filepath.Join(absRoot, filepath.FromSlash(rel)))
	return b, err == nil
}
