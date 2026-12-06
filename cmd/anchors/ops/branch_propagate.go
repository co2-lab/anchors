// @anchors
//   code: BPCBR
//   ref: BRPRB

package ops

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/spf13/cobra"
)

// The propagation the branch flow asks (`branch_flow.propagate`): every commit of a branch
// reaches the branches it propagates to — a hotfix on production goes back to review and to
// develop. What is confronted is one set: the commits of the source the destination will not
// contain. A pull request into the destination will contain its base and its head; a push, the
// commit pushed. Within `propagate_within` the missing commits inform; past it — or with no
// window declared — work into the destination that does not bring them is refused. A change
// that carries the source is the propagation itself, and passes.

// Propagation is a source branch and a branch it must reach: what is missing, since when.
type Propagation struct {
	From string `json:"from"`
	To   string `json:"to"`
	// FromRef and ToRef are the refs read: the remote-tracking branch when the copy has one,
	// else the local branch.
	FromRef string `json:"fromRef"`
	ToRef   string `json:"toRef"`
	// Missing is how many commits of the source the destination does not contain; OldestAt is
	// when the oldest of them was committed.
	Missing  int    `json:"missing"`
	OldestAt string `json:"oldestAt,omitempty"`
	// Overdue says the oldest has waited past `propagate_within` (with none declared, any
	// missing commit is overdue).
	Overdue bool `json:"overdue"`
	// Skipped is why the pair was not confronted: a branch the copy does not have.
	Skipped string `json:"skipped,omitempty"`
	// Conflicts are the files the merge of the source into the destination would leave in
	// conflict, asked with --conflicts; ConflictsUnknown why they could not be told.
	Conflicts        []string `json:"conflicts,omitempty"`
	ConflictsUnknown string   `json:"conflictsUnknown,omitempty"`
}

// PropagationReport is `anchors branch propagation --json`.
type PropagationReport struct {
	Protocol    string        `json:"protocol"`
	GeneratedAt string        `json:"generatedAt"`
	Within      string        `json:"within"`
	Pairs       []Propagation `json:"pairs"`
}

// PropagationProtocol is the report's version.
const PropagationProtocol = "anchors.propagation/v1"

