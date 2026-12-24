// @anchors
//   code: BDTBR
//   ref: BRDSB

package ops

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

// conflictRepo is a repository where review and production change the same line of one file,
// and production also adds a file of its own.
func conflictRepo(t *testing.T) string {
	t.Helper()
	dir := newGitRepo(t)
	git := func(args ...string) {
		if out, err := runGit(dir, args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("app.go", "package app\n\nconst limit = 1\n")
	git("add", "app.go")
	git("commit", "-q", "-m", "base")
	git("branch", "review")
	git("branch", "production")
	git("checkout", "-q", "production")
	write("app.go", "package app\n\nconst limit = 2\n")
	write("fix.go", "package app\n")
	git("add", ".")
	git("commit", "-q", "-m", "fix: limit (#70)")
	git("checkout", "-q", "review")
	write("app.go", "package app\n\nconst limit = 3\n")
	git("commit", "-q", "-am", "feat: limit")
	git("checkout", "-q", "main")
	return dir
}

func TestBranchDistance(t *testing.T) {
	t.Run("BRDSB-B01: The distance says each side's commits the other lacks, and the files their merge would leave in conflict", func(t *testing.T) {
		dir := conflictRepo(t)
		d := branchDistance(dir, "production", "review", "refs/heads/production", "refs/heads/review")
		if d.FromAhead != 1 || d.ToAhead != 1 || len(d.Conflicts) != 1 || d.Conflicts[0] != "app.go" || d.Unknown != "" {
			t.Errorf("%+v", d)
		}
		clean, _ := propagationRepo(t)
		if d := branchDistance(clean, "production", "review", "refs/heads/production", "refs/heads/review"); d.FromAhead != 3 || d.ToAhead != 0 || len(d.Conflicts) != 0 {
			t.Errorf("%+v", d)
		}
	})
	t.Run("BRDSB-B02: When the conflicts cannot be told, the distance says why", func(t *testing.T) {
		dir := conflictRepo(t)
		prev := mergeConflicts
		mergeConflicts = func(string, string, string) ([]string, error) {
			return nil, errors.New("git merge-tree --write-tree asks git 2.38 or newer")
		}
		defer func() { mergeConflicts = prev }()
		if d := branchDistance(dir, "production", "review", "refs/heads/production", "refs/heads/review"); !strings.Contains(d.Unknown, "2.38") {
			t.Errorf("%+v", d)
		}
		if d := branchDistance(dir, "production", "staging", "refs/heads/production", ""); d.Unknown == "" {
			t.Errorf("a branch the copy has not got: %+v", d)
		}
	})
	t.Run("BRDSB-B03: A stage's branch is measured against every branch the propagation ties it to", func(t *testing.T) {
		dir := conflictRepo(t)
		f := &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"production": {To: []string{"review"}}}}
		ds := stageDistances(dir, "origin", f, "production")
		if len(ds) != 1 || ds[0].To != "review" {
			t.Fatalf("%+v", ds)
		}
		if ds := stageDistances(dir, "origin", f, "review"); len(ds) != 1 || ds[0].To != "production" {
			t.Errorf("a destination is tied to its source too: %+v", ds)
		}
		if ds := stageDistances(dir, "origin", f, "main"); len(ds) != 0 {
			t.Errorf("a branch the propagation does not tie: %+v", ds)
		}
	})
	t.Run("BRDSB-B04: The stage's report says the distance, and goes to the CI's step summary", func(t *testing.T) {
		dir := conflictRepo(t)
		summary := filepath.Join(t.TempDir(), "summary.md")
		t.Setenv("GITHUB_STEP_SUMMARY", summary)
		f := &config.BranchFlow{Propagate: map[string]config.PropagateTargets{"production": {To: []string{"review"}}}}
		text := reportStageDistance(dir, f, "production")
		if !strings.Contains(text, "production ↔ review: 1 commit(s) only in production, 1 only in review") || !strings.Contains(text, "would conflict in 1 file(s): app.go") {
			t.Errorf("%s", text)
		}
		if b, _ := os.ReadFile(summary); !strings.Contains(string(b), "app.go") {
			t.Errorf("the step summary carries the report: %q", b)
		}
		if reportStageDistance(dir, &config.BranchFlow{}, "production") != "" {
			t.Error("no propagation, no report")
		}
	})
}

func TestBranchDistance_canRun(t *testing.T) {
	t.Run("BRDSB-B05: A stage's can-run reports its branch's distance", func(t *testing.T) {
		dir := conflictRepo(t)
		yaml := "version: 8\nbranch_flow:\n  propagate:\n    production: [review]\npipeline:\n  stages:\n    production-release:\n      branches: [production]\n      verify: \"true\"\n"
		if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		sha, _ := runGit(dir, "rev-parse", "production")
		t.Setenv("GITHUB_STEP_SUMMARY", "")
		err, out := runCmd(t, newPipelineCanRunCmd(), "--root", dir, "--branch", "production", "--sha", strings.TrimSpace(sha), "production-release")
		if err != nil || !strings.Contains(out, "production ↔ review") {
			t.Errorf("%v %s", err, out)
		}
	})
}

func TestMergeTree_outsideTheWorkTree(t *testing.T) {
	t.Run("BRDSB-B06: The merge in memory runs outside the work tree", func(t *testing.T) {})
	dir := conflictRepo(t)
	mark := filepath.Join(t.TempDir(), "seen")
	for _, kv := range [][]string{
		{"config", "merge.probe.driver", "ls -a >> '" + filepath.ToSlash(mark) + "'; cp %B %A"},
	} {
		if out, err := runGit(dir, kv...); err != nil {
			t.Fatalf("git %v: %v\n%s", kv, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitattributes"), []byte("app.go merge=probe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", ".gitattributes"}, {"commit", "-q", "-m", "attributes"}} {
		if out, err := runGit(dir, args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if _, err := mergeConflicts(dir, "review", "production"); err != nil {
		t.Fatal(err)
	}
	seen, err := os.ReadFile(mark)
	if err != nil {
		t.Fatalf("the project's merge driver ran in the merge: %v", err)
	}
	if strings.Contains(string(seen), "app.go") || !strings.Contains(string(seen), ".merge_file_") {
		t.Errorf("the driver runs in a folder of its own, with its temporary files, not in the work tree:\n%s", seen)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".merge_file_") {
			t.Errorf("a temporary file of the merge was left in the work tree: %s", e.Name())
		}
	}
}
