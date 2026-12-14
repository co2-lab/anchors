// @anchors
//   code: FLCNF
//   ref: FLWSO

package config

import (
	"fmt"

	"github.com/co2-lab/anchors/internal/i18n"
	"path"
	"slices"
	"strings"
)

// Flow is a board's workflow: the columns a card passes through and the transitions between
// them, with who may make each one and what it requires. A project declares one or more in
// `workflow.flows`; each card follows the flow its kind or labels pick.
//
// Every column and transition has an id — what Anchors writes and reads behind the scenes: the
// `anchors:<id>` label, the protocol, the commands — and a name, what a person reads. Renaming
// a name changes nothing; changing an id is a migration of the cards.
type Flow struct {
	ID        string           `yaml:"id" json:"id"`
	Name      string           `yaml:"name" json:"name"`
	Default   bool             `yaml:"default,omitempty" json:"default,omitempty"`
	AppliesTo *FlowAppliesTo   `yaml:"applies_to,omitempty" json:"appliesTo,omitempty"`
	Branches  *FlowBranches    `yaml:"branches,omitempty" json:"branches,omitempty"`
	Columns   []FlowColumn     `yaml:"columns" json:"columns"`
	Moves     []FlowTransition `yaml:"transitions" json:"transitions"`
}

// FlowAppliesTo picks the cards a flow takes: by the kind of work, or by a label.
type FlowAppliesTo struct {
	Kinds  []string `yaml:"kinds,omitempty" json:"kinds,omitempty"`
	Labels []string `yaml:"labels,omitempty" json:"labels,omitempty"`
}

// FlowBranches are where a flow's cards may be worked: only branches matching one pattern of
// Only, and none matching Never. A name the branch flow declares stands for itself.
type FlowBranches struct {
	Only  []string `yaml:"only,omitempty" json:"only,omitempty"`
	Never []string `yaml:"never,omitempty" json:"never,omitempty"`
}

// FlowColumn is a column of a flow, with the roles Anchors acts on.
type FlowColumn struct {
	ID   string `yaml:"id" json:"id"`
	Name string `yaml:"name" json:"name"`
	// Category is todo, doing, waiting or done — the summary a board and a progress read. A
	// waiting column is a queue between steps: still by definition, never stalled.
	Category string `yaml:"category" json:"category"`
	// Initial: a card is born here. InitialFor narrows it to the kinds of work named.
	Initial    bool     `yaml:"initial,omitempty" json:"initial,omitempty"`
	InitialFor []string `yaml:"initial_for,omitempty" json:"initialFor,omitempty"`
	// Final: the card is resolved here, with its Resolution — done, cancelled or discarded.
	Final      bool   `yaml:"final,omitempty" json:"final,omitempty"`
	Resolution string `yaml:"resolution,omitempty" json:"resolution,omitempty"`
	// Active: someone works the card now — it counts toward WIP and can be stalled.
	Active bool `yaml:"active,omitempty" json:"active,omitempty"`
	// Claims: entering it claims the card for whoever moved it; leaving it releases the claim.
	Claims bool `yaml:"claims,omitempty" json:"claims,omitempty"`
	// NeedsPerson: the card waits for a person; no agent is handed it.
	NeedsPerson bool `yaml:"needs_person,omitempty" json:"needsPerson,omitempty"`
	// Review: whoever acts here may not be whoever implemented the card.
	Review bool `yaml:"review,omitempty" json:"review,omitempty"`
	// Attention: the column shows the cards that wait for a person — a card flagged needs-user
	// appears here whatever column it is in, and goes back to it when answered. One per flow.
	Attention bool `yaml:"attention,omitempty" json:"attention,omitempty"`
	// Backlog: the card exists and stays out of the queue.
	Backlog bool `yaml:"backlog,omitempty" json:"backlog,omitempty"`
	// WIP is the most cards the column holds; 0 is no limit.
	WIP int `yaml:"wip,omitempty" json:"wip,omitempty"`
	// Branch is the pattern the branch must match to work a card here: `feat/{card}-*`.
	Branch string `yaml:"branch,omitempty" json:"branch,omitempty"`
}

