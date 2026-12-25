// @anchors
//   code: FLGSO
//   ref: DMLDD

package progress

import (
	"fmt"
	"regexp"
	"strings"
)

// --- the flags: labels to filter the work by ---
//
// A flag is a label put on a demand, a stage or a task — `admin`, `site` — for a view to filter
// the work by. Unlike a group it holds no tree and no release: a task carries the flags put on
// it, on its stage and on its demand. The file lists every flag it uses, each with an optional
// description, as an OpenAPI document lists its tags: a reader offers the list to choose from
// without walking the items.

// Flag is a label and the items it is put on.
type Flag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Members are the demands, stages and tasks it is put on — each brings the tasks it holds.
	Members []string `json:"members,omitempty"`
}

// flagsHeading opens the section of the flags, after the groups and above the demands.
const flagsHeading = "## Flags"

// flagNameRE is a flag's name: lowercase, so it never reads as an item's code.
var flagNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]*$`)

// flagRE is a flag's line: its name, its description when it has one, its progress, its members.
var flagRE = regexp.MustCompile(`^- ([a-z0-9][a-z0-9._/-]*)(?: — (.+?))? — (?:\d+%|—) \([0-9.]+/[0-9.]+\)(?: · (.+))?$`)

// IsFlagName says whether a text is a flag's name.
func IsFlagName(s string) bool { return flagNameRE.MatchString(s) }

// Flag is the flag of that name, or nil.
func (f *File) Flag(name string) *Flag {
	for _, x := range f.Flags {
		if x.Name == name {
			return x
		}
	}
	return nil
}

// DeclareFlag lists a flag in the file, or gives a listed one its description; a nil
// description keeps the one it has. It says whether the flag is new.
func (f *File) DeclareFlag(name string, description *string) (bool, error) {
	if f.keepV1 {
		return false, fmt.Errorf("%s is of format v1, which holds no flag — `anchors migrate` converts it to the codes", FileName)
	}
	if !IsFlagName(name) {
		return false, fmt.Errorf("a flag is named in lowercase letters, digits and . _ / - (starting with a letter or digit): %q", name)
	}
	if description != nil && strings.TrimSpace(*description) != "" {
		if err := checkText("description", *description); err != nil {
			return false, err
		}
	}
	x := f.Flag(name)
	isNew := x == nil
	if isNew {
		x = &Flag{Name: name}
		f.Flags = append(f.Flags, x)
	}
	if description != nil {
		x.Description = strings.TrimSpace(*description)
	}
	return isNew, nil
}

// FlagItems puts a flag on items — demands, stages, tasks —, listing the flag when the file does
// not yet. An item already flagged is left as it is. It says what changed.
func (f *File) FlagItems(name string, items ...string) ([]string, error) {
	if _, err := f.DeclareFlag(name, nil); err != nil {
		return nil, err
	}
	x := f.Flag(name)
	var changed []string
	for _, id := range items {
		if !f.itemExists(id) {
			return changed, fmt.Errorf("no demand, stage or task %s", id)
		}
		if !contains(x.Members, id) {
			x.Members = append(x.Members, id)
			changed = append(changed, id)
		}
	}
	sortIDs(x.Members)
	return changed, nil
}

// UnflagItems takes a flag off items; the flag stays listed. It says what changed.
func (f *File) UnflagItems(name string, items ...string) ([]string, error) {
	x := f.Flag(name)
	if x == nil {
		return nil, fmt.Errorf("no flag %s", name)
	}
	var changed []string
	for _, id := range items {
		if !contains(x.Members, id) {
			return changed, fmt.Errorf("%s is not flagged %s", id, name)
		}
		x.Members = remove(x.Members, id)
		changed = append(changed, id)
	}
	return changed, nil
}

// DropFlag takes a flag out of the list and off every item; the work stays as it is.
func (f *File) DropFlag(name string) error {
	for i, x := range f.Flags {
		if x.Name == name {
			f.Flags = append(f.Flags[:i:i], f.Flags[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no flag %s", name)
}

// FlagTasks are the tasks a flag falls on — those of its members, each once, in the file's
// order; counted leaves out a frozen demand's.
func (f *File) FlagTasks(name string, counted bool) []*Task {
	x := f.Flag(name)
	if x == nil {
		return nil
	}
	on := map[*Task]bool{}
	for _, m := range x.Members {
		for _, t := range f.memberTasks(m) {
			on[t] = true
		}
	}
	var out []*Task
	for _, d := range f.Demands {
		if counted && d.Frozen != "" {
			continue
		}
		for _, t := range d.AllTasks() {
			if on[t] {
				out = append(out, t)
			}
		}
	}
	return out
}

// FlagsOf gives each demand, stage and task that carries a flag every flag it carries, in the
// file's list order: those put on it and those of the stage and demand that hold it.
func (f *File) FlagsOf() map[string][]string {
	direct := map[string]map[string]bool{}
	for _, x := range f.Flags {
		for _, m := range x.Members {
			if direct[m] == nil {
				direct[m] = map[string]bool{}
			}
			direct[m][x.Name] = true
		}
	}
	out := map[string][]string{}
	put := func(id string, from ...string) {
		for _, x := range f.Flags {
			for _, s := range from {
				if direct[s][x.Name] {
					out[id] = append(out[id], x.Name)
					break
				}
			}
		}
	}
	for _, d := range f.Demands {
		put(d.ID, d.ID)
		for _, t := range d.Tasks {
			put(t.ID, t.ID, d.ID)
		}
		for _, st := range d.Stages {
			put(st.ID, st.ID, d.ID)
			for _, t := range st.Tasks {
				put(t.ID, t.ID, st.ID, d.ID)
			}
		}
	}
	return out
}

// renderFlags writes the section of the flags, in the file's list order; nothing when there is none.
func renderFlags(b *strings.Builder, f *File) {
	if len(f.Flags) == 0 {
		return
	}
	b.WriteString("\n" + flagsHeading + "\n")
	for _, x := range f.Flags {
		done, total := Totals(f.FlagTasks(x.Name, false))
		line := "- " + x.Name
		if x.Description != "" {
			line += " — " + x.Description
		}
		line += " — " + ratio(done, total) + ")"
		if len(x.Members) > 0 {
			line += " · " + strings.Join(x.Members, ", ")
		}
		b.WriteString(line + "\n")
	}
}

// parseFlag reads a flag's line.
func parseFlag(line string) *Flag {
	m := flagRE.FindStringSubmatch(line)
	x := &Flag{Name: m[1], Description: m[2]}
	if m[3] != "" {
		for _, id := range strings.Split(m[3], ", ") {
			x.Members = append(x.Members, strings.TrimSpace(id))
		}
	}
	return x
}

// checkFlags refuses a file whose flags repeat a name, or are put on an item the file does not hold.
func checkFlags(f *File) error {
	seen := map[string]bool{}
	for _, x := range f.Flags {
		if seen[x.Name] {
			return fmt.Errorf("%s: flag %s twice", FileName, x.Name)
		}
		seen[x.Name] = true
		for _, m := range x.Members {
			if !f.itemExists(m) {
				return fmt.Errorf("%s: flag %s is on %s, which the file does not hold", FileName, x.Name, m)
			}
		}
	}
	return nil
}

// forgetFlags takes an item off every flag — a demand or a stage the file no longer holds.
func (f *File) forgetFlags(id string) {
	for _, x := range f.Flags {
		x.Members = remove(x.Members, id)
	}
}

// mergeFlags brings their side's flags into ours: a flag or an item one side put it on is kept,
// one a side took off the base's stays off while the other did not change it, and a description
// changed on one side takes that side's.
func mergeFlags(base, out, theirs *File) {
	for _, tx := range theirs.Flags {
		ox, bx := out.Flag(tx.Name), base.Flag(tx.Name)
		if ox == nil {
			// Ours dropped a flag of the base: it stays dropped unless their side changed it.
			if bx != nil && sameFlag(bx, tx) {
				continue
			}
			out.Flags = append(out.Flags, &Flag{Name: tx.Name, Description: tx.Description, Members: append([]string(nil), tx.Members...)})
			continue
		}
		var bm []string
		if bx != nil {
			if tx.Description != bx.Description && ox.Description == bx.Description {
				ox.Description = tx.Description
			}
			bm = bx.Members
		} else if ox.Description == "" {
			ox.Description = tx.Description
		}
		ox.Members = mergeSet(bm, ox.Members, tx.Members)
	}
	kept := out.Flags[:0]
	for _, ox := range out.Flags {
		if bx := base.Flag(ox.Name); bx != nil && theirs.Flag(ox.Name) == nil && sameFlag(bx, ox) {
			continue
		}
		kept = append(kept, ox)
	}
	out.Flags = kept
}

func sameFlag(a, b *Flag) bool {
	return a.Description == b.Description && strings.Join(a.Members, ",") == strings.Join(b.Members, ",")
}

// renameFlagMembers points their side's flag members at the codes their demands were given anew.
func renameFlagMembers(f *File, renamed map[string]string) {
	for _, x := range f.Flags {
		for i, m := range x.Members {
			d, rest, cut := strings.Cut(m, "-")
			if to, ok := renamed[d]; ok {
				if cut {
					x.Members[i] = to + "-" + rest
				} else {
					x.Members[i] = to
				}
			}
		}
	}
}

// settleFlags drops the members a merge left with no item.
func settleFlags(f *File) {
	for _, x := range f.Flags {
		var kept []string
		for _, m := range x.Members {
			if f.itemExists(m) {
				kept = append(kept, m)
			}
		}
		x.Members = kept
	}
}

// --- in the tree ---

// TreeFlag is a flag in anchors.progress/v1: its name and description, its progress over the
// tasks it falls on, its members by kind, and those tasks with where each lives.
type TreeFlag struct {
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Done        float64      `json:"done"`
	Total       float64      `json:"total"`
	Percent     string       `json:"percent"`
	Open        int          `json:"open"`
	Doing       int          `json:"doing"`
	Members     []TreeMember `json:"members"`
	Tasks       []TreeTask   `json:"tasks"`
}

func treeFlags(f *File) []TreeFlag {
	out := []TreeFlag{}
	for _, x := range f.Flags {
		tasks := f.FlagTasks(x.Name, true)
		tt := treeTotal(tasks)
		tf := TreeFlag{Name: x.Name, Description: x.Description, Done: tt.Done, Total: tt.Total, Percent: tt.Percent, Open: tt.Open, Doing: tt.Doing,
			Members: []TreeMember{}, Tasks: []TreeTask{}}
		for _, m := range x.Members {
			tf.Members = append(tf.Members, TreeMember{m, f.kindOf(m)})
		}
		for _, t := range tasks {
			d, st := f.placeOf(t)
			tf.Tasks = append(tf.Tasks, TreeTask{ID: t.ID, Title: t.Title, Weight: t.Weight, Spent: t.Spent, State: t.State, Demand: d, Stage: st})
		}
		out = append(out, tf)
	}
	return out
}
