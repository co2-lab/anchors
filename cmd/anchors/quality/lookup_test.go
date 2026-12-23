// @anchors
//   code: LATSL
//   ref: LKSPL

package quality

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/mapx"
)

func lookupProject(t *testing.T) string {
	t.Helper()
	files := map[string]string{
		"src/login.spec.md": "# Login\n\n## Effects\n\n| Code | Effect |\n| --- | --- |\n| `LOGIN-B01` | checks |\n| `LOGIN-B02` | locks |\n",
		"src/login.feature": "@LOGIN\nFeature: x\n\n  @LOGIN-B01\n  Scenario: a\n",
		"src/login_test.go": "package src\n\nfunc TestLogin(t *testing.T) {\n\tt.Run(\"LOGIN-B01: checks\", func(t *testing.T) {})\n\tCheck(\"pw\")\n}\n",
		"src/login.go":      "package src\n\nfunc Check(pw string) bool { return pw != \"\" }\n",
		"src/other.go":      "package src\n\n// LOGIN-B01 LOGIN-B01\n// LOGIN-B01\nvar _ = Check\n",
	}
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/login.spec.md", Kind: mapx.KindSpec, Code: "LOGIN", Signal: &mapx.TestSignal{ProvenCodes: []string{"LOGIN-B01"}, ProvenBySuite: map[string][]string{"junit.xml": {"LOGIN-B01"}}, RanAt: "2026-12-23T10:00:00Z"}},
		{ID: "src/login.feature", Kind: mapx.KindFeature, Code: "LOGIN"},
		{ID: "src/login_test.go", Kind: mapx.KindTest, Code: "LOGIN"},
		{ID: "src/login.go", Kind: mapx.KindCode, Code: "LOGIN"},
		{ID: "src/other.go", Kind: mapx.KindCode, Code: "OTHER"},
	}}
	dir := qProject(t, suiteLayers+"dialect:\n  definition: (?m)^func\\s+(\\w+)\n", files, g)
	last := LastCheck{CheckedAt: "2026-12-23T11:00:00Z"}
	last.Findings = []CheckFinding{{Gate: "code-conforms", Target: "src/login.go", Verdict: "fail", Blocks: true, Detail: "the header\nmore"}}
	b, _ := json.Marshal(last)
	p := checklog.LastPath(dir, false)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestWhere(t *testing.T) {
	t.Run("LKSPL-B01: where answers a rule and a unit", func(t *testing.T) {})
	t.Run("LKSPL-B02: A unit is printed in short", func(t *testing.T) {})
	dir := lookupProject(t)
	out, err := runQ(t, newWhereCmd(), "LOGIN-B01", "--root", dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"LOGIN-B01 — proven by junit.xml · 2026-12-23T10:00:00Z", "spec      src/login.spec.md:7", "scenario  src/login.feature:4", "test      src/login_test.go:4", "cited outside the unit (2):"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	out, _ = runQ(t, newWhereCmd(), "LOGIN-B02", "--root", dir)
	if !strings.Contains(out, "scenario  — none carries @LOGIN-B02") || !strings.Contains(out, "test      — none of the unit's tests names it") {
		t.Errorf("a rule with no scenario nor test says so:\n%s", out)
	}
	out, _ = runQ(t, newWhereCmd(), "src/login.go", "--root", dir)
	for _, want := range []string{"unit LOGIN", "  spec     src/login.spec.md", "rules (2): 1 proven, 1 unproven", "  LOGIN-B02 — unproven", "1 open on its files", "BLOCKS code-conforms @ src/login.go — the header"} {
		if !strings.Contains(out, want) {
			t.Errorf("unit missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "more") {
		t.Errorf("a finding's detail is its first line:\n%s", out)
	}
	out, _ = runQ(t, newWhereCmd(), "LOGIN", "--root", dir, "--json")
	var ans whereAnswer
	if json.Unmarshal([]byte(out), &ans) != nil || ans.Protocol != "anchors.where/v1" || ans.Kind != "unit" || ans.Unit == nil || len(ans.Unit.Rules) != 2 {
		t.Errorf("anchors.where/v1:\n%s", out)
	}
}

func TestWhere_limitAndRefusals(t *testing.T) {
	t.Run("LKSPL-B05: A long list stops at the limit", func(t *testing.T) {})
	t.Run("LKSPL-E01: A stranger is refused with the way out", func(t *testing.T) {})
	t.Run("LKSPL-E02: No map, no answer", func(t *testing.T) {})
	dir := lookupProject(t)
	out, _ := runQ(t, newWhereCmd(), "LOGIN-B01", "--root", dir, "--limit", "1")
	if !strings.Contains(out, "… 1 more (--limit 0 lists them, --json gives all)") {
		t.Errorf("the list stops at the limit:\n%s", out)
	}
	if _, err := runQ(t, newWhereCmd(), "Nope", "--root", dir); err == nil || !strings.Contains(err.Error(), "anchors refs Nope") {
		t.Errorf("where points at refs: %v", err)
	}
	if _, err := runQ(t, newUnitCmd(), "show", "nope.go", "--root", dir); err == nil || !strings.Contains(err.Error(), "anchors map build") {
		t.Errorf("unit show points at map build: %v", err)
	}
	if _, err := runQ(t, newWhereCmd(), "LOGIN", "--root", t.TempDir()); err == nil || !strings.Contains(err.Error(), "anchors map build") {
		t.Errorf("no map: %v", err)
	}
}

func TestRefs(t *testing.T) {
	t.Run("LKSPL-B03: refs prints definitions and uses with context", func(t *testing.T) {})
	dir := lookupProject(t)
	out, err := runQ(t, newRefsCmd(), "Check", "--root", dir, "--context", "1")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"defined (1):\n  src/login.go:3 [LOGIN]", "used (2):", "src/login_test.go:5 [LOGIN LOGIN-B01]", "        5> \tCheck(\"pw\")", "        4  \tt.Run(", "tests of the units that use it:", "LOGIN  src/login_test.go"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	out, _ = runQ(t, newRefsCmd(), "LOGIN-B02", "--root", dir)
	if !strings.Contains(out, "LOGIN-B02 — unproven") {
		t.Errorf("a code is answered as where:\n%s", out)
	}
}

func TestUnitShow(t *testing.T) {
	t.Run("LKSPL-B04: unit show answers in JSON", func(t *testing.T) {})
	dir := lookupProject(t)
	out, err := runQ(t, newUnitCmd(), "show", "src/login_test.go", "--root", dir)
	if err != nil || !strings.Contains(out, "  LOGIN-B01    proven    spec:7 scenario:4 test:4") || !strings.Contains(out, "  LOGIN-B02    unproven  spec:8 scenario:— test:—") {
		t.Errorf("a line per rule: %v\n%s", err, out)
	}
	out, _ = runQ(t, newUnitCmd(), "show", "LOGIN", "--root", dir, "--json")
	if !strings.Contains(out, `"protocol": "anchors.unit/v1"`) || !strings.Contains(out, `"code": "LOGIN"`) {
		t.Errorf("anchors.unit/v1:\n%s", out)
	}
}
