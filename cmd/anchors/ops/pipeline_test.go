// @anchors
//   code: PPTSP
//   ref: PPLNI

package ops

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pipelineProject is a project with the branch flow and the stages of a review-then-production
// release, with hotfixes going straight to production.
func pipelineProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	yaml := `version: 8
branch_flow:
  merges:
    review: [develop, "hotfix/*"]
    production: [review, "hotfix/*"]
  protected: [review, production]
pipeline:
  stages:
    review-release:
      branches: [review]
      requires: [flow, { gates: ci }]
      verify: verify-review
    production-release:
      branches: [production]
      requires:
        - flow
        - any:
            - passed: review-release
            - from: "hotfix/*"
      verify: verify-prod
    lint:
      run: run-lint
      verify: verify-lint
`
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// forge stands in for GitHub and the commands: the pull requests of a commit, the statuses
// recorded, the gates' outcome and the commands run.
type forge struct {
	statuses map[string]string // sha|context → state
	gatesErr error
	ran      []string
	failing  map[string]bool
}

func fakeForge(t *testing.T, prs ...pullRequest) *forge {
	t.Helper()
	f := &forge{statuses: map[string]string{}, failing: map[string]bool{}}
	pulls(t, prs...)
	oldS, oldSet, oldG, oldR := statusOf, setStatus, runGates, runCommand
	statusOf = func(_, sha, ctx string) (string, error) { return f.statuses[sha+"|"+ctx], nil }
	setStatus = func(_, sha, ctx, state, _ string) error { f.statuses[sha+"|"+ctx] = state; return nil }
	runGates = func(string, string) error { return f.gatesErr }
	runCommand = func(_, script string) error {
		f.ran = append(f.ran, script)
		if f.failing[script] {
			return errors.New("exit status 1")
		}
		return nil
	}
	t.Cleanup(func() { statusOf, setStatus, runGates, runCommand = oldS, oldSet, oldG, oldR })
	return f
}

func runPipeline(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	cmd := newPipelineCmd()
	cmd.SetArgs(append(args, "--root", root))
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	var err error
	out := captureStdout(t, func() { err = cmd.Execute() })
	return out, err
}

func withHead(p pullRequest, sha string) pullRequest {
	p.Head.SHA = sha
	return p
}

func TestPipeline_aStageRunsOnItsBranchWhenItsRequirementsHold(t *testing.T) {
	t.Run("PPLNI-B01: can-run passes a stage on its branch when every requirement holds, naming each, and refuses it otherwise", func(t *testing.T) {})
	root := pipelineProject(t)
	f := fakeForge(t, pr(4, "develop", "review", "r1"))
	out, err := runPipeline(t, root, "can-run", "review-release", "--branch", "review", "--sha", "r1")
	if err != nil || !strings.Contains(out, "✓ flow: the merge of #4 from develop") || !strings.Contains(out, "✓ gates: ci: the ci gates pass") {
		t.Errorf("review-release may run on review: %v\n%s", err, out)
	}
	if _, err := runPipeline(t, root, "can-run", "review-release", "--branch", "production", "--sha", "r1"); err == nil || !strings.Contains(err.Error(), "runs on review") {
		t.Errorf("a stage does not run on another branch: %v", err)
	}
	f.gatesErr = errors.New("exit 1")
	if out, err := runPipeline(t, root, "can-run", "review-release", "--branch", "review", "--sha", "r1"); err == nil || !strings.Contains(out, "✗ gates: ci") {
		t.Errorf("failing gates refuse the stage: %v\n%s", err, out)
	}
	pulls(t, pr(5, "feat/x", "review", "r2"))
	f.gatesErr = nil
	if out, err := runPipeline(t, root, "can-run", "review-release", "--branch", "review", "--sha", "r2"); err == nil || !strings.Contains(out, "✗ flow") {
		t.Errorf("a sha that did not come by the flow refuses the stage: %v\n%s", err, out)
	}
}

