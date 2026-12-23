// @anchors
//   code: UOCNT
//   ref: UOSNT

package quality

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/doct"
	"github.com/co2-lab/anchors/internal/lookup"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

// unitShift is one file of a unit going from one path to another, both from the root.
type unitShift struct{ From, To string }

// unitFiles are the files of the unit the argument names — a file of it or its code —, in
// the map's order.
func unitFiles(in lookup.Inputs, arg string) (string, []string, error) {
	kind, unit := lookup.Resolve(in.Graph, arg)
	if unit == "" {
		if kind == lookup.KindFile {
			return "", nil, fmt.Errorf("%s belongs to no unit in the map", arg)
		}
		return "", nil, fmt.Errorf("%q is no file of the map nor a unit's code — `anchors map build` registers a new file", arg)
	}
	var files []string
	for _, n := range in.Graph.Nodes {
		if n.Code == unit && !n.External {
			files = append(files, n.ID)
		}
	}
	return unit, files, nil
}

// movesTo puts each file in dir, keeping its name.
func movesTo(files []string, dir string) []unitShift {
	dir = path.Clean(filepath.ToSlash(dir))
	var out []unitShift
	for _, f := range files {
		out = append(out, unitShift{f, path.Join(dir, path.Base(f))})
	}
	return out
}

// renamesTo gives each file whose name starts with the unit's name the new name in its
// place, in the same folder; a file named otherwise keeps its name. The unit's name is the
// shortest name its files give (login, of login.spec.md and login_test.go).
func renamesTo(cfg *config.Config, files []string, name string) []unitShift {
	stem := ""
	for _, f := range files {
		if n := cfg.UnitName(f); n != "" && (stem == "" || len(n) < len(stem)) {
			stem = n
		}
	}
	var out []unitShift
	for _, f := range files {
		base := path.Base(f)
		if stem == "" || !strings.HasPrefix(base, stem) {
			continue
		}
		out = append(out, unitShift{f, path.Join(path.Dir(f), name+strings.TrimPrefix(base, stem))})
	}
	return out
}