// FlowTransition is a move from one or more columns to one.
type FlowTransition struct {
	ID   string `yaml:"id" json:"id"`
	Name string `yaml:"name" json:"name"`
	// From are the columns it leaves; `*` is any column that is not final.
	From FlowFrom `yaml:"from" json:"from"`
	To   string   `yaml:"to" json:"to"`
	// Who may make it: agent, human, reviewer (never whoever implemented the card).
	Who      []string          `yaml:"who,omitempty" json:"who,omitempty"`
	Requires []FlowRequirement `yaml:"requires,omitempty" json:"requires,omitempty"`
	// Then is what happens after it: release-claim, enqueue-judgment.
	Then []string `yaml:"then,omitempty" json:"then,omitempty"`
	// Reopen lets the move leave a final column.
	Reopen bool `yaml:"reopen,omitempty" json:"reopen,omitempty"`
}

// FlowFrom is one column or a list of them.
type FlowFrom []string

// UnmarshalYAML reads `from: in-review` as well as `from: [in-review, in-test]`.
func (f *FlowFrom) UnmarshalYAML(unmarshal func(any) error) error {
	var one string
	if err := unmarshal(&one); err == nil {
		*f = FlowFrom{one}
		return nil
	}
	var many []string
	if err := unmarshal(&many); err != nil {
		return err
	}
	*f = many
	return nil
}

// FlowRequirement is what must hold for a move: a check Anchors knows (`pr-approved`), a gate
// clean up to a level over a scope, or the branch the move is made from.
type FlowRequirement struct {
	Check string `yaml:"-" json:"check,omitempty"`
	// Gate is a gate's name or a pattern of names; Clean the most severe level that must be
	// clean — fail (no failure), diverge (nor a divergence), pending (nor a pending item);
	// Scope where it is measured — card, branch or project.
	Gate   string `yaml:"gate,omitempty" json:"gate,omitempty"`
	Clean  string `yaml:"clean,omitempty" json:"clean,omitempty"`
	Scope  string `yaml:"scope,omitempty" json:"scope,omitempty"`
	Branch string `yaml:"branch,omitempty" json:"branch,omitempty"`
}

// UnmarshalYAML reads a requirement as a check's name or as a map.
func (r *FlowRequirement) UnmarshalYAML(unmarshal func(any) error) error {
	var name string
	if err := unmarshal(&name); err == nil {
		r.Check = name
		return nil
	}
	type plain FlowRequirement
	var p plain
	if err := unmarshal(&p); err != nil {
		return err
	}
	*r = FlowRequirement(p)
	return nil
}

// MarshalYAML writes a check back as its name.
func (r FlowRequirement) MarshalYAML() (any, error) {
	if r.Check != "" {
		return r.Check, nil
	}
	type plain FlowRequirement
	return plain(r), nil
}

// The closed vocabularies a flow is written in: Anchors acts on each word.
var (
	FlowCategories  = []string{"todo", "doing", "waiting", "done"}
	FlowResolutions = []string{"done", "cancelled", "discarded"}
	FlowWho         = []string{"agent", "human", "reviewer"}
	FlowChecks      = []string{"pr-open", "pr-approved", "pr-merged", "ci-green", "blocking-gates-pass", "comment", "judged"}
	FlowThen        = []string{"release-claim", "enqueue-judgment"}
	FlowClean       = []string{"fail", "diverge", "pending"}
	FlowScopes      = []string{"card", "branch", "project"}
)

// FlowsOf are the project's flows: the declared ones, or Anchors' own (DefaultFlow) when the
// project declares none.
func (c *Config) FlowsOf() []Flow {
	if c != nil && c.Workflow != nil && len(c.Workflow.Flows) > 0 {
		return c.Workflow.Flows
	}
	return []Flow{DefaultFlow()}
}

// FlowsDeclared says whether the project declares its flows.
func (c *Config) FlowsDeclared() bool {
	return c != nil && c.Workflow != nil && len(c.Workflow.Flows) > 0
}

// FlowFor is the flow a card follows: the first whose applies_to takes its kind or one of its
// labels, else the default flow, else the first.
func (c *Config) FlowFor(kind string, labels []string) Flow {
	flows := c.FlowsOf()
	for _, f := range flows {
		if a := f.AppliesTo; a != nil {
			if slices.Contains(a.Kinds, kind) {
				return f
			}
			for _, l := range labels {
				if slices.Contains(a.Labels, l) {
					return f
				}
			}
		}
	}
	for _, f := range flows {
		if f.Default {
			return f
		}
	}
	return flows[0]
}