func TestPipeline_productionTakesWhatPassedReview(t *testing.T) {
	t.Run("PPLNI-B02: passed: asks whether the head the sha was merged from passed that stage; from: whether it came from that head", func(t *testing.T) {})
	root := pipelineProject(t)
	f := fakeForge(t, withHead(pr(9, "review", "production", "p1"), "r1"))
	if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p1"); err == nil || !strings.Contains(out, "neither this commit nor the head of #9") {
		t.Errorf("a review head that did not pass review refuses production: %v\n%s", err, out)
	}
	f.statuses["r1|anchors/pipeline/review-release"] = "success"
	if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p1"); err != nil || !strings.Contains(out, "passed review-release") {
		t.Errorf("the head that passed review lets production run: %v\n%s", err, out)
	}
	pulls(t, withHead(pr(10, "hotfix/login", "production", "p2"), "h1"))
	if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p2"); err != nil || !strings.Contains(out, "comes from hotfix/login") {
		t.Errorf("a hotfix goes to production without review: %v\n%s", err, out)
	}
}

func TestPipeline_anUndeclaredStageDoesNotRun(t *testing.T) {
	t.Run("PPLNI-E01: A stage the configuration does not declare does not run", func(t *testing.T) {})
	t.Run("PPLNI-E02: A stage with no branch or sha, by flag or environment, does not run", func(t *testing.T) {})
	root := pipelineProject(t)
	fakeForge(t)
	if _, err := runPipeline(t, root, "can-run", "deploy", "--branch", "review", "--sha", "x"); err == nil || !strings.Contains(err.Error(), "no stage of the pipeline") {
		t.Errorf("an undeclared stage does not run: %v", err)
	}
	t.Setenv("GITHUB_REF_NAME", "")
	t.Setenv("GITHUB_SHA", "")
	if _, err := runPipeline(t, root, "can-run", "lint"); err == nil || !strings.Contains(err.Error(), "--branch and --sha") {
		t.Errorf("a stage with no commit named does not run: %v", err)
	}
}

func TestPipeline_doneRecordsThePass(t *testing.T) {
	t.Run("PPLNI-B03: record runs verify: and records the stage's outcome on the sha as a commit status", func(t *testing.T) {})
	root := pipelineProject(t)
	f := fakeForge(t)
	t.Setenv("GITHUB_REF_NAME", "review")
	t.Setenv("GITHUB_SHA", "r1")
	if out, err := runPipeline(t, root, "record", "review-release"); err != nil || f.statuses["r1|anchors/pipeline/review-release"] != "success" || !strings.Contains(out, "recorded on r1") {
		t.Errorf("a verify that passes records success: %v %v\n%s", err, f.statuses, out)
	}
	f.failing["verify-review"] = true
	if _, err := runPipeline(t, root, "done", "review-release"); err == nil || f.statuses["r1|anchors/pipeline/review-release"] != "failure" {
		t.Errorf("a verify that fails records failure and fails: %v %v", err, f.statuses)
	}
}

func TestPipeline_runRunsTheStage(t *testing.T) {
	t.Run("PPLNI-B04: run confronts the stage, runs its run: and its verify:, and records the outcome", func(t *testing.T) {})
	root := pipelineProject(t)
	f := fakeForge(t)
	if _, err := runPipeline(t, root, "run", "lint", "--branch", "feat/x", "--sha", "l1"); err != nil || strings.Join(f.ran, ",") != "run-lint,verify-lint" || f.statuses["l1|anchors/pipeline/lint"] != "success" {
		t.Errorf("run runs run: then verify:, and records success: %v %v %v", err, f.ran, f.statuses)
	}
	f.ran, f.failing["run-lint"] = nil, true
	if _, err := runPipeline(t, root, "run", "lint", "--branch", "feat/x", "--sha", "l2"); err == nil || strings.Join(f.ran, ",") != "run-lint" || f.statuses["l2|anchors/pipeline/lint"] != "failure" {
		t.Errorf("a run: that fails stops before verify: and records failure: %v %v %v", err, f.ran, f.statuses)
	}
	if _, err := runPipeline(t, root, "run", "review-release", "--branch", "production", "--sha", "x"); err == nil {
		t.Error("run refuses what can-run refuses")
	}
}

