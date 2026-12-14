// @anchors
//   code: CGCCR
//   ref: CRGTC

package flow

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/co2-lab/anchors/internal/cardevents"
	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/flowmove"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/spf13/cobra"
)

// In github mode the forge holds the board: a card is an issue, its column the `anchors:<id>`
// label of one of its flow's columns, and a card resolved as done is a closed issue. A move is
// checked against the flow as anywhere, and made by changing the issue's labels.

// ghIssue is what a move reads of an issue.
type ghIssue struct {
	Number int    `json:"number"`
	State  string `json:"state"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func (i ghIssue) labelNames() []string {
	var out []string
	for _, l := range i.Labels {
		out = append(out, l.Name)
	}
	return out
}

// gh runs the GitHub CLI against the project's repository; a test replaces it.
var gh = func(repo string, args ...string) ([]byte, error) {
	return exec.Command("gh", append(args, "--repo", repo)...).CombinedOutput()
}

// ghAPI calls the GitHub API; a test replaces it.
var ghAPI = func(path string) ([]byte, error) {
	return exec.Command("gh", "api", "--paginate", path).CombinedOutput()
}

// lastLeft is the column label an issue lost last, read from its events: where a card was when a
// person took its label off before putting the new one on.
func lastLeft(repo, number string, columns []string) string {
	b, err := ghAPI(fmt.Sprintf("repos/%s/issues/%s/events", repo, number))
	if err != nil {
		return ""
	}
	var evs []struct {
		Event string `json:"event"`
		Label struct {
			Name string `json:"name"`
		} `json:"label"`
	}
	if json.Unmarshal(b, &evs) != nil {
		return ""
	}
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Event == "unlabeled" && strings.HasPrefix(evs[i].Label.Name, "anchors:") {
			if id := strings.TrimPrefix(evs[i].Label.Name, "anchors:"); slices.Contains(columns, id) {
				return id
			}
		}
	}
	return ""
}

// issueColumn is the column of the flow an issue's labels put it in: a closed issue is in the
// flow's column that resolves a card as done.
func issueColumn(f config.Flow, is ghIssue) string {
	if strings.EqualFold(is.State, "closed") {
		for _, c := range f.Columns {
			if c.Final && c.Resolution == "done" {
				return c.ID
			}
		}
	}
	names := is.labelNames()
	for _, id := range f.LabelColumns() {
		if slices.Contains(names, config.FlowLabel(id)) {
			return id
		}
	}
	return f.InitialColumn("")
}

// transitionOnGitHub checks a move of an issue against its flow and makes it by its labels.
func transitionOnGitHub(root string, cfg *config.Config, number, to string, actor flowmove.Actor, comment string) (transitionResult, error) {
	repo := cfg.Workflow.Repo
	out, err := gh(repo, "issue", "view", strings.TrimPrefix(number, "#"), "--json", "number,state,labels")
	if err != nil {
		return transitionResult{}, fmt.Errorf("read issue %s: %s", number, strings.TrimSpace(string(out)))
	}
	var is ghIssue
	if err := json.Unmarshal(out, &is); err != nil {
		return transitionResult{}, err
	}
	fl := cfg.FlowFor("", is.labelNames())
	card := &cardstate.Card{ID: fmt.Sprintf("%d", is.Number), Flow: fl.ID, Column: issueColumn(fl, is)}
	if slices.Contains(is.labelNames(), config.FlowLabel("needs-user")) {
		card.Flag = &cardstate.Flag{Reason: "needs-user"}
	}
	count := func(column string) int {
		b, err := gh(repo, "issue", "list", "--state", "open", "--label", config.FlowLabel(column), "--json", "number", "--limit", "500")
		if err != nil {
			return 0
		}
		var xs []json.RawMessage
		_ = json.Unmarshal(b, &xs)
		return len(xs)
	}
	t, unmet, err := flowmove.Check(flowmove.Request{Root: root, Cfg: cfg, Flow: fl, Card: card, Count: count, To: to, Actor: actor,
		Comment: comment, Branch: gitOut(root, "rev-parse", "--abbrev-ref", "HEAD"), Head: gitOut(root, "rev-parse", "HEAD")})
	if err != nil {
		return transitionResult{}, err
	}
	r := transitionResult{Card: card.ID, Flow: fl.ID, From: card.Column, To: t.To, Transition: t.ID, Refused: unmet}
	if r.To == "" {
		r.To = to
	}
	if len(unmet) > 0 {
		return r, errRefused
	}
	toCol, _ := fl.Column(t.To)
	args := []string{"issue", "edit", card.ID}
	if card.Column != "" && slices.Contains(fl.LabelColumns(), card.Column) {
		args = append(args, "--remove-label", config.FlowLabel(card.Column))
	}
	if slices.Contains(fl.LabelColumns(), t.To) {
		args = append(args, "--add-label", config.FlowLabel(t.To))
	}
	if out, err := gh(repo, args...); err != nil {
		return r, fmt.Errorf("move issue %s: %s", card.ID, strings.TrimSpace(string(out)))
	}
	if toCol.Final {
		if out, err := gh(repo, "issue", "close", card.ID); err != nil {
			return r, fmt.Errorf("close issue %s: %s", card.ID, strings.TrimSpace(string(out)))
		}
	}
	ev := cardevents.Event{Type: cardevents.Moved, Card: card.ID, Flow: fl.ID, From: card.Column, To: t.To, Transition: t.ID, By: actor.ID, Reason: comment}
	if eerr := cardevents.Emit(root, cfg, nowFn(), ev); eerr != nil {
		fmt.Fprintln(os.Stderr, "⚠ "+eerr.Error())
	}
	return r, nil
}

// guardLabel says whether a column label a person put on an issue is a move its flow allows, and
// undoes it when it is not — the label comes off, the column it left goes back, and the issue is
// told why and which moves leave from there. A label that names no column, or a project that
// declares no flow, is not the guard's.
func guardLabel(cfg *config.Config, number, label string) (bool, string, error) {
	if !cfg.FlowsDeclared() || !strings.HasPrefix(label, "anchors:") {
		return true, "", nil
	}
	repo := cfg.Workflow.Repo
	out, err := gh(repo, "issue", "view", number, "--json", "number,state,labels")
	if err != nil {
		return true, "", fmt.Errorf("read issue %s: %s", number, strings.TrimSpace(string(out)))
	}
	var is ghIssue
	if err := json.Unmarshal(out, &is); err != nil {
		return true, "", err
	}
	fl := cfg.FlowFor("", is.labelNames())
	to := strings.TrimPrefix(label, "anchors:")
	if !slices.Contains(fl.LabelColumns(), to) {
		return true, "", nil
	}
	from := ""
	for _, id := range fl.LabelColumns() {
		if id != to && slices.Contains(is.labelNames(), config.FlowLabel(id)) {
			from = id
			break
		}
	}
	if from == "" {
		from = lastLeft(repo, number, fl.LabelColumns())
	}
	if from == "" || from == to {
		return true, "", nil // the card entered the flow here: born, not moved
	}
	if _, err := flowmove.Resolve(fl, from, to); err == nil {
		return true, "", nil
	}
	var can []string
	for _, m := range fl.MovesFrom(from) {
		can = append(can, fmt.Sprintf("`%s` → %s", m.ID, m.To))
	}
	why := i18n.T("workflow.guard_undone", label, from, strings.Join(can, ", "))
	if out, err := gh(repo, "issue", "edit", number, "--remove-label", label, "--add-label", config.FlowLabel(from)); err != nil {
		return false, why, fmt.Errorf("undo %s on issue %s: %s", label, number, strings.TrimSpace(string(out)))
	}
	_, _ = gh(repo, "issue", "comment", number, "--body", why)
	return false, why, nil
}

func newWorkflowGuardCmd() *cobra.Command {
	var root, issue, label string
	cmd := &cobra.Command{
		Use:   "workflow-guard --issue <n> --label <label>",
		Short: "Undo a column label a person put on an issue when its flow has no move to that column",
		Long: `Run by the seeded anchors-guard pipeline on every label a person adds to a card, in github
mode, when the project declares its flows (` + "`workflow.flows`" + `). A column label (` + "`anchors:<id>`" + `) the
flow has no move to, from the column the card was in, comes off, the column it left goes back,
and the issue is told why and which moves leave from there. A label of no column, a card entering
the flow, or a project with no declared flow is left as it is.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := config.Load(filepath.Join(absRoot, config.DefaultFile))
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}
			if !cfg.GitHubMode() {
				return errors.New("`workflow-guard` guards a forge's issues: it runs in github mode")
			}
			ok, why, err := guardLabel(cfg, strings.TrimPrefix(issue, "#"), label)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Println(why)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&issue, "issue", "", "the issue's number")
	cmd.Flags().StringVar(&label, "label", "", "the label a person added")
	return cmd
}
