// @anchors
//   code: LKCML
//   ref: LKSPL

package quality

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/lookup"
	"github.com/co2-lab/anchors/internal/mapx"
)

// lookupInputs reads the map, the config and the newer of the two last checks.
func lookupInputs(root string) (lookup.Inputs, error) {
	absRoot, err := config.AbsRoot(root)
	if err != nil {
		return lookup.Inputs{}, err
	}
	g, err := mapx.Load(filepath.Join(absRoot, mapx.DefaultPath))
	if err != nil {
		return lookup.Inputs{}, fmt.Errorf("load map: %w (run `anchors map build`)", err)
	}
	cfg, _ := config.Load(filepath.Join(absRoot, config.DefaultFile))
	in := lookup.Inputs{Root: absRoot, Graph: g, Config: cfg}
	var newest time.Time
	for _, all := range []bool{false, true} {
		b, err := checklog.ReadLast(absRoot, all)
		if err != nil {
			continue
		}
		var lc LastCheck
		if json.Unmarshal(b, &lc) != nil {
			continue
		}
		at, err := time.Parse(time.RFC3339, lc.CheckedAt)
		if err != nil || !at.After(newest) {
			continue
		}
		newest, in.CheckAt, in.Findings = at, lc.CheckedAt, nil
		for _, f := range lc.Findings {
			in.Findings = append(in.Findings, lookup.Finding{Gate: f.Gate, Target: f.Target, Verdict: f.Verdict, Blocks: f.Blocks, Detail: detailHead(f.Detail)})
		}
	}
	return in, nil
}

func detailHead(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if r := []rune(s); len(r) > 140 {
		s = string(r[:140]) + "…"
	}
	return s
}

func printJSON(w io.Writer, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

// whereAnswer is anchors.where/v1.
type whereAnswer struct {
	Protocol string         `json:"protocol"`
	Query    string         `json:"query"`
	Kind     string         `json:"kind"`
	Unit     *lookup.Unit   `json:"unit,omitempty"`
	Rule     *lookup.Rule   `json:"rule,omitempty"`
	CitedBy  []lookup.Place `json:"cited_by,omitempty"`
}

func newWhereCmd() *cobra.Command {
	var root string
	var asJSON bool
	var limit int
	cmd := &cobra.Command{
		Use:   "where <code|file>",
		Short: "Where a code lives: a unit's pieces and rules, or a rule's spec line, scenarios, tests, proof and citers",
		Long: `Answers from the map, in one call, what a search over the project and a read of each hit
would: no grep for a code.

  anchors where LOGIN           a unit: its pieces, each rule with its proof, who cites it
  anchors where LOGIN-B01       a rule: the spec line, the scenarios and tests that carry it,
                                the last proof (state, suites, when), who cites it outside the unit
  anchors where src/login.ts    the unit the file belongs to

A proof is proven, unproven, stale (the spec changed after it) or frozen, as the map last
ingested it. A citation is a line of a file of the map, outside the unit, that carries the
code as a whole word — comments included.

  --json   anchors.where/v1, for a reader`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := lookupInputs(root)
			if err != nil {
				return err
			}
			kind, unit := lookup.Resolve(in.Graph, args[0])
			ans := whereAnswer{Protocol: "anchors.where/v1", Query: args[0], Kind: kind}
			switch kind {
			case lookup.KindNone:
				return fmt.Errorf("%q is no unit code, rule code or file of the map — `anchors refs %s` searches it as a name", args[0], args[0])
			case lookup.KindRule:
				r, cited := lookup.RuleOf(in, args[0])
				ans.Rule, ans.CitedBy = &r, cited
			case lookup.KindFile:
				if unit == "" {
					return fmt.Errorf("%s belongs to no unit in the map", args[0])
				}
				fallthrough
			default:
				u := lookup.UnitOf(in, unit)
				ans.Unit = &u
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), ans)
			}
			w := cmd.OutOrStdout()
			if ans.Rule != nil {
				printRule(w, *ans.Rule, "")
				printPlaces(w, "cited outside the unit", ans.CitedBy, limit)
				return nil
			}
			printUnit(w, *ans.Unit, limit, false)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print anchors.where/v1")
	cmd.Flags().IntVar(&limit, "limit", 10, "the citations shown of each list (0: all)")
	return cmd
}