// applyMoves moves each file — with git when it is tracked, so the history follows it —, and
// points the progress file's `(plan: …)` at a moved plan.
func applyMoves(root string, moves []unitShift) error {
	seen := map[string]bool{}
	for _, m := range moves {
		if seen[m.To] {
			return fmt.Errorf("two files would become %s — nothing was moved", m.To)
		}
		seen[m.To] = true
		to := filepath.Join(root, filepath.FromSlash(m.To))
		if _, err := os.Stat(to); err == nil {
			return fmt.Errorf("%s already exists — nothing was moved past it", m.To)
		}
	}
	for _, m := range moves {
		to := filepath.Join(root, filepath.FromSlash(m.To))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if exec.Command("git", "-C", root, "ls-files", "--error-unmatch", m.From).Run() == nil {
			if out, err := exec.Command("git", "-C", root, "mv", m.From, m.To).CombinedOutput(); err != nil {
				return fmt.Errorf("git mv %s %s: %v %s", m.From, m.To, err, out)
			}
			continue
		}
		if err := os.Rename(filepath.Join(root, filepath.FromSlash(m.From)), to); err != nil {
			return err
		}
	}
	p := filepath.Join(root, progress.FileName)
	if b, err := os.ReadFile(p); err == nil {
		s := string(b)
		for _, m := range moves {
			s = strings.ReplaceAll(s, "(plan: "+m.From+")", "(plan: "+m.To+")")
		}
		if s != string(b) {
			if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// stillNaming are the lines of the map's files, the moved ones aside, that name an old path —
// whole, or without its extension, as an import names it.
func stillNaming(in lookup.Inputs, moves []unitShift) []lookup.Place {
	moved := map[string]bool{}
	var needles []string
	for _, m := range moves {
		moved[m.From] = true
		needles = append(needles, m.From, strings.TrimSuffix(m.From, path.Ext(m.From)))
	}
	var out []lookup.Place
	for _, n := range in.Graph.Nodes {
		if moved[n.ID] || n.External {
			continue
		}
		b, err := os.ReadFile(filepath.Join(in.Root, filepath.FromSlash(n.ID)))
		if err != nil || doct.IsGenerated(b) {
			continue
		}
		for i, l := range strings.Split(string(b), "\n") {
			for _, s := range needles {
				if strings.Contains(l, s) {
					out = append(out, lookup.Place{File: n.ID, Line: i + 1, Text: strings.TrimSpace(l), Unit: n.Code})
					break
				}
			}
		}
	}
	return out
}

// rebuildMap runs `anchors map build` with this binary, its output to w.
var rebuildMap = func(root string, w io.Writer) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(self, "map", "build", "--root", root)
	c.Stdout, c.Stderr = w, w
	return c.Run()
}

func relocate(c *cobra.Command, root, arg string, dryRun bool, plan func(cfg *config.Config, files []string) []unitShift) error {
	in, err := lookupInputs(root)
	if err != nil {
		return err
	}
	unit, files, err := unitFiles(in, arg)
	if err != nil {
		return err
	}
	moves := plan(in.Config, files)
	w := c.OutOrStdout()
	if len(moves) == 0 {
		return fmt.Errorf("no file of %s would move", unit)
	}
	for _, m := range moves {
		fmt.Fprintf(w, "  %s → %s\n", m.From, m.To)
	}
	if dryRun {
		fmt.Fprintf(w, "(dry run: %d file(s) of %s would move)\n", len(moves), unit)
		return nil
	}
	if err := applyMoves(in.Root, moves); err != nil {
		return err
	}
	if err := rebuildMap(in.Root, io.Discard); err != nil {
		return fmt.Errorf("moved, but `anchors map build` failed: %w", err)
	}
	fmt.Fprintf(w, "✓ %d file(s) of %s moved; the codes in their headers did not change, and the map was rebuilt\n", len(moves), unit)
	if g, err := mapx.LoadGraphOnly(filepath.Join(in.Root, mapx.DefaultPath)); err == nil {
		var out []string
		for _, m := range moves {
			if g.Node(m.To) == nil {
				out = append(out, m.To)
			}
		}
		if len(out) > 0 {
			fmt.Fprintf(w, "  ⚠ %d moved file(s) are in no layer now, so the map left them out: %s — add the folder to a layer's pattern in anchors.yaml\n", len(out), strings.Join(out, ", "))
		}
	}
	left := stillNaming(in, moves)
	if len(left) == 0 {
		fmt.Fprintln(w, "  no file of the map names an old path")
		return nil
	}
	printPlaces(w, "still naming an old path — imports and links to fix", left, 0)
	return nil
}

func newUnitRelocateCmd() *cobra.Command {
	var root string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "move <file|code> <folder>",
		Short: "Move every piece of a unit into a folder, together",
		Long: `Moves the unit's pieces — its spec, feature, test, code and every other file the map gives
its code — into the folder, keeping their names: with ` + "`git mv`" + ` when tracked. A plan's path
in the progress file follows it. The headers keep their codes, so the ties hold; the map is
rebuilt, and the lines that still name an old path (an import, a link) are listed to fix:
Anchors knows no language's import.

  anchors unit move src/login/Login.ts src/auth/
  anchors unit move LOGIN src/auth/ --dry-run`,
		Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			return relocate(c, root, args[0], dryRun, func(_ *config.Config, files []string) []unitShift {
				return movesTo(files, args[1])
			})
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "say what would move, move nothing")
	return cmd
}

func newUnitRenameCmd() *cobra.Command {
	var root string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "rename <file|code> <NewName>",
		Short: "Rename every piece of a unit, together",
		Long: `Renames each piece of the unit whose file name starts with the unit's name — Login.spec.md,
Login.feature, Login.test.ts, Login.tsx — to the new name, in the same folder, as
` + "`unit move`" + ` moves them. The code stays: ` + "`anchors recode`" + ` changes a code.

  anchors unit rename src/Login.tsx SignIn`,
		Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			name := args[1]
			if strings.ContainsAny(name, `/\`) {
				return fmt.Errorf("the new name is a name, not a path — `anchors unit move` moves a unit")
			}
			return relocate(c, root, args[0], dryRun, func(cfg *config.Config, files []string) []unitShift {
				return renamesTo(cfg, files, name)
			})
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "say what would be renamed, rename nothing")
	return cmd
}

func newUnitRemoveCmd() *cobra.Command {
	var root string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "remove <file|code>",
		Short: "Remove every piece of a unit — refused while another file cites its codes",
		Long: `Removes the unit's pieces (` + "`git rm`" + ` when tracked) and rebuilds the map. It is refused while a
file of the map outside the unit cites the unit's code or one of its rules — a generated
document aside —, naming who does: those citations would point at nothing.`,
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			in, err := lookupInputs(root)
			if err != nil {
				return err
			}
			unit, files, err := unitFiles(in, args[0])
			if err != nil {
				return err
			}
			own := map[string]bool{}
			for _, f := range files {
				own[f] = true
			}
			var cited []lookup.Place
			for _, p := range lookup.Citations(in, unit, own) {
				if b, err := os.ReadFile(filepath.Join(in.Root, filepath.FromSlash(p.File))); err == nil && doct.IsGenerated(b) {
					continue
				}
				cited = append(cited, p)
			}
			w := c.OutOrStdout()
			if len(cited) > 0 {
				printPlaces(w, "cited outside the unit", cited, 10)
				return fmt.Errorf("%s is cited by %d line(s) outside it — remove or repoint those first", unit, len(cited))
			}
			for _, f := range files {
				fmt.Fprintf(w, "  remove %s\n", f)
			}
			if dryRun {
				fmt.Fprintf(w, "(dry run: %d file(s) of %s would go)\n", len(files), unit)
				return nil
			}
			for _, f := range files {
				if exec.Command("git", "-C", in.Root, "ls-files", "--error-unmatch", f).Run() == nil {
					if out, err := exec.Command("git", "-C", in.Root, "rm", "-q", "--", f).CombinedOutput(); err != nil {
						return fmt.Errorf("git rm %s: %v %s", f, err, out)
					}
					continue
				}
				if err := os.Remove(filepath.Join(in.Root, filepath.FromSlash(f))); err != nil {
					return err
				}
			}
			if err := rebuildMap(in.Root, io.Discard); err != nil {
				return fmt.Errorf("removed, but `anchors map build` failed: %w", err)
			}
			fmt.Fprintf(w, "✓ %d file(s) of %s removed, and the map was rebuilt\n", len(files), unit)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "say what would go, remove nothing")
	return cmd
}

// ruleAddition is what `rule add` writes: the spec's new row, the feature's scenario, and the
// test case when the project declares its frame.
type ruleAddition struct {
	Code     string
	Spec     string // the file and its new content
	SpecText string
	Feature  string
	FeatText string
	Test     string
	TestText string
}

// nextRule is the unit's next behavior rule code and where its row goes: after the last row of
// the spec that names one, with as many cells; refused when the spec names none.
func nextRule(spec, unit string) (code string, at int, cells int, err error) {
	re := regexp.MustCompile(`^\|\s*` + "`?" + regexp.QuoteMeta(unit) + `-B(\d+)` + "`?" + `\s*\|`)
	max, width := 0, 2
	at = -1
	lines := strings.Split(spec, "\n")
	for i, l := range lines {
		m := re.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if n, _ := strconv.Atoi(m[1]); n > max {
			max = n
		}
		if len(m[1]) > width {
			width = len(m[1])
		}
		at = i
		cells = strings.Count(strings.TrimSpace(l), "|") - 1
	}
	if at < 0 {
		return "", 0, 0, fmt.Errorf("the spec names no %s-B rule in a table row — write the first one by hand, then `rule add` numbers the next", unit)
	}
	return fmt.Sprintf("%s-B%0*d", unit, width, max+1), at, cells, nil
}

func planRule(in lookup.Inputs, unit string, files []string, text string) (ruleAddition, error) {
	var a ruleAddition
	kinds := map[mapx.Kind]string{}
	for _, f := range files {
		if n := in.Graph.Node(f); n != nil && kinds[n.Kind] == "" {
			kinds[n.Kind] = f
		}
	}
	a.Spec, a.Feature, a.Test = kinds[mapx.KindSpec], kinds[mapx.KindFeature], kinds[mapx.KindTest]
	if a.Spec == "" {
		return a, fmt.Errorf("%s has no spec in the map — a rule is written in its spec", unit)
	}
	read := func(rel string) string {
		b, _ := os.ReadFile(filepath.Join(in.Root, filepath.FromSlash(rel)))
		return string(b)
	}
	spec := read(a.Spec)
	code, at, cells, err := nextRule(spec, unit)
	if err != nil {
		return a, err
	}
	a.Code = code
	row := "| `" + code + "` | " + text + " |" + strings.Repeat(" |", max(cells-2, 0))
	lines := strings.Split(spec, "\n")
	a.SpecText = strings.Join(append(lines[:at+1:at+1], append([]string{row}, lines[at+1:]...)...), "\n")
	if a.Feature != "" {
		a.FeatText = strings.TrimRight(read(a.Feature), "\n") + "\n\n  @" + code + " @unit-level\n  Scenario: " + text +
			"\n    Given TODO the state before\n    When TODO what happens\n    Then TODO what the rule says comes out\n"
	}
	if a.Test != "" && in.Config != nil {
		if t := in.Config.DialectAt(a.Test).Tests; t != nil && strings.TrimSpace(t.CaseTemplate) != "" {
			body := strings.NewReplacer("{{code}}", code, "{{title}}", text, "{{ident}}", strings.ReplaceAll(code, "-", "")).Replace(t.CaseTemplate)
			a.TestText = strings.TrimRight(read(a.Test), "\n") + "\n\n" + strings.TrimRight(body, "\n") + "\n"
		}
	}
	return a, nil
}

func newRuleCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "rule", Short: "Add a rule to a unit: its spec row, its scenario and its test case"}
	var root string
	var dryRun bool
	add := &cobra.Command{
		Use:   "add <file|code> \"<the rule>\"",
		Short: "Add a behavior rule with its code allocated: spec row, feature scenario, test case",
		Long: `Gives the unit its next behavior rule code (` + "`CODE-Bnn`" + `, after the highest its spec names) and
writes it in the three places that carry it:

  • the spec: a row after the last ` + "`CODE-B`" + ` row, with as many cells;
  • the feature: a scenario tagged ` + "`@CODE-Bnn @unit-level`" + `, its steps left as TODO to write;
  • the test: a case from ` + "`dialect.tests.case_template`" + ` — {{code}}, {{title}}, {{ident}} —
    at the end of the unit's test file. Without the template, the case is left to write, said.

  anchors rule add src/Login.tsx "Three wrong passwords lock the account for ten minutes"`,
		Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			in, err := lookupInputs(root)
			if err != nil {
				return err
			}
			unit, files, err := unitFiles(in, args[0])
			if err != nil {
				return err
			}
			text := strings.TrimSpace(args[1])
			if text == "" || strings.Contains(text, "\n") || strings.Contains(text, "|") {
				return fmt.Errorf("the rule is one line of text, with no `|`")
			}
			a, err := planRule(in, unit, files, text)
			if err != nil {
				return err
			}
			w := c.OutOrStdout()
			writes := [][2]string{{a.Spec, a.SpecText}}
			fmt.Fprintf(w, "%s — %s\n  spec      %s\n", a.Code, text, a.Spec)
			if a.Feature != "" {
				writes = append(writes, [2]string{a.Feature, a.FeatText})
				fmt.Fprintf(w, "  scenario  %s (its steps are TODO: write them)\n", a.Feature)
			} else {
				fmt.Fprintln(w, "  scenario  — the unit has no feature in the map")
			}
			switch {
			case a.TestText != "":
				writes = append(writes, [2]string{a.Test, a.TestText})
				fmt.Fprintf(w, "  test      %s (from dialect.tests.case_template: fill its body)\n", a.Test)
			case a.Test != "":
				fmt.Fprintf(w, "  test      — write a case in %s whose name carries %s (declare `dialect.tests.case_template` and rule add writes its frame)\n", a.Test, a.Code)
			default:
				fmt.Fprintln(w, "  test      — the unit has no test in the map")
			}
			if dryRun {
				fmt.Fprintln(w, "(dry run: nothing written)")
				return nil
			}
			for _, wr := range writes {
				if err := os.WriteFile(filepath.Join(in.Root, filepath.FromSlash(wr[0])), []byte(wr[1]), 0o644); err != nil {
					return err
				}
			}
			return nil
		},
	}
	add.Flags().StringVar(&root, "root", ".", "project root")
	add.Flags().BoolVar(&dryRun, "dry-run", false, "say what would be written, write nothing")
	cmd.AddCommand(add)
	return cmd
}
