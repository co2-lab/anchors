// @anchors
//   code: BRDPR
//   ref: BRDPS

// Package boardproto is the work-management protocol `anchors.board/v1`: one shape for the
// project's tickets, plans, phases and progress, whatever backend holds the work — the
// local queue and issue folders, or a GitHub repository's issues. An orchestrator reads it
// without knowing which backend is behind it.
//
// It invents no vocabulary where an open one exists: a ticket and its relations use the terms
// of ForgeFed (`Ticket`, `assignedTo`, `isResolved`, `dependsOn`, `dependedBy`) and Activity
// Streams (`name`, `attributedTo`, `published`, `updated`), and an agent's execution of a
// ticket uses the task states of A2A. What is Anchors' own — the board column, the kind of
// work, the unit code, the plan phase, the gate — is prefixed `anchors:`.
package boardproto

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

// Protocol is the name and version every output carries.
const Protocol = "anchors.board/v1"

// Context maps the protocol's terms to the vocabularies they come from (JSON-LD), so an
// adapter to ForgeFed or Activity Streams reads them as they are.
func Context() map[string]any {
	return map[string]any{
		"@vocab":       "https://www.w3.org/ns/activitystreams#",
		"forge":        "https://forgefed.org/ns#",
		"anchors":      "https://anchors.co2lab.io/ns/board/v1#",
		"Ticket":       "forge:Ticket",
		"assignedTo":   "forge:assignedTo",
		"isResolved":   "forge:isResolved",
		"resolved":     "forge:resolved",
		"dependsOn":    "forge:dependsOn",
		"dependedBy":   "forge:dependedBy",
		"attributedTo": "attributedTo",
	}
}

// Board is the protocol's document.
type Board struct {
	Protocol string `json:"protocol"`
	// Contracts are the resource contracts the document carries, by name and version — what a
	// consumer gates on (RSRCP).
	Contracts   map[string]string `json:"contracts,omitempty"`
	Context     map[string]any    `json:"@context"`
	GeneratedAt string            `json:"generatedAt"`
	Mode        string            `json:"mode"`
	Repo        string            `json:"repo,omitempty"`
	Plans       []Plan            `json:"plans"`
	Phases      []Phase           `json:"phases"`
	Tickets     []Ticket          `json:"tickets"`
	Progress    *Progress         `json:"progress,omitempty"`
	// Workflows are the board's flows, once for the whole board (`anchors.workflow/v1`): the
	// columns by id and name, their roles, and the moves between them.
	Workflows []config.Flow `json:"workflows,omitempty"`
	// SLE is, by kind of card, how many days a card takes from its first doing column to a
	// final one — the 50th, 85th and 95th percentiles of the cards that finished.
	SLE map[string]SLE `json:"sle,omitempty"`
	// Omitted counts the tickets a filter left out (Filter): a panel that asked for the open
	// ones and the recently resolved knows how many more the board holds.
	Omitted int `json:"anchors:omitted,omitempty"`
}

// TicketFilter is what a reader of the board asks of its tickets: the open ones, those
// resolved since a time, at most a number. The zero value keeps them all.
type TicketFilter struct {
	Open          bool
	ResolvedSince time.Time
	Limit         int
}

// Filter keeps the tickets the filter asks for, in the board's order, and counts the rest in
// Omitted. With Open, an unresolved ticket is kept, and a resolved one only when it was
// resolved at or after ResolvedSince. Limit caps how many are kept, never in the list's order —
// which emptied the kinds that come last (reported from a project): the resolved go first,
// the longest resolved before the others, and an open ticket only when the open ones alone pass
// the limit, then shared among the kinds as their numbers are, so none is emptied.
func (b *Board) Filter(f TicketFilter) {
	if !f.Open && f.ResolvedSince.IsZero() && f.Limit <= 0 {
		return
	}
	kept := b.Tickets[:0:0]
	for _, t := range b.Tickets {
		if f.Open || !f.ResolvedSince.IsZero() {
			if t.IsResolved && (f.ResolvedSince.IsZero() || !resolvedSince(t, f.ResolvedSince)) {
				b.Omitted++
				continue
			}
		}
		kept = append(kept, t)
	}
	if f.Limit > 0 && len(kept) > f.Limit {
		drop := limitDrop(kept, f.Limit)
		cut := kept[:0:0]
		for i, t := range kept {
			if drop[i] {
				b.Omitted++
				continue
			}
			cut = append(cut, t)
		}
		kept = cut
	}
	b.Tickets = kept
}

