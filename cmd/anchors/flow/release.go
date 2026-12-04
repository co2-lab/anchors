// @anchors
//   code: RLSCM
//   ref: RLSAC

package flow

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/board"
	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/queue"
	"github.com/spf13/cobra"
)

// ghBoard is the board client release talks to; a test sets it.
var ghBoard = func(cfg *config.Config) boardClient {
	return board.Client{Repo: cfg.Workflow.Repo, Labels: cfg.Workflow.Labels}
}

// boardClient is what release needs of the board.
type boardClient interface {
	Mine(agent string) (*board.Card, error)
	Comment(n int, body string) error
}

func newReleaseCmd() *cobra.Command {
	var root, worker, reason string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "release [task-id | #card]",
		Short: "Hand back the work you hold, for whoever claims next",
		Long: `Hands back the work this agent holds, so the next claim may hand it to another.

In the local queue it is the task given, claimed by this worker: it becomes pending, of no one.
In github mode it is the card this agent holds (a number given must be that card): the ownership comment
` + "`anchors-owner: (liberado) — <reason>`" + ` is written on it, as the pipelines write it when they
release a card. Only the holder releases: a card or task another holds is refused.

--json writes the answer in the protocol anchors.board/v1.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				return err
			}
			cfg, err := common.LoadConfig(absRoot)
			if err != nil {
				return err
			}
			if strings.TrimSpace(reason) == "" {
				return errors.New("--reason is required: whoever takes the work next reads why it came back")
			}
			target := ""
			if len(args) == 1 {
				target = args[0]
			}
			var act *boardproto.Action
			if cfg.GitHubMode() {
				act, err = releaseCard(cfg, agentID(), target, reason)
			} else {
				if target == "" {
					return errors.New("name the task to release: `anchors release <task-id>` (`anchors queue` lists them)")
				}
				if worker == "" {
					worker = defaultWorkerID()
				}
				act, err = releaseTask(absRoot, cfg, target, worker)
			}
			if err != nil {
				return err
			}
			if asJSON {
				return act.Write(os.Stdout)
			}
			fmt.Println(act.Message)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	cmd.Flags().StringVar(&worker, "worker", "", "local queue: the worker that holds the task (default: pid@host; empty holder check when another worker id was used)")
	cmd.Flags().StringVar(&reason, "reason", "", "why the work comes back (required)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "write the answer in the protocol anchors.board/v1")
	return cmd
}

// releaseTask hands a claimed task of the local queue back.
func releaseTask(root string, cfg *config.Config, id, worker string) (*boardproto.Action, error) {
	t, err := queue.Release(root, id, worker)
	if err != nil {
		return nil, err
	}
	mode := config.ModeLocal
	if cfg.Workflow != nil && cfg.Workflow.Mode != "" {
		mode = cfg.Workflow.Mode
	}
	a := boardproto.NewAction("release", mode)
	tk := boardproto.FromTasks([]boardproto.Task{{ID: t.ID, Changed: t.Changed, Kind: t.Kind, SuggestedNext: t.SuggestedNext,
		State: string(t.State), CreatedAt: t.CreatedAt}})[0]
	a.Ticket = &tk
	a.Message = "task " + t.ID + " released — it is pending again"
	return a, nil
}

// releaseCard writes the release on the card this agent holds: the one given, or its own.
func releaseCard(cfg *config.Config, agent, target, reason string) (*boardproto.Action, error) {
	if err := requireSession(); err != nil {
		return nil, err
	}
	cli := ghBoard(cfg)
	card, err := cli.Mine(agent)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return nil, errors.New("you hold no open card to release")
	}
	if target != "" {
		n, convErr := strconv.Atoi(strings.TrimPrefix(target, "#"))
		if convErr != nil {
			return nil, fmt.Errorf("in github mode release names a card number (#12), got %q", target)
		}
		if n != card.Number {
			return nil, fmt.Errorf("you hold card #%d, not #%d — only its holder releases a card", card.Number, n)
		}
	}
	if err := cli.Comment(card.Number, board.OwnerMarker+" (liberado) — "+strings.TrimSpace(reason)); err != nil {
		return nil, err
	}
	a := boardproto.NewAction("release", config.ModeGitHub)
	card.Owner = ""
	a.Ticket = ticketOfCard(card, "")
	a.Message = fmt.Sprintf("card #%d released — the next claim may hand it to another agent", card.Number)
	return a, nil
}
