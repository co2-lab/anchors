// @anchors
//   code: PPCMP
//   ref: PPLNI

package ops

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/notify"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/spf13/cobra"
)

// A stage of the pipeline asks the Anchors before it runs, and tells it when it passed. The
// rules are the project's (`pipeline.stages`): the branch, the branch flow the sha came by, the
// gates of a phase, a stage the sha passed before. What passed is recorded where the next stage
// can read it, on the sha itself, as a commit status `anchors/pipeline/<stage>`. A stage the
// configuration does not declare does not run (reported from a project: the production release ran
// on commits no review had seen, and nothing it consulted said it should not).

// statusContext is the commit status a stage's pass is recorded under.
func statusContext(stage string) string { return "anchors/pipeline/" + stage }

// statusOf is the state of a commit status on sha: success, failure, pending, or empty.
var statusOf = func(root, sha, context string) (string, error) {
	out, err := ghAPI(root, "repos/{owner}/{repo}/commits/"+sha+"/status")
	if err != nil {
		return "", err
	}
	var combined struct {
		Statuses []struct {
			Context string `json:"context"`
			State   string `json:"state"`
		} `json:"statuses"`
	}
	if err := json.Unmarshal(out, &combined); err != nil {
		return "", fmt.Errorf("read the statuses of %s: %w", sha, err)
	}
	for _, s := range combined.Statuses {
		if s.Context == context {
			return s.State, nil
		}
	}
	return "", nil
}

// setStatus records a commit status on sha.
var setStatus = func(root, sha, context, state, description string) error {
	_, err := ghAPI(root, "-X", "POST", "repos/{owner}/{repo}/statuses/"+sha,
		"-f", "state="+state, "-f", "context="+context, "-f", "description="+description)
	return err
}

// runGates runs the gates of a phase over the whole project, as `anchors verify` does.
var runGates = func(root, phase string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(exe, "verify", "--phase", phase, "--all", "--no-record", "--root", root)
	c.Stdout, c.Stderr = os.Stderr, os.Stderr
	return c.Run()
}

// runCommand runs a stage's command in the project's root, its output the CI's.
var runCommand = func(root, script string) error {
	c, err := shell.Command(script)
	if err != nil {
		return err
	}
	c.Dir, c.Stdout, c.Stderr = root, os.Stdout, os.Stderr
	return c.Run()
}

func ghAPI(root string, args ...string) ([]byte, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return nil, errors.New("the gh CLI is not in the PATH: a stage's record lives in GitHub's commit statuses")
	}
	c := exec.Command("gh", append([]string{"api"}, args...)...)
	c.Dir = root
	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("gh api %s: %w", strings.Join(args, " "), err)
	}
	return out, nil
}

func newPipelineCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pipeline",
		Short: "Ask whether a stage of the pipeline may run, and record that it passed (`pipeline:`)",
		Long: `The stages anchors.yaml declares, asked by the pipeline:

  pipeline:
    stages:
      review-release:
        branches: [review]
        requires:
          - flow
          - { gates: ci }
          - contains: production
          - version: { product: app, fresh: true, listed: { where: { target: review } } }
        verify: node scripts/smoke-review.mjs
      production-release:
        branches: [production]
        requires:
          - flow
          - any:
              - [{ passed: review-release }, { version: { product: app, same_as_passed: review-release } }]
              - [{ from: "hotfix/*" }, { version: { product: app, fresh: true } }]
        verify: node scripts/smoke-prod.mjs

  anchors pipeline can-run <stage>   the first job: refuses a stage that may not run
  anchors pipeline record <stage>    the last job: runs verify:, records the pass on the sha
                                     (alias done; record reads clean to shellcheck, done does not)
  anchors pipeline run <stage>       can-run, run:, verify: and the record, in one step

A list of requirements is one path of an any:, and holds when all of them do.

version: asks of the version the sha carries (versioning:): fresh, listed, same_as_passed,
expected; contains: asks that the head of a branch on origin is in the sha. Both read the sha,
not the working tree, and the tags must be in the checkout.

A stage with release: <product> writes, when it passes, the product's tag on its sha with the
version the sha carries, and the tag's GitHub Release with its changelog (contents: write). A tag
already on the sha is a rerun; on another sha, the version was released twice, and the record fails.

When the branch flow declares propagate:, can-run also reports how far the stage's branch is from
each branch the propagation ties it to — the commits each lacks and the files their merge would
leave in conflict — and appends it to $GITHUB_STEP_SUMMARY: the release knows the distance before
the merge is due. It informs only.

A stage with when: { changed: [<glob>, …] } applies only to a merge that changes one of those
files — against its first parent, and on a pull request against where it left the base.
Another is skipped: branch check passes it, can-run says so, exits 0 and writes applies=false
into $GITHUB_OUTPUT (applies=true when it applies) for the jobs after it, and run and record do
nothing — no status, no tag. Changes that cannot be read leave the stage to its requirements.

A stage the configuration does not declare does not run. The branch and the sha come from
--branch and --sha, or $GITHUB_REF_NAME and $GITHUB_SHA. The pass is a commit status
anchors/pipeline/<stage>, written and read with the gh CLI (GH_TOKEN, statuses: write).`,
	}
	cmd.AddCommand(newPipelineCanRunCmd(), newPipelineRecordCmd(), newPipelineRunCmd())
	return cmd
}

