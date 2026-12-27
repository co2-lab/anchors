// @anchors
//   code: PSTNO
//   ref: PSTNA

// Package position computes where the work stands now, for the files a piece of work touches:
// the process step the latest run put it at and the ways out, and, for each unit, whether the
// map and the last check still describe the files, what bars, what was waived, the judgments
// that wait, and a spec committed after its code. Nothing is stored: it is computed on each
// call from the map, the last check, git and the journal, and says when.
package position

import (
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/declare"
	"github.com/co2-lab/anchors/internal/flowx"
	"github.com/co2-lab/anchors/internal/journal"
	"github.com/co2-lab/anchors/internal/mapx"
)

// Protocol is the contract of a position.
const Protocol = "anchors.position/v1"

// Position is where the work on some files stands.
type Position struct {
	Protocol        string    `json:"protocol"`
	ComputedAt      time.Time `json:"computedAt"`
	Ref             string    `json:"ref,omitempty"`
	Commit          string    `json:"commit,omitempty"`
	Card            int       `json:"card,omitempty"`
	FlowFingerprint string    `json:"flowFingerprint,omitempty"`
	Files           []string  `json:"files"`
	Step            *Step     `json:"step,omitempty"`
	Units           []Unit    `json:"units"`
	// OutsideMap are the files the map has no node for: new, or in no layer.
	OutsideMap []string `json:"outsideMap,omitempty"`
	// Marks are the newest mark of each step of the card (`anchors process mark`): what a person
	// declared of steps with no machine evidence.
	Marks []declare.Mark `json:"marks,omitempty"`
}

// Step is the step the latest run on these files was the work of, and the ways out of it.
type Step struct {
	Candidates []StepAt  `json:"candidates"`
	Run        string    `json:"run"` // the journal run it comes from
	Command    string    `json:"command"`
	Result     string    `json:"result"`
	At         time.Time `json:"at"`
}

// StepAt is one step a run may have been at, with its exits.
type StepAt struct {
	Code  string          `json:"code"`
	Title string          `json:"title"`
	Flow  string          `json:"flow"`
	Exits []flowx.DocExit `json:"exits"`
}

// Unit is what the position says of one unit of the files.
type Unit struct {
	Code  string     `json:"code"`
	Files []UnitFile `json:"files"`
	// MapBehind are the unit's files changed since the map was built: whatever reads the map
	// reads an older version of them.
	MapBehind []string   `json:"mapBehind,omitempty"`
	Check     *UnitCheck `json:"check,omitempty"`
	SpecAfter *SpecAfter `json:"specAfterCode,omitempty"`
}

// UnitFile is a file of the unit, by its kind in the map.
type UnitFile struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// UnitCheck is what the last check said of the unit's files.
type UnitCheck struct {
	At string `json:"at"`
	// Behind: a file of the unit changed after the check ran, so its answer may no longer hold.
	Behind    bool        `json:"behind,omitempty"`
	Blocking  []GateCount `json:"blocking,omitempty"`
	Informing []GateCount `json:"informing,omitempty"`
	Waived    []Waived    `json:"waived,omitempty"`
	Judgments int         `json:"pendingJudgments,omitempty"`
}

// GateCount is how many findings of a gate.
type GateCount struct {
	Gate  string `json:"gate"`
	Count int    `json:"count"`
}

// Waived is a finding a waiver spared.
type Waived struct {
	Gate   string `json:"gate"`
	Target string `json:"target"`
	By     string `json:"by"`
}

// SpecAfter says the unit's spec was committed after its code: the rule changed after what it
// rules, and a reader asks whether on purpose.
type SpecAfter struct {
	Spec   string `json:"spec"`
	SpecAt string `json:"specAt"`
	Code   string `json:"code"`
	CodeAt string `json:"codeAt"`
	// Declared: the spec's last commit says, with spec-follows-code, that it changed to match
	// the code on purpose.
	Declared bool `json:"declared,omitempty"`
}

// Finding is one finding of the last check, as the position reads it.
type Finding struct {
	Gate, Target, Verdict, WaivedBy string
	Blocks                          bool
}