// Column is the flow's column of an id.
func (f Flow) Column(id string) (FlowColumn, bool) {
	for _, c := range f.Columns {
		if c.ID == id {
			return c, true
		}
	}
	return FlowColumn{}, false
}

// InitialColumn is where a card of the kind is born: a column initial for that kind, else one
// initial for every kind.
func (f Flow) InitialColumn(kind string) string {
	for _, c := range f.Columns {
		if slices.Contains(c.InitialFor, kind) {
			return c.ID
		}
	}
	for _, c := range f.Columns {
		if c.Initial {
			return c.ID
		}
	}
	return ""
}

// MovesFrom are the transitions that leave a column.
func (f Flow) MovesFrom(column string) []FlowTransition {
	col, _ := f.Column(column)
	var out []FlowTransition
	for _, t := range f.Moves {
		if slices.Contains(t.From, column) || (slices.Contains(t.From, "*") && !col.Final) {
			out = append(out, t)
		}
	}
	return out
}

// DefaultFlow is the flow Anchors works by when a project declares none: the columns and moves
// its commands and pipelines have always used. Its names are in the project's language
// (`lang:`) — what `anchors init` and `anchors workflow --yaml` write into anchors.yaml, where
// the project's own names then live.
func DefaultFlow() Flow {
	return Flow{ID: "work", Name: flowName("work", "Work"), Default: true,
		Columns: []FlowColumn{
			{ID: "future", Name: flowName("future", "Future"), Category: "todo", Backlog: true},
			{ID: "to-do", Name: flowName("to-do", "To do"), Category: "todo", Initial: true},
			{ID: "in-progress", Name: flowName("in-progress", "In progress"), Category: "doing", Active: true, Claims: true},
			{ID: "ready-to-review", Name: flowName("ready-to-review", "Ready to review"), Category: "waiting"},
			{ID: "in-review", Name: flowName("in-review", "In review"), Category: "doing", Active: true, Claims: true, Review: true},
			{ID: "ready-to-test", Name: flowName("ready-to-test", "Ready to test"), Category: "waiting"},
			{ID: "in-test", Name: flowName("in-test", "In test"), Category: "doing", Active: true, Claims: true},
			{ID: "ready-to-release", Name: flowName("ready-to-release", "Ready to release"), Category: "waiting"},
			{ID: "production", Name: flowName("production", "In production"), Category: "done"},
			{ID: "needs-user", Name: flowName("needs-user", "Needs you"), Category: "waiting", Attention: true},
			{ID: "done", Name: flowName("done", "Done"), Category: "done", Final: true, Resolution: "done"},
			{ID: "discarded", Name: flowName("discarded", "Discarded"), Category: "done", Final: true, Resolution: "discarded"},
		},
		Moves: []FlowTransition{
			{ID: "plan", Name: flowName("plan", "Plan"), From: FlowFrom{"future"}, To: "to-do"},
			{ID: "start", Name: flowName("start", "Start"), From: FlowFrom{"to-do"}, To: "in-progress", Who: []string{"agent", "human"}},
			{ID: "give-back", Name: flowName("give-back", "Give back"), From: FlowFrom{"in-progress", "in-review", "in-test"}, To: "to-do", Then: []string{"release-claim"}},
			{ID: "submit", Name: flowName("submit", "Submit for review"), From: FlowFrom{"in-progress"}, To: "ready-to-review", Requires: []FlowRequirement{{Check: "pr-open"}}, Then: []string{"release-claim"}},
			{ID: "review", Name: flowName("review", "Review"), From: FlowFrom{"ready-to-review"}, To: "in-review", Who: []string{"reviewer"}},
			{ID: "approve", Name: flowName("approve", "Approve"), From: FlowFrom{"in-review"}, To: "ready-to-test", Requires: []FlowRequirement{{Check: "pr-approved"}}, Then: []string{"release-claim"}},
			{ID: "reject", Name: flowName("reject", "Send back"), From: FlowFrom{"in-review", "in-test"}, To: "in-progress", Requires: []FlowRequirement{{Check: "comment"}}},
			{ID: "test", Name: flowName("test", "Test"), From: FlowFrom{"ready-to-test"}, To: "in-test"},
			{ID: "pass", Name: flowName("pass", "Pass the test"), From: FlowFrom{"in-test"}, To: "ready-to-release", Then: []string{"release-claim"}},
			{ID: "ship", Name: flowName("ship", "Ship"), From: FlowFrom{"ready-to-release"}, To: "production"},
			{ID: "close", Name: flowName("close", "Close"), From: FlowFrom{"production", "ready-to-test"}, To: "done"},
			{ID: "discard", Name: flowName("discard", "Discard"), From: FlowFrom{"*"}, To: "discarded", Who: []string{"human"}, Requires: []FlowRequirement{{Check: "comment"}}},
		},
	}
}

