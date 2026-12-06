// @anchors
//   code: BJTBA
//   ref: BRJSS

package ops

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

func sampleFlow() *config.BranchFlow {
	return &config.BranchFlow{
		Merges: map[string][]string{
			"production": {"develop", "hotfix/*"},
			"develop":    {"production", "re:feat/.+"},
		},
		Protected: []string{"production"},
		Transitions: []config.BranchTransition{
			{From: "develop", To: "production", Label: "promotion"},
			{From: "production", To: "develop", Label: "back-merge"},
		},
	}
}

var jsonNow = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

func TestBranchFlowReport_Flow(t *testing.T) {
	t.Run("BRJSS-B01: The flow's report holds the flow as declared", func(t *testing.T) {})
	r := branchFlowReport(sampleFlow(), nil, "", jsonNow)
	if r.Protocol != "anchors.branchflow/v1" || r.GeneratedAt != "2026-12-04T00:00:00Z" || !r.Declared || r.Fetched {
		t.Errorf("the envelope: %+v", r)
	}
	if len(r.Merges) != 2 || r.Merges[0].Base.Pattern != "develop" || r.Merges[0].Heads[1] != (BranchPattern{"re:feat/.+", "re"}) || r.Merges[1].Heads[1].Kind != "glob" {
		t.Errorf("the merges, by base, each pattern with its kind: %+v", r.Merges)
	}
	if len(r.Protected) != 1 || len(r.Transitions) != 2 || r.Transitions[0].Label != "promotion" || r.Transitions[1].From.Pattern != "production" {
		t.Errorf("protected and the transitions in order: %+v %+v", r.Protected, r.Transitions)
	}
}

func TestBranchFlowReport_Branches(t *testing.T) {
	t.Run("BRJSS-B02: Each known branch is placed in the flow", func(t *testing.T) {})
	known := map[string]*knownBranch{
		"hotfix/login": {local: true},
		"production":   {local: true, remotes: []string{"origin"}},
		"main":         {remotes: []string{"origin"}},
	}
	r := branchFlowReport(sampleFlow(), known, "main", jsonNow)
	if len(r.Branches) != 3 || r.Branches[0].Name != "hotfix/login" || r.DefaultBranch != "main" {
		t.Fatalf("the branches by name: %+v", r.Branches)
	}
	hf, main, prod := r.Branches[0], r.Branches[1], r.Branches[2]
	if !hf.Local || hf.AsBase != "" || strings.Join(hf.AsHead, ",") != "production" || strings.Join(hf.MergesInto, ",") != "production" || hf.Protected {
		t.Errorf("the hotfix: %+v", hf)
	}
	if !main.Default || main.Local || main.Remotes[0] != "origin" || len(main.MergesInto) != 0 {
		t.Errorf("the default branch, only on origin: %+v", main)
	}
	if prod.AsBase != "production" || strings.Join(prod.AcceptsHeads, ",") != "develop,hotfix/*" || !prod.Protected || prod.ProtectedBy[0] != "production" || strings.Join(prod.MergesInto, ",") != "develop" {
		t.Errorf("production: %+v", prod)
	}
	none := branchFlowReport(nil, known, "main", jsonNow)
	if none.Declared || len(none.Merges) != 0 || none.Branches[2].AsBase != "" || len(none.Branches[2].MergesInto) != 0 {
		t.Errorf("with no flow, nothing is placed: %+v", none)
	}
}