// limitDrop picks which of the tickets go, by index, so that limit stay: the resolved first,
// the longest resolved first; then, if the open ones alone pass the limit, each kind keeps its
// share of the limit — its part of the open ones, the leftover seats to the largest remainders
// — and its first tickets in the board's order.
func limitDrop(ts []Ticket, limit int) map[int]bool {
	drop := map[int]bool{}
	var resolved, open []int
	for i, t := range ts {
		if t.IsResolved {
			resolved = append(resolved, i)
		} else {
			open = append(open, i)
		}
	}
	sort.SliceStable(resolved, func(a, b int) bool { return resolvedAt(ts[resolved[a]]).Before(resolvedAt(ts[resolved[b]])) })
	over := len(ts) - limit
	for _, i := range resolved {
		if over == 0 {
			return drop
		}
		drop[i] = true
		over--
	}
	if over == 0 {
		return drop
	}
	byKind := map[string][]int{}
	var kinds []string
	for _, i := range open {
		k := ts[i].Kind
		if _, ok := byKind[k]; !ok {
			kinds = append(kinds, k)
		}
		byKind[k] = append(byKind[k], i)
	}
	seats := map[string]int{}
	given := 0
	for _, k := range kinds {
		seats[k] = limit * len(byKind[k]) / len(open)
		given += seats[k]
	}
	rest := append([]string(nil), kinds...)
	sort.SliceStable(rest, func(a, b int) bool {
		ra := limit * len(byKind[rest[a]]) % len(open)
		rb := limit * len(byKind[rest[b]]) % len(open)
		return ra > rb
	})
	for _, k := range rest {
		if given >= limit {
			break
		}
		seats[k]++
		given++
	}
	for _, k := range kinds {
		for j, i := range byKind[k] {
			if j >= seats[k] {
				drop[i] = true
			}
		}
	}
	return drop
}

// resolvedAt is when a resolved ticket was resolved; one whose time does not read sorts
// first, the first to go.
func resolvedAt(t Ticket) time.Time {
	at := t.Resolved
	if at == "" {
		at = t.Updated
	}
	when, _ := time.Parse(time.RFC3339, at)
	return when
}

// resolvedSince says whether a resolved ticket was resolved at or after the time; one whose
// time does not read is kept, rather than dropped unseen.
func resolvedSince(t Ticket, since time.Time) bool {
	at := t.Resolved
	if at == "" {
		at = t.Updated
	}
	when, err := time.Parse(time.RFC3339, at)
	return err != nil || !when.Before(since)
}

// SLE are the percentiles of a kind's cycle time, in days, and how many cards they read.
type SLE struct {
	P50   float64 `json:"p50"`
	P85   float64 `json:"p85"`
	P95   float64 `json:"p95"`
	Cards int     `json:"cards"`
}

// Plan is a plan of the project.
type Plan struct {
	Code  string   `json:"code"`
	Path  string   `json:"path"`
	Title string   `json:"title"`
	Needs []string `json:"needs"`
	Dates
}

// Phase is a cataloged phase of a plan, with the phases it depends on.
type Phase struct {
	Code      string   `json:"code"`
	Plan      string   `json:"plan"`
	Title     string   `json:"title"`
	DependsOn []string `json:"dependsOn"`
	// Groups are the progress groups the phase's stage falls in, inherited ones counted.
	Groups []string `json:"groups,omitempty"`
	Dates
}

// Execution is an agent's execution of a ticket, in A2A's task states.
type Execution struct {
	State string `json:"state"`
	Agent string `json:"agent,omitempty"`
}

// The A2A task states a ticket's execution takes.
const (
	Submitted     = "submitted"
	Working       = "working"
	InputRequired = "input-required"
	Completed     = "completed"
	Canceled      = "canceled"
)