// validateFlows refuses a flow a board could not follow: ids missing or repeated, a word out of
// a vocabulary, a move citing a column that does not exist, no column a card is born in or
// resolved in, a column no card can reach or no card can leave toward a final one, a final
// column left by a move that does not say it reopens, a gate pattern no gate matches.
func validateFlows(flows []Flow, gates []string) error {
	ids := map[string]bool{}
	defaults := 0
	for i, f := range flows {
		where := fmt.Sprintf("workflow.flows[%d]", i)
		if !concernNameRE.MatchString(f.ID) || strings.TrimSpace(f.Name) == "" {
			return fmt.Errorf("%s: a flow needs an id (lower case, words joined by hyphens) and a name", where)
		}
		if ids[f.ID] {
			return fmt.Errorf("%s: the flow id %q is declared twice", where, f.ID)
		}
		ids[f.ID] = true
		if f.Default {
			defaults++
		}
		if err := validateFlow(f, gates); err != nil {
			return fmt.Errorf("workflow.flows %q: %w", f.ID, err)
		}
	}
	if defaults > 1 {
		return fmt.Errorf("workflow.flows: %d flows say `default: true` — one at most", defaults)
	}
	return nil
}

func validateFlow(f Flow, gates []string) error {
	cols := map[string]FlowColumn{}
	for _, c := range f.Columns {
		if !concernNameRE.MatchString(c.ID) || strings.TrimSpace(c.Name) == "" {
			return fmt.Errorf("a column needs an id (lower case, words joined by hyphens) and a name: %+v", c)
		}
		if _, dup := cols[c.ID]; dup {
			return fmt.Errorf("column %q is declared twice", c.ID)
		}
		if !slices.Contains(FlowCategories, c.Category) {
			return fmt.Errorf("column %q: category %q is none of %s", c.ID, c.Category, strings.Join(FlowCategories, ", "))
		}
		if c.Final != (c.Resolution != "") {
			return fmt.Errorf("column %q: a final column says its resolution (%s), and only a final one does", c.ID, strings.Join(FlowResolutions, ", "))
		}
		if c.Final && !slices.Contains(FlowResolutions, c.Resolution) {
			return fmt.Errorf("column %q: resolution %q is none of %s", c.ID, c.Resolution, strings.Join(FlowResolutions, ", "))
		}
		if c.WIP < 0 {
			return fmt.Errorf("column %q: wip is a count of cards, 0 for no limit", c.ID)
		}
		if err := validPattern(c.Branch); err != nil {
			return fmt.Errorf("column %q: branch %w", c.ID, err)
		}
		cols[c.ID] = c
	}
	attention := 0
	for _, c := range f.Columns {
		if c.Attention {
			attention++
			if c.Initial || c.Final || len(c.InitialFor) > 0 {
				return fmt.Errorf("column %q: an attention column shows flagged cards; it is no column a card is born or resolved in", c.ID)
			}
		}
	}
	if attention > 1 {
		return fmt.Errorf("%d columns say `attention: true` — one per flow shows the cards that wait for a person", attention)
	}
	var initials, finals []string
	for _, c := range f.Columns {
		if c.Initial || len(c.InitialFor) > 0 {
			initials = append(initials, c.ID)
		}
		if c.Final {
			finals = append(finals, c.ID)
		}
	}
	if len(initials) == 0 {
		return fmt.Errorf("no column is initial — say where a card is born (`initial: true`)")
	}
	if len(finals) == 0 {
		return fmt.Errorf("no column is final — say where a card is resolved (`final: true` with its resolution)")
	}
	moves := map[string]bool{}
	next := map[string][]string{}
	for _, t := range f.Moves {
		if !concernNameRE.MatchString(t.ID) || strings.TrimSpace(t.Name) == "" {
			return fmt.Errorf("a transition needs an id (lower case, words joined by hyphens) and a name: %+v", t)
		}
		if moves[t.ID] {
			return fmt.Errorf("transition %q is declared twice", t.ID)
		}
		moves[t.ID] = true
		if _, ok := cols[t.To]; !ok {
			return fmt.Errorf("transition %q goes to %q, which is no column of the flow", t.ID, t.To)
		}
		if len(t.From) == 0 {
			return fmt.Errorf("transition %q leaves no column — `from:` a column, a list, or `*`", t.ID)
		}
		for _, from := range t.From {
			if from == "*" {
				for id, c := range cols {
					if !c.Final && id != t.To {
						next[id] = append(next[id], t.To)
					}
				}
				continue
			}
			c, ok := cols[from]
			if !ok {
				return fmt.Errorf("transition %q leaves %q, which is no column of the flow", t.ID, from)
			}
			if c.Final && !t.Reopen {
				return fmt.Errorf("transition %q leaves the final column %q — say `reopen: true` if it reopens the card", t.ID, from)
			}
			next[from] = append(next[from], t.To)
		}
		for _, w := range t.Who {
			if !slices.Contains(FlowWho, w) {
				return fmt.Errorf("transition %q: who %q is none of %s", t.ID, w, strings.Join(FlowWho, ", "))
			}
		}
		for _, th := range t.Then {
			if !slices.Contains(FlowThen, th) {
				return fmt.Errorf("transition %q: then %q is none of %s", t.ID, th, strings.Join(FlowThen, ", "))
			}
		}
		for _, r := range t.Requires {
			if err := validRequirement(r, gates); err != nil {
				return fmt.Errorf("transition %q: %w", t.ID, err)
			}
		}
	}
	// Every column is reached from where cards are born, and leads to where they are resolved.
	reach := map[string]bool{}
	var walk func(string)
	walk = func(id string) {
		if reach[id] {
			return
		}
		reach[id] = true
		for _, n := range next[id] {
			walk(n)
		}
	}
	for _, i := range initials {
		walk(i)
	}
	for _, c := range f.Columns {
		if c.Attention {
			continue // a flagged card shows here; no move takes it in or out
		}
		if !reach[c.ID] && !c.Backlog {
			return fmt.Errorf("column %q is reached by no move from an initial column", c.ID)
		}
		if !c.Final && !leadsToFinal(c.ID, next, cols) {
			return fmt.Errorf("column %q leads to no final column — a card there could never be resolved", c.ID)
		}
	}
	return nil
}

