// @anchors
//   code: WRBIN
//   ref: WRBSW

// Package workbase is the one base of the project's work that the progress, the board and the
// roadmap read, each in its own shape: the tasks people planned, and the judgments the gates
// ask and the findings recorded in issues/, counted in the progress file by plan.
package workbase

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/issue"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

// UnplannedTitle is the demand that counts the judgments and findings no plan's unit and no
// task in progress takes.
const UnplannedTitle = "Unplanned work"

// oldUnplannedTitle is the title v0.2.151 gave that demand, still read as it.
const oldUnplannedTitle = "Unplanned judgments"

// Judgment is one judgment a gate asks of a target, and whether it holds an answer.
type Judgment struct {
	Gate     string
	Target   string
	Answered bool
}

// Judgments are the judgments the project's judgment gates ask of the map's nodes, each
// answered when its verdict holds — at the target's revisions, against the same ruler —, and
// open when it was never given or no longer holds. A gate judges the nodes it applies to; one
// that judges per edge (`judges:`), only the nodes with such an edge.
func Judgments(root string, cfg *config.Config, g *mapx.Graph) []Judgment {
	if cfg == nil || g == nil {
		return nil
	}
	var out []Judgment
	for _, gt := range cfg.Gates {
		if !gt.IsJudgment() {
			continue
		}
		ruler := gate.RulerRev(gt, root)
		for _, n := range g.Nodes {
			if !gate.Applies(gt, n, root) {
				continue
			}
			j := Judgment{Gate: gt.Name, Target: n.ID}
			if gt.Judges != "" {
				v, pending, has := g.EdgesJudged(n.ID, gt.Name, mapx.EdgeType(gt.Judges), gt.StaleOnConfig, ruler)
				if !has {
					continue
				}
				j.Answered = len(pending) == 0 && v != ""
			} else {
				_, j.Answered = g.JudgedAgainst(n.ID, gt.Name, gt.StaleOnConfig, ruler)
			}
			out = append(out, j)
		}
	}
	return out
}

// DemandOf is the demand a judgment of the target counts in: the demand of the task that was in
// progress when it was first asked (the node's WorkTask), else the demand that develops a plan
// seeding the target's unit, else none.
func DemandOf(f *progress.File, g *mapx.Graph, target string) string {
	n := g.Node(target)
	if n == nil {
		return ""
	}
	if n.WorkTask != "" {
		for _, d := range f.Demands {
			for _, t := range d.AllTasks() {
				if t.ID == n.WorkTask {
					return d.ID
				}
			}
		}
	}
	plans := plansOf(g, n)
	for _, d := range f.Demands {
		if d.Plan != "" && plans[d.Plan] {
			return d.ID
		}
	}
	return ""
}

// plansOf are the plans that seed the node's unit: its spec, the spec itself.
func plansOf(g *mapx.Graph, n *mapx.Node) map[string]bool {
	specs := map[string]bool{}
	if n.Kind == mapx.KindSpec {
		specs[n.ID] = true
	}
	for _, m := range g.Nodes {
		if m.Kind == mapx.KindSpec && n.Code != "" && m.Code == n.Code {
			specs[m.ID] = true
		}
	}
	out := map[string]bool{}
	for _, e := range g.Edges {
		if e.Type == mapx.EdgeSeeds && specs[e.To] {
			out[e.From] = true
		}
	}
	return out
}

// Counts are the open and answered judgments of each demand; those of no demand under "".
type Counts map[string]*[2]int

// CountJudgments places each judgment in its demand (DemandOf).
func CountJudgments(f *progress.File, g *mapx.Graph, js []Judgment) Counts {
	out := Counts{}
	for _, j := range js {
		d := DemandOf(f, g, j.Target)
		if out[d] == nil {
			out[d] = &[2]int{}
		}
		if j.Answered {
			out[d][1]++
		} else {
			out[d][0]++
		}
	}
	return out
}

// WriteTallies writes the counts into the progress file: each demand's tally of judgments, the
// judgments of no demand in the unplanned one — created when it has any —, and a tally whose
// demand counts none dropped. Each judgment weighs `progress.weights.judgment` (0 when not
// declared: seen, not counted). It says whether the file changed; a project with no progress
// file is left as it is.
func WriteTallies(root string, cfg *config.Config, counts Counts) (bool, error) {
	return WriteKind(root, cfg, "judgment", counts)
}

