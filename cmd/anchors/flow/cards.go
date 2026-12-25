// @anchors
//   code: CRCMA
//   ref: CRDSA

package flow

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/cardevents"
	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/flowmove"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/queue"
	"github.com/spf13/cobra"
)

// ExitTransitionRefused is the exit code of a move the flow does not allow: whoever automates tells
// "the move is refused" from a failure to run.
const ExitTransitionRefused = 5

// nowFn is the clock of the card commands; a test sets it.
var nowFn = time.Now

// cardRef is what a card command knows of a card besides its state: its kind, labels and the
// files it is about, read from the backend that holds it — the queue, an issue file —, or from
// the state for a card that exists only there.
type cardRef struct {
	ID      string
	Kind    string
	Labels  []string
	Targets []string
	Column  string // the column the backend puts it in
}

// findCard is the card of an id: in the state, else among the queue's tasks and the issue files.
func findCard(root string, cfg *config.Config, id string, st *cardstate.File) (cardRef, bool) {
	if c := st.Card(id); c != nil && c.Kind != "" {
		ref := cardRef{ID: id, Kind: c.Kind, Labels: c.Labels, Column: c.Column}
		if c.Target != "" {
			ref.Targets = []string{c.Target}
		}
		return ref, true
	}
	tasks, _ := queue.List(root)
	var ts []boardproto.Task
	for _, t := range tasks {
		ts = append(ts, boardproto.Task{ID: t.ID, Changed: t.Changed, Kind: t.Kind, SuggestedNext: t.SuggestedNext,
			State: string(t.State), CreatedAt: t.CreatedAt, ClaimedBy: t.ClaimedBy, ClaimedAt: t.ClaimedAt,
			Origin: t.Origin, Reason: t.Reason, Gate: boardproto.GateOfTask(t.ID, judgmentGateNames(cfg))})
	}
	tickets := boardproto.FromTasks(ts)
	issues, _ := boardproto.FromIssues(root)
	tickets = append(tickets, issues...)
	for _, t := range tickets {
		if t.ID == id || t.ID == "task:"+id {
			ref := cardRef{ID: t.ID, Kind: t.Kind, Labels: t.Labels, Column: t.State}
			if t.Target != "" {
				ref.Targets = []string{t.Target}
			}
			return ref, true
		}
	}
	if c := st.Card(id); c != nil {
		return cardRef{ID: id, Column: c.Column}, true
	}
	return cardRef{}, false
}

// cardState is the card's state, created where the backend puts it — or where the flow has
// cards of its kind born, when that column is not one of the flow's.
func cardState(st *cardstate.File, f config.Flow, ref cardRef, now time.Time) *cardstate.Card {
	col := ref.Column
	if _, ok := f.Column(col); !ok {
		col = f.InitialColumn(ref.Kind)
	}
	return st.Ensure(ref.ID, f.ID, col, now)
}

