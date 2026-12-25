// @anchors
//   code: BPTBR
//   ref: BRPRB

package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/health"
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
	return &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"production": {To: []string{"review", "develop"}}}, PropagateWithin: within}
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
		f := &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"production": {To: []string{"staging"}}}}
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

// patternRepo is a repository whose develop received hotfix/a by its commits and hotfix/b by
// a squash; hotfix/c never came back, and feat/x is no hotfix.
func patternRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	dir := newGitRepo(t)
	git := func(args ...string) string {
		out, err := runGit(dir, args...)
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	file := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", name)
	}
	git("branch", "develop")
	for _, b := range []string{"a", "b", "c"} {
		git("checkout", "-q", "-b", "hotfix/"+b, "main")
		file(b+".txt", b+"1\n")
		git("commit", "-q", "-m", "fix "+b)
		file(b+".txt", b+"2\n")
		git("commit", "-q", "-m", "fix "+b+" again")
	}
	git("checkout", "-q", "-b", "feat/x", "main")
	file("x.txt", "x\n")
	git("commit", "-q", "-m", "feat x")
	git("checkout", "-q", "develop")
	git("merge", "-q", "--no-ff", "-m", "merge hotfix/a", "hotfix/a")
	git("merge", "-q", "--squash", "hotfix/b")
	git("commit", "-q", "-m", "hotfix/b (squash)")
	git("checkout", "-q", "main")
	return dir, map[string]string{"develop": git("rev-parse", "develop"), "main": git("rev-parse", "main")}
}

func patternFlow(mode string) *config.BranchFlow {
	return &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"hotfix/*": {To: []string{"develop"}, Mode: mode}}}
}

