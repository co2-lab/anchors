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
	"github.com/co2-lab/anchors/internal/health"
	"github.com/spf13/cobra"
)

// The propagation the branch flow asks (`branch_flow.propagate`): every commit of a branch
// reaches the branches it propagates to — a hotfix on production goes back to review and to
// develop. What is confronted is one set: the commits of the source the destination will not
// contain. A pull request into the destination will contain its base and its head; a push, the
// commit pushed. Within `propagate_within` the missing commits inform; past it — or with no
// window declared — work into the destination that does not bring them is refused. A change
// that carries the source is the propagation itself, and passes. An entry in `mode: warn`
// only informs, as long as the source has not come back.
//
// A pattern source (`hotfix/*`) names the branches it matches, read at the remote's branches.
// A branch merged by squash or cherry-pick never has its own commits in the destination, so a
// pattern's branch is also carried when its content is: the merge of it into the destination,
// in memory, leaves the destination's tree as it is.

// Propagation is a source branch and a branch it must reach: what is missing, since when.
type Propagation struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Source is the pattern the source matched, when it was declared by one.
	Source string `json:"source,omitempty"`
	// Mode is the entry's mode, required or warn; Within the window it waits, as written.
	Mode   string `json:"mode"`
	Within string `json:"within,omitempty"`
	// CarriedBy says the source came back by its content — a squash, a cherry-pick — and
	// not by its commits.
	CarriedBy string `json:"carriedBy,omitempty"`
	// FromRef and ToRef are the refs read: the remote-tracking branch when the copy has one,
	// else the local branch.
	FromRef string `json:"fromRef"`
	ToRef   string `json:"toRef"`
	// Missing is how many commits of the source the destination does not contain; OldestAt is
	// when the oldest of them was committed.
	Missing  int    `json:"missing"`
	OldestAt string `json:"oldestAt,omitempty"`
	// Overdue says the oldest has waited past its window (with none declared, any missing
	// commit is overdue); never in mode warn, which refuses nothing.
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
// given. key is the entry that declared it — the branch itself, or the pattern it matched.
func propagationOf(root, remote string, f *config.BranchFlow, key, from, to string, contains []string, now time.Time) Propagation {
	p := Propagation{From: from, To: to, Mode: f.PropagateModeOf(key)}
	if key != from {
		p.Source = key
	}
	window, within := f.PropagateWindowOf(key)
	p.Within = within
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
	if n > 0 && p.Source != "" && contentCarried(root, p.FromRef, contains) {
		p.CarriedBy = "content"
		return p
	}
	p.Missing = n
	if n > 0 {
		p.OldestAt = oldest.UTC().Format(time.RFC3339)
		p.Overdue = p.Mode != config.PropagateWarn && (window == 0 || now.Sub(oldest) > window)
	}
	return p
}

// contentCarried says whether one of the commits given already holds src's content: the merge
// of src into it, in memory, conflicts in nothing and leaves its tree as it is. It is how a
// branch merged by squash or cherry-pick comes back.
// The answer is kept by the two commits in `.anchors/cache/carried.json`: it cannot change
// while they are the same, and each merge in memory costs seconds on a large repository
// (reported from a project: a `branch flow --json` over the hotfix branches took 44 s).
var contentCarried = func(root, src string, contains []string) bool {
	cache := loadCarried(root)
	defer cache.save()
	srcSHA, _ := gitOutput(root, "rev-parse", src+"^{commit}")
	for _, c := range contains {
		cSHA, _ := gitOutput(root, "rev-parse", c+"^{commit}")
		key := strings.TrimSpace(cSHA) + ":" + strings.TrimSpace(srcSHA)
		if known, ok := cache.get(key); ok {
			if known {
				return true
			}
			continue
		}
		carried := mergeCarries(root, src, c)
		cache.put(key, carried)
		if carried {
			return true
		}
	}
	return false
}