// stageTarget is what a pipeline command acts on.
type stageTarget struct {
	root, name, branch, sha string
	cfg                     *config.Config
	stage                   config.Stage
}

func stageCommand(use, short string, act func(t stageTarget) error) *cobra.Command {
	var root, branch, sha string
	cmd := &cobra.Command{
		Use:   use + " <stage>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			t := stageTarget{root: absRoot, name: args[0], cfg: cfg,
				branch: or(branch, os.Getenv("GITHUB_REF_NAME")), sha: or(sha, os.Getenv("GITHUB_SHA"))}
			var s config.Stage
			ok := false
			if cfg.Pipeline != nil {
				s, ok = cfg.Pipeline.Stages[t.name]
			}
			if !ok {
				return fmt.Errorf("✗ %s is no stage of the pipeline (pipeline.stages: %s) — a stage the configuration does not declare does not run",
					t.name, strings.Join(cfg.Pipeline.StageNames(), ", "))
			}
			if t.branch == "" || t.sha == "" {
				return errors.New("name the stage's commit: --branch and --sha, or $GITHUB_REF_NAME and $GITHUB_SHA")
			}
			t.stage = s
			return act(t)
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&branch, "branch", "", "the branch the stage runs on (default $GITHUB_REF_NAME)")
	cmd.Flags().StringVar(&sha, "sha", "", "the commit the stage runs on (default $GITHUB_SHA)")
	return cmd
}

func newPipelineCanRunCmd() *cobra.Command {
	return stageCommand("can-run", "Refuse a stage that may not run on this branch and sha", func(t stageTarget) error {
		lines, err := canRun(t)
		fmt.Print(lines)
		// The stage's report: how far its branch is from the branches the propagation ties it
		// to — told at every stage, so a release does not meet the distance at the merge.
		if f := t.cfg.BranchFlow; f != nil && len(f.Propagate) > 0 {
			fetchAllSources(t.root, "origin", f)
			fmt.Print(reportStageDistance(t.root, f, t.branch))
		}
		if errors.Is(err, errSkipped) {
			return nil
		}
		return err
	})
}

// newPipelineRecordCmd is the stage's last job. It was named `done`, and shellcheck — through
// actionlint, on every workflow that calls it — read the word as the end of a loop (SC1010,
// reported from a project); `done` stays as an alias, so a workflow written with it still runs.
func newPipelineRecordCmd() *cobra.Command {
	cmd := stageCommand("record", "Run the stage's verify: and record on the sha that the stage passed", func(t stageTarget) error {
		if strings.TrimSpace(t.stage.Verify) == "" {
			return fmt.Errorf("✗ %s declares no verify: — a stage the Anchors runs is run with `anchors pipeline run %s`", t.name, t.name)
		}
		if skip, why := stageSkipped(t); skip {
			fmt.Printf("○ %s is skipped on %s (%s): the merge %s — nothing verified, recorded or tagged\n", t.name, t.branch, short(t.sha), why)
			return nil
		}
		return finish(t, runCommand(t.root, t.stage.Verify), "verify")
	})
	cmd.Aliases = []string{"done"}
	return cmd
}

func newPipelineRunCmd() *cobra.Command {
	return stageCommand("run", "Run a stage: can-run, its run:, its verify:, and the record", func(t stageTarget) error {
		lines, err := canRun(t)
		fmt.Print(lines)
		if errors.Is(err, errSkipped) {
			return nil
		}
		if err != nil {
			return err
		}
		if strings.TrimSpace(t.stage.Run) != "" {
			if err := runCommand(t.root, t.stage.Run); err != nil {
				return finish(t, err, "run")
			}
		}
		var verr error
		if strings.TrimSpace(t.stage.Verify) != "" {
			verr = runCommand(t.root, t.stage.Verify)
		}
		return finish(t, verr, "verify")
	})
}

