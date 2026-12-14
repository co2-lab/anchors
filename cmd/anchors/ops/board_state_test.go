// @anchors
//   code: BSTBA
//   ref: BRSTB

package ops

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/cardevents"
	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/config"
)

var bt0 = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func TestApplyState(t *testing.T) {
	t.Run("BRSTB-B01: The state is laid over the tickets", func(t *testing.T) {})
	b := &boardproto.Board{Tickets: []boardproto.Ticket{{ID: "task:1", State: "to-do", Kind: "spec"}}}
	st := &cardstate.File{}
	c := st.Ensure("task:1", "work", "to-do", bt0)
	c.Enter("in-progress", bt0.Add(time.Hour), 0)
	c.ClaimedBy = "agent:w"
	only := st.Ensure("q-1", "work", "done", bt0)
	only.Title, only.Kind = "a decision", "decision"
	applyState(b, &config.Config{}, st)
	if len(b.Tickets) != 2 {
		t.Fatalf("the state-only card is a ticket: %+v", b.Tickets)
	}
	t1 := b.Tickets[0]
	if t1.State != "in-progress" || len(t1.Trail) != 2 || t1.AssignedTo != "agent:w" || t1.Flow != "work" {
		t.Errorf("laid over: %+v", t1)
	}
	if q := b.Tickets[1]; q.Name != "a decision" || !q.IsResolved {
		t.Errorf("a resolved ticket: %+v", q)
	}
}

func TestApplyState_attention(t *testing.T) {
	t.Run("BRSTB-B02: A card waiting for a person shows in the attention column", func(t *testing.T) {})
	b := &boardproto.Board{}
	st := &cardstate.File{}
	c := st.Ensure("q-1", "work", "in-review", bt0)
	c.Flag = &cardstate.Flag{Reason: "needs-user", Since: cardstate.Stamp(bt0)}
	applyState(b, &config.Config{}, st)
	tk := b.Tickets[0]
	if tk.State != "needs-user" || tk.Origin != "in-review" || tk.BlockedBy != "needs-user" || tk.BlockedSince == "" || tk.Execution.State != "input-required" {
		t.Errorf("in the attention column: %+v", tk)
	}
}

func TestSLE(t *testing.T) {
	t.Run("BRSTB-B03: The SLE from the events", func(t *testing.T) {})
	ev := func(card, to string, d time.Duration) cardevents.Event {
		return cardevents.Event{Type: cardevents.Moved, Card: card, Flow: "work", To: to, At: bt0.Add(d).Format(time.RFC3339)}
	}
	day := 24 * time.Hour
	evs := []cardevents.Event{ev("a", "in-progress", 0), ev("a", "done", day), ev("b", "in-progress", 0), ev("b", "done", 3*day), ev("c", "in-progress", 0)}
	got := sleOf(&config.Config{}, evs, map[string]string{"a": "spec", "b": "spec", "c": "spec"})
	if s := got["spec"]; s.P50 != 1 || s.P85 != 3 || s.P95 != 3 || s.Cards != 2 {
		t.Errorf("spec percentiles: %+v", got)
	}
	if sleOf(&config.Config{}, nil, nil) != nil {
		t.Error("no events, no SLE")
	}
}

func TestBoard_brokenState(t *testing.T) {
	t.Run("BRSTB-E01: A broken state file does not take the board away", func(t *testing.T) {})
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 6\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "anchors.board.yaml"), []byte("cards: [\n"), 0o644)
	b, err := buildBoard(root, bt0)
	if err != nil || b == nil || len(b.Tickets) != 0 {
		t.Errorf("the board goes out without the state: %v %+v", err, b)
	}
}