// mergeCarries says whether the merge of src into c, in memory, conflicts in nothing and
// leaves c's tree as it is.
func mergeCarries(root, src, c string) bool {
	tree, err := gitOutput(root, "rev-parse", c+"^{tree}")
	if err != nil {
		return false
	}
	cmd, done, err := mergeTreeCmd(root, "--write-tree", "--no-messages", c, src)
	if err != nil {
		return false
	}
	out, err := cmd.Output()
	done()
	if err != nil {
		return false // a conflict, or a git older than 2.38: not told carried
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return first == strings.TrimSpace(tree)
}

// carriedCache is the kept answers of mergeCarries, by the two commits' ids.
type carriedCache struct {
	path    string
	known   map[string]bool
	changed bool
}

func loadCarried(root string) *carriedCache {
	c := &carriedCache{path: filepath.Join(root, ".anchors", "cache", "carried.json"), known: map[string]bool{}}
	if b, err := os.ReadFile(c.path); err == nil {
		_ = json.Unmarshal(b, &c.known) // @resilient: a cache that does not read is asked again
	}
	return c
}

func (c *carriedCache) get(key string) (bool, bool) {
	if strings.HasPrefix(key, ":") || strings.HasSuffix(key, ":") {
		return false, false // a commit that did not resolve is never kept
	}
	v, ok := c.known[key]
	return v, ok
}

func (c *carriedCache) put(key string, v bool) {
	if strings.HasPrefix(key, ":") || strings.HasSuffix(key, ":") {
		return
	}
	c.known[key] = v
	c.changed = true
}

func (c *carriedCache) save() {
	if !c.changed {
		return
	}
	b, err := json.Marshal(c.known)
	if err != nil || os.MkdirAll(filepath.Dir(c.path), 0o755) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".carried-*.json")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), c.path) != nil {
		_ = os.Remove(tmp.Name())
	}
}