func TestBranchPropagation_modesAndPatterns(t *testing.T) {
	now := time.Now()
	t.Run("BRPRB-B11: An entry in mode warn informs whatever the wait, and never refuses", func(t *testing.T) {
		dir, shas := propagationRepo(t)
		f := &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"production": {To: []string{"develop"}, Mode: config.PropagateWarn}}}
		rep := propagationReport(dir, "origin", f, now)
		if len(rep.Pairs) != 1 || rep.Pairs[0].Overdue || rep.Pairs[0].Mode != "warn" || rep.Pairs[0].Missing != 3 {
			t.Fatalf("%+v", rep.Pairs)
		}
		msg, err := propagationVerdict(dir, "origin", f, []string{shas["develop"]}, now)
		if err != nil || !strings.Contains(msg, "mode warn, it informs until it comes back: bring production into develop") {
			t.Errorf("%v %s", err, msg)
		}
		if out := propagationText(rep); !strings.Contains(out, "⚠ production → develop: 3 commit(s) missing") || !strings.Contains(out, "mode warn") {
			t.Errorf("%s", out)
		}
		if msg, _ := propagationVerdict(dir, "origin", f, []string{shas["production"]}, now); msg != "" {
			t.Errorf("work that brings it says nothing: %q", msg)
		}
	})
	t.Run("BRPRB-B12: A pattern names the branches it matches, carried by their commits or by their content", func(t *testing.T) {
		dir, shas := patternRepo(t)
		rep := propagationReport(dir, "origin", patternFlow(config.PropagateRequired), now)
		got := map[string]Propagation{}
		for _, p := range rep.Pairs {
			got[p.From] = p
		}
		if len(rep.Pairs) != 3 || got["feat/x"].From != "" {
			t.Fatalf("the hotfixes, not feat/x: %+v", rep.Pairs)
		}
		if p := got["hotfix/a"]; p.Missing != 0 || p.CarriedBy != "" || p.Source != "hotfix/*" {
			t.Errorf("merged, carried by its commits: %+v", p)
		}
		if p := got["hotfix/b"]; p.Missing != 0 || p.CarriedBy != "content" {
			t.Errorf("squashed, carried by its content: %+v", p)
		}
		if p := got["hotfix/c"]; p.Missing != 2 || !p.Overdue {
			t.Errorf("never came back: %+v", p)
		}
		_, err := propagationVerdict(dir, "origin", patternFlow(config.PropagateRequired), []string{shas["develop"]}, now)
		if err == nil || !strings.Contains(err.Error(), "bring hotfix/c into develop: 2 commit(s)") || strings.Contains(err.Error(), "hotfix/b") {
			t.Errorf("only hotfix/c is refused: %v", err)
		}
		if out := propagationText(rep); !strings.Contains(out, "✓ hotfix/b → develop: carried over by its content") {
			t.Errorf("%s", out)
		}
		if msg, err := propagationVerdict(dir, "origin", patternFlow(config.PropagateWarn), []string{shas["develop"]}, now); err != nil || !strings.Contains(msg, "hotfix/c") {
			t.Errorf("in mode warn it informs: %v %s", err, msg)
		}
	})
	t.Run("BRPRB-B13: The pairs not come back are one line each, said by check and the doctor", func(t *testing.T) {
		dir, _ := patternRepo(t)
		lines := pendingPropagation(dir, patternFlow(config.PropagateWarn), now)
		if len(lines) != 1 || !strings.Contains(lines[0], "develop lacks 2 commit(s) of hotfix/c") || !strings.Contains(lines[0], "(mode warn)") {
			t.Errorf("%q", lines)
		}
		if lines := pendingPropagation(dir, nil, now); lines != nil {
			t.Errorf("no flow, nothing: %q", lines)
		}
		if health.PropagationPending == nil {
			t.Error("the branch commands set the doctor's confrontation")
		}
	})
	t.Run("BRPRB-B14: A pattern fetches the branches under it and prunes the ones the remote deleted", func(t *testing.T) {
		dir, _ := patternRepo(t)
		remote := t.TempDir()
		for _, args := range [][]string{{"init", "-q", "--bare", remote}} {
			if out, err := runGit(dir, args...); err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
		for _, args := range [][]string{{"remote", "add", "origin", remote}, {"push", "-q", "origin", "develop", "hotfix/a", "hotfix/c", "feat/x"}} {
			if out, err := runGit(dir, args...); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		fetchAllSources(dir, "origin", patternFlow(config.PropagateWarn))
		if got := patternBranches(dir, "origin", patternFlow(config.PropagateWarn), "hotfix/*"); strings.Join(got, ",") != "hotfix/a,hotfix/c" {
			t.Errorf("the remote's hotfixes: %v", got)
		}
		if out, err := runGit(dir, "push", "-q", "origin", "--delete", "hotfix/a"); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		_, _ = runGit(dir, "update-ref", "refs/remotes/origin/hotfix/a", "hotfix/a") // as a copy that saw it before
		fetchAllSources(dir, "origin", patternFlow(config.PropagateWarn))
		if got := patternBranches(dir, "origin", patternFlow(config.PropagateWarn), "hotfix/*"); strings.Join(got, ",") != "hotfix/c" {
			t.Errorf("a branch deleted on the remote is no longer asked: %v", got)
		}
	})
}

func TestContentCarriedIsKept(t *testing.T) {
	t.Run("BRPRB-B15: Whether a commit carries a branch content is asked of git once per pair of commits, and kept", func(t *testing.T) {})
	dir, shas := propagationRepo(t)
	first := contentCarried(dir, "production", []string{"develop"})
	b, err := os.ReadFile(filepath.Join(dir, ".anchors", "cache", "carried.json"))
	key := shas["develop"] + ":" + shas["production"]
	if err != nil || !strings.Contains(string(b), key) {
		t.Fatalf("the answer is kept by the two ids: %v %s", err, b)
	}
	if err := os.WriteFile(filepath.Join(dir, ".anchors", "cache", "carried.json"), []byte(fmt.Sprintf(`{%q:%v}`, key, !first)), 0o644); err != nil {
		t.Fatal(err)
	}
	if contentCarried(dir, "production", []string{"develop"}) == first {
		t.Error("the kept answer is read, not asked again")
	}
}