// WriteKind writes the counts of one kind of item — judgment, finding — into the progress file
// as WriteTallies does, each item weighing `progress.weights.<kind>`.
func WriteKind(root string, cfg *config.Config, kind string, counts Counts) (bool, error) {
	if _, err := os.Stat(filepath.Join(root, progress.FileName)); err != nil {
		return false, nil
	}
	weight := cfg.ProgressWeight(kind)
	unit := cfg.ProgressUnit()
	changed := false
	err := progress.Update(root, unit, func(f *progress.File) error {
		ids := make([]string, 0, len(counts))
		for d := range counts {
			ids = append(ids, d)
		}
		sort.Strings(ids)
		touched := map[string]bool{}
		for _, d := range ids {
			c := counts[d]
			id := d
			if id == "" {
				id = unplannedDemand(f)
				if id == "" {
					var err error
					if id, err = f.AddDemand(UnplannedTitle, ""); err != nil {
						return err
					}
				}
			}
			touched[id] = true
			ch, err := f.SetTally(id, kind, c[0], c[1], weight)
			if err != nil {
				return err
			}
			changed = changed || ch
		}
		for d, kinds := range f.Tallies() {
			if _, ok := kinds[kind]; ok && !touched[d] {
				ch, err := f.SetTally(d, kind, 0, 0, weight)
				if err != nil {
					return err
				}
				changed = changed || ch
			}
		}
		return nil
	})
	return changed, err
}

// Finding is one finding recorded in issues/: its target, and whether it was handled (done/).
type Finding struct {
	Target string
	Done   bool
}

// Findings are the project's findings in issues/: those to do or being done open, those done
// handled. A finding deferred (future/) is not counted until it falls due; one whose file names
// no target is left out.
func Findings(root string) []Finding {
	var out []Finding
	for _, st := range []issue.State{issue.Todo, issue.Doing, issue.Done} {
		names, _ := issue.List(root, st)
		for _, name := range names {
			b, err := os.ReadFile(filepath.Join(root, issue.Dir, string(st), name))
			if err != nil {
				continue
			}
			if t := targetOf(string(b)); t != "" {
				out = append(out, Finding{Target: t, Done: st == issue.Done})
			}
		}
	}
	return out
}

// targetOf reads the target an issue file names (`- **target (ruled):** <id>`).
func targetOf(body string) string {
	const mark = "- **target (ruled):** "
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, mark) {
			return strings.TrimSpace(strings.TrimPrefix(line, mark))
		}
	}
	return ""
}

// CountFindings places each finding in the demand of its target (DemandOf); a target the map
// does not hold — the project itself — counts in none.
func CountFindings(f *progress.File, g *mapx.Graph, fs []Finding) Counts {
	out := Counts{}
	for _, x := range fs {
		d := DemandOf(f, g, x.Target)
		if out[d] == nil {
			out[d] = &[2]int{}
		}
		if x.Done {
			out[d][1]++
		} else {
			out[d][0]++
		}
	}
	return out
}

// unplannedDemand is the demand that counts the judgments of no plan, when the file has it.
func unplannedDemand(f *progress.File) string {
	for _, d := range f.Demands {
		if (d.Title == UnplannedTitle || d.Title == oldUnplannedTitle) && d.Plan == "" {
			return d.ID
		}
	}
	return ""
}

// TaskInProgress is the task a judgment asked now counts in: the one task in progress on this
// machine, or the one of them the actor holds; none when that does not decide.
func TaskInProgress(f *progress.File, actor string) string {
	var doing, mine []string
	for _, t := range f.AllTasks() {
		if t.State == progress.Doing {
			doing = append(doing, t.ID)
			if t.By == actor {
				mine = append(mine, t.ID)
			}
		}
	}
	switch {
	case len(doing) == 1:
		return doing[0]
	case len(mine) == 1:
		return mine[0]
	}
	return ""
}

// Refresh brings the progress file's tallies — judgments, then findings — to what the map and
// issues/ say: each open judgment
// of a file no task took yet is given the task in progress here (recorded in the map, so every
// machine counts it there), and every demand's tally is written again. A project with no
// progress file, or no map, is left as it is.
func Refresh(root string, cfg *config.Config, actor string) (bool, error) {
	if _, err := os.Stat(filepath.Join(root, progress.FileName)); err != nil {
		return false, nil
	}
	f, err := progress.Load(root)
	if err != nil {
		return false, err
	}
	mapPath := filepath.Join(root, mapx.DefaultPath)
	g, err := mapx.Load(mapPath)
	if err != nil {
		return false, nil
	}
	js := Judgments(root, cfg, g)
	if task := TaskInProgress(f, actor); task != "" {
		var take []string
		for _, j := range js {
			if n := g.Node(j.Target); !j.Answered && n != nil && n.WorkTask == "" {
				n.WorkTask = task
				take = append(take, j.Target)
			}
		}
		if len(take) > 0 {
			if err := mapx.Update(mapPath, func(m *mapx.Graph) error {
				for _, id := range take {
					if n := m.Node(id); n != nil && n.WorkTask == "" {
						n.WorkTask = task
					}
				}
				return nil
			}); err != nil {
				return false, err
			}
		}
	}
	changed, err := WriteTallies(root, cfg, CountJudgments(f, g, js))
	if err != nil {
		return changed, err
	}
	f2, err := progress.Load(root)
	if err != nil {
		return changed, err
	}
	more, err := WriteKind(root, cfg, "finding", CountFindings(f2, g, Findings(root)))
	return changed || more, err
}