func TestBranchCheckReport(t *testing.T) {
	t.Run("BRJSS-B03: A pair's verdict names the rule and the label", func(t *testing.T) {})
	f := sampleFlow()
	back := branchCheckReport(f, "production", "develop", jsonNow)
	if back.Protocol != "anchors.branchcheck/v1" || !back.Allowed || back.Rule != "entry" || back.Entry != "develop" || back.Label != "back-merge" {
		t.Errorf("an allowed back-merge: %+v", back)
	}
	refused := branchCheckReport(f, "feat/x", "production", jsonNow)
	if refused.Allowed || strings.Join(refused.AcceptedHeads, ",") != "develop,hotfix/*" || refused.Label != "" {
		t.Errorf("a refused pair names the heads its base takes: %+v", refused)
	}
	f.Protected = append(f.Protected, "release")
	if p := branchCheckReport(f, "x", "release", jsonNow); p.Allowed || p.Rule != "protected" {
		t.Errorf("a protected base no entry rules: %+v", p)
	}
	if u := branchCheckReport(nil, "x", "y", jsonNow); !u.Allowed || u.Rule != "unguarded" || u.AcceptedHeads == nil {
		t.Errorf("no flow guards nothing: %+v", u)
	}
}

func TestBranchCheckJSONCommand(t *testing.T) {
	t.Run("BRJSS-B04: branch check --json answers a refused pair with exit 0", func(t *testing.T) {})
	root := t.TempDir()
	yaml := "branch_flow:\n  merges:\n    production: [develop]\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_HEAD_REF", "")
	t.Setenv("GITHUB_BASE_REF", "")
	run := func(args ...string) (string, error) {
		cmd := newBranchCheckCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(append([]string{"--root", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("--head", "feat/x", "--base", "production", "--json")
	if err != nil {
		t.Fatalf("a refused pair is a verdict, not an error: %v", err)
	}
	var r BranchCheckReport
	if json.Unmarshal([]byte(out), &r) != nil || r.Allowed || r.Entry != "production" {
		t.Errorf("the verdict on stdout: %s", out)
	}
	if _, err := run("--push", "--json"); err == nil {
		t.Error("--json with --push must be refused")
	}
	if _, err := run("--head", "x", "--json"); err == nil {
		t.Error("--json with a side missing must be refused")
	}
	if txt := branchFlowText(branchFlowReport(nil, nil, "", jsonNow)); !strings.Contains(txt, "nothing is guarded") {
		t.Errorf("the text names an absent flow: %s", txt)
	}
}

func TestBranchFlowCommand(t *testing.T) {
	t.Run("BRJSS-B02: Each known branch is placed in the flow", func(t *testing.T) {})
	root := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "i")
	git("branch", "hotfix/login")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	yaml := "branch_flow:\n  merges:\n    main: [\"hotfix/*\"]\n  protected: [main]\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		cmd := newBranchFlowCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"--root", root}, args...))
		if err := cmd.Execute(); err != nil {
			t.Fatalf("branch flow %v: %v", args, err)
		}
		return out.String()
	}
	var r BranchFlowReport
	if err := json.Unmarshal([]byte(run("--json")), &r); err != nil {
		t.Fatal(err)
	}
	if r.DefaultBranch != "main" || len(r.Branches) != 2 || r.Branches[1].Name != "main" || !r.Branches[1].Local ||
		r.Branches[1].Remotes[0] != "origin" || !r.Branches[1].Default || !r.Branches[1].Protected {
		t.Errorf("the branches the copy knows, origin/HEAD left out: %+v", r)
	}
	if txt := run(); !strings.Contains(txt, "main ← hotfix/*") || !strings.Contains(txt, "hotfix/login → main") || !strings.Contains(txt, "main (default) (protected)") {
		t.Errorf("the text: %s", txt)
	}
}

func TestBranchFlowCommand_propagation(t *testing.T) {
	t.Run("BRJSS-B05: The flow's contract carries what each propagation still lacks", func(t *testing.T) {
		root, _ := propagationRepo(t)
		yaml := "version: 8\nbranch_flow:\n  propagate:\n    production: [review]\n"
		if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := newBranchFlowCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"--root", root, "--json"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		var r BranchFlowReport
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if len(r.Propagation) != 1 || r.Propagation[0].From != "production" || r.Propagation[0].To != "review" || r.Propagation[0].Missing != 3 {
			t.Errorf("%+v", r.Propagation)
		}
	})
}
