// @anchors
//   code: CRDST
//   ref: CRDSS

// Package cardstate keeps the board's current state, anchors.board.yaml: where each card is —
// its flow and column, since when, the columns it passed through —, who claimed it and when it
// was last worked, whether it waits for a person and why, and the question and answer it holds.
//
// Anchors owns it, whatever the events' destination: a reader that moves a card — an agent, a
// portal — reads the state here, and the board's JSON is built from it. It is versioned, like the
// progress file and the map, and merged by a driver: a card only one side changed takes that
// change; a card both moved takes the latest move, and its trail joins both.
package cardstate

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"gopkg.in/yaml.v3"
)

// FileName is the state file at the project's root.
const FileName = scan.BoardStateFile

// Version is the format of the file.
const Version = 1

// File is the board's state.
type File struct {
	Version int    `yaml:"version" json:"version"`
	Cards   []Card `yaml:"cards" json:"cards"`
}

// Card is one card's state.
type Card struct {
	ID string `yaml:"id" json:"id"`
	// Title, Kind and Target describe a card that exists only here — one escalated in a mode
	// with no other backend; a card of the queue or of an issue file is described there.
	Title   string `yaml:"title,omitempty" json:"title,omitempty"`
	Kind    string `yaml:"kind,omitempty" json:"kind,omitempty"`
	Target  string `yaml:"target,omitempty" json:"target,omitempty"`
	Flow    string `yaml:"flow" json:"flow"`
	Column  string `yaml:"column" json:"column"`
	Created string `yaml:"created" json:"created"`
	Since   string `yaml:"since" json:"since"`
	Trail   []Pass `yaml:"trail,omitempty" json:"trail,omitempty"`
	// ClaimedBy is who holds the card now; Implementer who worked it in an active column that is
	// no review — the one a review column refuses.
	ClaimedBy    string    `yaml:"claimed_by,omitempty" json:"claimedBy,omitempty"`
	ClaimedAt    string    `yaml:"claimed_at,omitempty" json:"claimedAt,omitempty"`
	Implementer  string    `yaml:"implementer,omitempty" json:"implementer,omitempty"`
	LastActivity string    `yaml:"last_activity,omitempty" json:"lastActivity,omitempty"`
	Flag         *Flag     `yaml:"flag,omitempty" json:"flag,omitempty"`
	Question     *Question `yaml:"question,omitempty" json:"question,omitempty"`
	Answer       *Answer   `yaml:"answer,omitempty" json:"answer,omitempty"`
	Labels       []string  `yaml:"labels,omitempty" json:"labels,omitempty"`
}

// Pass is a stay of the card in a column; Left is empty while it is there.
type Pass struct {
	Column  string `yaml:"column" json:"column"`
	Entered string `yaml:"entered" json:"enteredAt"`
	Left    string `yaml:"left,omitempty" json:"leftAt,omitempty"`
}

// Flag says the card waits: for a person (needs-user), for a requirement, for the CI.
type Flag struct {
	Reason string `yaml:"reason" json:"reason"`
	Since  string `yaml:"since" json:"since"`
}

// Question is what the card asks a person: its text, how it is framed — the first question of
// an unsure escalation is whether it changes the project's direction —, and the options, if any.
type Question struct {
	Text    string   `yaml:"text" json:"text"`
	Framing string   `yaml:"framing,omitempty" json:"framing,omitempty"`
	Options []string `yaml:"options,omitempty" json:"options,omitempty"`
	By      string   `yaml:"by,omitempty" json:"by,omitempty"`
	At      string   `yaml:"at" json:"at"`
}

// Answer is a person's answer to the card's question, recorded and not yet promoted to a rule.
type Answer struct {
	Text string `yaml:"text" json:"text"`
	By   string `yaml:"by,omitempty" json:"by,omitempty"`
	At   string `yaml:"at" json:"at"`
}

// Path is the state file of a project.
func Path(root string) string { return filepath.Join(root, FileName) }

