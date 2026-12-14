// @anchors
//   code: FLINF
//   ref: FLMVE

// Package flowmove decides whether a card may make a move of its flow: the move exists from the
// column it is in, whoever makes it is allowed, and every requirement holds — a check (a pull
// request open, approved or merged, the CI green, a comment), a gate clean up to a level on the
// card, the branch or the project, the branch the move is made from —, the column it enters has
// room (WIP) and the branch the flow and the column ask for.
//
// It decides only: the command that moves the card writes the state and the events. Every
// requirement that does not hold is said with what would make it hold.
package flowmove

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"slices"
	"strings"

	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/cistatus"
	"github.com/co2-lab/anchors/internal/config"
)

// Actor is who makes a move: an agent or a person, by an identity.
type Actor struct {
	ID   string
	Kind string // agent | human
}

// Request is a move asked for.
type Request struct {
	Root  string
	Cfg   *config.Config
	Flow  config.Flow
	Card  *cardstate.Card
	State *cardstate.File
	// Count is how many cards a column holds when there is no state to count them in — a
	// forge's issues, by their column's label.
	Count   func(column string) int
	Kind    string   // the card's kind of work
	Targets []string // the files the card is about
	To      string   // a column's id or a transition's id
	Actor   Actor
	Comment string
	// Branch and Head are where the move is made: the branch and the commit checked out.
	Branch string
	Head   string
}

// Unmet is a requirement that does not hold, with what would make it hold.
type Unmet struct {
	Requirement string `json:"requirement"`
	Why         string `json:"why"`
}

// PR is what a pull request of the branch says, as the forge answers it.
type PR struct {
	Open, Approved, Merged, Green bool
}

// PRInfo reads the pull request of a branch; a test replaces it.
var PRInfo = githubPR

// Resolve is the move a request names — a transition's id, or the column it goes to — from the
// column the card is in.
func Resolve(f config.Flow, from, to string) (config.FlowTransition, error) {
	moves := f.MovesFrom(from)
	for _, t := range moves {
		if t.ID == to {
			return t, nil
		}
	}
	var into []config.FlowTransition
	for _, t := range moves {
		if t.To == to {
			into = append(into, t)
		}
	}
	switch len(into) {
	case 1:
		return into[0], nil
	case 0:
		var can []string
		for _, t := range moves {
			can = append(can, fmt.Sprintf("%s (→ %s)", t.ID, t.To))
		}
		return config.FlowTransition{}, fmt.Errorf("no move of the flow %q takes a card from %q to %q — from here: %s", f.ID, from, to, orNone(strings.Join(can, ", ")))
	}
	var ids []string
	for _, t := range into {
		ids = append(ids, t.ID)
	}
	return config.FlowTransition{}, fmt.Errorf("more than one move goes from %q to %q (%s) — name the transition by its id", from, to, strings.Join(ids, ", "))
}

// Check is the move a request makes and every requirement that does not hold.
func Check(r Request) (config.FlowTransition, []Unmet, error) {
	if r.Card.Flag != nil && r.Card.Flag.Reason == "needs-user" {
		return config.FlowTransition{}, []Unmet{{"needs-user", "the card waits for a person's answer — `anchors answer <card> --text` first"}}, nil
	}
	t, err := Resolve(r.Flow, r.Card.Column, r.To)
	if err != nil {
		return t, nil, err
	}
	to, _ := r.Flow.Column(t.To)
	var unmet []Unmet
	add := func(req, why string) { unmet = append(unmet, Unmet{req, why}) }

	if len(t.Who) > 0 {
		byKind := slices.Contains(t.Who, r.Actor.Kind)
		asReviewer := slices.Contains(t.Who, "reviewer") && reviewer(r)
		switch {
		case byKind || asReviewer:
		case slices.Contains(t.Who, "reviewer") && !reviewer(r):
			add("reviewer", fmt.Sprintf("%s implemented the card, and may not review it", r.Card.Implementer))
		default:
			add("who", fmt.Sprintf("%s may make the move %q, and this is a move by %s", strings.Join(t.Who, " or "), t.ID, r.Actor.Kind))
		}
	}
	if to.Review && !reviewer(r) && !slices.ContainsFunc(unmet, func(u Unmet) bool { return u.Requirement == "reviewer" }) {
		add("review", fmt.Sprintf("%q is a review column, and %s implemented the card", to.ID, r.Card.Implementer))
	}
	inColumn := func(id string) int {
		if r.State != nil {
			return r.State.CountIn(r.Flow.ID, id)
		}
		if r.Count != nil {
			return r.Count(id)
		}
		return 0
	}
	if to.WIP > 0 && inColumn(to.ID) >= to.WIP {
		add("wip", fmt.Sprintf("%q holds %d card(s), its limit", to.ID, to.WIP))
	}
	if to.NeedsPerson && r.Actor.Kind != "human" && to.Claims {
		add("needs_person", fmt.Sprintf("%q is worked by a person", to.ID))
	}
	if b := r.Flow.Branches; b != nil {
		if len(b.Only) > 0 && !matchesAny(b.Only, r) {
			add("branches.only", fmt.Sprintf("the flow %q is worked only on %s, and this is %q", r.Flow.ID, strings.Join(b.Only, ", "), r.Branch))
		}
		if matchesAny(b.Never, r) {
			add("branches.never", fmt.Sprintf("the flow %q is never worked on %q", r.Flow.ID, r.Branch))
		}
	}
	if to.Branch != "" && !matches(to.Branch, r) {
		add("branch", fmt.Sprintf("a card in %q is worked on a branch matching %q, and this is %q", to.ID, expand(to.Branch, r), r.Branch))
	}
	for _, req := range t.Requires {
		if u, ok := requirement(r, req); !ok {
			unmet = append(unmet, u)
		}
	}
	return t, unmet, nil
}

