// @anchors
//   code: LKTSL
//   ref: LKPOU

package lookup

import (
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
)

const spec = "# Login\n\n## Effects\n\n| Code | Effect |\n| --- | --- |\n| `LOGIN-B01` | checks the password |\n| `LOGIN-B02` | locks after three |\n| `LOGIN-B03` | frozen one |\n| `LOGIN-B04` | never proven |\n"

func project() (Inputs, map[string]string) {
	files := map[string]string{
		"src/login.spec.md": spec,
		"src/login.feature": "@LOGIN\nFeature: Login\n\n  @LOGIN-B01\n  Scenario: a\n\n  @LOGIN-B02\n  Scenario: b\n",
		"src/login_test.go": "package src\n\nfunc TestLogin(t *testing.T) {\n\tt.Run(\"LOGIN-B01: checks\", func(t *testing.T) {})\n\tCheck(\"pw\")\n}\n",
		"src/login.go":      "package src\n\n// Check is used by nobody in comments: Check\nfunc Check(pw string) bool { return pw != \"\" }\n",
		"src/other.go":      "package src\n\n// see LOGIN-B01 and LOGIN-B010\nvar _ = Check\n",
	}
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "src/login.spec.md", Kind: mapx.KindSpec, Code: "LOGIN", FileCode: "LOGIN",
			FrozenRules: map[string]string{"LOGIN-B03": "x"},
			Signal: &mapx.TestSignal{ProvenCodes: []string{"LOGIN-B01", "LOGIN-B02"}, StaleCodes: []string{"LOGIN-B02"},
				ProvenBySuite: map[string][]string{"junit.xml": {"LOGIN-B01"}}, RanAt: "2026-12-23T10:00:00Z"}},
		{ID: "src/login.feature", Kind: mapx.KindFeature, Code: "LOGIN", FileCode: "LGNFT"},
		{ID: "src/login_test.go", Kind: mapx.KindTest, Code: "LOGIN", FileCode: "LGNTS"},
		{ID: "src/login.go", Kind: mapx.KindCode, Code: "LOGIN", FileCode: "LGNCD"},
		{ID: "src/other.go", Kind: mapx.KindCode, Code: "OTHER"},
		{ID: "src/gone.go", Kind: mapx.KindCode, Code: "OTHER"},
	}}
	in := Inputs{Graph: g, ReadFile: func(rel string) (string, bool) { s, ok := files[rel]; return s, ok }}
	return in, files
}

func TestResolve(t *testing.T) {
	t.Run("LKPOU-B01: An argument resolves to a file, a rule, a unit or nothing", func(t *testing.T) {})
	in, _ := project()
	for arg, want := range map[string][2]string{
		"src/login.go": {KindFile, "LOGIN"}, "LOGIN-B02": {KindRule, "LOGIN"}, "login": {KindUnit, "LOGIN"},
		"LGNTS": {KindUnit, "LOGIN"}, "NOPE": {KindNone, ""}, "ZZZZZ-B01": {KindNone, ""},
	} {
		if k, u := Resolve(in.Graph, arg); k != want[0] || u != want[1] {
			t.Errorf("%s: %s %s, want %v", arg, k, u, want)
		}
	}
	if k, _ := Resolve(nil, "x"); k != KindNone {
		t.Error("no map, nothing")
	}
}

func TestUnitOf(t *testing.T) {
	t.Run("LKPOU-B02: A unit holds its pieces, rules, citers and open findings", func(t *testing.T) {})
	t.Run("LKPOU-B04: A rule's proof says how it stands", func(t *testing.T) {})
	in, _ := project()
	in.Findings = []Finding{{Gate: "g1", Target: "src/login.go", Verdict: "fail", Blocks: true}, {Gate: "g2", Target: "src/login.go", Verdict: "pass"},
		{Gate: "g3", Target: "src/login.go", Verdict: "skip"}, {Gate: "g4", Target: "src/other.go", Verdict: "fail"}}
	u := UnitOf(in, "LOGIN")
	var kinds []string
	for _, p := range u.Pieces {
		kinds = append(kinds, p.Kind)
	}
	if strings.Join(kinds, ",") != "spec,feature,test,code" {
		t.Errorf("pieces in order: %v", kinds)
	}
	states := map[string]string{}
	for _, r := range u.Rules {
		states[r.Code] = r.Proof.State
	}
	if states["LOGIN-B01"] != "proven" || states["LOGIN-B02"] != "stale" || states["LOGIN-B03"] != "frozen" || states["LOGIN-B04"] != "unproven" || len(u.Rules) != 4 {
		t.Errorf("proof states: %v", states)
	}
	if r := u.Rules[0]; strings.Join(r.Proof.Suites, ",") != "junit.xml" || r.Proof.At != "2026-12-23T10:00:00Z" {
		t.Errorf("suites and when: %+v", r.Proof)
	}
	if len(u.CitedBy) != 1 || u.CitedBy[0].File != "src/other.go" || u.CitedBy[0].Unit != "OTHER" {
		t.Errorf("the citer outside the unit: %+v", u.CitedBy)
	}
	if len(u.Findings) != 1 || u.Findings[0].Gate != "g1" {
		t.Errorf("only the open findings on its files: %+v", u.Findings)
	}
}

