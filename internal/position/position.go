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
	Flows      *flowx.Reading
	Now        time.Time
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
	return &SpecAfter{Spec: spec, SpecAt: in.Commits[spec], Code: impl, CodeAt: in.Commits[impl]}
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
		s := &Step{Run: r.ID, Command: r.Command, Result: r.Result, At: r.StartedAt, Candidates: []StepAt{}}
		for _, code := range r.Steps {
			at := StepAt{Code: code, Exits: []flowx.DocExit{}}
			if in.Flows != nil {
				if d, ok := flowx.DescribeStep(in.Flows, code); ok {
					at.Title, at.Flow, at.Exits = d.Step.Title, d.Flow, d.Step.Exits
				}
			}
			s.Candidates = append(s.Candidates, at)
		}
		return s
	}
	return nil
}