func leadsToFinal(start string, next map[string][]string, cols map[string]FlowColumn) bool {
	seen := map[string]bool{}
	queue := []string{start}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		if cols[id].Final {
			return true
		}
		queue = append(queue, next[id]...)
	}
	return false
}

func validRequirement(r FlowRequirement, gates []string) error {
	set := 0
	for _, v := range []string{r.Check, r.Gate, r.Branch} {
		if v != "" {
			set++
		}
	}
	if set != 1 {
		return fmt.Errorf("a requirement is one of a check (%s), `{gate: …}` or `{branch: …}`", strings.Join(FlowChecks, ", "))
	}
	switch {
	case r.Check != "":
		if !slices.Contains(FlowChecks, r.Check) {
			return fmt.Errorf("requirement %q is none of %s", r.Check, strings.Join(FlowChecks, ", "))
		}
	case r.Gate != "":
		if r.Clean != "" && !slices.Contains(FlowClean, r.Clean) {
			return fmt.Errorf("gate %q: clean %q is none of %s", r.Gate, r.Clean, strings.Join(FlowClean, ", "))
		}
		if r.Scope != "" && !slices.Contains(FlowScopes, r.Scope) {
			return fmt.Errorf("gate %q: scope %q is none of %s", r.Gate, r.Scope, strings.Join(FlowScopes, ", "))
		}
		if err := validPattern(r.Gate); err != nil {
			return fmt.Errorf("gate %w", err)
		}
		if len(gates) > 0 && !slices.ContainsFunc(gates, func(g string) bool { ok, _ := path.Match(r.Gate, g); return ok }) {
			return fmt.Errorf("gate %q matches no gate the project declares — a typo would make the move always pass", r.Gate)
		}
	case r.Branch != "":
		if err := validPattern(r.Branch); err != nil {
			return fmt.Errorf("branch %w", err)
		}
	}
	if r.Gate == "" && (r.Clean != "" || r.Scope != "") {
		return fmt.Errorf("clean and scope belong to a gate requirement")
	}
	return nil
}

