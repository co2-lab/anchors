// @anchors
//   code: FLTSG
//   ref: FLMVE

package flowmove

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/cistatus"
	"github.com/co2-lab/anchors/internal/config"
)

func req(t *testing.T, f config.Flow, column, to string) Request {
	t.Helper()
	return Request{Root: t.TempDir(), Flow: f, Card: &cardstate.Card{ID: "c1", Flow: f.ID, Column: column},
		State: &cardstate.File{}, To: to, Actor: Actor{ID: "agent-a", Kind: "agent"}, Branch: "feat/x", Head: "abc"}
}

func only(t config.FlowTransition) config.Flow {
	return config.Flow{ID: "f", Name: "F", Columns: []config.FlowColumn{
		{ID: "a", Name: "A", Category: "todo", Initial: true},
		{ID: "b", Name: "B", Category: "doing"},
		{ID: "z", Name: "Z", Category: "done", Final: true, Resolution: "done"}}, Moves: []config.FlowTransition{t}}
}

func TestResolve(t *testing.T) {
	t.Run("FLMVE-B01: The move is named by its id or its column", func(t *testing.T) {})
	f := config.DefaultFlow()
	if m, err := Resolve(f, "in-review", "approve"); err != nil || m.To != "ready-to-test" {
		t.Errorf("by id: %v %+v", err, m)
	}
	if m, err := Resolve(f, "in-review", "ready-to-test"); err != nil || m.ID != "approve" {
		t.Errorf("by column: %v %+v", err, m)
	}
	if _, err := Resolve(f, "in-review", "done"); err == nil || !strings.Contains(err.Error(), "approve (→ ready-to-test)") {
		t.Errorf("refused listing the moves: %v", err)
	}
}

func TestCheck_needsUser(t *testing.T) {
	t.Run("FLMVE-B02: A card waiting for a person does not move", func(t *testing.T) {})
	r := req(t, config.DefaultFlow(), "to-do", "in-progress")
	r.Card.Flag = &cardstate.Flag{Reason: "needs-user"}
	if _, unmet, _ := Check(r); len(unmet) != 1 || !strings.Contains(unmet[0].Why, "anchors answer") {
		t.Errorf("answer first: %+v", unmet)
	}
}

func TestCheck_who(t *testing.T) {
	t.Run("FLMVE-B03: Who may move, and a review by whoever implemented", func(t *testing.T) {})
	f := only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z", Who: []string{"human"}})
	if _, unmet, _ := Check(req(t, f, "a", "z")); len(unmet) != 1 || unmet[0].Requirement != "who" {
		t.Errorf("an agent may not: %+v", unmet)
	}
	d := config.DefaultFlow()
	r := req(t, d, "ready-to-review", "in-review")
	r.Card.Implementer = "agent-a"
	_, unmet, _ := Check(r)
	if len(unmet) == 0 || !strings.Contains(unmet[0].Why, "implemented") {
		t.Errorf("the implementer may not review: %+v", unmet)
	}
	r.Actor.ID = "agent-b"
	if _, unmet, _ := Check(r); len(unmet) != 0 {
		t.Errorf("another reviews: %+v", unmet)
	}
}

func TestCheck_wipAndBranches(t *testing.T) {
	t.Run("FLMVE-B04: WIP and branches", func(t *testing.T) {})
	f := only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "b"})
	f.Columns[1].WIP, f.Columns[1].Branch = 1, "feat/{card}-*"
	f.Branches = &config.FlowBranches{Only: []string{"hotfix/*"}}
	r := req(t, f, "a", "b")
	r.State.Ensure("other", "f", "b", t0())
	_, unmet, _ := Check(r)
	got := map[string]bool{}
	for _, u := range unmet {
		got[u.Requirement] = true
	}
	if !got["wip"] || !got["branch"] || !got["branches.only"] {
		t.Errorf("the limit and both branches: %+v", unmet)
	}
	r.Branch, r.State = "feat/c1-fix", &cardstate.File{}
	f.Branches = &config.FlowBranches{Never: []string{"main"}}
	r.Flow = f
	if _, unmet, _ := Check(r); len(unmet) != 0 {
		t.Errorf("the card's branch is allowed: %+v", unmet)
	}
}

func TestCheck_commentAndBranch(t *testing.T) {
	t.Run("FLMVE-B05: A comment and a branch requirement", func(t *testing.T) {})
	f := only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z",
		Requires: []config.FlowRequirement{{Check: "comment"}, {Branch: "release/*"}}})
	r := req(t, f, "a", "z")
	r.Branch = "main"
	if _, unmet, _ := Check(r); len(unmet) != 2 {
		t.Errorf("both refused: %+v", unmet)
	}
	r.Branch, r.Comment = "release/1.2", "ready"
	if _, unmet, _ := Check(r); len(unmet) != 0 {
		t.Errorf("both hold: %+v", unmet)
	}
}