// finish records the stage's outcome on its sha: success when step passed, failure otherwise.
// A stage that releases writes its tag first: a release that could not be recorded is a
// stage that did not pass.
func finish(t stageTarget, stepErr error, step string) error {
	if stepErr == nil && t.stage.Release != "" {
		msg, err := releaseOf(t)
		if err != nil {
			stepErr, step = err, "release"
		} else {
			fmt.Println(msg)
			for _, p := range notify.Send(t.cfg.Notify, "release", msg) {
				fmt.Fprintln(os.Stderr, p)
			}
		}
	}
	state, desc := "success", "passed"
	if stepErr != nil {
		state, desc = "failure", step+" failed"
	}
	if err := setStatus(t.root, t.sha, statusContext(t.name), state, desc); err != nil {
		return fmt.Errorf("record %s on %s: %w", t.name, short(t.sha), err)
	}
	// The stage's outcome is said where the project listens (`notify:`, NTFYO).
	event, text := "stage.passed", fmt.Sprintf("✓ %s passed on %s (%s)", t.name, t.branch, short(t.sha))
	if stepErr != nil {
		event, text = "stage.failed", fmt.Sprintf("✗ %s failed on %s (%s): %s failed", t.name, t.branch, short(t.sha), step)
	}
	for _, p := range notify.Send(t.cfg.Notify, event, text) {
		fmt.Fprintln(os.Stderr, p)
	}
	if stepErr != nil {
		return fmt.Errorf("✗ %s: %s failed (%v), recorded as failure on %s", t.name, step, stepErr, short(t.sha))
	}
	fmt.Printf("✓ %s passed, recorded on %s (%s)\n", t.name, short(t.sha), statusContext(t.name))
	return nil
}

// errSkipped is a stage its when: leaves out: it may not run, and it did not fail.
var errSkipped = errors.New("skipped")

// canRun confronts the stage with its branches, its when: and its requirements, and says
// each one.
func canRun(t stageTarget) (string, error) {
	var b strings.Builder
	if len(t.stage.Branches) > 0 {
		on := false
		for _, p := range t.stage.Branches {
			on = on || config.BranchMatches(p, t.branch)
		}
		if !on {
			return "", fmt.Errorf("✗ %s does not run on %s — it runs on %s", t.name, t.branch, strings.Join(t.stage.Branches, ", "))
		}
	}
	skip, why := stageSkipped(t)
	if skip {
		return fmt.Sprintf("○ %s is skipped on %s (%s): the merge %s\n", t.name, t.branch, short(t.sha), why), errSkipped
	}
	if why != "" {
		fmt.Fprintf(&b, "⚠ %s\n", why)
	}
	e := &stageEval{t: t}
	var failed []string
	for _, r := range t.stage.Requires {
		ok, why := e.holds(r)
		mark := "✓"
		if !ok {
			mark = "✗"
			failed = append(failed, r.String())
		}
		fmt.Fprintf(&b, "%s %s: %s\n", mark, r, why)
	}
	if len(failed) > 0 {
		return b.String(), fmt.Errorf("✗ %s may not run on %s (%s): %s", t.name, t.branch, short(t.sha), strings.Join(failed, "; "))
	}
	fmt.Fprintf(&b, "✓ %s may run on %s (%s)\n", t.name, t.branch, short(t.sha))
	return b.String(), nil
}

// stageEval answers a stage's requirements, asking GitHub for the sha's pull request once.
type stageEval struct {
	t       stageTarget
	asked   bool
	pr      *pullRequest
	prError error
}

// merged is the merged pull request into the stage's branch whose merge commit is its sha.
func (e *stageEval) merged() (*pullRequest, error) {
	if !e.asked {
		e.asked = true
		prs, err := pullsOf(e.t.root, e.t.sha)
		e.prError = err
		for i, pr := range prs {
			if pr.MergedAt != "" && pr.Base.Ref == e.t.branch && pr.MergeCommitSHA == e.t.sha {
				e.pr = &prs[i]
				break
			}
		}
	}
	return e.pr, e.prError
}

// passedBy is the commit that passed a stage. The sha itself first — a later stage of the
// same branch reads the stage before it there (reported from a project: the version pointer
// flipped only after the production release passed on the same sha, which the head of the
// review pull request never carries) —, then the head the sha was merged from, the commit a
// stage of the branch before it passed.
func (e *stageEval) passedBy(stage string) (sha, of, why string) {
	t := e.t
	state, err := statusOf(t.root, t.sha, statusContext(stage))
	if err != nil {
		return "", "", err.Error()
	}
	if state == "success" {
		return t.sha, "this commit", ""
	}
	pr, perr := e.merged()
	if perr != nil || pr == nil || pr.Head.SHA == "" {
		return "", "", fmt.Sprintf("this commit has not passed %s (%s)", stage, or(state, "no record"))
	}
	of = fmt.Sprintf("the head of #%d (%s)", pr.Number, short(pr.Head.SHA))
	if state, err = statusOf(t.root, pr.Head.SHA, statusContext(stage)); err != nil {
		return "", "", err.Error()
	}
	if state != "success" {
		return "", "", fmt.Sprintf("neither this commit nor %s passed %s (%s)", of, stage, or(state, "no record"))
	}
	return pr.Head.SHA, of, ""
}

