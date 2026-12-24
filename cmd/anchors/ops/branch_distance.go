// @anchors
//   code: BDCBR
//   ref: BRDSB

package ops

import (
	"fmt"
	"github.com/co2-lab/anchors/internal/shell"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// The distance between two branches: what each has that the other has not, and the files
// their merge would leave in conflict. A release that met thirty hotfixes nobody carried back
// learned the distance at the merge, as hours of conflicts; told at every release stage, the
// distance is known before the merge is due.

// Distance is how far two branches are from each other.
type Distance struct {
	From string `json:"from"`
	To   string `json:"to"`
	// FromAhead are the commits of From that To lacks; ToAhead those of To that From lacks.
	FromAhead int `json:"fromAhead"`
	ToAhead   int `json:"toAhead"`
	// Conflicts are the files the merge of From into To would leave in conflict, as git's own
	// merge computes it, without touching the working tree.
	Conflicts []string `json:"conflicts"`
	// Unknown says why the conflicts could not be told: a git older than 2.38, a branch the
	// copy does not have.
	Unknown string `json:"unknown,omitempty"`
}

// branchDistance measures the distance between two refs.
func branchDistance(root, from, to, fromRef, toRef string) Distance {
	d := Distance{From: from, To: to, Conflicts: []string{}}
	if fromRef == "" || toRef == "" {
		d.Unknown = "the copy has not got both branches"
		return d
	}
	if n, _, err := missingFrom(root, fromRef, toRef); err == nil {
		d.FromAhead = n
	}
	if n, _, err := missingFrom(root, toRef, fromRef); err == nil {
		d.ToAhead = n
	}
	files, err := mergeConflicts(root, fromRef, toRef)
	if err != nil {
		d.Unknown = err.Error()
		return d
	}
	d.Conflicts = files
	return d
}

// mergeConflicts are the files the merge of two refs would leave in conflict:
// `git merge-tree --write-tree --name-only` merges in memory and exits 1 when something
// conflicts, listing the files after the tree it wrote.
var mergeConflicts = func(root, a, b string) ([]string, error) {
	cmd, done, err := mergeTreeCmd(root, "--write-tree", "--name-only", "--no-messages", a, b)
	if err != nil {
		return nil, err
	}
	defer done()
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
			return nil, fmt.Errorf("git could not merge %s and %s in memory (the merge in memory asks git 2.40 or newer: merge-tree --write-tree and --attr-source)", refName(a), refName(b))
		}
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	files := []string{}
	seen := map[string]bool{}
	for _, l := range lines[1:] {
		if l = strings.TrimSpace(l); l != "" && !seen[l] {
			seen[l] = true
			files = append(files, l)
		}
	}
	sort.Strings(files)
	return files, nil
}

// mergeTreeCmd is `git merge-tree` over the repository at root, run from a folder of its own:
// a merge driver the project declares (the map's, the progress') runs in the merge too, and git
// writes its `.merge_file_*` where it is called from — in the work tree, the files appeared and
// vanished under a check reading it, which then failed (reported from a project). The
// attributes, and so the drivers, are HEAD's. done removes the folder.
func mergeTreeCmd(root string, args ...string) (*exec.Cmd, func(), error) {
	gd := exec.Command("git", "rev-parse", "--absolute-git-dir")
	gd.Dir = root
	out, err := gd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("git could not find the repository at %s: %w", root, err)
	}
	dir, err := os.MkdirTemp("", "anchors-merge-tree-")
	if err != nil {
		return nil, nil, err
	}
	// Out of the work tree git reads no .gitattributes, and the project's merge drivers would
	// not run — the map merged as text conflicts where the real merge does not: the
	// attributes are read from HEAD, the tree the work tree holds.
	cmd := exec.Command("git", append([]string{"--git-dir", strings.TrimSpace(string(out)), "--attr-source", "HEAD", "merge-tree"}, args...)...)
	cmd.Dir = dir
	cmd.Env = shell.WithoutRepoEnv(os.Environ())
	return cmd, func() { _ = os.RemoveAll(dir) }, nil
}

// stageDistances are the distances from a stage's branch to every branch the propagation ties
// it to — as a source or as a destination —, read as the copy has them.
func stageDistances(root, remote string, f *config.BranchFlow, branch string) []Distance {
	if f == nil {
		return nil
	}
	others := map[string]bool{}
	for from, t := range f.Propagate {
		for _, to := range t.To {
			switch {
			case config.BranchMatches(from, branch):
				others[to] = true
			case branch == to && !config.IsBranchPattern(from):
				others[from] = true // a pattern names no one branch to measure against
			}
		}
	}
	names := make([]string, 0, len(others))
	for o := range others {
		names = append(names, o)
	}
	sort.Strings(names)
	var out []Distance
	for _, o := range names {
		out = append(out, branchDistance(root, branch, o, branchRef(root, remote, branch), branchRef(root, remote, o)))
	}
	return out
}

// distanceText is the distances for a person; with a summary file — the CI's
// `$GITHUB_STEP_SUMMARY` —, the same lines go there too, as the stage's report.
func distanceText(ds []Distance) string {
	if len(ds) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("distance to the branches the propagation ties it to:\n")
	for _, d := range ds {
		fmt.Fprintf(&b, "  %s ↔ %s: %d commit(s) only in %s, %d only in %s", d.From, d.To, d.FromAhead, d.From, d.ToAhead, d.To)
		switch {
		case d.Unknown != "":
			fmt.Fprintf(&b, "; conflicts not told — %s\n", d.Unknown)
		case len(d.Conflicts) == 0:
			b.WriteString("; their merge conflicts in no file\n")
		default:
			shown := d.Conflicts
			if len(shown) > 10 {
				shown = shown[:10]
			}
			fmt.Fprintf(&b, "; their merge would conflict in %d file(s): %s", len(d.Conflicts), strings.Join(shown, ", "))
			if len(d.Conflicts) > len(shown) {
				fmt.Fprintf(&b, " and %d more", len(d.Conflicts)-len(shown))
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// reportStageDistance prints the stage branch's distances and appends them to the CI's step
// summary when there is one. It informs only.
func reportStageDistance(root string, f *config.BranchFlow, branch string) string {
	text := distanceText(stageDistances(root, "origin", f, branch))
	if text == "" {
		return ""
	}
	if p := os.Getenv("GITHUB_STEP_SUMMARY"); p != "" {
		if fh, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			_, _ = fmt.Fprintf(fh, "```\n%s```\n", text)
			_ = fh.Close()
		}
	}
	return text
}