func gitOut(root string, args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func newTransitionCmd() *cobra.Command {
	var root, as, comment string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "move <card> <column|transition>",
		Short: "Move a card along its flow — to a column, or by a transition's id — when the flow allows it",
		Long: `Moves a card along the flow it follows (` + "`anchors workflow`" + `): to a column by its id, or by
a transition's id. The move is made only when the flow allows it:

  · a move of the flow leaves the column the card is in toward the one asked;
  · whoever makes it is allowed (` + "`who:`" + `), and a review is never made by whoever implemented
    the card;
  · every requirement holds — a check (pr-open, pr-approved, pr-merged, ci-green,
    blocking-gates-pass, comment, judged), a gate clean up to a level, read from the last
    ` + "`anchors check`" + ` OF THIS COMMIT, the branch the move is made from;
  · the column entered has room (` + "`wip`" + `) and the branch the flow and the column ask for.

A refused move changes nothing and says every requirement that does not hold, exiting 5. A move
made is written to the board's state (anchors.board.yaml) and recorded where ` + "`workflow.events`" + `
says. A card waiting for a person (needs-user) moves only once answered (` + "`anchors answer`" + `).`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			if as != "agent" && as != "human" {
				return fmt.Errorf("--as is agent or human, not %q", as)
			}
			now := nowFn()
			actor := flowmove.Actor{ID: common.AgentID(), Kind: as}
			if cfg.GitHubMode() {
				result, err := transitionOnGitHub(absRoot, cfg, args[0], args[1], actor, comment)
				if errors.Is(err, errRefused) {
					printTransition(result, asJSON)
					return common.ExitCode{Code: ExitTransitionRefused}
				}
				if err != nil {
					return err
				}
				printTransition(result, asJSON)
				return nil
			}
			var result transitionResult
			var refused []flowmove.Unmet
			if strings.HasPrefix(args[0], "progress:") {
				return fmt.Errorf("%s is a task of the progress file: its state is the file's — `anchors progress start|done|cancel %s` moves it", args[0], strings.TrimPrefix(args[0], "progress:"))
			}
			err = cardstate.Update(absRoot, func(st *cardstate.File) error {
				ref, ok := findCard(absRoot, cfg, args[0], st)
				if !ok {
					return fmt.Errorf("no card %q — `anchors board --json` lists the cards", args[0])
				}
				fl := cfg.FlowFor(ref.Kind, ref.Labels)
				card := cardState(st, fl, ref, now)
				t, unmet, err := flowmove.Check(flowmove.Request{Root: absRoot, Cfg: cfg, Flow: fl, Card: card, State: st,
					Kind: ref.Kind, Targets: ref.Targets, To: args[1], Actor: actor, Comment: comment,
					Branch: gitOut(absRoot, "rev-parse", "--abbrev-ref", "HEAD"), Head: gitOut(absRoot, "rev-parse", "HEAD")})
				if err != nil {
					return err
				}
				result = transitionResult{Card: card.ID, Flow: fl.ID, From: card.Column, To: t.To, Transition: t.ID}
				if len(unmet) > 0 {
					refused = unmet
					return errRefused
				}
				result.Events = applyTransition(card, fl, t, actor, comment, now, cfg.TrailKeep())
				return nil
			})
			if errors.Is(err, errRefused) {
				result.Refused = refused
				if result.To == "" {
					result.To = args[1]
				}
				printTransition(result, asJSON)
				return common.ExitCode{Code: ExitTransitionRefused}
			}
			if err != nil {
				return err
			}
			if eerr := cardevents.Emit(absRoot, cfg, now, result.Events...); eerr != nil {
				fmt.Fprintln(os.Stderr, "⚠ "+eerr.Error())
			}
			printTransition(result, asJSON)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&as, "as", "agent", "who makes the move: agent or human")
	cmd.Flags().StringVar(&comment, "comment", "", "why — what a move requiring `comment` asks")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the outcome as JSON: the move, or each requirement that does not hold")
	return cmd
}

var errRefused = errors.New("move refused")

// transitionResult is the outcome of a move, as `--json` writes it.
type transitionResult struct {
	Card       string             `json:"card"`
	Flow       string             `json:"flow"`
	From       string             `json:"from"`
	To         string             `json:"to"`
	Transition string             `json:"transition"`
	Refused    []flowmove.Unmet   `json:"refused,omitempty"`
	Events     []cardevents.Event `json:"-"`
}

// applyTransition writes a move into the card's state — the stay that ends and the one that begins,
// the claim a claiming column takes and a move or a column without one releases, whoever
// implemented it — and is the events of it.
func applyTransition(card *cardstate.Card, fl config.Flow, t config.FlowTransition, actor flowmove.Actor, comment string, now time.Time, keep int) []cardevents.Event {
	from := card.Column
	to, _ := fl.Column(t.To)
	card.Enter(t.To, now, keep)
	card.LastActivity = cardstate.Stamp(now)
	events := []cardevents.Event{{Type: cardevents.Moved, Card: card.ID, Flow: fl.ID, From: from, To: t.To, Transition: t.ID, By: actor.ID, Reason: comment}}
	release := false
	for _, th := range t.Then {
		release = release || th == "release-claim"
	}
	switch {
	case to.Claims && !release:
		card.ClaimedBy, card.ClaimedAt = actor.ID, cardstate.Stamp(now)
		if to.Active && !to.Review && card.Implementer == "" {
			card.Implementer = actor.ID
		}
		events = append(events, cardevents.Event{Type: cardevents.Claimed, Card: card.ID, Flow: fl.ID, By: actor.ID})
	case card.ClaimedBy != "":
		events = append(events, cardevents.Event{Type: cardevents.Released, Card: card.ID, Flow: fl.ID, By: card.ClaimedBy})
		card.ClaimedBy, card.ClaimedAt = "", ""
	}
	return events
}

