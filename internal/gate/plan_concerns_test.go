// @anchors
//   code: PCTPL
//   ref: PLCNP

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

func concernsCfg() *config.Config {
	return &config.Config{Concerns: []config.Concern{
		{Name: "security", Ask: "who may do what"},
		{Name: "performance"},
	}}
}

func concernPlan(id string) mapx.Node { return mapx.Node{ID: id, Kind: mapx.KindPlan} }

func TestPlanConcerns_failsTheSilentConcern(t *testing.T) {
	t.Run("PLCNP-B01: A declared concern the plan does not answer fails", func(t *testing.T) {})
	v, msg := checkPlanConcerns("# Plan\n\n@concern performance: seeded in api/List.spec.md\n", concernPlan("plans/a.md"), t.TempDir(), nil, concernsCfg())
	if v != Fail || !strings.Contains(msg, "security — who may do what") {
		t.Fatalf("a silent concern fails, naming it and its question: %v — %s", v, msg)
	}
	if strings.Contains(msg, "performance") && !strings.Contains(msg, "declared") {
		t.Errorf("the answered concern is not charged: %s", msg)
	}
}

func TestPlanConcerns_readsMarkedLines(t *testing.T) {
	t.Run("PLCNP-B02: An answer is a marked line, and a TODO answer is not one", func(t *testing.T) {})
	got := ConcernAnswers("- @concern security: `AUTH-B03`\n> @concern privacy: does not apply — no personal data\n**@concern performance: Limits of List**\n@concern cost: TODO — who pays\n")
	if got["security"] != "`AUTH-B03`" || !strings.HasPrefix(got["privacy"], "does not apply") || got["performance"] != "Limits of List" {
		t.Fatalf("each marked line is an answer: %#v", got)
	}
	cfg := &config.Config{Concerns: []config.Concern{{Name: "cost"}}}
	v, msg := checkPlanConcerns("@concern cost: TODO — who pays\n", concernPlan("plans/a.md"), "", nil, cfg)
	if v != Fail || !strings.Contains(msg, "cost — still TODO") {
		t.Errorf("a TODO answer is named as still TODO: %v — %s", v, msg)
	}
}

func TestPlanConcerns_passesWhenAllAnswered(t *testing.T) {
	t.Run("PLCNP-B03: A plan answering every declared concern passes", func(t *testing.T) {})
	v, msg := checkPlanConcerns("@concern security: features/auth/Login.spec.md\n@concern performance: does not apply — a batch run once a day\n", concernPlan("plans/a.md"), "", nil, concernsCfg())
	if v != Pass || !strings.Contains(msg, "2") {
		t.Fatalf("every concern answered passes, counting them: %v — %s", v, msg)
	}
}

func TestPlanConcerns_failsTheUndeclaredName(t *testing.T) {
	t.Run("PLCNP-B04: An answer naming an undeclared concern fails", func(t *testing.T) {})
	v, msg := checkPlanConcerns("@concern security: x\n@concern performance: y\n@concern secruity: z\n", concernPlan("plans/a.md"), "", nil, concernsCfg())
	if v != Fail || !strings.Contains(msg, "`@concern secruity`") || !strings.Contains(msg, "security, performance") {
		t.Fatalf("an undeclared name fails, naming the declared ones: %v — %s", v, msg)
	}
}

func TestPlanConcerns_skipsTheClosedPlan(t *testing.T) {
	t.Run("PLCNP-B05: A closed plan is not charged, a plan with no demand is", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "plans", "done.md"), []byte("# Done\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := progress.Update(root, "", func(f *progress.File) error {
		d, _ := f.AddDemand("Done", "plans/done.md")
		task, _ := f.AddTask(d, "all of it", 1, false)
		return f.Done(task, "agent:x", "2026-12-12", 0)
	})
	if err != nil {
		t.Fatal(err)
	}
	if v, msg := checkPlanConcerns("# Done\n", concernPlan("plans/done.md"), root, nil, concernsCfg()); v != Skip {
		t.Errorf("a closed plan is skipped: %v — %s", v, msg)
	}
	if v, msg := checkPlanConcerns("# New\n", concernPlan("plans/new.md"), root, nil, concernsCfg()); v != Fail {
		t.Errorf("a plan with no demand is open: %v — %s", v, msg)
	}
}

func TestPlanConcerns_skipsWithoutConcernsOrPlan(t *testing.T) {
	t.Run("PLCNP-B06: No declared concern, or no plan, is skipped", func(t *testing.T) {})
	if v, _ := checkPlanConcerns("# Plan\n", concernPlan("plans/a.md"), "", nil, &config.Config{}); v != Skip {
		t.Errorf("no declared concern skips: %v", v)
	}
	if v, _ := checkPlanConcerns("# Spec\n", mapx.Node{ID: "a.spec.md", Kind: mapx.KindSpec}, "", nil, concernsCfg()); v != Skip {
		t.Errorf("a spec is skipped: %v", v)
	}
}

func TestPlanConcerns_showsHowToAnswer(t *testing.T) {
	t.Run("PLCNP-B07: The failing message shows how to answer", func(t *testing.T) {})
	_, msg := checkPlanConcerns("# Plan\n", concernPlan("plans/a.md"), "", nil, concernsCfg())
	for _, want := range []string{"@concern <name>: <the spec, doctrine or risk that carries it>", "does not apply — <why>", "anchors guide plan"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the message lacks %q:\n%s", want, msg)
		}
	}
}
