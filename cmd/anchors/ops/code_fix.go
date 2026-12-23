// @anchors
//   code: CFCCD
//   ref: CDFXC

package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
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
	// Kept are the cited mentions of a renamed code in a file the fix does not write — one
	// --skip names, or the history (the progress file, the push reviews) —: left as written,
	// they now cite the old code.
	Kept []string `json:"kept"`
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

What no rule can fix is listed apart, with what a person decides: a number past 999, a token
that would merge two rules, a rule defined under another unit's code. A code chosen by hand
with ` + "`@code-chosen: <why>`" + ` in its header is no fix.

  anchors code fix --dry                       # list, write nothing
  anchors code fix                             # fix everything
  anchors code fix --only WDGTX,'src/**'       # fix only these codes or paths
  anchors code fix --skip WDGTX-B1000          # fix everything else

--only and --skip take codes (the wrong one as written), paths and path globs; --skip wins.
A renamed code follows its mentions across the project, except into a file --skip names and
the history — the progress file and the push reviews, which say what was, under the code of
the time: those are left as written and listed, with the bare mentions, file:line, in --dry
too. The map is rebuilt after writing.`,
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
			if len(rep.Fixes) > 0 {
				keep := keptFiles(cfg, skip)
				if dry {
					rep.Bare, rep.Kept, err = mentionsOfFixes(absRoot, cfg, rep.Fixes, keep)
					if err != nil {
						return err
					}
				} else {
					bare, kept, done, err := applyCodeFixes(absRoot, cfg, rep.Fixes, keep)
					if err != nil {
						return err
					}
					rep.Bare, rep.Kept, rep.Applied = bare, kept, true
					if err := rebuildMapAfterFix(absRoot, cfg, mapPath, done); err != nil {
						return err
					}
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
		Manual: []gate.CodeFix{}, Bare: []string{}, Kept: []string{}}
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
// fixesDone is what applying the fixes did, for the rebuilt map to carry: the codes renamed and
// the governed files rewritten, at the path each ends at.
type fixesDone struct {
	renamed map[string]string
	written map[string]bool
}

func applyCodeFixes(root string, cfg *config.Config, fixes []gate.CodeFix, keep func(string) bool) ([]string, []string, fixesDone, error) {
	done := fixesDone{renamed: map[string]string{}, written: map[string]bool{}}
	kept := &[]string{}
	bare, err := applyCodeFixesTo(root, cfg, fixes, &done, keep, kept)
	sort.Strings(*kept)
	return bare, *kept, done, err
}

// keptFiles says which files a fix never writes: the paths and globs --skip names, and the
// history — the progress file and the push reviews, which say what was under the code of
// the time (reported from a project: a fix rewrote 38 old reviews, and the progress file's
// sum no longer matched).
func keptFiles(cfg *config.Config, skip []string) func(string) bool {
	history := isHistory(cfg)
	return func(p string) bool { return history(p) || matchesAnyFix(gate.CodeFix{Path: p}, skip) }
}

// isHistory says a file is the progress file or a push review.
func isHistory(cfg *config.Config) func(string) bool {
	reviews := config.DefaultReviewFile
	if cfg != nil && cfg.PushReview != nil {
		reviews = cfg.PushReview.ReviewsPath()
	}
	return func(p string) bool {
		return p == progress.FileName || p == reviews || (strings.HasSuffix(reviews, "/") && strings.HasPrefix(p, reviews))
	}
}

// keptReport is what a kept file leaves behind: in history, one line saying how many mentions
// stay under the old code — nothing there is to fix —; in a file --skip names, each line, to
// fix by hand.
func keptReport(cfg *config.Config) func(path, before, after string) []string {
	history := isHistory(cfg)
	return func(path, before, after string) []string {
		lines := keptLines(path, before, after)
		if len(lines) == 0 || !history(path) {
			return lines
		}
		return []string{fmt.Sprintf("%s  — history, %d line(s) still under the old code", path, len(lines))}
	}
}

// keptLines are the lines a rewrite would change in a file the fix keeps, for the report.
func keptLines(path, before, after string) []string {
	if before == after {
		return nil
	}
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	var out []string
	for i := range a {
		if i < len(b) && a[i] != b[i] {
			out = append(out, fmt.Sprintf("%s:%d  — %s", path, i+1, strings.TrimSpace(a[i])))
		}
	}
	return out
}

// mentionsOfFixes is what the fixes would leave behind, without writing: the bare mentions
// of each renamed code and the cited ones in the files kept.
func mentionsOfFixes(root string, cfg *config.Config, fixes []gate.CodeFix, keep func(string) bool) ([]string, []string, error) {
	var pairs [][2]string
	for _, f := range fixes {
		if f.Kind == "own" {
			pairs = append(pairs, [2]string{f.Old, f.New})
		}
	}
	bare, kept := []string{}, []string{}
	if len(pairs) == 0 {
		return bare, kept, nil
	}
	report := keptReport(cfg)
	batch, err := recode.BuildBatchCited(root, cfg, pairs, nil)
	if err != nil {
		return nil, nil, err
	}
	for _, fc := range batch.Files {
		if keep(fc.Path) {
			if raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(fc.Path))); err == nil {
				kept = append(kept, report(fc.Path, string(raw), fc.NewContent)...)
			}
		}
	}
	bare = bareOf(batch, pairs)
	cited := ungovernedRewrite(pairs)
	for _, rel := range ungovernedFiles(root, cfg) {
		if !keep(rel) {
			continue
		}
		if b, ok := readText(filepath.Join(root, filepath.FromSlash(rel))); ok {
			kept = append(kept, report(rel, b, cited(rel, b))...)
		}
	}
	sort.Strings(kept)
	return bare, kept, nil
}

// bareOf lists the bare mentions the batch left, file:line, code and the line.
func bareOf(batch *recode.Batch, pairs [][2]string) []string {
	bare := []string{}
	for _, p := range pairs {
		for file, ms := range batch.Bare[p[0]] {
			for _, m := range ms {
				bare = append(bare, fmt.Sprintf("%s:%d  %s  — %s", file, m.Line, p[0], m.Text))
			}
		}
	}
	sort.Strings(bare)
	return bare
}

func applyCodeFixesTo(root string, cfg *config.Config, fixes []gate.CodeFix, done *fixesDone, keep func(string) bool, kept *[]string) ([]string, error) {
	var pairs [][2]string
	units := map[string]string{}
	subs := map[string]map[string]string{} // path → token → code
	for _, f := range fixes {
		switch f.Kind {
		case "own":
			pairs = append(pairs, [2]string{f.Old, f.New})
			done.renamed[f.Old] = f.New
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
			done.written[p] = true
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
	files := batch.Files[:0]
	for _, fc := range batch.Files {
		if !keep(fc.Path) {
			files = append(files, fc)
			continue
		}
		if raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(fc.Path))); err == nil {
			*kept = append(*kept, keptReport(cfg)(fc.Path, string(raw), fc.NewContent)...)
		}
	}
	batch.Files = files
	renames := batch.Renames[:0]
	for _, r := range batch.Renames {
		if keep(r.From) {
			*kept = append(*kept, r.From+"  — the file's name carries the code; not renamed")
			continue
		}
		renames = append(renames, r)
	}
	batch.Renames = renames
	if err := batch.Apply(root); err != nil {
		return nil, err
	}
	moved := map[string]string{}
	for _, r := range batch.Renames {
		moved[r.From] = r.To
	}
	for p := range done.written {
		if t, ok := moved[p]; ok {
			delete(done.written, p)
			done.written[t] = true
		}
	}
	for _, fc := range batch.Files {
		if t, ok := moved[fc.Path]; ok {
			done.written[t] = true
		} else {
			done.written[fc.Path] = true
		}
	}
	bare = bareOf(batch, pairs)
	if err := sweepUngoverned(root, cfg, pairs, keep, kept); err != nil {
		return bare, err
	}
	// A unit's code is also the prefix of the testIDs the project derives from it
	// (`recode.test_id`), as `recode` rewrites them.
	if rc.TestID != "" && len(units) > 0 {
		files, err := scan.Walk(root, cfg)
		if err != nil {
			return bare, err
		}
		for _, f := range files {
			if keep(f.Path) {
				continue
			}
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
				done.written[f.Path] = true
			}
		}
	}
	return bare, nil
}

// sweepUngoverned follows the renamed codes into the files the map does not govern: the
// configuration, where a code is cited as one (a coordinating spec's `code:`), and every other
// versioned text file — the progress file, a runner script —, where only the rule and scenario
// codes follow (`DNTDD-W01`), never a bare code, which there is as likely a word. The map is
// rebuilt after, and left out here. Only the files git tracks are read.
func sweepUngoverned(root string, cfg *config.Config, pairs [][2]string, keep func(string) bool, kept *[]string) error {
	cited := ungovernedRewrite(pairs)
	for _, rel := range ungovernedFiles(root, cfg) {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		b, ok := readText(abs)
		if !ok {
			continue
		}
		out := cited(rel, b)
		if out == b {
			continue
		}
		if keep(rel) {
			*kept = append(*kept, keptReport(cfg)(rel, b, out)...)
			continue
		}
		if err := writeKeepingMode(abs, out); err != nil {
			return err
		}
	}
	return nil
}

// ungovernedRewrite is how a renamed code is followed into a file the map does not govern:
// in the configuration, wherever it is cited as a code; elsewhere, only its rule codes.
func ungovernedRewrite(pairs [][2]string) func(rel, content string) string {
	to := map[string]string{}
	for _, p := range pairs {
		to[p[0]] = p[1]
	}
	set := recode.NewCitedSet(to)
	return func(rel, content string) string {
		if rel == config.DefaultFile {
			out, _, _ := set.Rewrite(content)
			return out
		}
		out, _ := set.RewriteRuleCodes(content)
		return out
	}
}

// ungovernedFiles are the configuration and the versioned files the map does not govern.
func ungovernedFiles(root string, cfg *config.Config) []string {
	files, err := scan.Walk(root, cfg)
	if err != nil {
		return nil
	}
	governed := map[string]bool{mapx.DefaultPath: true, mapx.SignalsFile: true, config.DefaultFile: true}
	for _, f := range files {
		governed[f.Path] = true
	}
	out := []string{config.DefaultFile}
	for _, rel := range trackedFiles(root) {
		if !governed[rel] && !mapx.IsSignalsPath(rel) {
			out = append(out, rel)
		}
	}
	return out
}

// readText is a file's text, false for a binary — never rewritten as text.
func readText(abs string) (string, bool) {
	b, err := os.ReadFile(abs)
	if err != nil || bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
		return "", false
	}
	return string(b), true
}

// trackedFiles are the files git tracks, relative to root: an untracked file may be another
// session's work in progress, and is never rewritten.
func trackedFiles(root string) []string {
	cmd := exec.Command("git", "ls-files", "--cached", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil // @resilient: outside git there is no versioned file to follow
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, filepath.ToSlash(f))
		}
	}
	return files
}

// rebuildMapAfterFix rebuilds the map from the headers, keeping what the old map stamped.
func rebuildMapAfterFix(root string, cfg *config.Config, mapPath string, done fixesDone) error {
	files, err := scan.Walk(root, cfg)
	if err != nil {
		return fmt.Errorf("map rebuild (scan): %w", err)
	}
	g := mapx.Build(files, cfg, gitmeta.AllCommitDates(root))
	return mapx.WithLock(mapPath, func() error {
		before, err := mapx.LoadPrevious(mapPath)
		if err != nil {
			return err
		}
		if before != nil {
			mapx.FollowMoves(g, before, gitmeta.Renames(root))
			// The fix swapped codes and nothing else: the proofs follow the codes, and the
			// files it rewrote keep their evidence.
			after := map[string]string{}
			for p := range done.written {
				if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p))); err == nil {
					after[p] = scan.ShortHash(b)
				}
			}
			mapx.CarryRecode(before, done.renamed, after, "anchors code fix: only codes swapped", gitmeta.Today())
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
	if len(rep.Kept) > 0 {
		fmt.Fprintf(&b, "mentions in kept files left as written (%d) — --skip, or history (the progress file, the push reviews); they still cite the old code:\n", len(rep.Kept))
		for _, m := range rep.Kept {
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