func printRule(w io.Writer, r lookup.Rule, indent string) {
	proof := r.Proof.State
	if len(r.Proof.Suites) > 0 {
		proof += " by " + strings.Join(r.Proof.Suites, ", ")
	}
	if r.Proof.At != "" {
		proof += " · " + r.Proof.At
	}
	fmt.Fprintf(w, "%s%s — %s\n", indent, r.Code, proof)
	if r.Spec != nil {
		fmt.Fprintf(w, "%s  spec      %s:%d\n", indent, r.Spec.File, r.Spec.Line)
	} else {
		fmt.Fprintf(w, "%s  spec      — not written in the unit's spec\n", indent)
	}
	for _, p := range r.Scenarios {
		fmt.Fprintf(w, "%s  scenario  %s:%d\n", indent, p.File, p.Line)
	}
	if len(r.Scenarios) == 0 {
		fmt.Fprintf(w, "%s  scenario  — none carries @%s\n", indent, r.Code)
	}
	for _, p := range r.Tests {
		fmt.Fprintf(w, "%s  test      %s:%d\n", indent, p.File, p.Line)
	}
	if len(r.Tests) == 0 {
		fmt.Fprintf(w, "%s  test      — none of the unit's tests names it\n", indent)
	}
}

// ruleLines are the lines of a rule's places, in one line: `spec:41 feature:11 test:21`.
func ruleLines(r lookup.Rule) string {
	var parts []string
	if r.Spec != nil {
		parts = append(parts, fmt.Sprintf("spec:%d", r.Spec.Line))
	} else {
		parts = append(parts, "spec:—")
	}
	add := func(kind string, ps []lookup.Place) {
		if len(ps) == 0 {
			parts = append(parts, kind+":—")
			return
		}
		var ns []string
		for _, p := range ps {
			ns = append(ns, fmt.Sprint(p.Line))
		}
		parts = append(parts, kind+":"+strings.Join(ns, ","))
	}
	add("scenario", r.Scenarios)
	add("test", r.Tests)
	return strings.Join(parts, " ")
}

func printPlaces(w io.Writer, title string, ps []lookup.Place, limit int) {
	if len(ps) == 0 {
		fmt.Fprintf(w, "%s: none\n", title)
		return
	}
	fmt.Fprintf(w, "%s (%d):\n", title, len(ps))
	for i, p := range ps {
		if limit > 0 && i == limit {
			fmt.Fprintf(w, "  … %d more (--limit 0 lists them, --json gives all)\n", len(ps)-limit)
			break
		}
		unit := ""
		if p.Unit != "" {
			unit = " [" + p.Unit + "]"
		}
		fmt.Fprintf(w, "  %s:%d%s  %s\n", p.File, p.Line, unit, p.Text)
	}
}

func printUnit(w io.Writer, u lookup.Unit, limit int, rulesInFull bool) {
	fmt.Fprintf(w, "unit %s\n", u.Code)
	for _, p := range u.Pieces {
		fmt.Fprintf(w, "  %-8s %s\n", p.Kind, p.File)
	}
	if len(u.Rules) > 0 {
		counts := map[string]int{}
		for _, r := range u.Rules {
			counts[r.Proof.State]++
		}
		fmt.Fprintf(w, "rules (%d): %d proven", len(u.Rules), counts["proven"])
		for _, s := range []string{"unproven", "stale", "frozen"} {
			if counts[s] > 0 {
				fmt.Fprintf(w, ", %d %s", counts[s], s)
			}
		}
		fmt.Fprintln(w)
		for _, r := range u.Rules {
			if rulesInFull {
				fmt.Fprintf(w, "  %-12s %-9s %s\n", r.Code, r.Proof.State, ruleLines(r))
				continue
			}
			if r.Proof.State != "proven" {
				fmt.Fprintf(w, "  %s — %s\n", r.Code, r.Proof.State)
			}
		}
	}
	if u.CheckAt != "" {
		if len(u.Findings) == 0 {
			fmt.Fprintf(w, "last check (%s): nothing open on its files\n", u.CheckAt)
		} else {
			fmt.Fprintf(w, "last check (%s): %d open on its files\n", u.CheckAt, len(u.Findings))
			for _, f := range u.Findings {
				bar := "informs"
				if f.Blocks {
					bar = "BLOCKS"
				}
				fmt.Fprintf(w, "  %s %s @ %s — %s\n", bar, f.Gate, f.Target, f.Detail)
			}
		}
	}
	if len(u.Reasons) > 0 {
		fmt.Fprintf(w, "judged, the reasons kept: %d\n", len(u.Reasons))
		for _, r := range u.Reasons {
			since := ""
			if r.Stale {
				since = " — the file changed since"
			}
			fmt.Fprintf(w, "  %s %s @ %s (%s%s)\n", r.Verdict, r.Gate, r.File, r.At, since)
			for _, l := range strings.Split(r.Reason, "\n") {
				fmt.Fprintf(w, "    %s\n", l)
			}
		}
	}
	printPlaces(w, "cited outside the unit", u.CitedBy, limit)
}

