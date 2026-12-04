// @anchors
//   code: RLSTS
//   ref: RLSAC

package flow

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/board"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/queue"
)

func TestRelease_local(t *testing.T) {
	t.Run("RLSAC-B01: In the local queue the task its holder names becomes pending again, of no one", func(t *testing.T) {})
	root := queueProject(t)
	enqueue(t, root, queue.Task{ID: "a-code", Changed: "src/a.ts", Kind: "code", Origin: "watch", SuggestedNext: "feature"})
	if _, err := runFlowCmd(t, newNextCmd(), "--root", root, "--worker", "w1"); err != nil {
		t.Fatal(err)
	}
	if _, err := runFlowCmd(t, newReleaseCmd(), "--root", root, "--worker", "w2", "--reason", "x", "a-code"); err == nil || !strings.Contains(err.Error(), "held by w1") {
		t.Errorf("another worker's task is refused: %v", err)
	}
	out, err := runFlowCmd(t, newReleaseCmd(), "--root", root, "--worker", "w1", "--reason", "blocked on a decision", "--json", "a-code")
	if err != nil {
		t.Fatal(err)
	}
	var a struct {
		Protocol, Action string
		Ticket           struct {
			ID         string `json:"id"`
			AssignedTo string `json:"assignedTo"`
			State      string `json:"anchors:state"`
		}
	}
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &a); err != nil || a.Protocol != "anchors.board/v1" || a.Action != "release" || a.Ticket.ID != "task:a-code" || a.Ticket.State != "to-do" || a.Ticket.AssignedTo != "" {
		t.Errorf("the answer: %v %+v\n%s", err, a, out)
	}
	tasks, _ := queue.List(root)
	if len(tasks) != 1 || tasks[0].State != queue.Pending || tasks[0].ClaimedBy != "" {
		t.Errorf("pending again, of no one: %+v", tasks)
	}
	if _, err := runFlowCmd(t, newReleaseCmd(), "--root", root, "--reason", "x", "a-code"); err == nil || !strings.Contains(err.Error(), "not claimed") {
		t.Errorf("a task not claimed: %v", err)
	}
}

func TestRelease_needsAReason(t *testing.T) {
	t.Run("RLSAC-E01: release with no reason, or no task named in the local queue, is refused", func(t *testing.T) {})
	root := queueProject(t)
	if _, err := runFlowCmd(t, newReleaseCmd(), "--root", root, "a-code"); err == nil || !strings.Contains(err.Error(), "--reason") {
		t.Errorf("the reason is required: %v", err)
	}
	if _, err := runFlowCmd(t, newReleaseCmd(), "--root", root, "--reason", "x"); err == nil || !strings.Contains(err.Error(), "name the task") {
		t.Errorf("the task is required: %v", err)
	}
}

type fakeBoard struct {
	mine     *board.Card
	comments []string
}

func (f *fakeBoard) Mine(string) (*board.Card, error) { return f.mine, nil }
func (f *fakeBoard) Comment(n int, body string) error {
	f.comments = append(f.comments, body)
	return nil
}

func TestRelease_github(t *testing.T) {
	t.Run("RLSAC-B02: In github mode the card the agent holds is released by the ownership comment; another number, or no card, is refused", func(t *testing.T) {})
	t.Setenv("ANCHORS_SESSION", "s1")
	cfg := &config.Config{Workflow: &config.Workflow{Mode: config.ModeGitHub, Repo: "o/r", Labels: []string{"anchors"}}}
	fb := &fakeBoard{mine: &board.Card{Number: 12, Title: "[ABCDE] x", State: "anchors:in-progress"}}
	prev := ghBoard
	defer func() { ghBoard = prev }()
	ghBoard = func(*config.Config) boardClient { return fb }
	if _, err := releaseCard(cfg, agentID(), "#13", "x"); err == nil || !strings.Contains(err.Error(), "you hold card #12") {
		t.Errorf("another card: %v", err)
	}
	a, err := releaseCard(cfg, agentID(), "", "needs a decision")
	if err != nil || len(fb.comments) != 1 || fb.comments[0] != "anchors-owner: (liberado) — needs a decision" || a.Ticket.ID != "github:#12" || a.Ticket.AssignedTo != "" {
		t.Errorf("released: %v %v %+v", err, fb.comments, a)
	}
	fb.mine = nil
	if _, err := releaseCard(cfg, agentID(), "", "x"); err == nil || !strings.Contains(err.Error(), "no open card") {
		t.Errorf("no card held: %v", err)
	}
}