func TestRuleOf(t *testing.T) {
	t.Run("LKPOU-B03: A rule's places are its spec line, tagged scenarios and tests", func(t *testing.T) {})
	t.Run("LKPOU-B05: A rule is answered with its citers", func(t *testing.T) {})
	in, _ := project()
	r, cited := RuleOf(in, "login-b01")
	if r.Spec == nil || r.Spec.File != "src/login.spec.md" || r.Spec.Line != 7 {
		t.Errorf("spec line: %+v", r.Spec)
	}
	if len(r.Scenarios) != 1 || r.Scenarios[0].Line != 4 || len(r.Tests) != 1 || r.Tests[0].Line != 4 {
		t.Errorf("scenario and test: %+v %+v", r.Scenarios, r.Tests)
	}
	if len(cited) != 1 || cited[0].Line != 3 {
		t.Errorf("citers: %+v", cited)
	}
	in.Graph.Nodes = in.Graph.Nodes[1:]
	if r, _ := RuleOf(in, "LOGIN-B01"); r.Proof.State != "unproven" || len(r.Tests) != 1 {
		t.Errorf("no spec: places, no proof: %+v", r)
	}
}

func TestCitations_wholeWord(t *testing.T) {
	t.Run("LKPOU-B06: A citation is a whole word", func(t *testing.T) {})
	t.Run("LKPOU-E01: An unreadable file is left out", func(t *testing.T) {})
	in, files := project()
	files["src/x.md"] = "LOGIN-B010 only\n"
	in.Graph.Nodes = append(in.Graph.Nodes, mapx.Node{ID: "src/x.md", Kind: mapx.KindDoc}, mapx.Node{ID: "ext", External: true})
	files["ext"] = "LOGIN-B01"
	got := Citations(in, "LOGIN-B01", nil)
	var at []string
	for _, p := range got {
		at = append(at, p.File)
	}
	if strings.Contains(strings.Join(at, ","), "src/x.md") || strings.Contains(strings.Join(at, ","), "ext") || len(got) != 4 {
		t.Errorf("whole word, external skipped, the gone file left out: %v", at)
	}
}

func TestRefsOf(t *testing.T) {
	t.Run("LKPOU-B07: A name is defined once and used elsewhere, outside comments", func(t *testing.T) {})
	in, _ := project()
	r := RefsOf(in, "Check", 1)
	if !r.NoDefinition || len(r.Definitions) != 0 {
		t.Errorf("no definition pattern: all uses, said: %+v", r)
	}
	cfg := &config.Config{Dialect: &config.Dialect{
		Definition: `(?m)^(?:func\s+\(\s*(?:\w+\s+)?\*?(?P<owner>\w+)\)\s+(\w+)|func\s+(\w+))`,
		Comments:   []config.Comments{{Files: "**/*.go", Line: []string{"//"}, Strings: []string{`"`}}},
	}}
	in.Config = cfg
	r = RefsOf(in, "Check", 1)
	if r.NoDefinition || len(r.Definitions) != 1 || r.Definitions[0].File != "src/login.go" || r.Definitions[0].Line != 4 {
		t.Fatalf("the definition: %+v", r.Definitions)
	}
	var test *Hit
	for i, h := range r.Uses {
		if strings.Contains(h.Text, "//") {
			t.Errorf("a comment is no use: %+v", h)
		}
		if h.File == "src/login_test.go" {
			test = &r.Uses[i]
		}
	}
	if test == nil || test.Rule != "LOGIN-B01" || test.Source != "\tCheck(\"pw\")" || len(test.Before) != 1 || len(test.After) != 1 {
		t.Errorf("the test's use, with its rule, source and context: %+v", test)
	}
	if strings.Join(r.Tests["LOGIN"], ",") != "src/login_test.go" {
		t.Errorf("the tests of the units using it: %v", r.Tests)
	}
}