// branchRef is the ref a branch is read at: the remote-tracking one when the copy has it —
// what others see —, else the local branch; "" when neither exists.
var branchRef = func(root, remote, branch string) string {
	for _, ref := range []string{"refs/remotes/" + remote + "/" + branch, "refs/heads/" + branch} {
		if _, err := gitOutput(root, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err == nil {
			return ref
		}
	}
	return ""
}

// refName is a ref as a person writes it: `origin/production`, or `production` for a local
// branch.
func refName(ref string) string {
	if r, ok := strings.CutPrefix(ref, "refs/remotes/"); ok {
		return r
	}
	return strings.TrimPrefix(ref, "refs/heads/")
}

// missingFrom counts the commits of ref that none of the excluded refs contains, and when the
// oldest of them was committed.
func missingFrom(root, ref string, exclude ...string) (int, time.Time, error) {
	args := []string{"log", "--format=%ct", ref}
	for _, x := range exclude {
		args = append(args, "^"+x)
	}
	out, err := gitOutput(root, args...)
	if err != nil {
		return 0, time.Time{}, err
	}
	lines := strings.Fields(out)
	if len(lines) == 0 {
		return 0, time.Time{}, nil
	}
	var oldest time.Time
	for _, l := range lines {
		if s, err := strconv.ParseInt(l, 10, 64); err == nil {
			if t := time.Unix(s, 0); oldest.IsZero() || t.Before(oldest) {
				oldest = t
			}
		}
	}
	return len(lines), oldest, nil
}

// propagationOf confronts one source with what a destination will contain: the refs or commits
// given.
func propagationOf(root, remote string, f *config.BranchFlow, from, to string, contains []string, now time.Time) Propagation {
	p := Propagation{From: from, To: to}
	p.FromRef = branchRef(root, remote, from)
	if p.FromRef == "" {
		p.Skipped = "the copy has no branch " + from
		return p
	}
	n, oldest, err := missingFrom(root, p.FromRef, contains...)
	if err != nil {
		p.Skipped = "git could not compare " + from + " with " + to + ": " + err.Error()
		return p
	}
	p.Missing = n
	if n > 0 {
		p.OldestAt = oldest.UTC().Format(time.RFC3339)
		window := f.PropagateWindow()
		p.Overdue = window == 0 || now.Sub(oldest) > window
	}
	return p
}

// propagationReport confronts every pair the flow declares with the copy's branches, as they
// are.
func propagationReport(root, remote string, f *config.BranchFlow, now time.Time) PropagationReport {
	r := PropagationReport{Protocol: PropagationProtocol, GeneratedAt: now.UTC().Format(time.RFC3339), Pairs: []Propagation{}}
	if f == nil {
		return r
	}
	r.Within = f.PropagateWithin
	froms := make([]string, 0, len(f.Propagate))
	for from := range f.Propagate {
		froms = append(froms, from)
	}
	sort.Strings(froms)
	for _, from := range froms {
		for _, to := range f.Propagate[from] {
			toRef := branchRef(root, remote, to)
			if toRef == "" {
				r.Pairs = append(r.Pairs, Propagation{From: from, To: to, Skipped: "the copy has no branch " + to})
				continue
			}
			p := propagationOf(root, remote, f, from, to, []string{toRef}, now)
			p.ToRef = toRef
			r.Pairs = append(r.Pairs, p)
		}
	}
	return r
}

// prNumbersRE finds the pull request a commit's subject names: `(#64)`, `Merge pull request #64`.
var prNumbersRE = regexp.MustCompile(`#(\d+)\b`)

// pullRequestsOf are the pull requests the commits of ref not in exclude name, as `#64–#76`
// when they run in sequence, or a list; "" when none is named.
func pullRequestsOf(root, ref string, exclude string) string {
	out, err := gitOutput(root, "log", "--format=%s", ref, "^"+exclude)
	if err != nil {
		return ""
	}
	seen := map[int]bool{}
	var nums []int
	for _, m := range prNumbersRE.FindAllStringSubmatch(out, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && !seen[n] {
			seen[n] = true
			nums = append(nums, n)
		}
	}
	if len(nums) == 0 {
		return ""
	}
	sort.Ints(nums)
	if len(nums) > 2 && nums[len(nums)-1]-nums[0] == len(nums)-1 {
		return fmt.Sprintf("#%d–#%d", nums[0], nums[len(nums)-1])
	}
	parts := make([]string, 0, len(nums))
	for i, n := range nums {
		if i == 8 {
			parts = append(parts, fmt.Sprintf("and %d more", len(nums)-8))
			break
		}
		parts = append(parts, fmt.Sprintf("#%d", n))
	}
	return strings.Join(parts, ", ")
}

// propagationVerdict confronts work going up — a pull request, a push — with what the flow
// propagates. Within the window a missing commit informs. Past it, the work passes only if
// what it brings already holds every overdue source: the merge that carries a source over
// does, and so does work built on a branch that already received it; anything else is refused,
// saying which branch to bring into which, how many commits and which pull requests.
func propagationVerdict(root, remote string, f *config.BranchFlow, contains []string, now time.Time) (string, error) {
	if f == nil || len(f.Propagate) == 0 {
		return "", nil
	}
	rep := propagationReport(root, remote, f, now)
	var notes, todo []string
	for _, p := range rep.Pairs {
		switch {
		case p.Skipped != "":
			notes = append(notes, fmt.Sprintf("· propagation %s → %s not confronted: %s", p.From, p.To, p.Skipped))
		case p.Missing == 0:
		case !p.Overdue:
			notes = append(notes, fmt.Sprintf("⚠ %s lacks %d commit(s) of %s, the oldest from %s — within propagate_within (%s): bring %s into %s before it ends",
				p.To, p.Missing, p.From, p.OldestAt[:10], f.PropagateWithin, refName(p.FromRef), p.To))
		default:
			if n, _, err := missingFrom(root, p.FromRef, contains...); err == nil && n == 0 {
				continue // what goes up already holds the source: it is, or rests on, the propagation
			}
			line := fmt.Sprintf("bring %s into %s: %d commit(s)", refName(p.FromRef), p.To, p.Missing)
			if prs := pullRequestsOf(root, p.FromRef, p.ToRef); prs != "" {
				line += ", " + prs
			}
			line += ", the oldest from " + p.OldestAt[:10]
			todo = append(todo, line)
		}
	}
	msg := strings.Join(notes, "\n")
	if len(todo) > 0 {
		return msg, fmt.Errorf("✗ propagation overdue (branch_flow.propagate, past propagate_within) — resolve it before going on:\n  %s\nMerge each and push it first: work that holds the propagation passes",
			strings.Join(todo, "\n  "))
	}
	return msg, nil
}

// prePushPropagation reads the refs a push sends (git's pre-push stdin: local ref, local sha,
// remote ref, remote sha) and confronts each commit pushed with the propagation. A deletion
// pushes nothing.
func prePushPropagation(root, remote string, f *config.BranchFlow, in io.Reader, now time.Time) (string, error) {
	var shas []string
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		parts := strings.Fields(sc.Text())
		if len(parts) < 4 || strings.Trim(parts[1], "0") == "" {
			continue
		}
		shas = append(shas, parts[1])
	}
	if len(shas) == 0 {
		return "", nil
	}
	fetchAllSources(root, remote, f)
	var notes, errs []string
	for _, sha := range shas {
		msg, err := propagationVerdict(root, remote, f, []string{sha}, now)
		if msg != "" && len(notes) == 0 {
			notes = append(notes, msg)
		}
		if err != nil {
			errs = append(errs, err.Error())
			break
		}
	}
	out := strings.Join(notes, "\n")
	if len(errs) > 0 {
		return out, fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return out, nil
}

func newBranchPropagationCmd() *cobra.Command {
	var root, remote string
	var asJSON, prePush, conflicts bool
	cmd := &cobra.Command{
		Use:   "propagation",
		Short: "Say what each branch still has to carry to the branches the flow propagates it to",
		Long: `Confronts branch_flow.propagate — every commit of a branch reaches the branches it propagates
to, a hotfix on production going back to review and develop — with the branches the copy has,
as they are (no fetch): for each pair, the commits the destination lacks and since when, and
whether they waited past propagate_within.

The same confrontation refuses work into a destination that does not bring what is overdue:
a pull request (anchors branch check), a push (branch check --push, and the pre-push hook with
--pre-push, which reads the refs git sends on stdin).

With --json, writes anchors.propagation/v1.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			now := time.Now()
			if prePush {
				if cfg.BranchFlow == nil || len(cfg.BranchFlow.Propagate) == 0 {
					return nil
				}
				msg, err := prePushPropagation(absRoot, remote, cfg.BranchFlow, os.Stdin, now)
				if msg != "" {
					fmt.Fprintln(os.Stderr, msg)
				}
				return err
			}
			rep := propagationReport(absRoot, remote, cfg.BranchFlow, now)
			if conflicts {
				for i, p := range rep.Pairs {
					if p.Skipped != "" || p.Missing == 0 {
						continue
					}
					files, err := mergeConflicts(absRoot, p.FromRef, p.ToRef)
					if err != nil {
						rep.Pairs[i].ConflictsUnknown = err.Error()
						continue
					}
					rep.Pairs[i].Conflicts = files
				}
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(rep)
			}
			fmt.Print(propagationText(rep))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&remote, "remote", "origin", "the remote whose branches are read")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the report as "+PropagationProtocol)
	cmd.Flags().BoolVar(&prePush, "pre-push", false, "confront the refs a push sends (git's pre-push stdin)")
	cmd.Flags().BoolVar(&conflicts, "conflicts", false, "also say the files each pair's merge would leave in conflict")
	return cmd
}

// propagationText is the report for a person.
func propagationText(r PropagationReport) string {
	if len(r.Pairs) == 0 {
		return "no branch_flow.propagate declared — nothing must be carried over\n"
	}
	var b strings.Builder
	for _, p := range r.Pairs {
		switch {
		case p.Skipped != "":
			fmt.Fprintf(&b, "· %s → %s: not confronted — %s\n", p.From, p.To, p.Skipped)
		case p.Missing == 0:
			fmt.Fprintf(&b, "✓ %s → %s: carried over\n", p.From, p.To)
		case p.Overdue:
			fmt.Fprintf(&b, "✗ %s → %s: %d commit(s) missing, the oldest from %s — overdue, work into %s is refused until it brings them\n",
				p.From, p.To, p.Missing, p.OldestAt[:10], p.To)
			b.WriteString(conflictsLine(p))
		default:
			fmt.Fprintf(&b, "⚠ %s → %s: %d commit(s) missing, the oldest from %s — within propagate_within (%s)\n",
				p.From, p.To, p.Missing, p.OldestAt[:10], r.Within)
			b.WriteString(conflictsLine(p))
		}
	}
	return b.String()
}

// fetchAllSources reads fresh, from the remote, every branch the propagation confronts —
// what others pushed to a source is what must come back, and a destination may have
// received it meanwhile. A fetch that fails leaves the copy as it is.
func fetchAllSources(root, remote string, f *config.BranchFlow) {
	if f == nil {
		return
	}
	seen := map[string]bool{}
	for from, tos := range f.Propagate {
		for _, b := range append([]string{from}, tos...) {
			if !seen[b] {
				seen[b] = true
				_, _ = gitOutput(root, "fetch", "-q", "--no-tags", remote, "+refs/heads/"+b+":refs/remotes/"+remote+"/"+b)
			}
		}
	}
}

// checkPullPropagation confronts a pull request with the propagation: the merge will hold the
// base and the head, so a source either already holds is carried.
func checkPullPropagation(root string, f *config.BranchFlow, head, base, headSHA string) (string, error) {
	if f == nil || len(f.Propagate) == 0 {
		return "", nil
	}
	fetchAllSources(root, "origin", f)
	var contains []string
	if ref := branchRef(root, "origin", base); ref != "" {
		contains = append(contains, ref)
	}
	if headSHA != "" {
		contains = append(contains, headSHA)
	} else if ref := branchRef(root, "origin", head); ref != "" {
		contains = append(contains, ref)
	}
	return propagationVerdict(root, "origin", f, contains, time.Now())
}

// joinNonEmpty joins the non-empty parts, one per line.
func joinNonEmpty(parts ...string) string {
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

// conflictsLine says a pair's predicted conflicts, when they were asked.
func conflictsLine(p Propagation) string {
	switch {
	case p.ConflictsUnknown != "":
		return "    conflicts not told — " + p.ConflictsUnknown + "\n"
	case p.Conflicts == nil:
		return ""
	case len(p.Conflicts) == 0:
		return "    the merge conflicts in no file\n"
	}
	return fmt.Sprintf("    the merge would conflict in %d file(s): %s\n", len(p.Conflicts), strings.Join(p.Conflicts, ", "))
}