// Inputs are what the position is computed from.
type Inputs struct {
	Files      []string
	Graph      *mapx.Graph
	CurrentRev func(path string) (string, bool) // the content's revision now; false when unreadable
	Modified   func(path string) (time.Time, bool)
	CheckAt    time.Time // when the last check ran; zero for none
	Findings   []Finding
	Commits    map[string]string // the last commit date of each path (RFC 3339 or ISO)
	Runs       []journal.Run     // the journal, oldest first
	Marks      []declare.Mark    // the card's marks, oldest first
	// LastMessage is the message of the last commit that touched a path; nil or "" for none.
	LastMessage func(path string) string
	Flows       *flowx.Reading
	Now         time.Time
}

// Compute is the position of the files.
func Compute(in Inputs) Position {
	p := Position{Protocol: Protocol, ComputedAt: in.Now.UTC(), Files: append([]string{}, in.Files...), Units: []Unit{}}
	if in.Flows != nil {
		p.FlowFingerprint = in.Flows.Fingerprint
	}
	nodes := map[string]mapx.Node{}
	if in.Graph != nil {
		for _, n := range in.Graph.Nodes {
			nodes[n.ID] = n
		}
	}
	byUnit := map[string]*Unit{}
	var order []string
	for _, f := range in.Files {
		n, ok := nodes[f]
		if !ok || n.Code == "" {
			p.OutsideMap = append(p.OutsideMap, f)
			continue
		}
		u, ok := byUnit[n.Code]
		if !ok {
			u = &Unit{Code: n.Code}
			byUnit[n.Code] = u
			order = append(order, n.Code)
		}
		u.Files = append(u.Files, UnitFile{Path: f, Kind: string(n.Kind)})
		if in.CurrentRev != nil {
			if rev, ok := in.CurrentRev(f); ok && rev != n.Rev {
				u.MapBehind = append(u.MapBehind, f)
			}
		}
	}
	for _, code := range order {
		u := byUnit[code]
		u.Check = unitCheck(u, in)
		u.SpecAfter = specAfter(code, in)
		p.Units = append(p.Units, *u)
	}
	p.Step = latestStep(in)
	p.Marks = declare.Latest(in.Marks)
	return p
}

func unitCheck(u *Unit, in Inputs) *UnitCheck {
	if in.CheckAt.IsZero() {
		return nil
	}
	mine := map[string]bool{}
	for _, f := range u.Files {
		mine[f.Path] = true
	}
	c := &UnitCheck{At: in.CheckAt.UTC().Format(time.RFC3339)}
	for _, f := range u.Files {
		if in.Modified != nil {
			if m, ok := in.Modified(f.Path); ok && m.After(in.CheckAt) {
				c.Behind = true
			}
		}
	}
	blocking, informing := map[string]int{}, map[string]int{}
	for _, f := range in.Findings {
		if !mine[f.Target] {
			continue
		}
		switch {
		case f.WaivedBy != "":
			c.Waived = append(c.Waived, Waived{Gate: f.Gate, Target: f.Target, By: f.WaivedBy})
		case f.Verdict == "judge":
			c.Judgments++
		case f.Blocks:
			blocking[f.Gate]++
		case f.Verdict != "pass" && f.Verdict != "skip":
			informing[f.Gate]++
		}
	}
	c.Blocking, c.Informing = counts(blocking), counts(informing)
	return c
}

