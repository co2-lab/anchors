// @anchors
//   code: TLLIN
//   ref: DMLDD

package progress

import (
	"fmt"
	"regexp"
	"strconv"
)

// Tally is a task that stands for many items the project does not list one by one — the open
// and answered judgments of a plan's units, or its findings open and handled —: a count of each, and the weight of one item in
// its task's Weight. Its done weight is the answered items', and the weight that counts every
// item's, so the file's sum moves as judgments are answered without a line for each of them.
// The items themselves are derived (the queue, the map), never written here.
type Tally struct {
	Kind     string `json:"kind"`
	Open     int    `json:"open"`
	Answered int    `json:"answered"`
}

// tallyTitles are the titles a tally's task is written with, by kind: the title says what the
// line counts, and reads it back.
var tallyTitles = map[string]string{"judgment": "judgments", "finding": "findings"}

var tallyRE = regexp.MustCompile(`^([0-9.]+) each · (\d+) open · (\d+) answered$`)

// tallyLine is the rest of a tally task's line after its title: the weight of one item and the
// counts.
func tallyLine(t *Task) string {
	return fmt.Sprintf("%s each · %d open · %d answered", weightText(t.Weight), t.Tally.Open, t.Tally.Answered)
}

// parseTally reads a tally task's line back, when its title is a tally's and its rest is one.
func parseTally(t *Task, rest string) bool {
	kind := ""
	for k, title := range tallyTitles {
		if t.Title == title {
			kind = k
		}
	}
	m := tallyRE.FindStringSubmatch(rest)
	if kind == "" || m == nil {
		return false
	}
	w, err := strconv.ParseFloat(m[1], 64)
	if err != nil || w < 0 {
		return false
	}
	open, _ := strconv.Atoi(m[2])
	answered, _ := strconv.Atoi(m[3])
	t.Weight, t.Tally = w, &Tally{Kind: kind, Open: open, Answered: answered}
	return true
}

// tallyWeights are a tally's done weight and the weight that counts.
func tallyWeights(t *Task) (done, total float64) {
	return float64(t.Tally.Answered) * t.Weight, float64(t.Tally.Open+t.Tally.Answered) * t.Weight
}

// SetTally writes the demand's tally of a kind: its counts and the weight of one item. A tally
// with nothing open and nothing answered is dropped; one with nothing open is done. It says
// whether the file changed.
func (f *File) SetTally(demand, kind string, open, answered int, weight float64) (bool, error) {
	d := f.Demand(demand)
	if d == nil {
		return false, fmt.Errorf("no demand %s", demand)
	}
	title, ok := tallyTitles[kind]
	if !ok {
		return false, fmt.Errorf("no tally of %q", kind)
	}
	state := Todo
	if open == 0 {
		state = Done
	}
	for i, t := range d.Tasks {
		if t.Tally == nil || t.Tally.Kind != kind {
			continue
		}
		if open+answered == 0 {
			d.Tasks = append(d.Tasks[:i], d.Tasks[i+1:]...)
			return true, nil
		}
		if t.Tally.Open == open && t.Tally.Answered == answered && t.Weight == weight && t.State == state {
			return false, nil
		}
		t.Tally.Open, t.Tally.Answered, t.Weight, t.State = open, answered, weight, state
		return true, nil
	}
	if open+answered == 0 {
		return false, nil
	}
	n := 0
	for _, t := range d.AllTasks() {
		n = max(n, t.num)
	}
	d.Tasks = append(d.Tasks, &Task{ID: taskID(d.ID, n+1), num: n + 1, Title: title, Weight: weight, State: state,
		Tally: &Tally{Kind: kind, Open: open, Answered: answered}})
	return true, nil
}

// Tallies are the file's tally tasks by demand and kind.
func (f *File) Tallies() map[string]map[string]*Task {
	out := map[string]map[string]*Task{}
	for _, d := range f.Demands {
		for _, t := range d.Tasks {
			if t.Tally == nil {
				continue
			}
			if out[d.ID] == nil {
				out[d.ID] = map[string]*Task{}
			}
			out[d.ID][t.Tally.Kind] = t
		}
	}
	return out
}

// onlyTallies says whether every task of a demand is a count — the demand of the judgments no
// plan takes.
func onlyTallies(d *Demand) bool {
	ts := d.AllTasks()
	for _, t := range ts {
		if t.Tally == nil {
			return false
		}
	}
	return len(ts) > 0
}

// planned are the tasks people planned, the counts left out: a plan's work is over, settled or
// open by them, while the judgments it still has open weigh only in its percentage.
func planned(ts []*Task) []*Task {
	out := make([]*Task, 0, len(ts))
	for _, t := range ts {
		if t.Tally == nil {
			out = append(out, t)
		}
	}
	return out
}