// Load reads the state; a project with no state file has an empty one.
func Load(root string) (*File, error) {
	b, err := os.ReadFile(Path(root))
	if errors.Is(err, os.ErrNotExist) {
		return &File{Version: Version}, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse reads a state file's content, refusing a format this binary does not know.
func Parse(b []byte) (*File, error) {
	var f File
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	if f.Version > Version {
		return nil, fmt.Errorf("%s is format %d and this Anchors reads up to %d — update Anchors", FileName, f.Version, Version)
	}
	f.Version = Version
	return &f, nil
}

// Render is the file as written: cards by id, so two writes of one state are one text.
func Render(f *File) ([]byte, error) {
	sort.Slice(f.Cards, func(i, j int) bool { return f.Cards[i].ID < f.Cards[j].ID })
	f.Version = Version
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Update changes the state under its lock, reading the file as it is now and writing it whole
// and atomically, so two agents changing it at once lose nothing of each other's.
func Update(root string, change func(*File) error) error {
	if err := os.MkdirAll(filepath.Join(root, ".anchors"), 0o755); err != nil {
		return err
	}
	unlock, err := mapx.LockNamed(filepath.Join(root, ".anchors", "board-state"), "the board's state")
	if err != nil {
		return err
	}
	defer unlock()
	f, err := Load(root)
	if err != nil {
		return err
	}
	if err := change(f); err != nil {
		return err
	}
	b, err := Render(f)
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.%d.tmp", Path(root), os.Getpid())
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, Path(root))
}

// Card is the state of a card, nil when the file holds none.
func (f *File) Card(id string) *Card {
	for i := range f.Cards {
		if f.Cards[i].ID == id {
			return &f.Cards[i]
		}
	}
	return nil
}

// Ensure is the card's state, created in the column given when the file holds none.
func (f *File) Ensure(id, flow, column string, now time.Time) *Card {
	if c := f.Card(id); c != nil {
		return c
	}
	at := Stamp(now)
	f.Cards = append(f.Cards, Card{ID: id, Flow: flow, Column: column, Created: at, Since: at,
		Trail: []Pass{{Column: column, Entered: at}}})
	return &f.Cards[len(f.Cards)-1]
}

// Enter takes the card to a column: the stay in the one it leaves ends, a stay in the new one
// begins, and the trail keeps the last `keep` stays (0: all).
func (c *Card) Enter(column string, now time.Time, keep int) {
	at := Stamp(now)
	if n := len(c.Trail); n > 0 && c.Trail[n-1].Left == "" {
		c.Trail[n-1].Left = at
	}
	c.Trail = append(c.Trail, Pass{Column: column, Entered: at})
	if keep > 0 && len(c.Trail) > keep {
		c.Trail = c.Trail[len(c.Trail)-keep:]
	}
	c.Column, c.Since = column, at
}

// CountIn is how many cards of a flow are in a column.
func (f *File) CountIn(flow, column string) int {
	n := 0
	for _, c := range f.Cards {
		if c.Flow == flow && c.Column == column {
			n++
		}
	}
	return n
}

// Stamp is the time as the file writes it: RFC 3339, in UTC.
func Stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// Merge unites two sides of the state over their base: a card only one side has, or only one
// side changed, keeps that side; a card both changed keeps the side whose column changed last
// (`since`), with the trail of both joined by stay; a card one side removed and the other did not
// change goes.
func Merge(base, ours, theirs *File) *File {
	index := func(f *File) map[string]Card {
		m := map[string]Card{}
		if f != nil {
			for _, c := range f.Cards {
				m[c.ID] = c
			}
		}
		return m
	}
	b, o, t := index(base), index(ours), index(theirs)
	ids := map[string]bool{}
	for id := range o {
		ids[id] = true
	}
	for id := range t {
		ids[id] = true
	}
	out := &File{Version: Version}
	for id := range ids {
		bc, inBase := b[id]
		oc, inOurs := o[id]
		tc, inTheirs := t[id]
		switch {
		case inOurs && !inTheirs:
			if inBase && same(bc, oc) {
				continue // theirs removed it, ours did not change it
			}
			out.Cards = append(out.Cards, oc)
		case inTheirs && !inOurs:
			if inBase && same(bc, tc) {
				continue
			}
			out.Cards = append(out.Cards, tc)
		case inBase && same(bc, oc):
			out.Cards = append(out.Cards, tc)
		case inBase && same(bc, tc):
			out.Cards = append(out.Cards, oc)
		default:
			win, lose := oc, tc
			if tc.Since > oc.Since {
				win, lose = tc, oc
			}
			win.Trail = joinTrail(win.Trail, lose.Trail)
			out.Cards = append(out.Cards, win)
		}
	}
	sort.Slice(out.Cards, func(i, j int) bool { return out.Cards[i].ID < out.Cards[j].ID })
	return out
}

func same(a, b Card) bool {
	x, _ := yaml.Marshal(a)
	y, _ := yaml.Marshal(b)
	return string(x) == string(y)
}

// joinTrail is the stays of both sides, each once, in order of entry.
func joinTrail(a, b []Pass) []Pass {
	seen := map[string]bool{}
	var out []Pass
	for _, p := range append(append([]Pass{}, a...), b...) {
		k := p.Column + "\x00" + p.Entered
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Entered < out[j].Entered })
	return out
}
