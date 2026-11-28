// @anchors
//   code: BOTBR
//   ref: BROVB

package config

import (
	"strings"
	"testing"
)

const overridden = `layers:
  code: { kind: code, pattern: "*.go" }
branch_flow:
  merges:
    develop: ["feat/*"]
  protected: [production]
push_review:
  required: true
  require_gates: true
gates:
  - name: secrets
    on: [code]
    run: "true"
    blocking: true
  - name: line-coverage
    check: line-coverage
    on: [code]
    blocking: true
    severity: { divergence: block, pending: block }
  - name: slow
    on: [code]
    run: "true"
    blocking: true
branch_overrides:
  "feat/*":
    push_review: { require_gates: false }
    only_gates: [secrets, line-coverage]
    gates:
      line-coverage: { blocking: false, min_coverage: 40 }
`

func TestBranchOverrides_apply(t *testing.T) {
	t.Run("BROVB-B01: A branch a pattern matches runs only the gates it names, with the fields it gives, and the push asks what it says", func(t *testing.T) {
		c, err := loadRaw(t, overridden)
		if err != nil {
			t.Fatal(err)
		}
		declared := c.Gates[1]
		ov, err := c.ApplyBranch("feat/agent-1")
		if err != nil || ov == nil || ov.Pattern != "feat/*" || ov.Ran != 2 || ov.Of != 3 {
			t.Fatalf("%+v %v", ov, err)
		}
		if len(c.Gates) != 2 || c.Gates[0].Name != "secrets" || c.Gates[1].IsBlocking() || c.Gates[1].MinCoverage != 40 || c.Gates[1].Check != "line-coverage" {
			t.Errorf("the gates the override leaves, as it says: %+v", c.Gates)
		}
		if c.PushReview.RequireGates || !c.PushReview.Required {
			t.Errorf("the push's demands it replaces, and only those: %+v", c.PushReview)
		}
		if !declared.IsBlocking() || declared.Severity == nil || declared.Severity.Pending != "block" {
			t.Errorf("the declared gate is left as it was: %+v", declared)
		}
	})
	t.Run("BROVB-B02: A branch no pattern matches, or no branch known, runs as the project declares", func(t *testing.T) {
		for _, b := range []string{"develop", ""} {
			c, _ := loadRaw(t, overridden)
			if ov, err := c.ApplyBranch(b); ov != nil || err != nil || len(c.Gates) != 3 || !c.PushReview.RequireGates {
				t.Errorf("%q: %+v %v", b, ov, err)
			}
		}
	})
}

func TestBranchOverrides_refusals(t *testing.T) {
	t.Run("BROVB-E01: An override of a protected branch, of a gate not declared, or with a field the gate or push_review lacks refuses the configuration", func(t *testing.T) {
		for _, c := range []struct{ from, to, says string }{
			{`  "feat/*":`, `  "prod*":`, "production is protected"},
			{`[secrets, line-coverage]`, `[secrets, nope]`, "nope is no gate"},
			{`{ blocking: false, min_coverage: 40 }`, `{ blockng: false }`, "blockng"},
			{`{ blocking: false, min_coverage: 40 }`, `{ name: other }`, "is not overridden"},
			{`{ require_gates: false }`, `{ retention: soon }`, "retention"},
		} {
			if _, err := loadRaw(t, strings.Replace(overridden, c.from, c.to, 1)); err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("%s: %v, want %q", c.to, err, c.says)
			}
		}
	})
	t.Run("BROVB-E02: A branch two patterns match is refused naming both", func(t *testing.T) {
		c, err := loadRaw(t, overridden+"  \"feat/agent-*\":\n    only_gates: [secrets]\n")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.ApplyBranch("feat/agent-1"); err == nil || !strings.Contains(err.Error(), "feat/* and feat/agent-*") {
			t.Errorf("%v", err)
		}
	})
}
