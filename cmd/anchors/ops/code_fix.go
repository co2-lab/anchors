// @anchors
//   code: CFCCD
//   ref: CDFXC

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/recode"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/spf13/cobra"
)

// CodeFixReport is `anchors code fix --json`: the codes that leave Anchors' rules, the code
// each takes, and whether they were written.
type CodeFixReport struct {
	Protocol string         `json:"protocol"`
	Applied  bool           `json:"applied"`
	Fixes    []gate.CodeFix `json:"fixes"`
	// Skipped are the fixes --only or --skip left out; Manual are the codes no rule fixes.
	Skipped []gate.CodeFix `json:"skipped"`
	Manual  []gate.CodeFix `json:"manual"`
	// Bare are the bare mentions of a renamed own code left as written, for a person to judge.
	Bare []string `json:"bare"`
}

// CodeFixProtocol is the version of the report's shape.
const CodeFixProtocol = "anchors.codefix/v1"

func newCodeFixCmd() *cobra.Command {
	var root string
	var dry, asJSON bool
	var only, skip []string
	cmd := &cobra.Command{
		Use:   "fix",
		Short: "Rewrite every code that leaves Anchors' rules into the code the rules give",
		Long: `Lists every code the code-conforms gate charges and the code that replaces it, and
writes them:

  • a file's own code that is not the generator's for the file — renamed across the
    project, as recode does: the header, the rule and scenario codes, the cited mentions;
  • a rule's or scenario's code out of the grammar (WDGTX-B1, wdgtx-B01, WDGTX-B01#2) —
    rewritten where it is written, as the code it stands for (WDGTX-B01, WDGTX-B01#02).

What no rule can fix is listed apart, with what a person decides: a number past 99, a token
that would merge two rules, a rule defined under another unit's code. A code chosen by hand
with ` + "`@code-chosen: <why>`" + ` in its header is no fix.

  anchors code fix --dry                       # list, write nothing
  anchors code fix                             # fix everything
  anchors code fix --only MRNJS,'src/**'       # fix only these codes or paths
  anchors code fix --skip WDGTX-B100           # fix everything else

--only and --skip take codes (the wrong one as written), paths and path globs; --skip wins.
The map is rebuilt after writing.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load %s: %w%s", config.DefaultFile, err, config.InitHint(err))
			}
			mapPath := filepath.Join(absRoot, mapx.DefaultPath)
			g, err := mapx.Load(mapPath)
			if err != nil {
				return fmt.Errorf("read the map (%s) — run `anchors map build` first: %w", mapx.DefaultPath, err)
			}
			rep := planCodeFix(gate.PlanCodeFixes(absRoot, cfg, g), only, skip)
			if !dry && len(rep.Fixes) > 0 {
				bare, err := applyCodeFixes(absRoot, cfg, rep.Fixes)
				if err != nil {
					return err
				}
				rep.Bare, rep.Applied = bare, true
				if err := rebuildMapAfterFix(absRoot, cfg, mapPath); err != nil {
					return err
				}
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(rep)
			}
			fmt.Print(codeFixText(rep, dry))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&dry, "dry", false, "list the fixes, write nothing")
	cmd.Flags().StringSliceVar(&only, "only", nil, "fix only these codes, paths or path globs")
	cmd.Flags().StringSliceVar(&skip, "skip", nil, "leave these codes, paths or path globs as written")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the report as "+CodeFixProtocol)
	return cmd
}

// planCodeFix splits the plan: what is written, what --only and --skip leave out, and what no
// rule fixes.
func planCodeFix(all []gate.CodeFix, only, skip []string) CodeFixReport {
	rep := CodeFixReport{Protocol: CodeFixProtocol, Fixes: []gate.CodeFix{}, Skipped: []gate.CodeFix{},
		Manual: []gate.CodeFix{}, Bare: []string{}}
	for _, f := range all {
		switch {
		case f.New == "":
			rep.Manual = append(rep.Manual, f)
		case matchesAnyFix(f, skip), len(only) > 0 && !matchesAnyFix(f, only):
			rep.Skipped = append(rep.Skipped, f)
		default:
			rep.Fixes = append(rep.Fixes, f)
		}
	}
	return rep
}

// matchesAnyFix says a fix is named by one of the entries: its wrong code as written, its
// path, or a glob over its path (`**` crossing folders).
func matchesAnyFix(f gate.CodeFix, entries []string) bool {
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if e == f.Old || e == f.Path || globMatch(e, f.Path) {
			return true
		}
	}
	return false
}

// globMatch matches a path glob where `**` stands for any folders.
func globMatch(glob, p string) bool {
	if !strings.Contains(glob, "**") {
		ok, _ := path.Match(glob, p)
		return ok
	}
	head, tail, _ := strings.Cut(glob, "**")
	if !strings.HasPrefix(p, head) {
		return false
	}
	rest := strings.TrimPrefix(p, head)
	tail = strings.TrimPrefix(tail, "/")
	if tail == "" {
		return true
	}
	parts := strings.Split(rest, "/")
	for i := range parts {
		if globMatch(tail, strings.Join(parts[i:], "/")) {
			return true
		}
	}
	return false
}

// applyCodeFixes writes the fixes: the own codes renamed across the project in one walk, as
// a migration renames them, then each sub-code rewritten in the files it is written in. It
// returns the bare mentions of a renamed code left as written.
func applyCodeFixes(root string, cfg *config.Config, fixes []gate.CodeFix) ([]string, error) {
	var pairs [][2]string
	units := map[string]string{}
	subs := map[string]map[string]string{} // path → token → code
	for _, f := range fixes {
		switch f.Kind {
		case "own":
			pairs = append(pairs, [2]string{f.Old, f.New})
			if f.Unit {
				units[f.Old] = f.New
			}
		case "sub":
			if subs[f.Path] == nil {
				subs[f.Path] = map[string]string{}
			}
			subs[f.Path][f.Old] = f.New
		}
	}
	// Sub-codes first: their prefix is a unit's code, and a unit renamed after them carries
	// them along as the rule codes they now are.
	for p, set := range subs {
		full := filepath.Join(root, filepath.FromSlash(p))
		raw, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		if out, n := gate.RewriteSubCodes(string(raw), set); n > 0 {
			if err := os.WriteFile(full, []byte(out), 0o644); err != nil {
				return nil, err
			}
		}
	}
	bare := []string{}
	if len(pairs) == 0 {
		return bare, nil
	}
	rc := config.Recode{}
	if cfg.Recode != nil {
		rc = *cfg.Recode
	}
	patterns := append(append([]string(nil), rc.FilePatterns...), "**/*{{code}}*")
	batch, err := recode.BuildBatchCited(root, cfg, pairs, patterns)
	if err != nil {
		return nil, err
	}
	if err := batch.Apply(root); err != nil {
		return nil, err
	}
	for _, p := range pairs {
		for file, ms := range batch.Bare[p[0]] {
			for _, m := range ms {
				bare = append(bare, fmt.Sprintf("%s:%d  %s  — %s", file, m.Line, p[0], m.Text))
			}
		}
	}
	sort.Strings(bare)
	// A unit's code is also the prefix of the testIDs the project derives from it
	// (`recode.test_id`), as `recode` rewrites them.
	if rc.TestID != "" && len(units) > 0 {
		files, err := scan.Walk(root, cfg)
		if err != nil {
			return bare, err
		}
		for _, f := range files {
			full := filepath.Join(root, filepath.FromSlash(f.Path))
			raw, err := os.ReadFile(full)
			if err != nil {
				continue
			}
			content, total := string(raw), 0
			for old, nw := range units {
				var n int
				content, n = recode.RewriteTestIDs(content, recode.TestIDPrefix(old, rc.TestID), recode.TestIDPrefix(nw, rc.TestID))
				total += n
			}
			if total > 0 {
				if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
					return bare, err
				}
			}
		}
	}
	return bare, nil
}

// rebuildMapAfterFix rebuilds the map from the headers, keeping what the old map stamped.
func rebuildMapAfterFix(root string, cfg *config.Config, mapPath string) error {
	files, err := scan.Walk(root, cfg)
	if err != nil {
		return fmt.Errorf("map rebuild (scan): %w", err)
	}
	g := mapx.Build(files, cfg, gitmeta.AllCommitDates(root))
	return mapx.WithLock(mapPath, func() error {
		if before, err := mapx.Load(mapPath); err == nil {
			mapx.FollowMoves(g, before, gitmeta.Renames(root))
			mapx.PreserveStamps(g, before)
			g.Flow = before.Flow
		}
		return mapx.Save(g, mapPath)
	})
}

// codeFixText is the report for a person.
func codeFixText(rep CodeFixReport, dry bool) string {
	var b strings.Builder
	if len(rep.Fixes)+len(rep.Skipped)+len(rep.Manual) == 0 {
		return "every code follows Anchors' rules\n"
	}
	verb := "fixed"
	if !rep.Applied {
		verb = "to fix"
	}
	section := func(title string, fs []gate.CodeFix, line func(gate.CodeFix) string) {
		if len(fs) == 0 {
			return
		}
		fmt.Fprintf(&b, "%s (%d):\n", title, len(fs))
		for _, f := range fs {
			fmt.Fprintf(&b, "  %s\n", line(f))
		}
	}
	arrow := func(f gate.CodeFix) string {
		return fmt.Sprintf("%-14s → %-14s %s:%d", f.Old, f.New, f.Path, f.Line)
	}
	section(verb, rep.Fixes, arrow)
	section("left out (--only/--skip)", rep.Skipped, arrow)
	section("no automatic fix", rep.Manual, func(f gate.CodeFix) string {
		return fmt.Sprintf("%-14s %s:%d — %s", f.Old, f.Path, f.Line, f.Why)
	})
	if len(rep.Bare) > 0 {
		fmt.Fprintf(&b, "bare mentions left as written (%d) — a word with the same letters is no code; rewrite the ones that cite it:\n", len(rep.Bare))
		for _, m := range rep.Bare {
			fmt.Fprintf(&b, "  %s\n", m)
		}
	}
	if dry {
		b.WriteString("(--dry — nothing was written)\n")
	} else if rep.Applied {
		b.WriteString("map rebuilt — check it with `anchors check --all`\n")
	}
	return b.String()
}