func keepCheck(t *testing.T, root, commit string, passed bool, findings ...map[string]string) {
	t.Helper()
	v := map[string]any{"commit": commit, "passed": passed, "findings": findings}
	b, _ := json.Marshal(v)
	var any map[string]any
	_ = json.Unmarshal(b, &any)
	if err := checklog.WriteLast(root, true, any); err != nil {
		t.Fatal(err)
	}
}

func TestCheck_gateClean(t *testing.T) {
	t.Run("FLMVE-B06: A gate clean up to a level, from the last check of this commit", func(t *testing.T) {})
	gate := func(g, clean, scope string) config.Flow {
		return only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z",
			Requires: []config.FlowRequirement{{Gate: g, Clean: clean, Scope: scope}}})
	}
	r := req(t, gate("vr-*", "fail", "card"), "a", "z")
	r.Targets = []string{"src/A.tsx"}
	keepCheck(t, r.Root, "abc", false,
		map[string]string{"Gate": "vr-states-covered", "Target": "src/A.tsx", "Verdict": "diverge"},
		map[string]string{"Gate": "unit-complete", "Target": "src/B.go", "Verdict": "fail"})
	if _, unmet, _ := Check(r); len(unmet) != 0 {
		t.Errorf("clean to fail holds: %+v", unmet)
	}
	r.Flow = gate("vr-*", "diverge", "card")
	if _, unmet, _ := Check(r); len(unmet) != 1 {
		t.Errorf("clean to diverge does not: %+v", unmet)
	}
	r.Flow = gate("*", "fail", "project")
	if _, unmet, _ := Check(r); len(unmet) != 1 {
		t.Errorf("the project clean to fail does not: %+v", unmet)
	}
	r.Flow, r.Head = gate("vr-*", "fail", "card"), "other"
	if _, unmet, _ := Check(r); len(unmet) != 1 || !strings.Contains(unmet[0].Why, "never authorizes") {
		t.Errorf("a check of another commit holds nothing: %+v", unmet)
	}
	r.Head = "abc"
	r.Flow = only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z",
		Requires: []config.FlowRequirement{{Check: "blocking-gates-pass"}}})
	if _, unmet, _ := Check(r); len(unmet) != 1 {
		t.Errorf("a failed check does not pass the blocking gates: %+v", unmet)
	}
}

func TestCheck_pr(t *testing.T) {
	t.Run("FLMVE-B07: The pull request checks read the branch's pull request", func(t *testing.T) {})
	old := PRInfo
	t.Cleanup(func() { PRInfo = old })
	PRInfo = func(root, branch string) (PR, error) { return PR{Open: true}, nil }
	f := only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z",
		Requires: []config.FlowRequirement{{Check: "pr-open"}, {Check: "pr-approved"}}})
	if _, unmet, _ := Check(req(t, f, "a", "z")); len(unmet) != 1 || unmet[0].Requirement != "pr-approved" {
		t.Errorf("open holds, approved does not: %+v", unmet)
	}
}

func TestCheck_unmeasurable(t *testing.T) {
	t.Run("FLMVE-E01: A requirement nobody could measure does not hold", func(t *testing.T) {})
	old := PRInfo
	t.Cleanup(func() { PRInfo = old })
	PRInfo = func(root, branch string) (PR, error) { return PR{}, errors.New("no pull request of \"feat/x\"") }
	f := only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z",
		Requires: []config.FlowRequirement{{Gate: "x"}, {Check: "pr-open"}}})
	_, unmet, _ := Check(req(t, f, "a", "z"))
	if len(unmet) != 2 || !strings.Contains(unmet[0].Why, "run `anchors check`") || !strings.Contains(unmet[1].Why, "no pull request") {
		t.Errorf("both say how to measure: %+v", unmet)
	}
}

func t0() (z time.Time) { return time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC) }

func TestCheck_ciFirst(t *testing.T) {
	t.Run("FLMVE-B08: The CI's result of the commit comes first", func(t *testing.T) {})
	old := CIStatuses
	t.Cleanup(func() { CIStatuses = old })
	f := only(config.FlowTransition{ID: "m", Name: "M", From: config.FlowFrom{"a"}, To: "z",
		Requires: []config.FlowRequirement{{Gate: "vr-*", Clean: "diverge", Scope: "card"}}})
	r := req(t, f, "a", "z")
	r.Cfg = &config.Config{}
	keepCheck(t, r.Root, "abc", true)
	CIStatuses = func(*config.Config, string, string) ([]cistatus.Status, error) {
		return []cistatus.Status{{Context: "anchors/vr-states-covered", State: "success", Description: "informs · pass 3 · fail 0 · diverge 1 · pending 0 · judge 0"}}, nil
	}
	if _, unmet, _ := Check(r); len(unmet) != 1 || !strings.Contains(unmet[0].Why, "gate as a whole") {
		t.Errorf("the CI's divergence refuses: %+v", unmet)
	}
	CIStatuses = func(*config.Config, string, string) ([]cistatus.Status, error) { return nil, nil }
	if _, unmet, _ := Check(r); len(unmet) != 0 {
		t.Errorf("with no CI status the local clean check decides: %+v", unmet)
	}
}