// Ticket is one unit of work, in ForgeFed's terms where they fit.
type Ticket struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Name         string    `json:"name"`
	URL          string    `json:"url,omitempty"`
	AttributedTo string    `json:"attributedTo,omitempty"`
	AssignedTo   string    `json:"assignedTo"`
	IsResolved   bool      `json:"isResolved"`
	Published    string    `json:"published,omitempty"`
	Updated      string    `json:"updated,omitempty"`
	Resolved     string    `json:"resolved,omitempty"`
	DependsOn    []string  `json:"dependsOn"`
	DependedBy   []string  `json:"dependedBy"`
	Execution    Execution `json:"execution"`
	State        string    `json:"anchors:state"`
	Kind         string    `json:"anchors:kind"`
	Code         string    `json:"anchors:code,omitempty"`
	Target       string    `json:"anchors:target,omitempty"`
	Gate         string    `json:"anchors:gate,omitempty"`
	Phase        string    `json:"anchors:phase,omitempty"`
	Needs        []string  `json:"anchors:needs,omitempty"`
	Labels       []string  `json:"anchors:labels,omitempty"`
	// Groups are the progress groups of the phase the card works (anchors:phase), inherited
	// ones counted: a board filters its cards by the groups the progress tree shows.
	Groups []string `json:"anchors:groups,omitempty"`
	// What the board's state says of the card (CRDSS): its flow, since when it is in its
	// column, the stays it passed through, what holds it and since when, the last time it was
	// worked, the question it asks a person and the answer. A card waiting for a person stays in
	// its column, marked: how it is drawn is each reader's.
	Flow         string          `json:"anchors:flow,omitempty"`
	Since        string          `json:"anchors:since,omitempty"`
	Trail        []TrailStay     `json:"anchors:trail,omitempty"`
	BlockedSince string          `json:"anchors:blockedSince,omitempty"`
	BlockedBy    string          `json:"anchors:blockedBy,omitempty"`
	LastActivity string          `json:"anchors:lastActivity,omitempty"`
	Question     *TicketQuestion `json:"anchors:question,omitempty"`
	Answer       *TicketAnswer   `json:"anchors:answer,omitempty"`
	// What a queue task is: the step it suggests, the command that does it, the files it is
	// about and why it exists, capped.
	Action  string   `json:"anchors:action,omitempty"`
	Command string   `json:"anchors:command,omitempty"`
	Changed []string `json:"anchors:changed,omitempty"`
	Brief   string   `json:"anchors:brief,omitempty"`
	// Source is where a queue task came from: a gate (and which), a changed file, a person.
	Source *TicketSource `json:"anchors:source,omitempty"`
	// Task — of a progress ticket (`progress:<id>`): the task itself, as the roadmap lists it
	// (`anchors.task/v1`): its demand, plan, phase, weight, state, start and end. One schema for
	// the task wherever it is read.
	Task *WorkTask `json:"anchors:task,omitempty"`
}

// TicketSource is where a queue task came from.
type TicketSource struct {
	// Type is gate (a gate's check asked it), watch (a file changed), seed (a plan seeded it),
	// or who queued it by hand (manual, human).
	Type string `json:"type"`
	Gate string `json:"gate,omitempty"`
}

// TrailStay is a stay of a card in a column.
type TrailStay struct {
	Column    string `json:"column"`
	EnteredAt string `json:"enteredAt"`
	LeftAt    string `json:"leftAt,omitempty"`
}

// TicketQuestion is what a card asks a person.
type TicketQuestion struct {
	Text    string   `json:"text"`
	Framing string   `json:"framing,omitempty"`
	Options []string `json:"options,omitempty"`
}

// TicketAnswer is a person's answer to a card's question.
type TicketAnswer struct {
	Text string `json:"text"`
	By   string `json:"by,omitempty"`
	At   string `json:"at"`
}

// Progress is the weighted progress of the project's demands.
type Progress struct {
	Unit    string   `json:"unit"`
	Done    float64  `json:"done"`
	Total   float64  `json:"total"`
	Percent float64  `json:"percent"`
	Demands []Demand `json:"demands"`
}

// Demand is one demand of the progress file.
type Demand struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Plan    string  `json:"plan,omitempty"`
	Done    float64 `json:"done"`
	Total   float64 `json:"total"`
	Percent float64 `json:"percent"`
	// Groups are the progress groups the demand falls in, inherited ones counted.
	Groups []string `json:"groups,omitempty"`
}

// New is an empty board of the mode.
func New(mode, now string) *Board {
	return &Board{Protocol: Protocol, Contracts: BoardContracts(), Context: Context(), GeneratedAt: now, Mode: mode,
		Plans: []Plan{}, Phases: []Phase{}, Tickets: []Ticket{}}
}