func printTransition(r transitionResult, asJSON bool) {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
		return
	}
	if len(r.Refused) > 0 {
		fmt.Println(i18n.T("move.refused", r.Card, r.Transition, r.From, r.To))
		for _, u := range r.Refused {
			fmt.Printf("  ✗ %s — %s\n", u.Requirement, u.Why)
		}
		return
	}
	fmt.Println(i18n.T("move.done", r.Card, r.From, r.To, r.Transition))
}

func newAnswerCmd() *cobra.Command {
	var root, text, by string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "answer <card> --text <answer>",
		Short: "Record a person's answer to a card's question; the card no longer waits for a person",
		Long: `Records a person's answer to the question a card holds (an escalation, a decision): the
answer is kept on the card, the card no longer waits for a person and goes back to its column,
and the answer is recorded where ` + "`workflow.events`" + ` says.

The answer is not yet a rule: whoever works the card next reads it, writes the rule it decides
and closes the decision with ` + "`anchors decided`" + `. Non-interactive; --json writes the card's answer.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			if strings.TrimSpace(text) == "" {
				return errors.New("--text is the answer, and it is empty")
			}
			if by == "" {
				by = common.AgentID()
			}
			now := nowFn()
			var out answerResult
			var events []cardevents.Event
			err = cardstate.Update(absRoot, func(st *cardstate.File) error {
				c := st.Card(args[0])
				if c == nil || c.Question == nil {
					return fmt.Errorf("card %q holds no question — `anchors escalate` asks one", args[0])
				}
				c.Answer = &cardstate.Answer{Text: text, By: by, At: cardstate.Stamp(now)}
				events = append(events, cardevents.Event{Type: cardevents.Answered, Card: c.ID, Flow: c.Flow, By: by, Text: text})
				if c.Flag != nil {
					events = append(events, cardevents.Event{Type: cardevents.Unflagged, Card: c.ID, Flow: c.Flow, Reason: c.Flag.Reason, By: by})
					c.Flag = nil
				}
				c.LastActivity = cardstate.Stamp(now)
				out = answerResult{Card: c.ID, Column: c.Column, Answer: *c.Answer}
				return nil
			})
			if err != nil {
				return err
			}
			if eerr := cardevents.Emit(absRoot, cfg, now, events...); eerr != nil {
				fmt.Fprintln(os.Stderr, "⚠ "+eerr.Error())
			}
			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(out)
			}
			fmt.Println(i18n.T("answer.done", out.Card, out.Column))
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&text, "text", "", "the answer")
	cmd.Flags().StringVar(&by, "by", "", "who answers (default: this session's identity)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the card's answer as JSON")
	return cmd
}

type answerResult struct {
	Card   string           `json:"card"`
	Column string           `json:"column"`
	Answer cardstate.Answer `json:"answer"`
}

// escalateLocal is `anchors escalate` in a mode with no forge: the question becomes a card of
// the board's state — or flags the card named —, waiting for a person when it is a decision.
func escalateLocal(absRoot string, cfg *config.Config, reason, cardID string, forUser, unsure bool, options []string) error {
	now := nowFn()
	by := common.AgentID()
	var events []cardevents.Event
	var id string
	err := cardstate.Update(absRoot, func(st *cardstate.File) error {
		var c *cardstate.Card
		if cardID != "" {
			ref, ok := findCard(absRoot, cfg, cardID, st)
			if !ok {
				return fmt.Errorf("no card %q — `anchors board --json` lists the cards", cardID)
			}
			fl := cfg.FlowFor(ref.Kind, ref.Labels)
			c = cardState(st, fl, ref, now)
		} else {
			fl := cfg.FlowFor("decision", nil)
			id = "q-" + strconv.FormatInt(now.UnixNano(), 36)
			c = st.Ensure(id, fl.ID, fl.InitialColumn("decision"), now)
			c.Kind, c.Title = "decision", common.FirstLineOfReason(reason)
			events = append(events, cardevents.Event{Type: cardevents.Created, Card: c.ID, Flow: c.Flow, To: c.Column, Kind: c.Kind, By: by})
		}
		id = c.ID
		q := &cardstate.Question{Text: reason, Options: options, By: by, At: cardstate.Stamp(now)}
		if unsure {
			q.Framing = i18n.T("escalate.local_framing")
		}
		c.Question, c.Answer = q, nil
		events = append(events, cardevents.Event{Type: cardevents.Asked, Card: c.ID, Flow: c.Flow, By: by, Text: q.Text, Framing: q.Framing, Options: q.Options})
		if forUser || unsure {
			c.Flag = &cardstate.Flag{Reason: "needs-user", Since: cardstate.Stamp(now)}
			events = append(events, cardevents.Event{Type: cardevents.Flagged, Card: c.ID, Flow: c.Flow, Reason: "needs-user", By: by})
		}
		c.LastActivity = cardstate.Stamp(now)
		return nil
	})
	if err != nil {
		return err
	}
	if eerr := cardevents.Emit(absRoot, cfg, now, events...); eerr != nil {
		fmt.Fprintln(os.Stderr, "⚠ "+eerr.Error())
	}
	fmt.Println(i18n.T("escalate.local_done", id))
	return nil
}

// recordQueueStep writes a queue claim into the board's state: the card enters the column its
// flow's first claiming move takes it to, claimed by the worker, and the move is recorded. The
// claim is the queue's to decide; the state only follows it, so no requirement is asked here.
func recordQueueStep(root string, cfg *config.Config, tk boardproto.Ticket, worker string, claim bool) {
	now := nowFn()
	var events []cardevents.Event
	_ = cardstate.Update(root, func(st *cardstate.File) error {
		fl := cfg.FlowFor(tk.Kind, tk.Labels)
		ref := cardRef{ID: tk.ID, Kind: tk.Kind, Labels: tk.Labels, Column: fl.InitialColumn(tk.Kind)}
		card := cardState(st, fl, ref, now)
		for _, t := range fl.MovesFrom(card.Column) {
			if col, _ := fl.Column(t.To); col.Claims {
				events = applyTransition(card, fl, t, flowmove.Actor{ID: worker, Kind: "agent"}, "", now, cfg.TrailKeep())
				return nil
			}
		}
		return nil
	})
	if err := cardevents.Emit(root, cfg, now, events...); err != nil {
		fmt.Fprintln(os.Stderr, "⚠ "+err.Error())
	}
}

// recordDone writes a task closed by the queue into the board's state: a card the state holds
// moves to its flow's column that resolves it as done, and the move is recorded.
func recordDone(root, id string) {
	cfg, err := config.Load(filepath.Join(root, config.DefaultFile))
	if err != nil {
		return
	}
	now := nowFn()
	var events []cardevents.Event
	_ = cardstate.Update(root, func(st *cardstate.File) error {
		card := st.Card("task:" + id)
		if card == nil {
			card = st.Card(id)
		}
		if card == nil {
			return nil
		}
		fl := flowOf(cfg, card.Flow)
		for _, c := range fl.Columns {
			if c.Final && c.Resolution == "done" && c.ID != card.Column {
				t := config.FlowTransition{ID: "done", Name: "Done", To: c.ID}
				events = applyTransition(card, fl, t, flowmove.Actor{ID: common.AgentID(), Kind: "agent"}, "", now, cfg.TrailKeep())
				return nil
			}
		}
		return nil
	})
	if err := cardevents.Emit(root, cfg, now, events...); err != nil {
		fmt.Fprintln(os.Stderr, "⚠ "+err.Error())
	}
}

func flowOf(cfg *config.Config, id string) config.Flow {
	for _, f := range cfg.FlowsOf() {
		if f.ID == id {
			return f
		}
	}
	return cfg.FlowFor("", nil)
}

// judgmentGateNames are the project's judgment gates — what a judgment task's id is read by.
func judgmentGateNames(cfg *config.Config) []string {
	var out []string
	if cfg == nil {
		return out
	}
	for _, g := range cfg.Gates {
		if g.IsJudgment() {
			out = append(out, g.Name)
		}
	}
	return out
}
