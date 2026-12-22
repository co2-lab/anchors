// @anchors
//   code: DCLRE
//   ref: DCLRA

// Package declare reads what an agent declares because nothing can deduce it: in the commit
// message, that a spec rule changed to match the code on purpose, and that a turn fixes what a
// check said; and, as one file per event, that a step of the process with no machine evidence —
// a prototype approved, a review by a person — was done, approved, blocked or reopened.
package declare

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Marker is one declaration a commit message writes.
type Marker struct {
	Kind   string // spec-follows-code | fix-turn
	Code   string // the unit or rule, for spec-follows-code
	Reason string
}

// String is the marker as the journal keeps it: kind and code, never the reason.
func (m Marker) String() string {
	if m.Code != "" {
		return m.Kind + "@" + m.Code
	}
	return m.Kind
}

// Kinds of marker.
const (
	SpecFollowsCode = "spec-follows-code"
	FixTurn         = "fix-turn"
)

var (
	specFollowsRE = regexp.MustCompile(`\[spec-follows-code@([A-Z0-9]{3,6}(?:-[A-Z][0-9]{2,3})?):[^\S\n]*([^\]\n]*)\]`)
	fixTurnRE     = regexp.MustCompile(`\[fix-turn(?::[^\S\n]*([^\]\n]*))?\]`)
	// openRE finds what reads as an attempt at a marker, well formed or not.
	openRE = regexp.MustCompile(`\[(?:spec-follows-code|fix-turn)[^\]\n]*\]?`)
)

// Writes says whether a message writes anything that reads as a marker.
func Writes(msg string) bool { return openRE.MatchString(msg) }

// Markers are the declarations a message writes, in order.
func Markers(msg string) []Marker {
	var out []Marker
	for _, m := range specFollowsRE.FindAllStringSubmatch(msg, -1) {
		out = append(out, Marker{Kind: SpecFollowsCode, Code: m[1], Reason: strings.TrimSpace(m[2])})
	}
	for _, m := range fixTurnRE.FindAllStringSubmatch(msg, -1) {
		out = append(out, Marker{Kind: FixTurn, Reason: strings.TrimSpace(m[1])})
	}
	return out
}

// Problems are the markers a message writes that would not do what they say: one not read as a
// marker, a spec-follows-code with no reason, or naming a code `known` does not hold (nil to
// skip that part).
func Problems(msg string, known func(code string) bool) []string {
	var out []string
	for _, raw := range openRE.FindAllString(msg, -1) {
		if !specFollowsRE.MatchString(raw) && !fixTurnRE.MatchString(raw) {
			out = append(out, fmt.Sprintf("`%s` is read as no marker — write `[spec-follows-code@<CODE>: why]` or `[fix-turn: what the check said]`", raw))
		}
	}
	for _, m := range Markers(msg) {
		if m.Kind != SpecFollowsCode {
			continue
		}
		if m.Reason == "" {
			out = append(out, fmt.Sprintf("`[spec-follows-code@%s]` says no why — a rule changed to match the code needs the reason written down", m.Code))
		}
		if known != nil && !known(m.Code) && !known(strings.SplitN(m.Code, "-", 2)[0]) {
			out = append(out, fmt.Sprintf("`[spec-follows-code@%s]` names a code no file of the map carries — `anchors code list` lists them", m.Code))
		}
	}
	return out
}

// Declares says whether a message declares that a spec of the unit `unit` follows its code:
// a spec-follows-code naming the unit or one of its rules.
func Declares(msg, unit string) bool {
	for _, m := range Markers(msg) {
		if m.Kind == SpecFollowsCode && strings.SplitN(m.Code, "-", 2)[0] == unit {
			return true
		}
	}
	return false
}

// MarkProtocol is the contract of one mark.
const MarkProtocol = "anchors.mark/v1"

// MarksDir is the folder of the marks, in the tree: they are committed with the work, one file
// per event, so two branches never conflict on them.
const MarksDir = "anchors.marks.d"

// States a mark sets.
var States = []string{"done", "approved", "blocked", "reopen"}

// Mark is one declaration that a step of a card's work changed state.
type Mark struct {
	Protocol string    `json:"protocol"`
	ID       string    `json:"id"`
	Card     string    `json:"card"`
	Step     string    `json:"step"`
	State    string    `json:"state"`
	By       string    `json:"by"`
	Evidence string    `json:"evidence,omitempty"`
	At       time.Time `json:"at"`
}

// Write records a mark as a file of its own under the project's marks folder, and returns it.
func Write(root string, m Mark, now time.Time) (Mark, error) {
	m.Protocol = MarkProtocol
	m.At = now.UTC()
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	m.ID = m.At.Format("20060102T150405.000000000Z") + "-" + hex.EncodeToString(b)
	dir := filepath.Join(root, MarksDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return m, err
	}
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return m, err
	}
	return m, os.WriteFile(filepath.Join(dir, m.ID+".json"), append(out, '\n'), 0o644)
}

// Read lists the project's marks, oldest first, of one card when card is not empty. A file that
// does not read as a mark is an error naming it: a mark lost in silence would let a step read as
// never done.
func Read(root, card string) ([]Mark, error) {
	dir := filepath.Join(root, MarksDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Mark
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var m Mark
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(MarksDir, e.Name()), err)
		}
		if card == "" || m.Card == card {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Latest is, for each card and step, the newest mark: the state the step is in now.
func Latest(marks []Mark) []Mark {
	last := map[string]Mark{}
	var keys []string
	for _, m := range marks {
		k := m.Card + "\x00" + m.Step
		if _, ok := last[k]; !ok {
			keys = append(keys, k)
		}
		last[k] = m
	}
	out := make([]Mark, 0, len(keys))
	for _, k := range keys {
		out = append(out, last[k])
	}
	return out
}