// validPattern refuses a glob that path.Match cannot read, with the placeholders a branch
// pattern may hold ({card}, {kind}, {code}) taken as any text.
func validPattern(p string) error {
	if p == "" {
		return nil
	}
	q := strings.NewReplacer("{card}", "x", "{kind}", "x", "{code}", "x").Replace(p)
	if _, err := path.Match(q, ""); err != nil {
		return fmt.Errorf("%q is no pattern: %v", p, err)
	}
	return nil
}

// AttentionColumn is the flow's column that shows the cards waiting for a person, empty when it
// has none.
func (f Flow) AttentionColumn() string {
	for _, c := range f.Columns {
		if c.Attention {
			return c.ID
		}
	}
	return ""
}

// FlowEvents says where the events of the board's cards go, besides the state Anchors keeps in
// anchors.board.yaml: `files` appends them to anchors.events.jsonl, `hook` hands them to a
// command or a URL — what a system that keeps the history on its side subscribes to.
type FlowEvents struct {
	Store []string        `yaml:"store,omitempty"`
	Hook  *FlowEventsHook `yaml:"hook,omitempty"`
	// Trail is how many stays in columns the state keeps per card (default 20, 0 for all).
	Trail *int `yaml:"trail,omitempty"`
}

// FlowEventsHook is where `hook` hands each event, as JSON: a command's standard input, or a POST.
type FlowEventsHook struct {
	Command string `yaml:"command,omitempty"`
	URL     string `yaml:"url,omitempty"`
}

// DefaultTrail is how many stays the state keeps per card when the project says nothing.
const DefaultTrail = 20

// EventsTo says whether the events go to a store: files or hook.
func (c *Config) EventsTo(store string) bool {
	if c == nil || c.Workflow == nil || c.Workflow.Events == nil {
		return false
	}
	return slices.Contains(c.Workflow.Events.Store, store)
}

// TrailKeep is how many stays the state keeps per card.
func (c *Config) TrailKeep() int {
	if c == nil || c.Workflow == nil || c.Workflow.Events == nil || c.Workflow.Events.Trail == nil {
		return DefaultTrail
	}
	return max(0, *c.Workflow.Events.Trail)
}

// validateEvents refuses a destination Anchors does not know, or a hook with nowhere to go.
func validateEvents(e *FlowEvents) error {
	if e == nil {
		return nil
	}
	for _, s := range e.Store {
		if s != "files" && s != "hook" {
			return fmt.Errorf("workflow.events.store: %q is none of files, hook", s)
		}
	}
	hook := e.Hook != nil && (e.Hook.Command != "" || e.Hook.URL != "")
	if slices.Contains(e.Store, "hook") != hook {
		return fmt.Errorf("workflow.events: `store: [hook]` and `hook: {command | url}` go together")
	}
	if e.Hook != nil && e.Hook.Command != "" && e.Hook.URL != "" {
		return fmt.Errorf("workflow.events.hook: a command or a url, not both")
	}
	return nil
}

// LabelColumns are the columns a backend of labels marks with `anchors:<id>`: every column but a
// final one resolving the card as done — there the issue is closed, and the closed state says it.
func (f Flow) LabelColumns() []string {
	var out []string
	for _, c := range f.Columns {
		if c.Final && c.Resolution == "done" {
			continue
		}
		out = append(out, c.ID)
	}
	return out
}

// FlowLabels are the labels of every flow's label columns, each once, in the flows' order.
func (c *Config) FlowLabels() []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range c.FlowsOf() {
		for _, id := range f.LabelColumns() {
			if l := FlowLabel(id); !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	return out
}

// flowName is the name of a part of Anchors' own flow in the language of the run, or its English
// name when the catalog has none.
func flowName(id, english string) string {
	if t := i18n.T("flow.name." + id); t != "" && t != "flow.name."+id {
		return t
	}
	return english
}

// FlowLabel is the label a card in a column carries in a backend of labels: `anchors:<id>`.
func FlowLabel(column string) string { return "anchors:" + column }

// FlowGatesOf are the gate names a flow's requirements can match: the project's.
func gateNames(gs []Gate) []string {
	out := make([]string, 0, len(gs))
	for _, g := range gs {
		out = append(out, g.Name)
	}
	return out
}