// Sort orders the tickets by id, the plans by path and the phases by code, so two reads of
// the same state are the same document.
func (b *Board) Sort() {
	sort.Slice(b.Tickets, func(i, j int) bool { return b.Tickets[i].ID < b.Tickets[j].ID })
	sort.Slice(b.Plans, func(i, j int) bool { return b.Plans[i].Path < b.Plans[j].Path })
	sort.Slice(b.Phases, func(i, j int) bool { return b.Phases[i].Code < b.Phases[j].Code })
}

// ExecutionState is the A2A state of a ticket in a board column: waiting in a column nobody
// works (to-do, ready-to-*) is submitted, a column someone works is working, a ticket that
// waits for a person is input-required, a resolved one completed, a discarded one canceled.
func ExecutionState(column string, waitsForPerson, resolved, discarded bool) string {
	switch {
	case discarded:
		return Canceled
	case resolved, column == "production", column == "done":
		return Completed
	case waitsForPerson:
		return InputRequired
	case column == "in-progress", column == "in-review", column == "in-test":
		return Working
	}
	return Submitted
}

// GitHubItem is one item of the board the GitHub collection builds (the pipeline's jq).
type GitHubItem struct {
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	Updated   string   `json:"updated"`
	Created   string   `json:"created"`
	Closed    string   `json:"closed"`
	Author    string   `json:"author"`
	Labels    []string `json:"labels"`
	Code      string   `json:"code"`
	Target    string   `json:"target"`
	State     string   `json:"state"`
	Escalated bool     `json:"escalated"`
	Framing   bool     `json:"framing"`
	Bug       bool     `json:"bug"`
	BlockedBy string   `json:"blockedBy"`
	LinkedTo  string   `json:"linkedTo"`
	Unblocks  string   `json:"unblocks"`
	Owner     string   `json:"owner"`
	Needs     []string `json:"needs"`
	Parent    string   `json:"parent"`
}

var gateTitleRE = regexp.MustCompile(`^\[([a-z0-9-]+)\]\s`)

// FromGitHub turns the GitHub collection's items into tickets: the `anchors:` label of the
// column is the state, `blocked-by-<n>` a dependency, `desbloqueia-<n>` the ticket it unblocks.
func FromGitHub(items []GitHubItem) []Ticket {
	id := func(n string) string { return "github:#" + n }
	byNumber := map[string]int{}
	out := make([]Ticket, 0, len(items))
	for _, it := range items {
		num := itoa(it.Number)
		column := strings.TrimPrefix(it.State, "anchors:")
		resolved := it.Closed != ""
		discarded := contains(it.Labels, "anchors:discarded")
		t := Ticket{
			ID: id(num), Type: "Ticket", Name: it.Title, URL: it.URL, AttributedTo: it.Author,
			AssignedTo: it.Owner, IsResolved: resolved, Published: it.Created, Updated: it.Updated,
			Resolved: it.Closed, DependsOn: []string{}, DependedBy: []string{},
			State: column, Kind: githubKind(it), Code: it.Code, Target: it.Target,
			Phase: it.Parent, Needs: it.Needs, Labels: it.Labels,
		}
		if m := gateTitleRE.FindStringSubmatch(it.Title); m != nil && it.Target != "" {
			t.Gate = m[1]
		}
		t.Execution = Execution{State: ExecutionState(column, it.Escalated, resolved, discarded), Agent: it.Owner}
		if it.BlockedBy != "" {
			t.DependsOn = append(t.DependsOn, id(it.BlockedBy))
		}
		byNumber[num] = len(out)
		out = append(out, t)
	}
	// dependedBy is the other side of each dependency, and of each `desbloqueia-<n>`.
	for i, it := range items {
		if it.BlockedBy != "" {
			if j, ok := byNumber[it.BlockedBy]; ok {
				out[j].DependedBy = appendOnce(out[j].DependedBy, out[i].ID)
			}
		}
		if it.Unblocks != "" {
			out[i].DependedBy = appendOnce(out[i].DependedBy, id(it.Unblocks))
			if j, ok := byNumber[it.Unblocks]; ok {
				out[j].DependsOn = appendOnce(out[j].DependsOn, out[i].ID)
			}
		}
	}
	return out
}