func newRefsCmd() *cobra.Command {
	var root string
	var asJSON bool
	var context, limit int
	cmd := &cobra.Command{
		Use:   "refs <symbol|code>",
		Short: "Where a name is defined and used, each hit with its lines around, its unit and its tests",
		Long: `Searches the files of the map for a name as a whole word, outside comments (as the
project's ` + "`comments:`" + ` say them), and answers each hit with the lines around it, the unit
of its file and, in a test, the rule the test proves. A line the dialect's ` + "`definition:`" + `
reads as defining the name is a definition; the others are uses. The tests of the units
that use it close the answer: what to run after changing it.

A unit or rule code is answered as ` + "`anchors where`" + ` answers it.

  anchors refs AgentID              definitions and uses, 2 lines around each
  anchors refs AgentID --context 0  the lines alone
  anchors refs LOGIN-B01            the rule's places and citers

Loose text — a message, a phrase — is still grep's.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := lookupInputs(root)
			if err != nil {
				return err
			}
			if kind, _ := lookup.Resolve(in.Graph, args[0]); kind == lookup.KindUnit || kind == lookup.KindRule {
				where := newWhereCmd()
				where.SetOut(cmd.OutOrStdout())
				a := []string{args[0], "--root", root}
				if asJSON {
					a = append(a, "--json")
				}
				where.SetArgs(a)
				return where.Execute()
			}
			r := lookup.RefsOf(in, args[0], context)
			if asJSON {
				return printJSON(cmd.OutOrStdout(), struct {
					Protocol string `json:"protocol"`
					lookup.Refs
				}{"anchors.refs/v1", r})
			}
			w := cmd.OutOrStdout()
			printHits(w, "defined", r.Definitions, limit)
			printHits(w, "used", r.Uses, limit)
			if r.NoDefinition {
				fmt.Fprintln(w, "· no `dialect.definition` covers these files: every hit is listed as a use")
			}
			if len(r.Tests) > 0 {
				fmt.Fprintln(w, "tests of the units that use it:")
				for unit, ts := range r.Tests {
					fmt.Fprintf(w, "  %s  %s\n", unit, strings.Join(ts, ", "))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print anchors.refs/v1")
	cmd.Flags().IntVar(&context, "context", 2, "the lines kept on each side of a hit")
	cmd.Flags().IntVar(&limit, "limit", 20, "the hits shown of each list (0: all)")
	return cmd
}

func printHits(w io.Writer, title string, hs []lookup.Hit, limit int) {
	if len(hs) == 0 {
		fmt.Fprintf(w, "%s: nowhere in the map's files\n", title)
		return
	}
	fmt.Fprintf(w, "%s (%d):\n", title, len(hs))
	for i, h := range hs {
		if limit > 0 && i == limit {
			fmt.Fprintf(w, "  … %d more (--limit 0 lists them, --json gives all)\n", len(hs)-limit)
			break
		}
		tag := ""
		if h.Unit != "" {
			tag = " [" + h.Unit
			if h.Rule != "" {
				tag += " " + h.Rule
			}
			tag += "]"
		}
		fmt.Fprintf(w, "  %s:%d%s\n", h.File, h.Line, tag)
		n := h.Line - len(h.Before)
		for _, l := range h.Before {
			fmt.Fprintf(w, "    %5d  %s\n", n, l)
			n++
		}
		fmt.Fprintf(w, "    %5d> %s\n", h.Line, h.Source)
		for j, l := range h.After {
			fmt.Fprintf(w, "    %5d  %s\n", h.Line+1+j, l)
		}
	}
}

func newUnitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unit",
		Short: "A unit: show its pieces, rules, proofs and citers; move, rename or remove them together",
	}
	var root, view string
	var asJSON bool
	var limit int
	show := &cobra.Command{
		Use:   "show <file|code>",
		Short: "Everything about one unit in one call: pieces, each rule with its places and proof, citers, findings",
		Long: `Shows the unit a file belongs to — or the unit of a code —: its pieces (spec, feature,
test, code), each rule with its spec line, scenarios, tests and last proof, who cites it
outside the unit, and the findings the last check left open on its files. What reading the
four files and searching for the code would give, from the map.

  --json          anchors.unit/v1, for a reader
  --view rules    each rule alone: its code, its proof's state, its spec line and the lines
                  of its tests, each text cut short — a unit that fits a reader's context
  --view judge    each rule's whole spec line and the whole lines of its tests: what a
                  judgment of rule-test-coherent confronts, and nothing else`,
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			in, err := lookupInputs(root)
			if err != nil {
				return err
			}
			kind, unit := lookup.Resolve(in.Graph, args[0])
			if unit == "" {
				if kind == lookup.KindFile {
					return fmt.Errorf("%s belongs to no unit in the map", args[0])
				}
				return fmt.Errorf("%q is no file of the map nor a unit's code — `anchors map build` registers a new file", args[0])
			}
			u := lookup.UnitOf(in, unit)
			if view != "" && view != "full" {
				rules, err := lookup.RulesView(in, u, view)
				if err != nil {
					return err
				}
				if asJSON {
					return printJSON(c.OutOrStdout(), struct {
						Protocol string             `json:"protocol"`
						Code     string             `json:"code"`
						View     string             `json:"view"`
						Rules    []lookup.RuleBrief `json:"rules"`
					}{"anchors.unit/v1", u.Code, view, rules})
				}
				printRulesView(c.OutOrStdout(), u.Code, rules)
				return nil
			}
			if asJSON {
				return printJSON(c.OutOrStdout(), struct {
					Protocol string `json:"protocol"`
					lookup.Unit
				}{"anchors.unit/v1", u})
			}
			printUnit(c.OutOrStdout(), u, limit, true)
			return nil
		},
	}
	show.Flags().StringVar(&root, "root", ".", "project root")
	show.Flags().BoolVar(&asJSON, "json", false, "print anchors.unit/v1")
	show.Flags().IntVar(&limit, "limit", 10, "the citations shown (0: all)")
	show.Flags().StringVar(&view, "view", "", "full (default) | rules — each rule with its proof and test lines, cut short | judge — each rule's spec line and its tests' lines, whole")
	cmd.AddCommand(show, newUnitRelocateCmd(), newUnitRenameCmd(), newUnitRemoveCmd())
	return cmd
}

// printRulesView prints a unit's rules as a view gives them: one block per rule.
func printRulesView(w io.Writer, code string, rules []lookup.RuleBrief) {
	fmt.Fprintf(w, "%s — %d rule(s)\n", code, len(rules))
	for _, r := range rules {
		head := r.Code
		if r.Proof != "" {
			head += " · " + r.Proof
		}
		fmt.Fprintf(w, "\n%s\n", head)
		if r.Spec != nil {
			fmt.Fprintf(w, "  %s:%d  %s\n", r.Spec.File, r.Spec.Line, r.Spec.Text)
		}
		for _, t := range r.Tests {
			fmt.Fprintf(w, "    %s:%d  %s\n", t.File, t.Line, t.Text)
			for _, l := range strings.Split(t.Body, "\n") {
				if t.Body != "" {
					fmt.Fprintf(w, "      │ %s\n", l)
				}
			}
		}
	}
}
