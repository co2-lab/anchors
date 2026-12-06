// @anchors
//   code: BRJSN
//   ref: BRJSS

package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/spf13/cobra"
)

// The branch flow as versioned documents, in the envelope the board's protocol uses (BRDPS):
// the flow the project declares with the branches the copy knows placed in it, and a pull
// request's verdict. A reader that never sees anchors.yaml learns the flow from the binary.
//
// A pattern's meaning is part of the contract: a glob whose `*` does not cross `/`, or a
// regular expression after `re:`, matched whole (BFSBR-B03) — so a reader may match branches
// it learns elsewhere against the declared patterns itself.
const (
	BranchFlowProtocol  = "anchors.branchflow/v1"
	BranchCheckProtocol = "anchors.branchcheck/v1"
)

// BranchPattern is a pattern as written, and its kind: glob or re.
type BranchPattern struct {
	Pattern string `json:"pattern"`
	Kind    string `json:"kind"`
}

func patternOf(p string) BranchPattern {
	if strings.HasPrefix(p, "re:") {
		return BranchPattern{Pattern: p, Kind: "re"}
	}
	return BranchPattern{Pattern: p, Kind: "glob"}
}

func patternsOf(ps []string) []BranchPattern {
	out := make([]BranchPattern, 0, len(ps))
	for _, p := range ps {
		out = append(out, patternOf(p))
	}
	return out
}

// FlowMerge is one entry of `merges`: a base and the heads it takes.
type FlowMerge struct {
	Base  BranchPattern   `json:"base"`
	Heads []BranchPattern `json:"heads"`
}

// FlowTransition is one entry of `transitions`, in the order written.
type FlowTransition struct {
	From  BranchPattern `json:"from"`
	To    BranchPattern `json:"to"`
	Label string        `json:"label"`
}

// FlowBranch is a branch the copy knows, placed in the flow.
type FlowBranch struct {
	Name string `json:"name"`
	// Local says a local branch exists; Remotes are the remotes with a tracking ref of it.
	Local   bool     `json:"local"`
	Remotes []string `json:"remotes"`
	Default bool     `json:"default"`
	// AsBase is the `merges` key that rules the branch as a base, "" when none does;
	// AcceptsHeads are that entry's heads.
	AsBase       string   `json:"asBase"`
	AcceptsHeads []string `json:"acceptsHeads"`
	// AsHead are the `merges` keys whose entry takes the branch as a head; MergesInto are
	// the bases, by their own name, it merges into (BFSBR-B04).
	AsHead      []string `json:"asHead"`
	MergesInto  []string `json:"mergesInto"`
	Protected   bool     `json:"protected"`
	ProtectedBy []string `json:"protectedBy"`
}

// BranchFlowReport is `anchors branch flow --json`.
type BranchFlowReport struct {
	Protocol    string `json:"protocol"`
	GeneratedAt string `json:"generatedAt"`
	// Declared is false when anchors.yaml has no `branch_flow:` — nothing is guarded.
	Declared bool `json:"declared"`
	// Fetched is always false: the branches are the refs the copy has, as they are.
	Fetched       bool             `json:"fetched"`
	DefaultBranch string           `json:"defaultBranch"`
	Merges        []FlowMerge      `json:"merges"`
	Protected     []BranchPattern  `json:"protected"`
	Transitions   []FlowTransition `json:"transitions"`
	Branches      []FlowBranch     `json:"branches"`
	// Propagation is, for each pair `propagate` declares, what the destination still lacks of
	// the source (anchors.propagation/v1's pairs).
	Propagation []Propagation `json:"propagation"`
}

// knownBranch is a branch name and where the copy has it.
type knownBranch struct {
	local   bool
	remotes []string
}

// listBranches reads the copy's local branches and remote-tracking refs, keyed by branch
// name; a remote's HEAD is no branch.
var listBranches = func(root string) (map[string]*knownBranch, string) {
	out := map[string]*knownBranch{}
	at := func(name string) *knownBranch {
		if out[name] == nil {
			out[name] = &knownBranch{}
		}
		return out[name]
	}
	if s, err := gitOutput(root, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes"); err == nil {
		for _, ref := range strings.Fields(s) {
			if name, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
				at(name).local = true
				continue
			}
			rest, _ := strings.CutPrefix(ref, "refs/remotes/")
			remote, name, ok := strings.Cut(rest, "/")
			if !ok || name == "HEAD" {
				continue
			}
			b := at(name)
			b.remotes = append(b.remotes, remote)
		}
	}
	def := ""
	if s, err := gitOutput(root, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		def = strings.TrimPrefix(strings.TrimSpace(s), "origin/")
	}
	return out, def
}

