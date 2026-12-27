// @anchors
//   code: PSTND
//   ref: PSTNE

package quality

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/declare"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/journal"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/position"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

func newPositionCmd() *cobra.Command {
	var root, base string
	var card int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "position [file...]",
		Short: "Where the work on these files stands now: the step, what bars, what was waived, what waits",
		Long: `Computes, on each call and storing nothing, where the work on some files stands:

  step       the process step the latest journal run on these files was the work of,
             and its ways out (anchors.process/v1)
  units      for each unit of the files: the files the map is behind on, what the last
             check said of them — what bars by gate, what informs, what a waiver spared
             and by whom, the judgments that wait —, whether a file changed after that
             check, and whether the unit's spec was committed after its code

With no file, the files the branch changed: since it left --base (the remote's default
branch, else main), and what is not committed yet.

--json prints anchors.position/v1 (protocols/anchors.position.v1.schema.json). No turn
count, no durations: whoever keeps the journal's history derives those.`,
		Example: `  anchors position                       the branch's files
  anchors position src/login.ts --json   one file, for a reader
  anchors position --card 303 --json     the same, tagged with the card`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, _ := config.Load(filepath.Join(absRoot, config.DefaultFile))
			files := args
			if len(files) == 0 {
				files = branchFiles(absRoot, base)
			}
			for i, f := range files {
				if filepath.IsAbs(f) {
					if rel, err := filepath.Rel(absRoot, f); err == nil {
						f = rel
					}
				}
				files[i] = filepath.ToSlash(filepath.Clean(f))
			}
			in := positionInputs(absRoot, cfg, files)
			if card != 0 {
				marks, err := declare.Read(absRoot, strconv.Itoa(card))
				if err != nil {
					return err
				}
				in.Marks = marks
			}
			p := position.Compute(in)
			p.Card = card
			if out, err := exec.Command("git", "-C", absRoot, "rev-parse", "HEAD", "--abbrev-ref", "HEAD").Output(); err == nil {
				if l := strings.Fields(string(out)); len(l) == 2 {
					p.Commit, p.Ref = l[0], l[1]
				}
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(p)
			}
			printPosition(p)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&base, "base", "", "the branch the work left, for the files it changed (default: the remote's default branch, else main)")
	cmd.Flags().IntVar(&card, "card", 0, "the card the work is for, carried in the answer")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print anchors.position/v1, for a reader")
	return common.TakesFiles(cmd)
}

// positionInputs reads what the position is computed from.
func positionInputs(root string, cfg *config.Config, files []string) position.Inputs {
	in := position.Inputs{Files: files, Now: time.Now(), Commits: gitmeta.AllCommitDates(root)}
	if g, err := mapx.Load(filepath.Join(root, mapx.DefaultPath)); err == nil {
		in.Graph = g
	}
	in.CurrentRev = func(p string) (string, bool) {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			return "", false
		}
		return scan.ShortHash(b), true
	}
	in.Modified = func(p string) (time.Time, bool) {
		st, err := os.Stat(filepath.Join(root, p))
		if err != nil {
			return time.Time{}, false
		}
		return st.ModTime(), true
	}
	// The newer of the two last checks, of the changed files or of all.
	for _, all := range []bool{false, true} {
		b, err := checklog.ReadLast(root, all)
		if err != nil {
			continue
		}
		var lc LastCheck
		if json.Unmarshal(b, &lc) != nil {
			continue
		}
		at, err := time.Parse(time.RFC3339, lc.CheckedAt)
		if err != nil || !at.After(in.CheckAt) {
			continue
		}
		in.CheckAt, in.Findings = at, nil
		for _, f := range lc.Findings {
			in.Findings = append(in.Findings, position.Finding{Gate: f.Gate, Target: f.Target, Verdict: f.Verdict, WaivedBy: f.WaivedBy, Blocks: f.Blocks})
		}
	}
	if l, err := journal.Read(journal.Dir(root), "", 0); err == nil {
		in.Runs = l.Runs
	}
	in.LastMessage = func(p string) string {
		out, err := exec.Command("git", "-C", root, "log", "-1", "--format=%B", "--", p).Output()
		if err != nil {
			return ""
		}
		return string(out)
	}
	if r, err := flowx.Read(root, flowx.Options{BeforePlan: cfg.BeforePlanFlows()}); err == nil {
		in.Flows = r
	}
	return in
}