func counts(m map[string]int) []GateCount {
	var out []GateCount
	for g, n := range m {
		out = append(out, GateCount{Gate: g, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Gate < out[j].Gate
	})
	return out
}

// specAfter compares the last commit of the unit's spec with its code's: every node of the unit,
// not only the files given, since the spec may not be among them.
func specAfter(code string, in Inputs) *SpecAfter {
	if in.Graph == nil || in.Commits == nil {
		return nil
	}
	var spec, impl string
	for _, n := range in.Graph.Nodes {
		if n.Code != code {
			continue
		}
		switch n.Kind {
		case mapx.KindSpec:
			if spec == "" || in.Commits[n.ID] > in.Commits[spec] {
				spec = n.ID
			}
		case mapx.KindCode:
			if impl == "" || in.Commits[n.ID] > in.Commits[impl] {
				impl = n.ID
			}
		}
	}
	if spec == "" || impl == "" || in.Commits[spec] == "" || in.Commits[impl] == "" || in.Commits[spec] <= in.Commits[impl] {
		return nil
	}
	a := &SpecAfter{Spec: spec, SpecAt: in.Commits[spec], Code: impl, CodeAt: in.Commits[impl]}
	if in.LastMessage != nil {
		a.Declared = declare.Declares(in.LastMessage(spec), code)
	}
	return a
}

// latestStep is the step of the newest run that names a step and touched one of the files;
// with none, nothing.
func latestStep(in Inputs) *Step {
	files := map[string]bool{}
	for _, f := range in.Files {
		files[f] = true
	}
	for i := len(in.Runs) - 1; i >= 0; i-- {
		r := in.Runs[i]
		if len(r.Steps) == 0 {
			continue
		}
		touched := false
		for _, f := range r.Files {
			if files[f] {
				touched = true
				break
			}
		}
		if !touched {
			continue
		}
		return stepOf(r, in.Flows)
	}
	return nil
}

// Where is the latest step of the work in one worktree: the newest journal run there that
// names steps, with its candidates; nil with none. It is what a session reads as it starts.
func Where(runs []journal.Run, worktree string, flows *flowx.Reading) *Step {
	for i := len(runs) - 1; i >= 0; i-- {
		r := runs[i]
		if len(r.Steps) == 0 || (worktree != "" && r.Worktree != worktree) {
			continue
		}
		s := stepOf(r, flows)
		if keep := lastFlows(runs[:i], worktree, flows, s.Candidates); len(keep) > 0 {
			var narrowed []StepAt
			for _, c := range s.Candidates {
				if keep[c.Flow] {
					narrowed = append(narrowed, c)
				}
			}
			s.Candidates = narrowed
		}
		return s
	}
	return nil
}

// lastFlows are, of the candidates' flows, the ones the newest earlier run in the worktree that
// names a step in one of them was in: the same command serves several flows, and the work is in
// one of them. None when no earlier run tells.
func lastFlows(runs []journal.Run, worktree string, flows *flowx.Reading, candidates []StepAt) map[string]bool {
	if flows == nil || len(candidates) < 2 {
		return nil
	}
	of := map[string]bool{}
	for _, c := range candidates {
		of[c.Flow] = true
	}
	for i := len(runs) - 1; i >= 0; i-- {
		r := runs[i]
		if worktree != "" && r.Worktree != worktree {
			continue
		}
		keep := map[string]bool{}
		for _, code := range r.Steps {
			if d, ok := flowx.DescribeStep(flows, code); ok && of[d.Flow] {
				keep[d.Flow] = true
			}
		}
		if len(keep) > 0 {
			return keep
		}
	}
	return nil
}

func stepOf(r journal.Run, flows *flowx.Reading) *Step {
	s := &Step{Run: r.ID, Command: r.Command, Result: r.Result, At: r.StartedAt, Candidates: []StepAt{}}
	for _, code := range r.Steps {
		at := StepAt{Code: code, Exits: []flowx.DocExit{}}
		if flows != nil {
			if d, ok := flowx.DescribeStep(flows, code); ok {
				at.Title, at.Flow, at.Exits = d.Step.Title, d.Flow, d.Step.Exits
			}
		}
		s.Candidates = append(s.Candidates, at)
	}
	return s
}

// Advance is where a result takes the work: from a step, on a result, to the next step.
type Advance struct {
	From, FromTitle string
	On, OnTitle     string
	To, ToTitle     string
}

// Next is where the result `on` of a command takes the work: from each step the command is the
// work of, the exit that result takes. When the work was last in one flow — the newest earlier
// run in the worktree that names steps of one of those flows —, only that flow's steps are
// kept: the same command serves several flows, and the work is in one of them.
func Next(flows *flowx.Reading, runs []journal.Run, worktree string, steps []string, on string) []Advance {
	if flows == nil {
		return nil
	}
	flowOf := map[string]string{}
	for _, code := range steps {
		if d, ok := flowx.DescribeStep(flows, code); ok {
			flowOf[code] = d.Flow
		}
	}
	var cands []StepAt
	for code, f := range flowOf {
		cands = append(cands, StepAt{Code: code, Flow: f})
	}
	keep := lastFlows(runs, worktree, flows, cands)
	var out []Advance
	for _, code := range steps {
		if len(keep) > 0 && !keep[flowOf[code]] {
			continue
		}
		d, ok := flowx.DescribeStep(flows, code)
		if !ok {
			continue
		}
		for _, e := range d.Step.Exits {
			if e.On == on {
				out = append(out, Advance{From: code, FromTitle: d.Step.Title, On: on, OnTitle: e.OnTitle, To: e.To, ToTitle: e.ToTitle})
			}
		}
	}
	return out
}