// branchFlowReport places the known branches in the flow.
func branchFlowReport(f *config.BranchFlow, known map[string]*knownBranch, def string, now time.Time) BranchFlowReport {
	r := BranchFlowReport{Protocol: BranchFlowProtocol, GeneratedAt: now.UTC().Format(time.RFC3339),
		Declared: f != nil, DefaultBranch: def, Merges: []FlowMerge{}, Protected: []BranchPattern{},
		Transitions: []FlowTransition{}, Branches: []FlowBranch{}, Propagation: []Propagation{}}
	if f != nil {
		keys := make([]string, 0, len(f.Merges))
		for k := range f.Merges {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			r.Merges = append(r.Merges, FlowMerge{Base: patternOf(k), Heads: patternsOf(f.Merges[k])})
		}
		r.Protected = patternsOf(f.Protected)
		for _, t := range f.Transitions {
			r.Transitions = append(r.Transitions, FlowTransition{From: patternOf(t.From), To: patternOf(t.To), Label: t.Label})
		}
	}
	names := make([]string, 0, len(known))
	for n := range known {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		k := known[n]
		b := FlowBranch{Name: n, Local: k.local, Remotes: append([]string{}, k.remotes...), Default: n == def,
			AcceptsHeads: []string{}, AsHead: []string{}, MergesInto: []string{}, ProtectedBy: []string{}}
		sort.Strings(b.Remotes)
		if key, heads, ok := f.EntryOf(n); ok {
			b.AsBase, b.AcceptsHeads = key, append([]string{}, heads...)
		}
		b.AsHead = append(b.AsHead, f.EntriesTaking(n)...)
		b.MergesInto = append(b.MergesInto, f.BasesOf(n)...)
		if f != nil {
			for _, p := range f.Protected {
				if config.BranchMatches(p, n) {
					b.ProtectedBy = append(b.ProtectedBy, p)
				}
			}
		}
		b.Protected = len(b.ProtectedBy) > 0
		r.Branches = append(r.Branches, b)
	}
	return r
}

// BranchCheckReport is `anchors branch check --head X --base Y --json`: the flow's verdict
// on a pull request's pair.
type BranchCheckReport struct {
	Protocol    string `json:"protocol"`
	GeneratedAt string `json:"generatedAt"`
	Head        string `json:"head"`
	Base        string `json:"base"`
	Allowed     bool   `json:"allowed"`
	// Rule is why: "entry" (the base's `merges` entry decided), "protected" (a protected
	// base no entry rules takes nothing), "unguarded" (no entry rules the base, or no flow).
	Rule string `json:"rule"`
	// Entry is the `merges` key that ruled, "" when none did; AcceptedHeads are its heads.
	Entry         string   `json:"entry"`
	AcceptedHeads []string `json:"acceptedHeads"`
	// Label is the project's label for this merge (`transitions`), "" when none matches.
	Label string `json:"label"`
}

func branchCheckReport(f *config.BranchFlow, head, base string, now time.Time) BranchCheckReport {
	r := BranchCheckReport{Protocol: BranchCheckProtocol, GeneratedAt: now.UTC().Format(time.RFC3339),
		Head: head, Base: base, AcceptedHeads: []string{}, Label: f.TransitionOf(head, base)}
	r.Allowed, _ = f.MergeAllowed(head, base)
	switch key, heads, ok := f.EntryOf(base); {
	case ok:
		r.Rule, r.Entry, r.AcceptedHeads = "entry", key, append([]string{}, heads...)
	case f.IsProtected(base):
		r.Rule = "protected"
	default:
		r.Rule = "unguarded"
	}
	return r
}

func writeBranchJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func newBranchFlowCmd() *cobra.Command {
	var root string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "flow",
		Short: "Show the branch flow, and where each branch the copy knows sits in it",
		Long: `Shows the branch flow anchors.yaml declares — merges, protected and transitions — and each
branch the copy knows, local or remote-tracking, as it is (no fetch): the entry that rules it as
a base and the heads it takes, the entries that take it as a head and the bases it merges into,
whether it is protected and whether it is the default branch.

With --json, writes it as anchors.branchflow/v1.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			known, def := listBranches(absRoot)
			r := branchFlowReport(cfg.BranchFlow, known, def, time.Now())
			r.Propagation = propagationReport(absRoot, "origin", cfg.BranchFlow, time.Now()).Pairs
			if asJSON {
				return writeBranchJSON(cmd.OutOrStdout(), r)
			}
			fmt.Fprint(cmd.OutOrStdout(), branchFlowText(r))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the flow as anchors.branchflow/v1")
	return cmd
}

// branchFlowText is the flow report for a person.
func branchFlowText(r BranchFlowReport) string {
	var b strings.Builder
	if !r.Declared {
		b.WriteString("no branch_flow: declared — nothing is guarded\n")
	}
	for _, m := range r.Merges {
		heads := make([]string, 0, len(m.Heads))
		for _, h := range m.Heads {
			heads = append(heads, h.Pattern)
		}
		fmt.Fprintf(&b, "%s ← %s\n", m.Base.Pattern, takes(heads))
	}
	for _, t := range r.Transitions {
		fmt.Fprintf(&b, "%s → %s: %s\n", t.From.Pattern, t.To.Pattern, t.Label)
	}
	for _, br := range r.Branches {
		marks := ""
		if br.Default {
			marks += " (default)"
		}
		if br.Protected {
			marks += " (protected)"
		}
		into := "—"
		if len(br.MergesInto) > 0 {
			into = strings.Join(br.MergesInto, ", ")
		}
		fmt.Fprintf(&b, "  %s%s → %s\n", br.Name, marks, into)
	}
	return b.String()
}
