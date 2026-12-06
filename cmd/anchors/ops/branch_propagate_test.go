// @anchors
//   code: BPTBR
//   ref: BRPRB

package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

// propagationRepo is a repository whose production received three hotfixes review and develop
// lack; develop also has work of its own. It returns the root and the sha of each branch.
func propagationRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	dir := newGitRepo(t)
	git := func(args ...string) string {
		out, err := runGit(dir, args...)
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	git("branch", "production")
	git("branch", "review")
	git("branch", "develop")
	git("checkout", "-q", "production")
	for _, n := range []string{"64", "65", "66"} {
		git("commit", "-q", "--allow-empty", "-m", "fix: hotfix (#"+n+")")
	}
	git("checkout", "-q", "develop")
	git("commit", "-q", "--allow-empty", "-m", "feat: work")
	git("checkout", "-q", "main")
	shas := map[string]string{}
	for _, b := range []string{"production", "review", "develop"} {
		shas[b] = git("rev-parse", b)
	}
	return dir, shas
}

func flowWith(within string) *config.BranchFlow {
	return &config.BranchFlow{Propagate: map[string][]string{"production": {"review", "develop"}}, PropagateWithin: within}
}

func TestBranchPropagation(t *testing.T) {
	now := time.Now()
	t.Run("BRPRB-B01: Each pair says what the destination lacks of the source, since when, and whether it is overdue", func(t *testing.T) {
		dir, _ := propagationRepo(t)
		rep := propagationReport(dir, "origin", flowWith(""), now)
		if rep.Protocol != PropagationProtocol || len(rep.Pairs) != 2 {
			t.Fatalf("%+v", rep)
		}
		for _, p := range rep.Pairs {
			if p.Missing != 3 || !p.Overdue || p.OldestAt == "" || p.FromRef != "refs/heads/production" {
				t.Errorf("with no window, a missing commit is overdue: %+v", p)
			}
		}
		if rep := propagationReport(dir, "origin", flowWith("30d"), now); rep.Pairs[0].Overdue {
			t.Errorf("within the window it is not overdue: %+v", rep.Pairs[0])
		}
	})
	t.Run("BRPRB-B02: A branch the copy does not have leaves its pair unconfronted, saying so", func(t *testing.T) {
		dir, _ := propagationRepo(t)
		f := &config.BranchFlow{Propagate: map[string][]string{"production": {"staging"}}}
		rep := propagationReport(dir, "origin", f, now)
		if len(rep.Pairs) != 1 || !strings.Contains(rep.Pairs[0].Skipped, "staging") {
			t.Errorf("%+v", rep.Pairs)
		}
	})
	t.Run("BRPRB-B03: Past the window, work that does not hold the source is refused, saying what to bring where, how many and which pull requests", func(t *testing.T) {
		dir, shas := propagationRepo(t)
		_, err := propagationVerdict(dir, "origin", flowWith(""), []string{shas["develop"]}, now)
		if err == nil || !strings.Contains(err.Error(), "bring production into review: 3 commit(s), #64–#66") ||
			!strings.Contains(err.Error(), "into develop") {
			t.Errorf("%v", err)
		}
	})
	t.Run("BRPRB-B04: Work that holds the source passes: the propagation, and work built on a branch that received it", func(t *testing.T) {
		dir, shas := propagationRepo(t)
		if _, err := propagationVerdict(dir, "origin", flowWith(""), []string{shas["production"]}, now); err != nil {
			t.Errorf("the merge carrying production passes: %v", err)
		}
		if _, err := propagationVerdict(dir, "origin", flowWith(""), []string{shas["review"], shas["production"]}, now); err != nil {
			t.Errorf("a pull request whose head holds production passes: %v", err)
		}
	})
	t.Run("BRPRB-B05: Within the window the missing commits inform, and work goes up", func(t *testing.T) {
		dir, shas := propagationRepo(t)
		msg, err := propagationVerdict(dir, "origin", flowWith("30d"), []string{shas["develop"]}, now)
		if err != nil || !strings.Contains(msg, "within propagate_within (30d)") {
			t.Errorf("%v %s", err, msg)
		}
	})
	t.Run("BRPRB-B06: The pre-push reads the refs git sends and confronts each commit pushed; a deletion pushes nothing", func(t *testing.T) {
		dir, shas := propagationRepo(t)
		zero := strings.Repeat("0", 40)
		in := "refs/heads/feat " + shas["develop"] + " refs/heads/feat " + zero + "\n"
		if _, err := prePushPropagation(dir, "origin", flowWith(""), strings.NewReader(in), now); err == nil {
			t.Error("a push lacking the overdue hotfixes is refused")
		}
		in = "refs/heads/review " + shas["production"] + " refs/heads/review " + shas["review"] + "\n"
		if _, err := prePushPropagation(dir, "origin", flowWith(""), strings.NewReader(in), now); err != nil {
			t.Errorf("the propagation goes up: %v", err)
		}
		in = "(delete) " + zero + " refs/heads/old " + shas["develop"] + "\n"
		if _, err := prePushPropagation(dir, "origin", flowWith(""), strings.NewReader(in), now); err != nil {
			t.Errorf("a deletion pushes nothing: %v", err)
		}
	})
	t.Run("BRPRB-B07: A pull request is confronted with what its merge will hold: the base and the head", func(t *testing.T) {
		dir, shas := propagationRepo(t)
		if _, err := checkPullPropagation(dir, flowWith(""), "feat/x", "develop", shas["develop"]); err == nil {
			t.Error("a pull request whose merge lacks the hotfixes is refused")
		}
		if _, err := checkPullPropagation(dir, flowWith(""), "production", "develop", shas["production"]); err != nil {
			t.Errorf("the back-merge passes: %v", err)
		}
		if msg, err := checkPullPropagation(dir, &config.BranchFlow{}, "feat/x", "develop", shas["develop"]); err != nil || msg != "" {
			t.Errorf("no propagate, nothing confronted: %v %q", err, msg)
		}
	})
	t.Run("BRPRB-B08: The report for a person says each pair's state", func(t *testing.T) {
		dir, _ := propagationRepo(t)
		out := propagationText(propagationReport(dir, "origin", flowWith(""), now))
		if !strings.Contains(out, "✗ production → review: 3 commit(s) missing") || !strings.Contains(out, "overdue") {
			t.Errorf("%s", out)
		}
		if out := propagationText(PropagationReport{}); !strings.Contains(out, "no branch_flow.propagate") {
			t.Errorf("%s", out)
		}
	})
	t.Run("BRPRB-B09: The pre-push hook hands the refs to the propagation step", func(t *testing.T) {
		if !strings.Contains(prePushScript, `refs="$(cat)"`) || !strings.Contains(prePushScript, "anchors branch propagation --pre-push") {
			t.Error("the pre-push hook runs the propagation step with the refs git sent")
		}
	})
}

func TestBranchPropagation_conflicts(t *testing.T) {
	t.Run("BRPRB-B10: With --conflicts each pair says the files its merge would leave in conflict", func(t *testing.T) {
		dir := conflictRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte("version: 8\nbranch_flow:\n  propagate:\n    production: [review]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		err, out := runCmd(t, newBranchPropagationCmd(), "--root", dir, "--conflicts")
		if err != nil || !strings.Contains(out, "the merge would conflict in 1 file(s): app.go") {
			t.Errorf("%v %s", err, out)
		}
	})
}