func TestPipeline_aStageItCannotConfrontDoesNotRun(t *testing.T) {
	t.Run("PPLNI-E03: A requirement GitHub cannot answer refuses the stage; a stage with no verify: is not recorded", func(t *testing.T) {})
	root := pipelineProject(t)
	fakeForge(t)
	old := pullsOf
	pullsOf = func(string, string) ([]pullRequest, error) { return nil, errors.New("no gh") }
	defer func() { pullsOf = old }()
	if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p"); err == nil || !strings.Contains(out, "no gh") {
		t.Errorf("a requirement GitHub cannot answer refuses the stage: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\npipeline:\n  stages:\n    only-run:\n      run: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runPipeline(t, root, "record", "only-run", "--branch", "b", "--sha", "s"); err == nil || !strings.Contains(err.Error(), "anchors pipeline run only-run") {
		t.Errorf("a stage with no verify: is not done: %v", err)
	}
}

func TestPipeline_aLaterStageOfTheSameShaReadsItsRecord(t *testing.T) {
	t.Run("PPLNI-B05: passed: holds when the sha itself carries the stage's success, before asking the head it was merged from", func(t *testing.T) {})
	root := t.TempDir()
	yaml := "version: 8\npipeline:\n  stages:\n    production-release:\n      branches: [production]\n      verify: v\n" +
		"    publish-app-config:\n      branches: [production]\n      requires: [{ passed: production-release }]\n      verify: v\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	f := fakeForge(t, withHead(pr(9, "review", "production", "p1"), "r1"))
	if _, err := runPipeline(t, root, "can-run", "publish-app-config", "--branch", "production", "--sha", "p1"); err == nil {
		t.Error("the pointer does not flip before production passed on the sha")
	}
	f.statuses["p1|anchors/pipeline/production-release"] = "success"
	if out, err := runPipeline(t, root, "can-run", "publish-app-config", "--branch", "production", "--sha", "p1"); err != nil || !strings.Contains(out, "this commit passed production-release") {
		t.Errorf("the production release recorded on the same sha lets the pointer flip: %v\n%s", err, out)
	}
}

func TestPipeline_versionAndContains(t *testing.T) {
	t.Run("PPLNI-B06: can-run answers version: and contains: on the stage's sha, same_as_passed against the commit that passed the stage", func(t *testing.T) {
		root := releasedRepo(t)
		review := commitFiles(t, root, "chore: 1.0.1", map[string]string{"app/version.json": `{"version": "1.0.1"}`,
			"policy.json": `{"versions": {"1.0.0": {"target": "production"}, "1.0.1": {"target": "review"}}}`})
		f := fakeForge(t)
		out, err := runPipeline(t, root, "can-run", "review-release", "--branch", "review", "--sha", review)
		if err != nil || !strings.Contains(out, "✓ contains: production: origin/production") || !strings.Contains(out, "✓ version: fresh, listed: 1.0.1 is above every release") {
			t.Errorf("review: %v\n%s", err, out)
		}
		gitIn(t, root, "checkout", "-q", "production")
		gitIn(t, root, "merge", "-q", "--no-ff", "--no-edit", "review")
		prod := headOf(t, root)
		pulls(t, withHead(pr(9, "review", "production", prod), review))
		if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", prod); err == nil || !strings.Contains(out, "✗ version: same_as_passed review-release: neither this commit nor the head of #9") {
			t.Errorf("nothing passed: %v\n%s", err, out)
		}
		f.statuses[review+"|anchors/pipeline/review-release"] = "success"
		if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", prod); err != nil || !strings.Contains(out, "✓ version: same_as_passed review-release: 1.0.1, the version the head of #9") {
			t.Errorf("passed: %v\n%s", err, out)
		}
	})
}