func TestRulesView(t *testing.T) {
	t.Run("LKPOU-B08: The rules and judge views give each rule alone, cut short or with its tests' bodies", func(t *testing.T) {})
	in, files := project()
	files["src/login.test.ts"] = "describe('login', () => {\n  it('LOGIN-B02: locks', () => {\n    expect(lock(3)).toBe(true)\n  })\n  it('other', () => {\n    expect(1).toBe(1)\n  })\n})\n"
	in.Graph.Nodes = append(in.Graph.Nodes, mapx.Node{ID: "src/login.test.ts", Kind: mapx.KindTest, Code: "LOGIN"})
	u := UnitOf(in, "LOGIN")
	u.Rules[0].Spec.Text = strings.Repeat("x", 300)
	rules, err := RulesView(in, u, ViewRules)
	if err != nil || len(rules) != 4 || rules[0].Proof != "proven" || len([]rune(rules[0].Spec.Text)) != briefSpecText+1 || rules[0].Tests[0].Body != "" {
		t.Fatalf("rules view: %v %+v", err, rules)
	}
	judge, _ := RulesView(in, u, ViewJudge)
	if judge[0].Proof != "" || len(judge[0].Spec.Text) != 300 {
		t.Errorf("the judge view keeps the rule whole, no proof: %+v", judge[0])
	}
	var goBody, tsBody string
	for _, r := range judge {
		for _, x := range r.Tests {
			switch x.File {
			case "src/login_test.go":
				goBody = x.Body
			case "src/login.test.ts":
				tsBody = x.Body
			}
		}
	}
	if goBody != "\tCheck(\"pw\")" {
		t.Errorf("a Go subtest's body is the lines below it, up to the closing brace: %q", goBody)
	}
	if tsBody != "    expect(lock(3)).toBe(true)\n  })" || strings.Contains(tsBody, "other") {
		t.Errorf("an it block's body ends at its closing bracket: %q", tsBody)
	}
	if _, err := RulesView(in, u, "nope"); err == nil {
		t.Error("an unknown view is refused")
	}
}

func TestUnitOf_reasons(t *testing.T) {
	t.Run("LKPOU-B09: A unit shows the reasons kept on its files, stale when the file changed since", func(t *testing.T) {})
	in, _ := project()
	for i := range in.Graph.Nodes {
		switch in.Graph.Nodes[i].ID {
		case "src/login.go":
			in.Graph.Nodes[i].Rev = "r2"
			in.Graph.Nodes[i].Reasons = []mapx.JudgmentReason{{Gate: "atomic", Verdict: "fail", Reason: "split it", Rev: "r1"}}
		case "src/other.go":
			in.Graph.Nodes[i].Reasons = []mapx.JudgmentReason{{Gate: "atomic", Verdict: "fail", Reason: "not ours"}}
		}
	}
	u := UnitOf(in, "LOGIN")
	if len(u.Reasons) != 1 || u.Reasons[0].File != "src/login.go" || u.Reasons[0].Reason != "split it" || !u.Reasons[0].Stale {
		t.Errorf("the unit's reasons, stale since the file changed: %+v", u.Reasons)
	}
}

func TestRulesOf(t *testing.T) {
	t.Run("LKPOU-B10: A unit's rules are read without who cites them", func(t *testing.T) {})
	in, _ := project()
	got, want := RulesOf(in, "LOGIN"), UnitOf(in, "LOGIN").Rules
	if len(got) == 0 || len(got) != len(want) {
		t.Fatalf("the rules: %+v want %+v", got, want)
	}
	for i := range got {
		if got[i].Code != want[i].Code || got[i].Proof.State != want[i].Proof.State || len(got[i].Tests) != len(want[i].Tests) {
			t.Errorf("rule %d: %+v want %+v", i, got[i], want[i])
		}
	}
	if RulesOf(in, "NOPEX") != nil {
		t.Error("no spec, no rules")
	}
}
