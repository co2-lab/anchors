// @anchors
//   code: CRTCC
//   ref: CRDSA

package flow

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/cardevents"
	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/flowmove"
	"github.com/co2-lab/anchors/internal/queue"
	"github.com/co2-lab/anchors/internal/testkit"
)

func cardsProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	yaml := "version: 6\nworkflow:\n  mode: manual\n  events:\n    store: [files]\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	old := nowFn
	nowFn = func() time.Time { return time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { nowFn = old })
	return root
}

func seed(t *testing.T, root, id, column string) {
	t.Helper()
	if err := cardstate.Update(root, func(f *cardstate.File) error {
		c := f.Ensure(id, "work", column, time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
		c.Kind, c.Title = "decision", "a card"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func runCards(t *testing.T, c interface {
	SetArgs([]string)
	Execute() error
}, args ...string) (string, error) {
	t.Helper()
	c.SetArgs(args)
	var err error
	out := testkit.CaptureStdout(t, func() { err = c.Execute() })
	return out, err
}

func TestMove_allowed(t *testing.T) {
	t.Run("CRDSA-B01: A move the flow allows is written and recorded", func(t *testing.T) {})
	root := cardsProject(t)
	seed(t, root, "c1", "to-do")
	if out, err := runCards(t, newTransitionCmd(), "c1", "in-progress", "--root", root); err != nil || !strings.Contains(out, "to-do → in-progress (start)") {
		t.Fatalf("moved: %v %s", err, out)
	}
	st, _ := cardstate.Load(root)
	c := st.Card("c1")
	if c.Column != "in-progress" || c.ClaimedBy == "" || c.Implementer == "" {
		t.Fatalf("claimed in in-progress: %+v", c)
	}
	if _, err := runCards(t, newTransitionCmd(), "c1", "give-back", "--root", root); err != nil {
		t.Fatal(err)
	}
	st, _ = cardstate.Load(root)
	if c := st.Card("c1"); c.Column != "to-do" || c.ClaimedBy != "" || len(c.Trail) != 3 {
		t.Errorf("released in to-do: %+v", c)
	}
	evs, _ := cardevents.Read(root)
	var types []string
	for _, e := range evs {
		types = append(types, e.Type)
	}
	if strings.Join(types, ",") != "card.moved,card.claimed,card.moved,card.released" {
		t.Errorf("each move recorded: %v", types)
	}
}

func TestMove_refused(t *testing.T) {
	t.Run("CRDSA-B02: A move the flow refuses changes nothing", func(t *testing.T) {})
	old := flowmove.PRInfo
	flowmove.PRInfo = func(string, string) (flowmove.PR, error) { return flowmove.PR{}, errors.New("no pull request") }
	t.Cleanup(func() { flowmove.PRInfo = old })
	root := cardsProject(t)
	seed(t, root, "c1", "in-progress")
	before, _ := os.ReadFile(cardstate.Path(root))
	out, err := runCards(t, newTransitionCmd(), "c1", "ready-to-review", "--root", root, "--json")
	var ec common.ExitCode
	if !errors.As(err, &ec) || ec.Code != ExitTransitionRefused {
		t.Fatalf("exits 5: %v", err)
	}
	if after, _ := os.ReadFile(cardstate.Path(root)); string(after) != string(before) {
		t.Error("the state is as it was")
	}
	var r transitionResult
	if json.Unmarshal([]byte(out), &r) != nil || len(r.Refused) != 1 || r.Refused[0].Requirement != "pr-open" {
		t.Errorf("pr-open unmet: %s", out)
	}
}

func TestAnswer(t *testing.T) {
	t.Run("CRDSA-B03: An answer lets the card go on", func(t *testing.T) {})
	root := cardsProject(t)
	seed(t, root, "c1", "to-do")
	_ = cardstate.Update(root, func(f *cardstate.File) error {
		c := f.Card("c1")
		c.Question = &cardstate.Question{Text: "A or B?", At: "x"}
		c.Flag = &cardstate.Flag{Reason: "needs-user", Since: "x"}
		return nil
	})
	out, err := runCards(t, newAnswerCmd(), "c1", "--text", "A", "--by", "human:ana", "--root", root, "--json")
	if err != nil || !strings.Contains(out, `"text": "A"`) {
		t.Fatalf("answered: %v %s", err, out)
	}
	st, _ := cardstate.Load(root)
	if c := st.Card("c1"); c.Answer == nil || c.Answer.By != "human:ana" || c.Flag != nil {
		t.Errorf("the card holds the answer and no longer waits: %+v", c)
	}
	evs, _ := cardevents.Read(root)
	if len(evs) != 2 || evs[0].Type != cardevents.Answered || evs[1].Type != cardevents.Unflagged {
		t.Errorf("the answer recorded: %+v", evs)
	}
}

func TestMove_queueCard(t *testing.T) {
	t.Run("CRDSA-B04: A card of the queue enters the state where the queue puts it", func(t *testing.T) {})
	root := cardsProject(t)
	if err := os.WriteFile(filepath.Join(root, "a.spec.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Enqueue(root, queue.Task{ID: "1-spec-a", Changed: "a.spec.md", Kind: "spec", Origin: "watch", SuggestedNext: "spec", CreatedAt: "2026-12-14T09:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if _, err := runCards(t, newTransitionCmd(), "1-spec-a", "in-progress", "--root", root); err != nil {
		t.Fatal(err)
	}
	st, _ := cardstate.Load(root)
	if c := st.Card("task:1-spec-a"); c == nil || c.Trail[0].Column != "to-do" || c.Column != "in-progress" {
		t.Errorf("written from the initial column: %+v", c)
	}
}

func TestQueueSteps(t *testing.T) {
	t.Run("CRDSA-B05: The queue's claim and close follow the flow", func(t *testing.T) {})
	root := cardsProject(t)
	cfg, _ := config.Load(filepath.Join(root, "anchors.yaml"))
	recordQueueStep(root, cfg, boardproto.Ticket{ID: "task:1-spec-a", Kind: "spec"}, "agent:w", true)
	st, _ := cardstate.Load(root)
	if c := st.Card("task:1-spec-a"); c == nil || c.Column != "in-progress" || c.ClaimedBy != "agent:w" {
		t.Fatalf("claimed in in-progress: %+v", c)
	}
	recordDone(root, "1-spec-a")
	st, _ = cardstate.Load(root)
	if c := st.Card("task:1-spec-a"); c.Column != "done" || c.ClaimedBy != "" {
		t.Errorf("done: %+v", c)
	}
}

func TestEscalateLocal(t *testing.T) {
	t.Run("CRDSA-B06: An escalation outside github mode is a card of the state", func(t *testing.T) {})
	root := cardsProject(t)
	cfg, _ := config.Load(filepath.Join(root, "anchors.yaml"))
	if _, err := runCards(t, &fnCmd{func() error { return escalateLocal(root, cfg, "A or B?", "", true, false, []string{"A"}) }}); err != nil {
		t.Fatal(err)
	}
	st, _ := cardstate.Load(root)
	if len(st.Cards) != 1 || st.Cards[0].Flag == nil || st.Cards[0].Question.Text != "A or B?" || st.Cards[0].Kind != "decision" {
		t.Errorf("a card waiting for a person: %+v", st.Cards)
	}
}

type fnCmd struct{ fn func() error }

func (f *fnCmd) SetArgs([]string) {}
func (f *fnCmd) Execute() error   { return f.fn() }

func TestCards_refused(t *testing.T) {
	t.Run("CRDSA-E01: A card nobody can find, or a bad argument, is refused", func(t *testing.T) {})
	root := cardsProject(t)
	seed(t, root, "plain", "to-do")
	for _, c := range []struct {
		cmd interface {
			SetArgs([]string)
			Execute() error
		}
		args []string
		want string
	}{
		{newTransitionCmd(), []string{"nope", "done", "--root", root}, "anchors board --json"},
		{newTransitionCmd(), []string{"plain", "done", "--as", "robot", "--root", root}, "agent or human"},
		{newAnswerCmd(), []string{"plain", "--text", "", "--root", root}, "empty"},
		{newAnswerCmd(), []string{"plain", "--text", "x", "--root", root}, "holds no question"},
	} {
		if _, err := runCards(t, c.cmd, c.args...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v refused with %q: %v", c.args, c.want, err)
		}
	}
}

func TestMove_hookFails(t *testing.T) {
	t.Run("CRDSA-E02: A hook that fails does not undo the move", func(t *testing.T) {})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	root := cardsProject(t)
	yaml := "version: 6\nworkflow:\n  mode: manual\n  events:\n    store: [hook]\n    hook: { url: \"" + srv.URL + "\" }\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	seed(t, root, "c1", "to-do")
	var err error
	msg := testkit.CaptureStderr(t, func() { _, err = runCards(t, newTransitionCmd(), "c1", "in-progress", "--root", root) })
	if err != nil {
		t.Fatalf("the move stands: %v", err)
	}
	st, _ := cardstate.Load(root)
	waiting, _ := filepath.Glob(filepath.Join(root, ".anchors", "outbox", "*.json"))
	if st.Card("c1").Column != "in-progress" || len(waiting) == 0 || !strings.Contains(msg, "outbox") {
		t.Errorf("state written, event waiting, failure said: %s %v %s", st.Card("c1").Column, waiting, msg)
	}
}

func TestMove_progressTask(t *testing.T) {
	t.Run("CRDSA-B07: A progress task is moved by the progress", func(t *testing.T) {})
	root := cardsProject(t)
	_, err := runCards(t, newTransitionCmd(), "progress:APBSP-K01", "in-progress", "--root", root)
	if err == nil || !strings.Contains(err.Error(), "anchors progress start|done|cancel APBSP-K01") {
		t.Fatalf("refused, naming the progress: %v", err)
	}
	if st, _ := cardstate.Load(root); st != nil && st.Card("progress:APBSP-K01") != nil {
		t.Error("nothing written to the board's state")
	}
}