func TestPipeline_recordReleases(t *testing.T) {
	t.Run("PPLNI-B07: record of a stage that releases writes its release once the stage passed, and a release that fails is the stage's failure", func(t *testing.T) {
		root, sha := releasingRepo(t)
		f := fakeForge(t)
		gh := stubReleaseAPI(t)
		if _, err := runPipeline(t, root, "record", "production-release", "--branch", "production", "--sha", sha); err != nil || len(gh.posts) != 2 || f.statuses[sha+"|anchors/pipeline/production-release"] != "success" {
			t.Errorf("released: %v %q %v", err, gh.posts, f.statuses)
		}
		gh.have["repos/{owner}/{repo}/git/ref/tags/app-v1.0.1"] = `{"object": {"sha": "fedcba9876543210"}}`
		if _, err := runPipeline(t, root, "record", "production-release", "--branch", "production", "--sha", sha); err == nil || !strings.Contains(err.Error(), "release failed") || f.statuses[sha+"|anchors/pipeline/production-release"] != "failure" {
			t.Errorf("refused: %v %v", err, f.statuses)
		}
		f.failing["x"] = true
		gh.posts = nil
		delete(gh.have, "repos/{owner}/{repo}/git/ref/tags/app-v1.0.1")
		if _, err := runPipeline(t, root, "record", "production-release", "--branch", "production", "--sha", sha); err == nil || len(gh.posts) != 0 {
			t.Errorf("a stage whose verify failed releases nothing: %v %q", err, gh.posts)
		}
	})
}

func TestPipeline_paths(t *testing.T) {
	t.Run("PPLNI-B08: A list inside any: is a path that holds when all of its requirements do, and a refusal names why each path failed", func(t *testing.T) {
		root := releasedRepo(t)
		gitIn(t, root, "checkout", "-q", "production")
		cfg := strings.Replace(releasedProject, "      requires:\n        - version: { same_as_passed: review-release }\n", `      requires:
        - any:
            - [{ passed: review-release }, { version: { same_as_passed: review-release } }]
            - [{ from: "hotfix/*" }, { version: { fresh: true } }]
`, 1)
		commitFiles(t, root, "chore: paths", map[string]string{"anchors.yaml": cfg})
		gitIn(t, root, "checkout", "-q", "-b", "hotfix/login")
		hotfix := commitFiles(t, root, "fix: login", appVersion("1.0.1"))
		gitIn(t, root, "checkout", "-q", "production")
		gitIn(t, root, "merge", "-q", "--no-ff", "--no-edit", "hotfix/login")
		prod := headOf(t, root)
		fakeForge(t, withHead(pr(7, "hotfix/login", "production", prod), hotfix))
		out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", prod)
		if err != nil || !strings.Contains(out, `✓ any: [[passed: review-release, version: same_as_passed review-release], [from: hotfix/*, version: fresh]]: [from: hotfix/*, version: fresh]: from: hotfix/*: #7 comes from hotfix/login; version: fresh: 1.0.1 is above every release`) {
			t.Errorf("the hotfix path: %v\n%s", err, out)
		}
		gitIn(t, root, "checkout", "-q", "hotfix/login")
		stale := commitFiles(t, root, "fix: back", appVersion("1.0.0"))
		gitIn(t, root, "checkout", "-q", "production")
		gitIn(t, root, "merge", "-q", "--no-ff", "--no-edit", "hotfix/login")
		prod = headOf(t, root)
		pulls(t, withHead(pr(8, "hotfix/login", "production", prod), stale))
		out, err = runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", prod)
		if err == nil || !strings.Contains(out, "none holds") || !strings.Contains(out, "passed: review-release: neither this commit nor the head of #8") || !strings.Contains(out, "version: fresh: 1.0.0 is released") {
			t.Errorf("no path: %v\n%s", err, out)
		}
	})
}