func TestNextCmd_json(t *testing.T) {
	t.Run("RLSAC-B03: next --json answers the claim in the protocol: the ticket claimed, or none, and whether the preference was honored", func(t *testing.T) {})
	root := queueProject(t)
	enqueue(t, root, queue.Task{ID: "a-code", Changed: "src/a.ts", Kind: "code", Origin: "watch", SuggestedNext: "feature"})
	out, err := runFlowCmd(t, newNextCmd(), "--root", root, "--worker", "w1", "--prefer", "a-code", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var a struct {
		Action     string
		Ticket     *struct{ ID, AssignedTo string }
		Preference *struct {
			Asked   string
			Honored bool
		}
	}
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &a); err != nil || a.Action != "claim" || a.Ticket == nil || a.Ticket.ID != "task:a-code" || a.Ticket.AssignedTo != "w1" || a.Preference == nil || !a.Preference.Honored {
		t.Errorf("the claim: %v %+v\n%s", err, a, out)
	}
	out, _ = runFlowCmd(t, newNextCmd(), "--root", root, "--worker", "w2", "--json")
	if !strings.Contains(out, `"ticket": null`) || !strings.Contains(out, `"action": "claim"`) {
		t.Errorf("nothing to claim:\n%s", out)
	}
}

func TestDeliverCmd_json(t *testing.T) {
	t.Run("RLSAC-B04: deliver --json answers the delivery in the protocol: where it was recorded", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, "anchors.yaml", deliverLocalYAML)
	writeFile(t, root, "anchors.graph.yaml", deliverMap)
	writeFile(t, root, "src/pricing.ts", "export const p = 1\n")
	gitRepo(t, root)
	writeFile(t, root, "src/pricing.ts", "export const p = 2\n")
	out, err := runDeliver(t, "--root", root, "--stage", "code", "--unit", "src/pricing.ts",
		"--file", "src/pricing.ts", "--intent", "implements PRICX-B01", "--date", "2026-12-04", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var a struct{ Protocol, Action, Record, Message string }
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &a); err != nil || a.Action != "deliver" || !strings.HasPrefix(a.Record, "changes/") || !strings.Contains(a.Message, "src/pricing.ts") {
		t.Errorf("the delivery: %v %+v\n%s", err, a, out)
	}
}

func TestNextCmd_only(t *testing.T) {
	t.Run("RLSAC-B05: next --only claims the task asked for or nothing, and the answer says why it refused", func(t *testing.T) {})
	root := queueProject(t)
	enqueue(t, root, queue.Task{ID: "a-code", Changed: "src/a.ts", Kind: "code", Origin: "watch", SuggestedNext: "feature"})
	enqueue(t, root, queue.Task{ID: "b-code", Changed: "src/b.ts", Kind: "code", Origin: "watch", SuggestedNext: "feature"})
	out, err := runFlowCmd(t, newNextCmd(), "--root", root, "--worker", "w1", "--only", "b-code", "--json")
	if err != nil || !strings.Contains(out, `"id": "task:b-code"`) {
		t.Errorf("the task asked for: %v\n%s", err, out)
	}
	out, err = runFlowCmd(t, newNextCmd(), "--root", root, "--worker", "w2", "--only", "b-code", "--json")
	if err != nil || !strings.Contains(out, `"ticket": null`) || !strings.Contains(out, `"refusal": "the task b-code is held by w1"`) {
		t.Errorf("held by another: refused, nothing claimed: %v\n%s", err, out)
	}
	tasks, _ := queue.List(root)
	for _, tk := range tasks {
		if tk.ID == "a-code" && tk.State != queue.Pending {
			t.Errorf("no other task is claimed in its place: %+v", tk)
		}
	}
	out, _ = runFlowCmd(t, newNextCmd(), "--root", root, "--worker", "w2", "--only", "zzz", "--json")
	if !strings.Contains(out, `"refusal": "no pending task zzz in the queue"`) {
		t.Errorf("an unknown task:\n%s", out)
	}
	if _, err := runFlowCmd(t, newNextCmd(), "--root", root, "--only", "a", "--prefer", "b"); err == nil {
		t.Error("--only and --prefer together are refused")
	}
}