// githubKind is what a GitHub card is: a decision or a framing question waiting for a person,
// a bug, a gate finding (`[gate] … @ target`), or work.
func githubKind(it GitHubItem) string {
	switch {
	case it.Bug:
		return "bug"
	case it.Framing:
		return "framing"
	case strings.HasPrefix(it.Title, "[decision]"):
		return "decision"
	case strings.HasPrefix(it.Title, "[plan]"):
		return "plan"
	case it.Target != "" && gateTitleRE.MatchString(it.Title):
		return "finding"
	}
	return "work"
}

// Task is a task of the local queue, as the board reads it.
type Task struct {
	ID, Changed, Kind, SuggestedNext, State, CreatedAt, ClaimedBy, ClaimedAt string
	// Origin is who queued it: check (a gate asked it), watch (a file changed), manual.
	Origin string
	// Reason is why the task exists — a judgment's question and the command that answers it —,
	// and Gate the gate a judgment task asks, when the caller knows it.
	Reason, Gate string
}

// BriefLimit caps a task's brief on the board: the question is long, and a board of hundreds
// of tasks carries one per card.
const BriefLimit = 280

var commandRE = regexp.MustCompile("`(anchors [^`]+)`")

// GateOfTask is the gate a judgment task asks, read from its id `judge-<gate>-<target>`: the
// longest of the judgment gates that prefixes it, so `review-deep` is not read as `review`.
func GateOfTask(id string, gates []string) string {
	best := ""
	for _, g := range gates {
		if strings.HasPrefix(id, "judge-"+g+"-") && len(g) > len(best) {
			best = g
		}
	}
	return best
}

// FromTasks turns the local queue's tasks into tickets: a pending task waits, a claimed one
// is worked by whoever claimed it.
func FromTasks(tasks []Task) []Ticket {
	out := make([]Ticket, 0, len(tasks))
	for _, t := range tasks {
		column := "to-do"
		if t.State == "claimed" {
			column = "in-progress"
		}
		name := strings.TrimSpace(t.SuggestedNext + " " + t.Changed)
		kind := "change"
		if t.Kind == "judgment" {
			kind = "judgment"
		}
		tk := Ticket{
			ID: "task:" + t.ID, Type: "Ticket", Name: name, AssignedTo: t.ClaimedBy,
			Published: t.CreatedAt, Updated: firstOf(t.ClaimedAt, t.CreatedAt),
			DependsOn: []string{}, DependedBy: []string{},
			Execution: Execution{State: ExecutionState(column, false, false, false), Agent: t.ClaimedBy},
			State:     column, Kind: kind, Target: t.Changed, Gate: t.Gate,
			Action: t.SuggestedNext, Since: firstOf(t.ClaimedAt, t.CreatedAt),
		}
		if t.Changed != "" {
			tk.Changed = []string{t.Changed}
		}
		switch {
		case t.Gate != "" || t.Origin == "check":
			tk.Source = &TicketSource{Type: "gate", Gate: t.Gate}
		case t.Origin != "":
			tk.Source = &TicketSource{Type: t.Origin}
		}
		if m := commandRE.FindStringSubmatch(t.Reason); m != nil {
			tk.Command = m[1]
		}
		if r := strings.TrimSpace(t.Reason); r != "" {
			if len([]rune(r)) > BriefLimit {
				r = string([]rune(r)[:BriefLimit-1]) + "…"
			}
			tk.Brief = r
		}
		out = append(out, tk)
	}
	return out
}

// issueFolders are the local issue folders, each a state of the finding.
var issueFolders = map[string]string{"future": "future", "todo": "to-do", "doing": "in-progress", "done": "done"}

var issueFieldRE = regexp.MustCompile(`^- \*\*([a-z ()]+):\*\* (.*)$`)

// FromIssues reads the local issue folders under root (`issues/<state>/*.md`) into tickets:
// the folder is the state, the body's bullets the kind, gate, target and owner. A finding a
// person owns waits for input.
func FromIssues(root string) ([]Ticket, error) {
	var out []Ticket
	for folder, column := range issueFolders {
		dir := filepath.Join(root, "issues", folder)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join("issues", folder, e.Name()))
			fields, title := issueFields(filepath.Join(dir, e.Name()))
			resolved := folder == "done"
			person := fields["owner"] == "usuario" || fields["owner"] == "user"
			kind := "finding"
			if fields["kind"] == "decision" {
				kind = "decision"
			}
			date := fields["detected on"]
			t := Ticket{
				ID: "issue:" + rel, Type: "Ticket", Name: title, IsResolved: resolved,
				Published: date, Updated: date, DependsOn: []string{}, DependedBy: []string{},
				State: column, Kind: kind, Target: fields["target (ruled)"], Gate: fields["gate"],
			}
			t.Execution = Execution{State: ExecutionState(column, person && !resolved, resolved, false)}
			out = append(out, t)
		}
	}
	return out, nil
}