func (e *stageEval) holds(r config.Requirement) (bool, string) {
	t := e.t
	switch {
	case r.Flow:
		if !guards(t.cfg.BranchFlow, t.branch) {
			return true, "the branch flow does not guard " + t.branch
		}
		pr, refused, err := mergingPR(t.root, t.cfg.BranchFlow, t.branch, t.sha)
		if err != nil {
			return false, err.Error()
		}
		if pr == nil {
			if len(refused) > 0 {
				return false, "the merge of " + strings.Join(refused, ", ") + ", which the branch flow refuses"
			}
			return false, "the merge of no pull request"
		}
		return true, fmt.Sprintf("the merge of #%d from %s", pr.Number, pr.Head.Ref)
	case r.Gates != "":
		if err := runGates(t.root, r.Gates); err != nil {
			return false, "the " + r.Gates + " gates fail"
		}
		return true, "the " + r.Gates + " gates pass"
	case r.Passed != "":
		at, of, why := e.passedBy(r.Passed)
		if at == "" {
			return false, why
		}
		return true, fmt.Sprintf("%s passed %s", of, r.Passed)
	case r.Version != nil:
		return versionHolds(t.root, t.cfg, r.Version, t.branch, t.sha, e.passedBy)
	case r.Contains != "":
		return containsHolds(t.root, r.Contains, t.sha)
	case r.From != "":
		pr, err := e.merged()
		if err != nil {
			return false, err.Error()
		}
		if pr == nil {
			return false, "the merge of no pull request"
		}
		if !config.BranchMatches(r.From, pr.Head.Ref) {
			return false, fmt.Sprintf("#%d comes from %s", pr.Number, pr.Head.Ref)
		}
		return true, fmt.Sprintf("#%d comes from %s", pr.Number, pr.Head.Ref)
	}
	if len(r.All) > 0 {
		var whys []string
		for _, a := range r.All {
			ok, why := e.holds(a)
			if !ok {
				return false, a.String() + ": " + why
			}
			whys = append(whys, a.String()+": "+why)
		}
		return true, strings.Join(whys, "; ")
	}
	var whys []string
	for _, a := range r.Any {
		ok, why := e.holds(a)
		if ok {
			return true, a.String() + ": " + why
		}
		whys = append(whys, a.String()+": "+why)
	}
	return false, "none holds — " + strings.Join(whys, "; ")
}

// mergeChanges are the files a merge commit changed against its first parent — the branch
// before the merge.
var mergeChanges = func(root, sha string) ([]string, error) {
	return diffNames(root, sha+"^1", sha)
}

// pullChanges are the files a pull request's head changed since it left the base, the head
// of origin/<base> fetched.
var pullChanges = func(root, base, sha string) ([]string, error) {
	ref := "refs/remotes/origin/" + base
	_ = exec.Command("git", "-C", root, "fetch", "-q", "--no-tags", "origin", "+refs/heads/"+base+":"+ref).Run()
	out, err := exec.Command("git", "-C", root, "merge-base", ref, sha).Output()
	if err != nil {
		return nil, fmt.Errorf("no common commit of origin/%s and %s (a checkout with fetch-depth: 0 has it)", base, short(sha))
	}
	return diffNames(root, strings.TrimSpace(string(out)), sha)
}

func diffNames(root, from, to string) ([]string, error) {
	out, err := exec.Command("git", "-C", root, "diff", "--name-only", "--no-renames", from, to).Output()
	if err != nil {
		return nil, fmt.Errorf("the files %s changed against %s: %v", short(to), from, err)
	}
	var files []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l != "" {
			files = append(files, l)
		}
	}
	return files, nil
}

// skipped says whether a stage's when: leaves the change out, and why. Changes that cannot be
// read leave the stage to its requirements, saying so: a skip must be proven, not assumed.
func skipped(st config.Stage, files []string, err error) (bool, string) {
	if st.When == nil {
		return false, ""
	}
	if err != nil {
		return false, "when: not read (" + err.Error() + ") — the stage is confronted"
	}
	if ok, _ := st.Applies(files); ok {
		return false, ""
	}
	return true, "changes none of " + strings.Join(st.When.Changed, ", ")
}

// stageSkipped is skipped for the merge a stage runs on; it says, into $GITHUB_OUTPUT when
// set, whether the stage applies (applies=true|false), so the jobs after can-run follow it.
func stageSkipped(t stageTarget) (bool, string) {
	if t.stage.When == nil {
		return false, ""
	}
	files, err := mergeChanges(t.root, t.sha)
	skip, why := skipped(t.stage, files, err)
	if out := os.Getenv("GITHUB_OUTPUT"); out != "" {
		if f, ferr := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); ferr == nil {
			fmt.Fprintf(f, "applies=%t\n", !skip)
			f.Close()
		}
	}
	return skip, why
}