func TestPipeline_aStageTheMergeLeavesOut(t *testing.T) {
	t.Run("PPLNI-B09: A stage whose when: the merge leaves out is skipped — can-run says so and exits clean with applies=false, run and record do nothing; a merge it touches, or changes that cannot be read, confront it", func(t *testing.T) {})
	root := pipelineProject(t)
	body, _ := os.ReadFile(filepath.Join(root, "anchors.yaml"))
	withWhen := strings.Replace(string(body), "      verify: verify-prod\n", "      verify: verify-prod\n      when: { changed: [\"apps/site/**\"] }\n", 1)
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(withWhen), 0o644); err != nil {
		t.Fatal(err)
	}
	f := fakeForge(t, withHead(pr(10, "hotfix/api", "production", "p1"), "h1"))
	changes := []string{"packages/api/x.ts"}
	var changesErr error
	old := mergeChanges
	mergeChanges = func(string, string) ([]string, error) { return changes, changesErr }
	t.Cleanup(func() { mergeChanges = old })
	output := filepath.Join(t.TempDir(), "out")
	t.Setenv("GITHUB_OUTPUT", output)
	out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p1")
	got, _ := os.ReadFile(output)
	if err != nil || !strings.Contains(out, "○ production-release is skipped on production (p1): the merge changes none of apps/site/**") || strings.Contains(out, "✓ flow") || string(got) != "applies=false\n" {
		t.Errorf("a merge outside the stage's files skips it: %v %q\n%s", err, got, out)
	}
	for _, sub := range []string{"run", "record"} {
		if out, err := runPipeline(t, root, sub, "production-release", "--branch", "production", "--sha", "p1"); err != nil || !strings.Contains(out, "is skipped") {
			t.Errorf("%s of a skipped stage does nothing: %v\n%s", sub, err, out)
		}
	}
	if len(f.ran) != 0 || f.statuses["p1|anchors/pipeline/production-release"] != "" {
		t.Errorf("nothing ran, nothing recorded: %v %v", f.ran, f.statuses)
	}
	os.Remove(output)
	changes = []string{"packages/api/x.ts", "apps/site/index.html"}
	out, err = runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p1")
	got, _ = os.ReadFile(output)
	if err != nil || !strings.Contains(out, "✓ flow") || string(got) != "applies=true\n" {
		t.Errorf("a merge touching the stage's files confronts it: %v %q\n%s", err, got, out)
	}
	changesErr = errors.New("no parent")
	if out, err := runPipeline(t, root, "can-run", "production-release", "--branch", "production", "--sha", "p1"); err != nil || !strings.Contains(out, "⚠ when: not read (no parent) — the stage is confronted") || !strings.Contains(out, "✓ flow") {
		t.Errorf("changes that cannot be read confront the stage: %v\n%s", err, out)
	}
}

func TestPipeline_theOutcomeIsSaid(t *testing.T) {
	t.Run("PPLNI-B10: A stage's outcome, passed or failed, goes where the project routes it", func(t *testing.T) {})
	var heard []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		heard = append(heard, string(b))
	}))
	defer srv.Close()
	t.Setenv("OPS_HOOK", srv.URL)
	root := pipelineProject(t)
	body, _ := os.ReadFile(filepath.Join(root, "anchors.yaml"))
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), append(body, []byte("notify:\n  - { events: [stage.*], channel: ops, webhook_env: OPS_HOOK }\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	f := fakeForge(t, pr(4, "develop", "review", "r1"))
	if _, err := runPipeline(t, root, "record", "lint", "--branch", "review", "--sha", "r1"); err != nil {
		t.Fatal(err)
	}
	f.failing["verify-lint"] = true
	_, _ = runPipeline(t, root, "record", "lint", "--branch", "review", "--sha", "r2")
	if len(heard) != 2 || !strings.Contains(heard[0], "lint passed on review") || !strings.Contains(heard[1], "lint failed on review") || !strings.Contains(heard[1], `"channel":"ops"`) {
		t.Errorf("%v", heard)
	}
}