// branchFiles are the files the branch changed since it left base, and what is not committed.
func branchFiles(root, base string) []string {
	if base == "" {
		base = "main"
		if out, err := exec.Command("git", "-C", root, "rev-parse", "--abbrev-ref", "origin/HEAD").Output(); err == nil {
			if b := strings.TrimSpace(string(out)); b != "" && b != "origin/HEAD" {
				base = b
			}
		}
	}
	seen := map[string]bool{}
	var out []string
	add := func(text string) {
		for _, l := range strings.Split(text, "\n") {
			if l = strings.TrimSpace(l); l != "" && !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	if mb, err := exec.Command("git", "-C", root, "merge-base", "HEAD", base).Output(); err == nil {
		if d, err := exec.Command("git", "-C", root, "diff", "--name-only", "--diff-filter=ACMR", strings.TrimSpace(string(mb))).Output(); err == nil {
			add(string(d))
		}
	}
	if d, err := exec.Command("git", "-C", root, "ls-files", "--others", "--exclude-standard").Output(); err == nil {
		add(string(d))
	}
	return out
}

func printPosition(p position.Position) {
	if len(p.Files) == 0 {
		fmt.Println("no file changed in this branch — name the files: anchors position <file>...")
		return
	}
	if s := p.Step; s != nil {
		fmt.Printf("step (from %s, %s, %s):\n", s.Command, s.Result, s.At.Local().Format("01-02 15:04"))
		for _, c := range s.Candidates {
			fmt.Printf("  %s — %s  [%s]\n", c.Code, c.Title, c.Flow)
			if len(s.Candidates) > 1 {
				continue // several steps run the same command: `anchors process next <step>` gives each one's exits
			}
			for _, e := range c.Exits {
				label := e.On
				if label == "" {
					label = "always"
				}
				fmt.Printf("      %-12s → %s %s\n", label, e.To, e.ToTitle)
			}
		}
		if len(s.Candidates) > 1 {
			fmt.Println("  (the same command is the work of each; `anchors process next <step>` gives its exits)")
		}
	} else {
		fmt.Println("step: no journaled run touched these files yet")
	}
	for _, u := range p.Units {
		fmt.Printf("\n%s  (%d file(s))\n", u.Code, len(u.Files))
		if len(u.MapBehind) > 0 {
			fmt.Printf("  ⚠ the map is behind on %s — anchors map build\n", strings.Join(u.MapBehind, ", "))
		}
		if c := u.Check; c != nil {
			if c.Behind {
				fmt.Printf("  ⚠ a file changed after the last check (%s) — check again\n", c.At)
			}
			for _, g := range c.Blocking {
				fmt.Printf("  ✗ %s: %d blocking\n", g.Gate, g.Count)
			}
			for _, w := range c.Waived {
				fmt.Printf("  ⏭ %s waived on %s by %s\n", w.Gate, w.Target, w.By)
			}
			if c.Judgments > 0 {
				fmt.Printf("  ? %d judgment(s) wait — anchors judge --pending\n", c.Judgments)
			}
			if len(c.Blocking) == 0 && !c.Behind {
				fmt.Println("  ✓ nothing bars in the last check")
			}
		} else {
			fmt.Println("  · no check kept yet — anchors check --changed <file>")
		}
		if s := u.SpecAfter; s != nil {
			if s.Declared {
				fmt.Printf("  ↺ the spec %s was committed after its code %s, declared on purpose (spec-follows-code)\n", s.Spec, s.Code)
			} else {
				fmt.Printf("  ↺ the spec %s was committed after its code %s — on purpose? say it: [spec-follows-code@%s: why]\n", s.Spec, s.Code, u.Code)
			}
		}
	}
	for _, m := range p.Marks {
		fmt.Printf("\nmark: %s %s by %s %s %s\n", m.Step, m.State, m.By, m.At.Local().Format("01-02 15:04"), m.Evidence)
	}
	if len(p.OutsideMap) > 0 {
		fmt.Printf("\noutside the map: %s\n", strings.Join(p.OutsideMap, ", "))
	}
}