func reviewer(r Request) bool {
	return r.Card.Implementer == "" || r.Card.Implementer != r.Actor.ID
}

func requirement(r Request, req config.FlowRequirement) (Unmet, bool) {
	switch {
	case req.Branch != "":
		if matches(req.Branch, r) {
			return Unmet{}, true
		}
		return Unmet{"branch:" + req.Branch, fmt.Sprintf("the move is made from a branch matching %q, and this is %q", expand(req.Branch, r), r.Branch)}, false
	case req.Gate != "":
		return gateClean(r, req)
	}
	switch req.Check {
	case "comment":
		if strings.TrimSpace(r.Comment) == "" {
			return Unmet{"comment", "the move asks why — pass `--comment \"…\"`"}, false
		}
		return Unmet{}, true
	case "blocking-gates-pass", "judged":
		last, err := lastCheck(r)
		if err != nil {
			return Unmet{req.Check, err.Error()}, false
		}
		if req.Check == "blocking-gates-pass" && !last.Passed {
			return Unmet{req.Check, "the last check of this commit has a blocking failure — `anchors check` shows it"}, false
		}
		if req.Check == "judged" {
			for _, f := range last.Findings {
				if f.Verdict == "judge" && (last.FromCI || onCard(r, f.Target)) {
					return Unmet{req.Check, fmt.Sprintf("%s awaits judgment by %s — `anchors judge --pending`", f.Target, f.Gate)}, false
				}
			}
		}
		return Unmet{}, true
	}
	pr, err := PRInfo(r.Root, r.Branch)
	if err != nil {
		return Unmet{req.Check, err.Error()}, false
	}
	ok := map[string]bool{"pr-open": pr.Open || pr.Merged, "pr-approved": pr.Approved, "pr-merged": pr.Merged, "ci-green": pr.Green}[req.Check]
	if !ok {
		return Unmet{req.Check, fmt.Sprintf("the pull request of %q is not %s", r.Branch, strings.TrimPrefix(req.Check, "pr-"))}, false
	}
	return Unmet{}, true
}

// verdict ranks: the levels a gate requirement may ask clean, most severe first.
var rank = map[string]int{"fail": 3, "diverge": 2, "pending": 1}

// gateClean says whether every gate the pattern matches is clean up to the level asked, on the
// scope asked, in the last check of this commit.
func gateClean(r Request, req config.FlowRequirement) (Unmet, bool) {
	clean, scope := req.Clean, req.Scope
	if clean == "" {
		clean = "fail"
	}
	if scope == "" {
		scope = "card"
	}
	name := fmt.Sprintf("gate:%s@%s", req.Gate, clean)
	last, err := lastCheck(r)
	if err != nil {
		return Unmet{name, err.Error()}, false
	}
	for _, f := range last.Findings {
		if ok, _ := path.Match(req.Gate, f.Gate); !ok || rank[f.Verdict] < rank[clean] {
			continue
		}
		if scope == "card" && !last.FromCI && !onCard(r, f.Target) {
			continue
		}
		if last.FromCI {
			return Unmet{name, fmt.Sprintf("the CI's status of %s has a %s, and the move asks %q clean up to %s — a commit status counts the gate as a whole, so a card's scope reads all of it", f.Gate, f.Verdict, req.Gate, clean)}, false
		}
		return Unmet{name, fmt.Sprintf("%s is %s on %s, and the move asks %q clean up to %s", f.Gate, f.Verdict, f.Target, req.Gate, clean)}, false
	}
	return Unmet{}, true
}

