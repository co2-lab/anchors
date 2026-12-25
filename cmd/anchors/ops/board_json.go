// @anchors
//   code: BJCBR
//   ref: BRJSB

package ops

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/cardevents"
	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/queue"
	"github.com/co2-lab/anchors/internal/roadmap"
)

// collectGitHub is how the board reads a GitHub repository's cards; a test sets it.
var collectGitHub = coletaCompleta

// buildBoard is the project's board in the protocol anchors.board/v1: the tickets of the
// workflow's backend — the GitHub repository's cards in github mode, else the local queue and
// issue folders —, the plans and phases of the map, and the weighted progress.
func buildBoard(root string, now time.Time) (*boardproto.Board, error) {
	return buildBoardFrom(root, "", now)
}

// buildBoardFrom is buildBoard reading, in github mode, the cards of a board the collection
// already wrote (`from`, the pipeline's board.json) instead of collecting them again.
func buildBoardFrom(root, from string, now time.Time) (*boardproto.Board, error) {
	source := collectGitHub
	if from != "" {
		source = func(string) ([]byte, error) { return os.ReadFile(from) }
	}
	return buildBoardWith(root, source, now)
}

// buildBoardWith is the board with the GitHub cards read from source — a collection, a file,
// or the live read `board serve` already holds.
func buildBoardWith(root string, source func(repo string) ([]byte, error), now time.Time) (*boardproto.Board, error) {
	cfg, err := config.Load(filepath.Join(root, config.DefaultFile))
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	mode := config.ModeLocal
	if cfg.Workflow != nil && cfg.Workflow.Mode != "" {
		mode = cfg.Workflow.Mode
	}
	b := boardproto.New(mode, now.UTC().Format(time.RFC3339))
	if cfg.GitHubMode() {
		b.Repo = cfg.Workflow.Repo
		raw, err := source(cfg.Workflow.Repo)
		if err != nil {
			return nil, err
		}
		var env struct {
			Items []boardproto.GitHubItem `json:"items"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, fmt.Errorf("read the GitHub board: %w", err)
		}
		b.Tickets = boardproto.FromGitHub(env.Items)
	} else {
		tasks, err := queue.List(root)
		if err != nil {
			return nil, err
		}
		var ts []boardproto.Task
		for _, t := range tasks {
			ts = append(ts, boardproto.Task{ID: t.ID, Changed: t.Changed, Kind: t.Kind, SuggestedNext: t.SuggestedNext,
				State: string(t.State), CreatedAt: t.CreatedAt, ClaimedBy: t.ClaimedBy, ClaimedAt: t.ClaimedAt,
				Origin: t.Origin, Reason: t.Reason, Gate: boardproto.GateOfTask(t.ID, judgmentGateNames(cfg))})
		}
		b.Tickets = append(b.Tickets, boardproto.FromTasks(ts)...)
		issues, err := boardproto.FromIssues(root)
		if err != nil {
			return nil, err
		}
		b.Tickets = append(b.Tickets, issues...)
		if f, err := progress.Load(root); err == nil {
			b.Tickets = append(b.Tickets, boardproto.FromWorkTasks(roadmap.WorkTasks(f))...)
		}
	}
	b.Workflows = cfg.FlowsOf()
	if !cfg.GitHubMode() {
		if st, err := cardstate.Load(root); err == nil {
			applyState(b, cfg, st)
			kinds := map[string]string{}
			for _, t := range b.Tickets {
				kinds[t.ID] = t.Kind
			}
			if evs, err := cardevents.Read(root); err == nil {
				b.SLE = sleOf(cfg, evs, kinds)
			}
		}
	}
	plansAndPhases(root, b)
	b.Progress = boardProgress(root)
	boardGroups(root, b)
	b.Sort()
	return b, nil
}

// plansAndPhases fills the board's plans, from the map, and the phases each catalogs.
func plansAndPhases(root string, b *boardproto.Board) {
	g, err := mapx.Load(filepath.Join(root, mapx.DefaultPath))
	if err != nil {
		return
	}
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindPlan {
			continue
		}
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.ID)))
		if err != nil {
			continue
		}
		needs := n.Needs
		if needs == nil {
			needs = []string{}
		}
		b.Plans = append(b.Plans, boardproto.Plan{Code: n.Code, Path: n.ID, Title: firstHeading(string(content)), Needs: needs})
		for _, p := range gate.PlanPhaseInfos(string(content)) {
			b.Phases = append(b.Phases, boardproto.Phase{Code: p.Code, Plan: n.ID, Title: p.Title, DependsOn: p.DependsOn})
		}
	}
}

// boardGroups gives the phases, the demands and the cards that work a phase the progress groups
// they fall in, inherited ones counted (progress.File.GroupsOf), for a board that filters by
// the groups the progress tree (anchors.progress/v1) shows.
func boardGroups(root string, b *boardproto.Board) {
	f, err := progress.Load(root)
	if err != nil || f == nil || len(f.Groups) == 0 {
		return
	}
	in := f.GroupsOf()
	byPhase := map[string][]string{}
	for _, dm := range f.Demands {
		for _, st := range dm.Stages {
			if ph := st.Phase(); ph != "" && len(in[st.ID]) > 0 {
				byPhase[ph] = in[st.ID]
			}
		}
	}
	for i := range b.Phases {
		b.Phases[i].Groups = byPhase[b.Phases[i].Code]
	}
	if b.Progress != nil {
		for i := range b.Progress.Demands {
			b.Progress.Demands[i].Groups = in[b.Progress.Demands[i].ID]
		}
	}
	for i := range b.Tickets {
		b.Tickets[i].Groups = byPhase[b.Tickets[i].Phase]
	}
}

// firstHeading is the text of the first `# ` heading.
func firstHeading(content string) string {
	for _, l := range strings.Split(content, "\n") {
		if strings.HasPrefix(l, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(l, "# "))
		}
	}
	return ""
}

// boardProgress is the weighted progress of the demands the progress file counts; none when
// the project keeps no progress file.
func boardProgress(root string) *boardproto.Progress {
	f, err := progress.Load(root)
	if err != nil || f == nil || len(f.Demands) == 0 {
		return nil
	}
	p := &boardproto.Progress{Unit: f.Unit, Demands: []boardproto.Demand{}}
	for _, r := range progress.Summary(f) {
		if r.Stage {
			continue
		}
		pct, _ := strconv.ParseFloat(strings.TrimSuffix(r.Percent, "%"), 64)
		p.Demands = append(p.Demands, boardproto.Demand{ID: r.ID, Title: r.Title, Plan: r.Plan, Done: r.Done, Total: r.Total, Percent: pct})
		if r.Frozen == "" {
			p.Done += r.Done
			p.Total += r.Total
		}
	}
	if p.Total > 0 {
		p.Percent, _ = strconv.ParseFloat(strings.TrimSuffix(progress.Percent(p.Done, p.Total), "%"), 64)
	}
	return p
}

// judgmentGateNames are the project's judgment gates — what a judgment task's id is read by.
func judgmentGateNames(cfg *config.Config) []string {
	var out []string
	for _, g := range cfg.Gates {
		if g.IsJudgment() {
			out = append(out, g.Name)
		}
	}
	return out
}