// issueFields are the bullets of an issue's header (`- **kind:** violation`) and its title.
func issueFields(path string) (map[string]string, string) {
	fields := map[string]string{}
	title := ""
	f, err := os.Open(path)
	if err != nil {
		return fields, title
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if title == "" && strings.HasPrefix(line, "# ") {
			title = strings.TrimPrefix(line, "# ")
			continue
		}
		if m := issueFieldRE.FindStringSubmatch(line); m != nil {
			fields[m[1]] = strings.TrimSpace(m[2])
		}
		if strings.HasPrefix(line, "## ") {
			break
		}
	}
	return fields, title
}

// Write writes the board as indented JSON.
func (b *Board) Write(w interface{ Write([]byte) (int, error) }) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(b)
}

func contains(list []string, s string) bool { return slices.Contains(list, s) }

func appendOnce(list []string, s string) []string {
	if contains(list, s) {
		return list
	}
	return append(list, s)
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func itoa(n int) string { return strconv.Itoa(n) }

// Action is the answer of an action on the board — claim, release, deliver —: what was asked,
// the ticket it acted on, or none, and what the backend said.
type Action struct {
	Protocol   string      `json:"protocol"`
	Action     string      `json:"action"`
	Mode       string      `json:"mode"`
	Ticket     *Ticket     `json:"ticket"`
	Preference *Preference `json:"preference,omitempty"`
	// Refusal is why a strict claim handed nothing: the asked ticket could not be taken, and no
	// other was taken in its place.
	Refusal string `json:"refusal,omitempty"`
	// Record is where a delivery was recorded: the record file, or the card it was posted on.
	Record  string `json:"record,omitempty"`
	Message string `json:"message,omitempty"`
}

// Preference is the ticket an agent asked for, and whether the backend handed it.
type Preference struct {
	Asked   string `json:"asked"`
	Honored bool   `json:"honored"`
}

// NewAction is the answer of an action in a mode, with no ticket yet.
func NewAction(action, mode string) *Action {
	return &Action{Protocol: Protocol, Action: action, Mode: mode}
}

// Write writes the action's answer as indented JSON.
func (a *Action) Write(w interface{ Write([]byte) (int, error) }) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(a)
}

// progressColumns are the board columns of a progress task's states.
var progressColumns = map[string]string{"todo": "to-do", "doing": "in-progress", "done": "done", "cancelled": "discarded"}

// FromWorkTasks are the progress file's tasks as tickets `progress:<id>`, of kind `progress`:
// a task to do is `to-do`, one in progress `in-progress` — worked by whoever marked it —, a
// done one `done` and resolved on its day, a cancelled one `discarded`. Each carries the task
// itself (`anchors:task`), its phase and its groups; it was published when it started, and
// last updated when it ended or started.
func FromWorkTasks(tasks []WorkTask) []Ticket {
	out := make([]Ticket, 0, len(tasks))
	for i := range tasks {
		t := tasks[i]
		column := progressColumns[t.State]
		if column == "" {
			column = "to-do"
		}
		resolved := t.State == "done" || t.State == "cancelled"
		agent := ""
		if t.State == "doing" {
			agent = t.By
		}
		tk := Ticket{
			ID: "progress:" + t.ID, Type: "Ticket", Name: t.Title, AttributedTo: t.By, AssignedTo: agent,
			IsResolved: resolved, Published: t.StartedAt, Updated: firstOf(t.DoneAt, t.StartedAt), Resolved: t.DoneAt,
			DependsOn: []string{}, DependedBy: []string{},
			Execution: Execution{State: ExecutionState(column, false, resolved && t.State == "done", t.State == "cancelled"), Agent: agent},
			State:     column, Kind: "progress", Phase: t.Phase, Groups: t.Groups,
			Since: firstOf(t.DoneAt, t.StartedAt), Task: &t,
		}
		out = append(out, tk)
	}
	return out
}
