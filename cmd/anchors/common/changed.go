// @anchors
//   code: CHNGD
//   ref: CMCLC

package common

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// FromDiff is the value `--changed` takes when it is given no file: the files the worktree
// changed. An agent wrote `--changed` with twenty paths, or `$(git diff --name-only)`, before
// each check (measured on a project's sessions); the flag alone now says it.
const FromDiff = "+git-diff"

// ChangedFlagDefault lets a `--changed` flag stand alone, meaning the files the worktree
// changed. `--changed a b` still reads a and b: they join the list as the files after the flags.
func ChangedFlagDefault(cmd *cobra.Command) {
	if f := cmd.Flags().Lookup("changed"); f != nil {
		f.NoOptDefVal = FromDiff
	}
}

// ChangedVsHEAD are the project's files the worktree changed against HEAD — staged or not —,
// and the untracked ones git does not ignore; deleted files are not among them. Every path is
// the project root's: `--relative` names them from the root, and drops the ones outside it.
func ChangedVsHEAD(root string) ([]string, error) {
	var lists [][]string
	out, err := exec.Command("git", "-C", root, "diff", "HEAD", "--relative", "--name-only", "--diff-filter=ACMR").Output()
	if err != nil {
		return nil, fmt.Errorf("git diff HEAD: %w", err)
	}
	lists = append(lists, strings.Fields(string(out)))
	out, err = exec.Command("git", "-C", root, "ls-files", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	lists = append(lists, strings.Fields(string(out)))
	seen := map[string]bool{}
	var files []string
	for _, l := range lists {
		for _, f := range l {
			if !seen[f] {
				seen[f] = true
				files = append(files, f)
			}
		}
	}
	sort.Strings(files)
	return files, nil
}

// ResolveChanged is the list `--changed` names: without FromDiff, the list as it is; with it
// and no other file, the files the worktree changed (said on stderr, with how many); with
// other files, those — they were the flag's own, read as the files after it.
func ResolveChanged(root string, changed []string) ([]string, error) {
	var files []string
	diff := false
	for _, c := range changed {
		if c == FromDiff {
			diff = true
			continue
		}
		files = append(files, c)
	}
	if !diff || len(files) > 0 {
		return files, nil
	}
	got, err := ChangedVsHEAD(root)
	if err != nil {
		return nil, err
	}
	if len(got) == 0 {
		return nil, fmt.Errorf("--changed with no file takes what the worktree changed, and nothing changed against HEAD — name the files, or use --all")
	}
	fmt.Fprintf(os.Stderr, "· --changed: the %d file(s) the worktree changed against HEAD\n", len(got))
	return got, nil
}
