// @anchors
//   code: DCMNT
//   ref: FLDCF

package flowx

import (
	"strings"

	"github.com/co2-lab/anchors/internal/mapx"
)

// Protocol is the contract of the flows as a reader outside Anchors sees them.
const Protocol = "anchors.process/v1"

// ProcessCode is the flow every project follows: each of its steps fits a whole flow.
const ProcessCode = "PROCS"

// Document is the whole definition: the flows, the actions they fit, and the fingerprint
// that changes when any of them, or the project's `process:`, changes.
type Document struct {
	Protocol    string        `json:"protocol"`
	Fingerprint string        `json:"fingerprint"`
	Process     string        `json:"process,omitempty"`
	Flows       []DocFlow     `json:"flows"`
	Actions     []DocAction   `json:"actions"`
	Commands    []CommandStep `json:"commands"`
}

// DocFlow is one flow: where it came from and its steps in the order they are written.
type DocFlow struct {
	Code   string    `json:"code"`
	Name   string    `json:"name"`
	Title  string    `json:"title"`
	Path   string    `json:"path"`
	Source string    `json:"source"` // anchors | project
	Entry  string    `json:"entry,omitempty"`
	Steps  []DocStep `json:"steps"`
}

// DocStep is a step of a flow, with what it fits and its exits.
type DocStep struct {
	Code     string    `json:"code"`
	Title    string    `json:"title"`
	Terminal bool      `json:"terminal,omitempty"`
	Fits     string    `json:"fits,omitempty"`
	FitsKind string    `json:"fitsKind,omitempty"` // action | flow | missing
	Slot     string    `json:"slot,omitempty"`
	Exits    []DocExit `json:"exits"`
}

// DocExit is one way out of a step: the result or end step that takes it, when there is
// one, the condition in prose, and what the result suggests.
type DocExit struct {
	To       string `json:"to"`
	ToTitle  string `json:"toTitle,omitempty"`
	On       string `json:"on,omitempty"`
	OnTitle  string `json:"onTitle,omitempty"`
	When     string `json:"when,omitempty"`
	Suggests string `json:"suggests,omitempty"`
}

// DocAction is an action: the command it runs and the results it can answer.
type DocAction struct {
	Code    string      `json:"code"`
	Name    string      `json:"name"`
	Title   string      `json:"title"`
	Path    string      `json:"path"`
	Source  string      `json:"source"`
	Command string      `json:"command,omitempty"`
	Results []DocResult `json:"results"`
}

// DocResult is one answer an action can give.
type DocResult struct {
	Code     string `json:"code"`
	Title    string `json:"title"`
	Suggests string `json:"suggests,omitempty"`
}

// CommandStep says which steps a command is the work of: a reader that sees `anchors check`
// run knows the steps it may be at.
type CommandStep struct {
	Command string   `json:"command"`
	Action  string   `json:"action"`
	Steps   []string `json:"steps"`
}

func sourceOf(path string) string {
	if strings.HasPrefix(path, DefaultPrefix) {
		return "anchors"
	}
	return "project"
}

// Describe is the document of a reading.
func Describe(r *Reading) Document {
	g := r.Graph
	d := Document{Protocol: Protocol, Fingerprint: r.Fingerprint, Flows: []DocFlow{}, Actions: []DocAction{}, Commands: []CommandStep{}}
	if _, ok := FlowFile(g, ProcessCode); ok {
		d.Process = ProcessCode
	}
	fitsBy := map[string][]string{}
	for _, f := range r.Files {
		if f.Action {
			a := DocAction{Code: f.Code, Name: FlowName(f.Path), Title: f.Title, Path: f.Path, Source: sourceOf(f.Path), Command: f.Command, Results: []DocResult{}}
			for _, s := range StatesOf(g, f.Path) {
				a.Results = append(a.Results, DocResult{Code: s.Code, Title: s.Title, Suggests: s.Suggests})
			}
			d.Actions = append(d.Actions, a)
			continue
		}
		fl := DocFlow{Code: f.Code, Name: FlowName(f.Path), Title: f.Title, Path: f.Path, Source: sourceOf(f.Path), Steps: []DocStep{}}
		if e, ok := Entry(g, f.Path); ok {
			fl.Entry = e.Code
		}
		for _, s := range StatesOf(g, f.Path) {
			fl.Steps = append(fl.Steps, describeStep(g, s))
			if s.Fits != "" {
				fitsBy[s.Fits] = append(fitsBy[s.Fits], s.Code)
			}
		}
		d.Flows = append(d.Flows, fl)
	}
	for _, a := range d.Actions {
		if a.Command != "" && len(fitsBy[a.Code]) > 0 {
			d.Commands = append(d.Commands, CommandStep{Command: a.Command, Action: a.Code, Steps: fitsBy[a.Code]})
		}
	}
	return d
}

func describeStep(g *mapx.FlowGraph, s mapx.FlowState) DocStep {
	st := DocStep{Code: s.Code, Title: s.Title, Terminal: s.Terminal, Fits: s.Fits, Slot: s.Slot, Exits: []DocExit{}}
	if s.Fits != "" {
		switch {
		case func() bool { _, ok := FlowFile(g, s.Fits); return ok }():
			st.FitsKind = "flow"
		case func() bool { _, ok := ActionTitle(g, s.Fits); return ok }():
			st.FitsKind = "action"
		default:
			st.FitsKind = "missing"
		}
	}
	for _, t := range Next(g, s.Code) {
		e := DocExit{To: t.To, On: t.On, When: t.When}
		if d, ok := StateByCode(g, t.To); ok {
			e.ToTitle = d.Title
		}
		if r, ok := StateByCode(g, t.On); ok {
			e.OnTitle, e.Suggests = r.Title, r.Suggests
		}
		st.Exits = append(st.Exits, e)
	}
	return st
}

// StepDocument is what `process next --json` answers: one step, the piece it fits and its exits.
type StepDocument struct {
	Protocol    string  `json:"protocol"`
	Fingerprint string  `json:"fingerprint"`
	Flow        string  `json:"flow"`
	Step        DocStep `json:"step"`
	Stuck       bool    `json:"stuck,omitempty"` // no exit and not terminal
	// Returns are, for the end of a flow another one fits, where the work goes on: each
	// fitting step's exit this end takes.
	Returns []DocExit `json:"returns,omitempty"`
}

// DescribeStep is the document of one step; false when no flow has it.
func DescribeStep(r *Reading, code string) (StepDocument, bool) {
	s, ok := StateByCode(r.Graph, code)
	if !ok {
		return StepDocument{}, false
	}
	st := describeStep(r.Graph, s)
	sd := StepDocument{Protocol: Protocol, Fingerprint: r.Fingerprint, Flow: FlowName(s.Flow), Step: st,
		Stuck: len(st.Exits) == 0 && !s.Terminal}
	for _, t := range Returns(r.Graph, code) {
		e := DocExit{To: t.To, On: t.From, When: t.When}
		if d, ok := StateByCode(r.Graph, t.To); ok {
			e.ToTitle = d.Title
		}
		if f, ok := StateByCode(r.Graph, t.From); ok {
			e.OnTitle = f.Title
		}
		sd.Returns = append(sd.Returns, e)
	}
	return sd, true
}
