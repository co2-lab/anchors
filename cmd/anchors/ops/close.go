// @anchors
//   code: CLCMC
//   ref: CLSPC

package ops

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/internal/config"
)

// closeStep is one step of closing a piece of work: what it says, and the anchors or git
// command line it runs.
type closeStep struct {
	Name string
	Argv []string // argv[0] is "anchors" (this binary) or "git"
}

// closeRunner runs a step at the root, its output going to w; a variable so tests stand in.
var closeRunner = func(root string, argv []string, w io.Writer) error {
	name := argv[0]
	if name == "anchors" {
		self, err := os.Executable()
		if err != nil {
			return err
		}
		name = self
	}
	c := exec.Command(name, argv[1:]...)
	c.Dir, c.Stdout, c.Stderr, c.Stdin = root, w, w, os.Stdin
	return c.Run()
}

// stagedFiles are the files the index holds against HEAD; a variable so tests stand in.
var stagedFiles = func(root string) ([]string, error) {
	out, err := exec.Command("git", "-C", root, "diff", "--cached", "--relative", "--name-only", "--diff-filter=ACMR").Output()
	if err != nil {
		return nil, fmt.Errorf("git diff --cached: %w", err)
	}
	return strings.Fields(string(out)), nil
}

// hooksInstalled says whether the repository's pre-commit is the one Anchors writes: then the
// commit itself runs the gates, and the close does not run them a second time.
var hooksInstalled = func(root string) bool {
	out, err := exec.Command("git", "-C", root, "rev-parse", "--path-format=absolute", "--git-path", "hooks/pre-commit").Output()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(strings.TrimSpace(string(out)))
	return err == nil && bytes.Contains(b, []byte(hookMarker))
}

// testsDeclared says whether anchors.yaml declares a suite that can run a change's impact path.
func testsDeclared(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	for _, s := range cfg.Tests {
		if strings.TrimSpace(s.RunChanged) != "" {
			return true
		}
	}
	return false
}

// closePlan is the steps that close what is staged, in order: the tests the change can break,
// the gates (when the commit's own hook will not run them), and the commit.
func closePlan(files []string, msgFile string, tests, hooks bool) []closeStep {
	var steps []closeStep
	if tests {
		steps = append(steps, closeStep{"tests", append([]string{"anchors", "test", "--skip-fresh", "--changed"}, files...)})
	}
	if !hooks {
		steps = append(steps,
			closeStep{"touch", []string{"anchors", "touch", "--staged"}},
			closeStep{"gates", []string{"anchors", "verify", "--phase", "pre-commit", "--staged", "--no-record"}})
	}
	return append(steps, closeStep{"commit", []string{"git", "commit", "-F", msgFile}})
}

func newCloseCmd() *cobra.Command {
	var root, message, file string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "close -m <message> | -F <file>",
		Short: "Close what is staged in one command: the message, the tests a change can break, the gates, the commit",
		Long: `Commits what is staged, after what a commit would refuse and what the change can break:

  1. the message, as the commit-msg hook reads it (subject, Bug footer, waivers) — refused
     at once, before anything runs;
  2. the tests the staged files can break (` + "`anchors test --changed <files>`" + `), when anchors.yaml
     declares a suite with ` + "`run_changed:`" + ` — skipped, saying so, when every test the change can
     break already holds passing evidence at the staged tree (a run elsewhere, ingested;
     ` + "`--skip-fresh`" + `), the evidence gates still guarding the commit;
  3. the gates of the pre-commit phase — by the commit's own hook when ` + "`anchors install-hooks`" + `
     installed it, else here (` + "`anchors touch --staged`" + `, ` + "`anchors verify --phase pre-commit --staged`" + `);
  4. ` + "`git commit -F`" + ` with the message.

It stops at the first step that fails and says which, with what it printed. It never stages:
` + "`git add <files>`" + ` first — only what you staged is closed. --dry-run says the steps and runs none.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if (message == "") == (file == "") {
				return fmt.Errorf("give the commit message with -m \"<message>\" or -F <file> (one of them)")
			}
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			msg := message
			if file != "" {
				b, err := os.ReadFile(file)
				if err != nil {
					return fmt.Errorf("-F: %w", err)
				}
				msg = string(b)
			}
			if probs := messageProblems(msg, absRoot); len(probs) > 0 {
				return fmt.Errorf("the commit-msg hook would refuse this message — fix it first:\n  %s", strings.Join(probs, "\n  "))
			}
			files, err := stagedFiles(absRoot)
			if err != nil {
				return err
			}
			if len(files) == 0 {
				return fmt.Errorf("nothing is staged — `git add <files>` what this work changed (only those), then close again")
			}
			cfg, _ := config.Load(filepath.Join(absRoot, config.DefaultFile))
			msgFile := file
			if msgFile == "" {
				f, err := os.CreateTemp("", "anchors-close-*.txt")
				if err != nil {
					return err
				}
				defer os.Remove(f.Name())
				if _, err := f.WriteString(msg); err != nil {
					f.Close()
					return err
				}
				f.Close()
				msgFile = f.Name()
			} else if abs, err := filepath.Abs(file); err == nil {
				msgFile = abs
			}
			hooks := hooksInstalled(absRoot)
			steps := closePlan(files, msgFile, testsDeclared(cfg), hooks)
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "· close: %d staged file(s)", len(files))
			if !testsDeclared(cfg) {
				fmt.Fprint(w, "; no suite declares `run_changed:`, so no tests run here")
			}
			if hooks {
				fmt.Fprint(w, "; the commit's hook runs the gates")
			}
			fmt.Fprintln(w)
			for i, s := range steps {
				if dryRun {
					fmt.Fprintf(w, "  %d. %-7s %s\n", i+1, s.Name, strings.Join(s.Argv, " "))
					continue
				}
				fmt.Fprintf(w, "━━━ close %d/%d: %s ━━━\n", i+1, len(steps), s.Name)
				if err := closeRunner(absRoot, s.Argv, w); err != nil {
					return fmt.Errorf("close stopped at %s (%s): %w — fix what it printed above, then close again", s.Name, strings.Join(s.Argv, " "), err)
				}
			}
			if !dryRun {
				fmt.Fprintln(w, "✓ closed: committed")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVarP(&message, "message", "m", "", "the commit message")
	cmd.Flags().StringVarP(&file, "file", "F", "", "read the commit message from this file")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "say the steps, run none")
	return cmd
}