// patternBranches are the branches a pattern source matches, sorted: the remote's branches,
// what others see; the local ones only in a copy with none of the remote. A branch some entry
// names, and the entry's own destinations, are not the pattern's.
func patternBranches(root, remote string, f *config.BranchFlow, key string) []string {
	read := func(prefix string) []string {
		out, err := gitOutput(root, "for-each-ref", "--format=%(refname)", prefix)
		if err != nil {
			return nil
		}
		var names []string
		for _, l := range strings.Fields(out) {
			if n := strings.TrimPrefix(l, prefix); n != "HEAD" {
				names = append(names, n)
			}
		}
		return names
	}
	names := read("refs/remotes/" + remote + "/")
	if len(names) == 0 {
		names = read("refs/heads/")
	}
	skip := map[string]bool{}
	for _, k := range f.PropagateKeys() {
		if !config.IsBranchPattern(k) {
			skip[k] = true
		}
	}
	for _, to := range f.Propagate[key].To {
		skip[to] = true
	}
	var out []string
	for _, n := range names {
		if !skip[n] && config.BranchMatches(key, n) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// propagationReport confronts every pair the flow declares with the copy's branches, as they
// are: a branch entry with its destinations, a pattern entry with each branch it matches.
func propagationReport(root, remote string, f *config.BranchFlow, now time.Time) PropagationReport {
	r := PropagationReport{Protocol: PropagationProtocol, GeneratedAt: now.UTC().Format(time.RFC3339), Pairs: []Propagation{}}
	if f == nil {
		return r
	}
	r.Within = f.PropagateWithin
	for _, key := range f.PropagateKeys() {
		froms := []string{key}
		if config.IsBranchPattern(key) {
			froms = patternBranches(root, remote, f, key)
		}
		for _, from := range froms {
			for _, to := range f.Propagate[key].To {
				toRef := branchRef(root, remote, to)
				if toRef == "" {
					r.Pairs = append(r.Pairs, Propagation{From: from, To: to, Mode: f.PropagateModeOf(key), Skipped: "the copy has no branch " + to})
					continue
				}
				p := propagationOf(root, remote, f, key, from, to, []string{toRef}, now)
				p.ToRef = toRef
				r.Pairs = append(r.Pairs, p)
			}
		}
	}
	return r
}

func init() {
	health.PropagationPending = func(root string, f *config.BranchFlow) []string {
		return pendingPropagation(root, f, time.Now())
	}
}

// pendingPropagation are the pairs whose source has not come back, one line each — what
// `anchors check` and the doctor repeat until it does.
func pendingPropagation(root string, f *config.BranchFlow, now time.Time) []string {
	if f == nil || len(f.Propagate) == 0 {
		return nil
	}
	var lines []string
	for _, p := range propagationReport(root, "origin", f, now).Pairs {
		if p.Skipped != "" || p.Missing == 0 {
			continue
		}
		state := "within " + or(p.Within, "no window")
		switch {
		case p.Mode == config.PropagateWarn:
			state = "mode warn"
		case p.Overdue:
			state = "overdue, work into " + p.To + " is refused"
		}
		lines = append(lines, fmt.Sprintf("%s lacks %d commit(s) of %s, the oldest from %s (%s): bring %s into %s",
			p.To, p.Missing, p.From, p.OldestAt[:10], state, refName(p.FromRef), p.To))
	}
	return lines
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
// An entry in mode warn informs, whatever the wait.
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
		case p.Mode == config.PropagateWarn:
			if held(root, p, contains) {
				continue
			}
			notes = append(notes, fmt.Sprintf("⚠ %s lacks %d commit(s) of %s, the oldest from %s — mode warn, it informs until it comes back: bring %s into %s",
				p.To, p.Missing, p.From, p.OldestAt[:10], refName(p.FromRef), p.To))
		case !p.Overdue:
			notes = append(notes, fmt.Sprintf("⚠ %s lacks %d commit(s) of %s, the oldest from %s — within propagate_within (%s): bring %s into %s before it ends",
				p.To, p.Missing, p.From, p.OldestAt[:10], p.Within, refName(p.FromRef), p.To))
		default:
			if held(root, p, contains) {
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

// held says whether what goes up holds a pair's source: all its commits, or — for a branch a
// pattern matched — its content.
func held(root string, p Propagation, contains []string) bool {
	if n, _, err := missingFrom(root, p.FromRef, contains...); err == nil && n == 0 {
		return true
	}
	return p.Source != "" && contentCarried(root, p.FromRef, contains)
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
whether they waited past its window. A pattern source names each branch it matches, and a
branch merged by squash or cherry-pick counts as carried by its content. An entry in mode
warn is only said, never refused — here, on a push, on a pull request, in anchors check and
in the doctor, until it comes back.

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
		case p.CarriedBy != "":
			fmt.Fprintf(&b, "✓ %s → %s: carried over by its content (a squash, a cherry-pick)\n", p.From, p.To)
		case p.Missing == 0:
			fmt.Fprintf(&b, "✓ %s → %s: carried over\n", p.From, p.To)
		case p.Mode == config.PropagateWarn:
			fmt.Fprintf(&b, "⚠ %s → %s: %d commit(s) missing, the oldest from %s — mode warn: it informs until it comes back\n",
				p.From, p.To, p.Missing, p.OldestAt[:10])
			b.WriteString(conflictsLine(p))
		case p.Overdue:
			fmt.Fprintf(&b, "✗ %s → %s: %d commit(s) missing, the oldest from %s — overdue, work into %s is refused until it brings them\n",
				p.From, p.To, p.Missing, p.OldestAt[:10], p.To)
			b.WriteString(conflictsLine(p))
		default:
			fmt.Fprintf(&b, "⚠ %s → %s: %d commit(s) missing, the oldest from %s — within propagate_within (%s)\n",
				p.From, p.To, p.Missing, p.OldestAt[:10], p.Within)
			b.WriteString(conflictsLine(p))
		}
	}
	return b.String()
}

// fetchAllSources reads fresh, from the remote, every branch the propagation confronts —
// what others pushed to a source is what must come back, and a destination may have
// received it meanwhile. A pattern fetches the branches under it, pruning the ones the remote
// deleted: a branch merged and deleted is no longer asked to come back. A fetch that fails
// leaves the copy as it is.
func fetchAllSources(root, remote string, f *config.BranchFlow) {
	if f == nil {
		return
	}
	seen := map[string]bool{}
	fetch := func(spec string, prune bool) {
		if seen[spec] {
			return
		}
		seen[spec] = true
		args := []string{"fetch", "-q", "--no-tags"}
		if prune {
			args = append(args, "--prune")
		}
		_, _ = gitOutput(root, append(args, remote, spec)...)
	}
	for _, key := range f.PropagateKeys() {
		switch {
		case !config.IsBranchPattern(key):
			fetch("+refs/heads/"+key+":refs/remotes/"+remote+"/"+key, false)
		case !strings.HasPrefix(key, "re:") && strings.Count(key, "*") == 1 && !strings.ContainsAny(key, "?["):
			fetch("+refs/heads/"+key+":refs/remotes/"+remote+"/"+key, true)
		default:
			fetch("+refs/heads/*:refs/remotes/"+remote+"/*", true)
		}
		for _, to := range f.Propagate[key].To {
			fetch("+refs/heads/"+to+":refs/remotes/"+remote+"/"+to, false)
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
