// @anchors
//   code: BRTSC
//   ref: BRDPS

package boardproto

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewBoardCarriesTheProtocol(t *testing.T) {
	t.Run("BRDPS-B01: A board names its protocol and version, maps its terms to ForgeFed and Activity Streams, and starts with empty lists", func(t *testing.T) {})
	b := New("local", "2026-12-04T10:00:00Z")
	if b.Protocol != "anchors.board/v1" || b.Mode != "local" || b.Context["assignedTo"] != "forge:assignedTo" || b.Context["@vocab"] == nil {
		t.Errorf("the envelope: %+v", b)
	}
	if b.Tickets == nil || b.Plans == nil || b.Phases == nil {
		t.Error("the lists are empty, never null")
	}
	var sb strings.Builder
	if err := b.Write(&sb); err != nil || !strings.Contains(sb.String(), `"protocol": "anchors.board/v1"`) || !strings.Contains(sb.String(), `"tickets": []`) {
		t.Errorf("written as JSON: %v\n%s", err, sb.String())
	}
}

func TestExecutionStateIsA2A(t *testing.T) {
	t.Run("BRDPS-B02: An agent's execution of a ticket is an A2A task state, from its column and what it waits for", func(t *testing.T) {})
	for _, c := range []struct {
		column                  string
		person, done, discarded bool
		want                    string
	}{
		{"to-do", false, false, false, "submitted"},
		{"ready-to-review", false, false, false, "submitted"},
		{"in-progress", false, false, false, "working"},
		{"in-review", false, false, false, "working"},
		{"in-test", false, false, false, "working"},
		{"in-progress", true, false, false, "input-required"},
		{"production", false, false, false, "completed"},
		{"to-do", false, true, false, "completed"},
		{"to-do", false, false, true, "canceled"},
	} {
		if got := ExecutionState(c.column, c.person, c.done, c.discarded); got != c.want {
			t.Errorf("%+v: %s, want %s", c, got, c.want)
		}
	}
}

func TestFromGitHub(t *testing.T) {
	t.Run("BRDPS-B03: A GitHub card is a ticket: its column the state, its owner the assignee, blocked-by and desbloqueia its dependencies, its title the kind", func(t *testing.T) {})
	items := []GitHubItem{
		{Number: 1, Title: "[ABCDE] Implementar spec — x", State: "anchors:in-progress", Owner: "host/a", Code: "ABCDE", Parent: "PLANX-W01", Needs: []string{"PLANX-W01"}, Created: "c", Updated: "u"},
		{Number: 2, Title: "[decision] which store", State: "anchors:in-progress", Escalated: true, BlockedBy: "", Unblocks: "3"},
		{Number: 3, Title: "[ABCDF] y", State: "anchors:to-do", BlockedBy: "2"},
		{Number: 4, Title: "[dep-honored] Violação @ src/a.ts", State: "anchors:production", Target: "src/a.ts", Closed: "z"},
		{Number: 5, Title: "[bug] the claim loops", State: "anchors:to-do", Bug: true, Labels: []string{"anchors:discarded"}},
	}
	got := map[string]Ticket{}
	for _, tk := range FromGitHub(items) {
		got[tk.ID] = tk
	}
	one := got["github:#1"]
	if one.Type != "Ticket" || one.State != "in-progress" || one.AssignedTo != "host/a" || one.Execution.State != "working" || one.Execution.Agent != "host/a" || one.Kind != "work" || one.Code != "ABCDE" || one.Phase != "PLANX-W01" {
		t.Errorf("a card worked: %+v", one)
	}
	if two := got["github:#2"]; two.Kind != "decision" || two.Execution.State != "input-required" || strings.Join(two.DependedBy, ",") != "github:#3" {
		t.Errorf("a decision a person owes, unblocking #3: %+v", two)
	}
	if three := got["github:#3"]; strings.Join(three.DependsOn, ",") != "github:#2" {
		t.Errorf("a card blocked by #2: %+v", three)
	}
	if four := got["github:#4"]; four.Kind != "finding" || four.Gate != "dep-honored" || !four.IsResolved || four.Execution.State != "completed" {
		t.Errorf("a gate finding resolved: %+v", four)
	}
	if five := got["github:#5"]; five.Kind != "bug" || five.Execution.State != "canceled" {
		t.Errorf("a discarded bug: %+v", five)
	}
}