func onCard(r Request, target string) bool {
	return slices.Contains(r.Targets, target)
}

type lastReport struct {
	Commit   string    `json:"commit"`
	Passed   bool      `json:"passed"`
	Findings []finding `json:"findings"`
	// FromCI: the result is the CI's commit statuses, which count each gate's verdicts and name
	// no target — a card's scope is the gate as a whole.
	FromCI bool `json:"-"`
}

type finding struct {
	Gate, Target, Verdict string
}

// CIStatuses reads the statuses the CI published for a commit; a test replaces it.
var CIStatuses = func(cfg *config.Config, root, head string) ([]cistatus.Status, error) {
	t := cistatus.Resolve(cfg.Publish)
	if t.Repo == "" {
		return nil, errors.New("no repository to read the CI's statuses of")
	}
	prefix := strings.SplitN(cfg.Publish.StatusContext("\x00"), "\x00", 2)[0]
	return cistatus.Read(t, head, prefix)
}

// ciCheck is the CI's result of a commit, as the statuses it published say; none when it published
// none, or they cannot be read.
func ciCheck(cfg *config.Config, root, head string) *lastReport {
	if cfg == nil || head == "" {
		return nil
	}
	sts, err := CIStatuses(cfg, root, head)
	if err != nil || len(sts) == 0 {
		return nil
	}
	prefix := strings.SplitN(cfg.Publish.StatusContext("\x00"), "\x00", 2)[0]
	lr := &lastReport{Commit: head, Passed: true, FromCI: true}
	for _, s := range sts {
		name := strings.TrimPrefix(s.Context, prefix)
		if name == "check" {
			lr.Passed = s.State == "success" || s.State == "warning"
			continue
		}
		c := cistatus.Parse(name, s.Description)
		for verdict, n := range map[string]int{"fail": c.Fail, "diverge": c.Diverge, "pending": c.Pending, "judge": c.Judge} {
			if n > 0 {
				lr.Findings = append(lr.Findings, finding{Gate: name, Verdict: verdict})
			}
		}
	}
	return lr
}

// lastCheck is the result of this commit: what the CI published for it, else the last check kept
// here — the whole project's, else the incremental one. A check of another commit never
// authorizes a move.
func lastCheck(r Request) (*lastReport, error) {
	if lr := ciCheck(r.Cfg, r.Root, r.Head); lr != nil {
		return lr, nil
	}
	return localCheck(r.Root, r.Head)
}

func localCheck(root, head string) (*lastReport, error) {
	for _, all := range []bool{true, false} {
		b, err := checklog.ReadLast(root, all)
		if err != nil {
			continue
		}
		var lr lastReport
		if json.Unmarshal(b, &lr) == nil && lr.Commit != "" && lr.Commit == head {
			return &lr, nil
		}
	}
	return nil, fmt.Errorf("no check of this commit (%s) was kept — run `anchors check` first: a result of another commit never authorizes a move", short(head))
}

func short(s string) string {
	if len(s) > 9 {
		return s[:9]
	}
	return s
}

// expand fills a branch pattern's placeholders with the card.
func expand(p string, r Request) string {
	code := ""
	return strings.NewReplacer("{card}", r.Card.ID, "{kind}", r.Kind, "{code}", code).Replace(p)
}

func matches(p string, r Request) bool {
	ok, _ := path.Match(expand(p, r), r.Branch)
	return ok
}

func matchesAny(ps []string, r Request) bool {
	for _, p := range ps {
		if matches(p, r) {
			return true
		}
	}
	return false
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// githubPR reads the pull request of a branch with the GitHub CLI.
func githubPR(root, branch string) (PR, error) {
	cmd := exec.Command("gh", "pr", "view", branch, "--json", "state,reviewDecision,statusCheckRollup")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return PR{}, fmt.Errorf("no pull request of %q could be read (`gh pr view`): open it, or check that `gh` is installed and signed in", branch)
	}
	var v struct {
		State          string `json:"state"`
		ReviewDecision string `json:"reviewDecision"`
		Checks         []struct {
			Conclusion string `json:"conclusion"`
			State      string `json:"state"`
		} `json:"statusCheckRollup"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return PR{}, err
	}
	green := len(v.Checks) > 0
	for _, c := range v.Checks {
		if c.Conclusion != "SUCCESS" && c.Conclusion != "SKIPPED" && c.Conclusion != "NEUTRAL" && c.State != "SUCCESS" {
			green = false
		}
	}
	return PR{Open: v.State == "OPEN", Merged: v.State == "MERGED", Approved: v.ReviewDecision == "APPROVED", Green: green}, nil
}