func TestFromTasks(t *testing.T) {
	t.Run("BRDPS-B04: A task of the local queue is a ticket of work: pending waits, claimed is worked by whoever claimed it", func(t *testing.T) {})
	tks := FromTasks([]Task{
		{ID: "1-spec-a", Changed: "a.spec.md", SuggestedNext: "code", State: "pending", CreatedAt: "t0"},
		{ID: "2-code-b", Changed: "b.go", SuggestedNext: "test", State: "claimed", CreatedAt: "t0", ClaimedBy: "w1", ClaimedAt: "t1"},
	})
	if tks[0].ID != "task:1-spec-a" || tks[0].Name != "code a.spec.md" || tks[0].State != "to-do" || tks[0].Execution.State != "submitted" || tks[0].AssignedTo != "" {
		t.Errorf("pending: %+v", tks[0])
	}
	if tks[1].State != "in-progress" || tks[1].AssignedTo != "w1" || tks[1].Execution.State != "working" || tks[1].Updated != "t1" || tks[1].Kind != "change" {
		t.Errorf("claimed: %+v", tks[1])
	}
}

func TestFromIssues(t *testing.T) {
	t.Run("BRDPS-B05: A local issue is a ticket: its folder the state, its bullets the kind, gate and target, a person's open decision waiting for input", func(t *testing.T) {})
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("issues/todo/2026-12-01--violation--dep-honored--src-a.ts.md", "# VIOLATION: src/a.ts\n\n- **kind:** violation\n- **target (ruled):** src/a.ts\n- **gate:** dep-honored\n- **owner:** agente\n- **detected on:** 2026-12-01\n\n## Violated invariant\n")
	write("issues/doing/2026-12-02--decision--x.md", "# DECISION: x.spec.md\n\n- **kind:** decision\n- **target (ruled):** x.spec.md\n- **owner:** usuario\n- **detected on:** 2026-12-02\n")
	write("issues/done/2026-11-01--stale--y.md", "# STALE: y\n\n- **kind:** stale\n- **target (ruled):** y\n- **owner:** agente\n- **detected on:** 2026-11-01\n")
	tks, err := FromIssues(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Ticket{}
	for _, tk := range tks {
		got[tk.ID] = tk
	}
	v := got["issue:issues/todo/2026-12-01--violation--dep-honored--src-a.ts.md"]
	if v.Name != "VIOLATION: src/a.ts" || v.State != "to-do" || v.Kind != "finding" || v.Gate != "dep-honored" || v.Target != "src/a.ts" || v.Execution.State != "submitted" || v.Published != "2026-12-01" {
		t.Errorf("a violation to do: %+v", v)
	}
	if d := got["issue:issues/doing/2026-12-02--decision--x.md"]; d.Kind != "decision" || d.State != "in-progress" || d.Execution.State != "input-required" {
		t.Errorf("a person's decision: %+v", d)
	}
	if s := got["issue:issues/done/2026-11-01--stale--y.md"]; !s.IsResolved || s.State != "done" || s.Execution.State != "completed" {
		t.Errorf("a stale finding done: %+v", s)
	}
	if none, err := FromIssues(t.TempDir()); err != nil || len(none) != 0 {
		t.Errorf("no issues folder, no tickets: %v %v", none, err)
	}
}

func TestSortIsStable(t *testing.T) {
	t.Run("BRDPS-B06: Two reads of the same state are the same document: tickets by id, plans by path, phases by code", func(t *testing.T) {})
	b := New("local", "t")
	b.Tickets = []Ticket{{ID: "task:b"}, {ID: "issue:a"}}
	b.Plans = []Plan{{Path: "plans/02.md"}, {Path: "plans/01.md"}}
	b.Phases = []Phase{{Code: "ZZZZZ-W01"}, {Code: "AAAAA-W02"}}
	b.Sort()
	if b.Tickets[0].ID != "issue:a" || b.Plans[0].Path != "plans/01.md" || b.Phases[0].Code != "AAAAA-W02" {
		t.Errorf("sorted: %+v %+v %+v", b.Tickets, b.Plans, b.Phases)
	}
}

func TestActionAnswer(t *testing.T) {
	t.Run("BRDPS-B07: An action's answer names the protocol, the action, the mode and its ticket", func(t *testing.T) {})
	a := NewAction("claim", "local")
	a.Preference = &Preference{Asked: "x", Honored: false}
	a.Record, a.Message = "changes/x.md", "nothing to claim"
	var sb strings.Builder
	if err := a.Write(&sb); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"protocol": "anchors.board/v1"`, `"action": "claim"`, `"mode": "local"`, `"ticket": null`, `"asked": "x"`, `"record": "changes/x.md"`, `"message": "nothing to claim"`} {
		if !strings.Contains(sb.String(), want) {
			t.Errorf("the answer lacks %s:\n%s", want, sb.String())
		}
	}
}

func TestFromTasks_meaning(t *testing.T) {
	t.Run("BRDPS-B32: A queue task says what it is, where it came from and what answers it", func(t *testing.T) {})
	long := strings.Repeat("x", 400)
	tks := FromTasks([]Task{
		{ID: "judge-guidance-honored-AGENTS", Changed: "AGENTS.md", Kind: "judgment", SuggestedNext: "review", State: "pending", CreatedAt: "t0", Origin: "check",
			Gate: "guidance-honored", Reason: "gate 'guidance-honored' — record the verdict with `anchors judge AGENTS.md --gate guidance-honored --verdict pass|fail|waived --reason ...` " + long},
		{ID: "3-spec-c", Changed: "c.spec.md", Kind: "spec", SuggestedNext: "code", State: "pending", CreatedAt: "t2", Origin: "watch"},
	})
	j := tks[0]
	if j.Kind != "judgment" || j.Gate != "guidance-honored" || j.Action != "review" || !strings.HasPrefix(j.Command, "anchors judge AGENTS.md --gate guidance-honored") ||
		len(j.Changed) != 1 || j.Since != "t0" || j.Source == nil || j.Source.Type != "gate" || j.Source.Gate != "guidance-honored" || len([]rune(j.Brief)) != BriefLimit {
		t.Errorf("a judgment task: %+v %+v", j, j.Source)
	}
	if c := tks[1]; c.Kind != "change" || c.Source == nil || c.Source.Type != "watch" || c.Gate != "" {
		t.Errorf("a change task: %+v", c)
	}
	if GateOfTask("judge-review-deep-src-x", []string{"review", "review-deep"}) != "review-deep" || GateOfTask("1-spec-a", []string{"review"}) != "" {
		t.Error("the longest gate prefixing the id")
	}
}

func TestBoardFilterKeepsTheWorkInHand(t *testing.T) {
	t.Run("BRDPS-B33: A reader asks the board for the tickets open, those resolved lately, at most a number, and is told how many were left out", func(t *testing.T) {})
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	board := func() *Board {
		b := New("local", now.Format(time.RFC3339))
		b.Tickets = []Ticket{
			{ID: "a"}, {ID: "b"},
			{ID: "c", IsResolved: true, Resolved: now.Add(-time.Hour).Format(time.RFC3339)},
			{ID: "d", IsResolved: true, Updated: now.Add(-30 * 24 * time.Hour).Format(time.RFC3339)},
		}
		return b
	}
	ids := func(b *Board) string {
		var s []string
		for _, t := range b.Tickets {
			s = append(s, t.ID)
		}
		return strings.Join(s, ",")
	}
	b := board()
	b.Filter(TicketFilter{})
	if ids(b) != "a,b,c,d" || b.Omitted != 0 {
		t.Errorf("no filter keeps all: %s %d", ids(b), b.Omitted)
	}
	b = board()
	b.Filter(TicketFilter{Open: true})
	if ids(b) != "a,b" || b.Omitted != 2 {
		t.Errorf("open: %s %d", ids(b), b.Omitted)
	}
	b = board()
	b.Filter(TicketFilter{Open: true, ResolvedSince: now.Add(-24 * time.Hour)})
	if ids(b) != "a,b,c" || b.Omitted != 1 {
		t.Errorf("open and resolved within a day: %s %d", ids(b), b.Omitted)
	}
	b = board()
	b.Filter(TicketFilter{Open: true, Limit: 1})
	if ids(b) != "a" || b.Omitted != 3 {
		t.Errorf("a limit of one: %s %d", ids(b), b.Omitted)
	}
}

func TestFromWorkTasks(t *testing.T) {
	t.Run("BRDPS-B34: A progress task is a ticket that carries the task", func(t *testing.T) {})
	got := FromWorkTasks([]WorkTask{
		{ID: "A-K01", Title: "a", State: "todo", Weight: 1},
		{ID: "A-K02", Title: "b", State: "doing", By: "ana", StartedAt: "2026-12-01", Phase: "A-W01"},
		{ID: "A-K03", Title: "c", State: "done", StartedAt: "2026-12-01", DoneAt: "2026-12-02"},
		{ID: "A-K04", Title: "d", State: "cancelled"},
	})
	want := []string{"progress:A-K01 to-do submitted false  ", "progress:A-K02 in-progress working false ana ", "progress:A-K03 done completed true  2026-12-02", "progress:A-K04 discarded canceled true  "}
	for i, tk := range got {
		line := fmt.Sprintf("%s %s %s %v %s %s", tk.ID, tk.State, tk.Execution.State, tk.IsResolved, tk.AssignedTo, tk.Resolved)
		if line != want[i] || tk.Kind != "progress" || tk.Task == nil || tk.Task.ID != tk.ID[len("progress:"):] {
			t.Errorf("%d: %q %+v", i, line, tk)
		}
	}
	if got[1].Phase != "A-W01" || got[1].Published != "2026-12-01" || got[2].Updated != "2026-12-02" {
		t.Errorf("phase and dates: %+v %+v", got[1], got[2])
	}
}

func TestFilterLimitByKind(t *testing.T) {
	t.Run("BRDPS-B35: The limit cuts the resolved first and never empties a kind", func(t *testing.T) {})
	tk := func(id, kind string, resolved string) Ticket {
		return Ticket{ID: id, Kind: kind, IsResolved: resolved != "", Resolved: resolved}
	}
	board := func() *Board {
		return &Board{Tickets: []Ticket{
			tk("p1", "progress", ""), tk("p2", "progress", ""), tk("p3", "progress", ""), tk("p4", "progress", ""),
			tk("p5", "progress", "2026-12-20T00:00:00Z"), tk("p6", "progress", "2026-12-25T00:00:00Z"),
			tk("j1", "judgment", ""), tk("j2", "judgment", ""),
		}}
	}
	ids := func(b *Board) string {
		var s []string
		for _, t := range b.Tickets {
			s = append(s, t.ID)
		}
		return strings.Join(s, ",")
	}
	b := board()
	b.Filter(TicketFilter{Limit: 7})
	if ids(b) != "p1,p2,p3,p4,p6,j1,j2" || b.Omitted != 1 {
		t.Errorf("the longest resolved goes first: %s %d", ids(b), b.Omitted)
	}
	b = board()
	b.Filter(TicketFilter{Limit: 6})
	if ids(b) != "p1,p2,p3,p4,j1,j2" || b.Omitted != 2 {
		t.Errorf("every resolved before an open one: %s %d", ids(b), b.Omitted)
	}
	b = board()
	b.Filter(TicketFilter{Limit: 3})
	if ids(b) != "p1,p2,j1" || b.Omitted != 5 {
		t.Errorf("the open shared among the kinds: %s %d", ids(b), b.Omitted)
	}
	b = board()
	b.Filter(TicketFilter{Limit: 1})
	if len(b.Tickets) != 1 || b.Omitted != 7 {
		t.Errorf("a limit of one keeps one: %s %d", ids(b), b.Omitted)
	}
}
