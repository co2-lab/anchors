// @anchors
//   code: GRPSO
//   ref: DMLDD

package progress

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// --- the groups: views the project organizes its work in ---
//
// A group is a view over the work: a product of a monorepo, a version, a team — whatever the
// project needs, at any level. Groups nest in groups, and a demand, a stage or a task is put
// in as many groups as it serves: the work stays where its plan has it, and each group counts
// the tasks that fall in it, each once. No sum runs across groups: the project's total is
// still its demands'.

// Group gathers work under one title.
type Group struct {
	ID    string `json:"id"`
	num   int    // its number in the file
	Title string `json:"title"`
	// Parent is the group it sits in; empty at the top.
	Parent string `json:"parent,omitempty"`
	// Members are the demands, stages and tasks put in the group — each brings the tasks it
	// holds.
	Members []string `json:"members,omitempty"`
	// Release is the release of `roadmap.releases` the group's work ships in: the roadmap
	// places the release's tasks, its effort and its real dates through it.
	Release string `json:"release,omitempty"`
}

// groupsHeading opens the section of the groups, above the demands.
const groupsHeading = "## Groups"

// groupRE is a group's line: indented two spaces for each group it sits in, its members after
// the progress.
var groupRE = regexp.MustCompile(`^((?:  )*)- G-(\d+) — (.+?) — (?:\d+%|—) \([0-9.]+/[0-9.]+\)(?: · release: (\S+))?(?: · (.+))?$`)

var groupIDRE = regexp.MustCompile(`^G-\d+$`)

func groupID(g int) string { return fmt.Sprintf("G-%02d", g) }

// IsGroupID says whether an id names a group rather than a demand, a stage or a task.
func IsGroupID(id string) bool { return groupIDRE.MatchString(id) }

// Group is the group of that id, or nil.
func (f *File) Group(id string) *Group {
	for _, g := range f.Groups {
		if g.ID == id {
			return g
		}
	}
	return nil
}

// AddGroup adds a group, at the top or inside another, and gives its id.
func (f *File) AddGroup(title, parent string) (string, error) {
	if f.keepV1 {
		return "", fmt.Errorf("%s is of format v1, which holds no group — `anchors migrate` converts it to the codes", FileName)
	}
	if err := checkText("title", title); err != nil {
		return "", err
	}
	if parent != "" && f.Group(parent) == nil {
		return "", fmt.Errorf("no group %s", parent)
	}
	n := 0
	for _, g := range f.Groups {
		n = max(n, g.num)
	}
	g := &Group{ID: groupID(n + 1), num: n + 1, Title: strings.TrimSpace(title), Parent: parent}
	f.Groups = append(f.Groups, g)
	return g.ID, nil
}

// SetRelease ties a group to the release its work ships in, or, with release empty, unties it.
// A release ties to one group: the roadmap would not know which one's work it is.
func (f *File) SetRelease(group, release string) error {
	g := f.Group(group)
	if g == nil {
		return fmt.Errorf("no group %s", group)
	}
	release = strings.TrimSpace(release)
	if strings.ContainsAny(release, " \t") {
		return fmt.Errorf("a release is named without spaces: %q", release)
	}
	for _, o := range f.Groups {
		if release != "" && o.ID != g.ID && o.Release == release {
			return fmt.Errorf("release %s is %s's already — one group holds a release's work", release, o.ID)
		}
	}
	g.Release = release
	return nil
}

// ReleaseGroup is the group tied to a release, or nil.
func (f *File) ReleaseGroup(release string) *Group {
	for _, g := range f.Groups {
		if g.Release == release {
			return g
		}
	}
	return nil
}

// itemExists says whether an id is a demand, a stage or a task of the file.
func (f *File) itemExists(id string) bool {
	if f.Demand(id) != nil || f.Task(id) != nil {
		return true
	}
	for _, d := range f.Demands {
		for _, s := range d.Stages {
			if s.ID == id {
				return true
			}
		}
	}
	return false
}

// Put puts items in a group: a demand, a stage or a task becomes one of its members, and a
// group moves inside it (a group sits in one group; it is never put inside itself or a group
// it holds). An item already in the group is left as it is. It says what changed.
func (f *File) Put(group string, items ...string) ([]string, error) {
	g := f.Group(group)
	if g == nil {
		return nil, fmt.Errorf("no group %s", group)
	}
	var changed []string
	for _, id := range items {
		if c := f.Group(id); c != nil {
			if f.Under(group, id) {
				return changed, fmt.Errorf("%s would sit inside itself — %s is %s or a group it holds", id, group, id)
			}
			if c.Parent != group {
				c.Parent = group
				changed = append(changed, id)
			}
			continue
		}
		if !f.itemExists(id) {
			return changed, fmt.Errorf("no demand, stage, task or group %s", id)
		}
		if !contains(g.Members, id) {
			g.Members = append(g.Members, id)
			changed = append(changed, id)
		}
	}
	sortIDs(g.Members)
	return changed, nil
}

// Take takes items out of a group: a member stops being one, and a group it holds goes up to
// the group above it. The work itself is never touched. It says what changed.
func (f *File) Take(group string, items ...string) ([]string, error) {
	g := f.Group(group)
	if g == nil {
		return nil, fmt.Errorf("no group %s", group)
	}
	var changed []string
	for _, id := range items {
		if c := f.Group(id); c != nil && c.Parent == group {
			c.Parent = g.Parent
			changed = append(changed, id)
			continue
		}
		if !contains(g.Members, id) {
			return changed, fmt.Errorf("%s is not in %s", id, group)
		}
		g.Members = remove(g.Members, id)
		changed = append(changed, id)
	}
	return changed, nil
}

// DropGroup removes a group: the groups it holds go up to the group above it, and its members
// leave it — the work they are stays where its plan has it.
func (f *File) DropGroup(id string) error {
	for i, g := range f.Groups {
		if g.ID != id {
			continue
		}
		for _, c := range f.Groups {
			if c.Parent == id {
				c.Parent = g.Parent
			}
		}
		f.Groups = append(f.Groups[:i:i], f.Groups[i+1:]...)
		return nil
	}
	return fmt.Errorf("no group %s", id)
}

// forget takes an item out of every group — a demand or a stage the file no longer holds.
func (f *File) forget(id string) {
	for _, g := range f.Groups {
		g.Members = remove(g.Members, id)
	}
}

// Children are the groups sitting directly in a group (the top ones for ""), in the file's order.
func (f *File) Children(parent string) []*Group {
	var out []*Group
	for _, g := range f.Groups {
		if g.Parent == parent {
			out = append(out, g)
		}
	}
	return out
}

// Under says whether a group sits in another, at any depth — or is it.
func (f *File) Under(id, ancestor string) bool {
	seen := map[string]bool{}
	for at := id; at != "" && !seen[at]; {
		if at == ancestor {
			return true
		}
		seen[at] = true
		g := f.Group(at)
		if g == nil {
			return false
		}
		at = g.Parent
	}
	return false
}

// Depth is how many groups a group sits in.
func (f *File) Depth(id string) int {
	n := 0
	for g := f.Group(id); g != nil && g.Parent != "" && n < len(f.Groups); g = f.Group(g.Parent) {
		n++
	}
	return n
}

// memberTasks are the tasks a member brings: a demand's, a stage's, or the task itself.
func (f *File) memberTasks(id string) []*Task {
	if d := f.Demand(id); d != nil {
		return d.AllTasks()
	}
	for _, d := range f.Demands {
		for _, s := range d.Stages {
			if s.ID == id {
				return s.Tasks
			}
		}
	}
	if t := f.Task(id); t != nil {
		return []*Task{t}
	}
	return nil
}

// GroupTasks are the tasks that fall in a group — its members' and those of the groups it
// holds, at any depth —, each once; counted leaves out a frozen demand's, as the counted
// total does.
func (f *File) GroupTasks(id string, counted bool) []*Task {
	seen := map[*Task]bool{}
	var out []*Task
	for _, g := range f.Groups {
		if !f.Under(g.ID, id) {
			continue
		}
		for _, m := range g.Members {
			for _, t := range f.memberTasks(m) {
				if seen[t] || (counted && f.demandOf(t).Frozen != "") {
					continue
				}
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out
}

// demandOf is the demand that holds a task.
func (f *File) demandOf(t *Task) *Demand {
	for _, d := range f.Demands {
		for _, x := range d.AllTasks() {
			if x == t {
				return d
			}
		}
	}
	return &Demand{}
}

// groupTree is the groups in tree order: each group, then the groups it holds.
func (f *File) groupTree() []*Group {
	var out []*Group
	seen := map[string]bool{}
	var walk func(parent string)
	walk = func(parent string) {
		for _, g := range f.Children(parent) {
			if seen[g.ID] {
				continue
			}
			seen[g.ID] = true
			out = append(out, g)
			walk(g.ID)
		}
	}
	walk("")
	return out
}

// renderGroups writes the section of the groups, in tree order; nothing when there is none.
func renderGroups(b *strings.Builder, f *File) {
	if len(f.Groups) == 0 {
		return
	}
	b.WriteString("\n" + groupsHeading + "\n")
	for _, g := range f.groupTree() {
		done, total := Totals(f.GroupTasks(g.ID, false))
		line := strings.Repeat("  ", f.Depth(g.ID)) + "- " + g.ID + " — " + g.Title + " — " + ratio(done, total) + ")"
		if g.Release != "" {
			line += " · release: " + g.Release
		}
		if len(g.Members) > 0 {
			line += " · " + strings.Join(g.Members, ", ")
		}
		b.WriteString(line + "\n")
	}
}

// parseGroup reads a group's line, its parent from the groups above it: `stack` holds the
// group open at each depth.
func parseGroup(line string, stack []string) (*Group, []string, error) {
	m := groupRE.FindStringSubmatch(line)
	depth := len(m[1]) / 2
	if depth > len(stack) {
		return nil, stack, fmt.Errorf("group G-%s is indented under no group", m[2])
	}
	num, _ := strconv.Atoi(m[2])
	g := &Group{ID: groupID(num), num: num, Title: m[3], Release: m[4]}
	if depth > 0 {
		g.Parent = stack[depth-1]
	}
	if m[5] != "" {
		for _, id := range strings.Split(m[5], ", ") {
			g.Members = append(g.Members, strings.TrimSpace(id))
		}
	}
	return g, append(stack[:depth:depth], g.ID), nil
}

// checkGroups refuses a file whose groups repeat an id, or hold an item the file does not.
func checkGroups(f *File) error {
	seen := map[string]bool{}
	for _, g := range f.Groups {
		if seen[g.ID] {
			return fmt.Errorf("%s: group %s twice", FileName, g.ID)
		}
		seen[g.ID] = true
		for _, m := range g.Members {
			if !f.itemExists(m) {
				return fmt.Errorf("%s: group %s holds %s, which the file does not", FileName, g.ID, m)
			}
		}
	}
	return nil
}

// --- the grouped view ---

// GroupRow is a group in the grouped view, with the demands it holds directly.
type GroupRow struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Parent string `json:"parent,omitempty"`
	Depth  int    `json:"depth"`
	// The group's own progress: the tasks that fall in it, each once.
	Done    float64 `json:"done"`
	Total   float64 `json:"total"`
	Percent string  `json:"percent"`
	Open    int     `json:"open"`
	Doing   int     `json:"doing"`
	// Unplanned is the weight of the work no plan listed, among the group's tasks.
	Unplanned float64     `json:"unplanned,omitempty"`
	Demands   []GroupPart `json:"demands,omitempty"`
	// Spent and SpentEstimate are estimate against spent over the group's done tasks that say both.
	Spent         float64 `json:"spent,omitempty"`
	SpentEstimate float64 `json:"spent_estimate,omitempty"`
}

// GroupPart is a demand as a group holds it: its local progress — the tasks of it that fall in
// the group — beside its global one, the whole demand's.
type GroupPart struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Plan          string  `json:"plan,omitempty"`
	Done          float64 `json:"done"`
	Total         float64 `json:"total"`
	Percent       string  `json:"percent"`
	GlobalDone    float64 `json:"global_done"`
	GlobalTotal   float64 `json:"global_total"`
	GlobalPercent string  `json:"global_percent"`
	Frozen        string  `json:"frozen,omitempty"`
}

// GroupView is the grouped view of the file, in tree order: each group with its progress, and
// the demands its own members fall in, local beside global. With a group named, only it and
// the groups it holds.
func GroupView(f *File, only string) []GroupRow {
	var out []GroupRow
	for _, g := range f.groupTree() {
		if only != "" && !f.Under(g.ID, only) {
			continue
		}
		tasks := f.GroupTasks(g.ID, true)
		done, total := Totals(tasks)
		r := GroupRow{ID: g.ID, Title: g.Title, Parent: g.Parent, Depth: f.Depth(g.ID), Done: done, Total: total, Percent: Percent(done, total)}
		r.Spent, r.SpentEstimate = SpentTotals(tasks)
		for _, t := range tasks {
			switch t.State {
			case Todo:
				r.Open++
			case Doing:
				r.Open++
				r.Doing++
			}
			if t.Unplanned && t.State != Cancelled {
				r.Unplanned += t.Weight
			}
		}
		// The demands the group's own members fall in, in the file's order.
		own := map[*Task]bool{}
		for _, m := range g.Members {
			for _, t := range f.memberTasks(m) {
				own[t] = true
			}
		}
		for _, d := range f.Demands {
			var local []*Task
			for _, t := range d.AllTasks() {
				if own[t] {
					local = append(local, t)
				}
			}
			if len(local) == 0 && !contains(g.Members, d.ID) {
				continue
			}
			ld, lt := Totals(local)
			gd, gt := Totals(d.AllTasks())
			r.Demands = append(r.Demands, GroupPart{ID: d.ID, Title: d.Title, Plan: d.Plan,
				Done: ld, Total: lt, Percent: Percent(ld, lt),
				GlobalDone: gd, GlobalTotal: gt, GlobalPercent: Percent(gd, gt), Frozen: d.Frozen})
		}
		out = append(out, r)
	}
	return out
}

// --- the merge of the groups ---

// mergeGroups brings their side's groups into ours, after the demands — their ids already
// renumbered where both sides made the same: a group both sides created under the same id
// for different work is renumbered on their side, its groups with it. A member one side put
// in and the other did not take out is kept; one a side took out of the base's group goes.
func mergeGroups(base, out, theirs *File) {
	for _, tg := range theirs.Groups {
		og, bg := out.Group(tg.ID), base.Group(tg.ID)
		if og != nil && bg == nil && og.Title != tg.Title {
			n := 0
			for _, g := range out.Groups {
				n = max(n, g.num)
			}
			for _, g := range theirs.Groups {
				n = max(n, g.num)
			}
			renumberGroup(theirs, tg, n+1)
			og = nil
		}
		if og == nil {
			// Ours dropped a group of the base: it stays dropped unless their side changed it.
			if bg != nil && sameGroup(bg, tg) {
				continue
			}
			out.Groups = append(out.Groups, &Group{ID: tg.ID, num: tg.num, Title: tg.Title, Parent: tg.Parent, Release: tg.Release, Members: append([]string(nil), tg.Members...)})
			continue
		}
		var bm []string
		if bg != nil {
			if tg.Title != bg.Title && og.Title == bg.Title {
				og.Title = tg.Title
			}
			if tg.Parent != bg.Parent && og.Parent == bg.Parent {
				og.Parent = tg.Parent
			}
			if tg.Release != bg.Release && og.Release == bg.Release {
				og.Release = tg.Release
			}
			bm = bg.Members
		}
		og.Members = mergeSet(bm, og.Members, tg.Members)
	}
	// Theirs dropped a group of the base that ours did not change: it stays dropped.
	kept := out.Groups[:0]
	for _, og := range out.Groups {
		if bg := base.Group(og.ID); bg != nil && theirs.Group(og.ID) == nil && sameGroup(bg, og) {
			continue
		}
		kept = append(kept, og)
	}
	out.Groups = kept
}

// sameGroup says whether a group is as the base had it.
func sameGroup(a, b *Group) bool {
	return a.Title == b.Title && a.Parent == b.Parent && a.Release == b.Release && strings.Join(a.Members, ",") == strings.Join(b.Members, ",")
}

// mergeSet is the three-way merge of two sides' members over the base's.
func mergeSet(base, ours, theirs []string) []string {
	in := func(s []string, x string) bool { return contains(s, x) }
	var out []string
	for _, x := range append(append([]string(nil), ours...), theirs...) {
		if contains(out, x) {
			continue
		}
		o, t, b := in(ours, x), in(theirs, x), in(base, x)
		if (o && t) || (o && !b) || (t && !b) {
			out = append(out, x)
		}
	}
	sortIDs(out)
	return out
}

// renumberGroup gives a group of one side another number, and points the groups in it there.
func renumberGroup(f *File, g *Group, n int) {
	old := g.ID
	g.num, g.ID = n, groupID(n)
	for _, c := range f.Groups {
		if c.Parent == old {
			c.Parent = g.ID
		}
	}
}

// renameMembers points their side's group members at the codes their demands were given anew.
func renameMembers(f *File, renamed map[string]string) {
	if len(renamed) == 0 {
		return
	}
	for _, g := range f.Groups {
		for i, m := range g.Members {
			d, rest, cut := strings.Cut(m, "-")
			if to, ok := renamed[d]; ok {
				if cut {
					g.Members[i] = to + "-" + rest
				} else {
					g.Members[i] = to
				}
			}
		}
	}
}

// settleGroups makes a merged file whole: a member the merge left with no item goes, a group
// pointing at a group the merge left out goes to the top, and a group the two sides placed
// inside each other leaves the loop.
func settleGroups(f *File) {
	for _, g := range f.Groups {
		var kept []string
		for _, m := range g.Members {
			if f.itemExists(m) {
				kept = append(kept, m)
			}
		}
		g.Members = kept
		if g.Parent != "" && f.Group(g.Parent) == nil {
			g.Parent = ""
		}
	}
	for _, g := range f.Groups {
		seen := map[string]bool{g.ID: true}
		for at := g.Parent; at != ""; {
			if seen[at] {
				g.Parent = ""
				break
			}
			seen[at] = true
			p := f.Group(at)
			if p == nil {
				break
			}
			at = p.Parent
		}
	}
}

func contains(s []string, x string) bool {
	for _, y := range s {
		if y == x {
			return true
		}
	}
	return false
}

func remove(s []string, x string) []string {
	var out []string
	for _, y := range s {
		if y != x {
			out = append(out, y)
		}
	}
	return out
}

// sortIDs orders ids by demand, the demand before its stages and its stages before its tasks,
// each by number.
func sortIDs(ids []string) {
	rank := map[string]int{KindDemand: 0, KindStage: 1, KindTask: 2}
	num := func(id string) int {
		_, n, _ := strings.Cut(id, "-")
		v, _ := strconv.Atoi(strings.TrimLeft(n, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"))
		return v
	}
	sort.SliceStable(ids, func(i, j int) bool {
		a, b := ids[i], ids[j]
		if da, db := demandPart(a), demandPart(b); da != db {
			return da < db
		}
		if ka, kb := rank[Kind(a)], rank[Kind(b)]; ka != kb {
			return ka < kb
		}
		return num(a) < num(b)
	})
}

// --- the tree, anchors.progress/v1 ---

// TreeProtocol names the shape of Tree, for a reader that checks it before using it.
const TreeProtocol = "anchors.progress/v1"

// TreeView is the whole progress as one versioned answer: the project's total and what falls
// in no group, the groups as a tree, the demands with their stages, and the groups each item
// is in.
type TreeView struct {
	Protocol  string       `json:"protocol"`
	Unit      string       `json:"unit"`
	Total     TreeTotal    `json:"total"`
	Ungrouped TreeTotal    `json:"ungrouped"`
	Groups    []*TreeGroup `json:"groups"`
	Demands   []TreeDemand `json:"demands"`
	// In gives each demand, stage and task that falls in a group the groups it is in, in tree
	// order: those it is put in, those its demand or stage is put in, and the groups above them.
	In map[string][]string `json:"in"`
	// Flags lists every flag of the file, as an OpenAPI document lists its tags, each with its
	// progress and the tasks it falls on; Flagged gives each demand, stage and task that carries
	// a flag every flag it carries — its own and those of its stage and demand.
	Flags   []TreeFlag          `json:"flags"`
	Flagged map[string][]string `json:"flagged"`
}

// TreeTotal is a counted progress: frozen demands left out.
type TreeTotal struct {
	Done    float64 `json:"done"`
	Total   float64 `json:"total"`
	Percent string  `json:"percent"`
	Open    int     `json:"open"`
	Doing   int     `json:"doing"`
}

func treeTotal(tasks []*Task) TreeTotal {
	var t TreeTotal
	t.Done, t.Total = Totals(tasks)
	t.Percent = Percent(t.Done, t.Total)
	for _, x := range tasks {
		switch x.State {
		case Todo:
			t.Open++
		case Doing:
			t.Open++
			t.Doing++
		}
	}
	return t
}

// TreeGroup is a group with its progress; the demands its own members fall in, each with the
// stages that hold its part here, local beside global; the tasks put in it directly; its
// members by kind; and the groups it holds — the plans before the subgroups.
type TreeGroup struct {
	ID            string            `json:"id"`
	Title         string            `json:"title"`
	Parent        string            `json:"parent,omitempty"`
	Depth         int               `json:"depth"`
	Done          float64           `json:"done"`
	Total         float64           `json:"total"`
	Percent       string            `json:"percent"`
	Open          int               `json:"open"`
	Doing         int               `json:"doing"`
	Unplanned     float64           `json:"unplanned,omitempty"`
	Spent         float64           `json:"spent,omitempty"`
	SpentEstimate float64           `json:"spent_estimate,omitempty"`
	Demands       []TreeGroupDemand `json:"demands"`
	Tasks         []TreeTask        `json:"tasks"`
	Members       []TreeMember      `json:"members"`
	Groups        []*TreeGroup      `json:"groups"`
}

// TreeGroupDemand is a demand as a group holds it, with its stages that hold work here.
type TreeGroupDemand struct {
	GroupPart
	Stages []GroupPart `json:"stages"`
	// Own is the progress of the demand's tasks of no stage that fall in the group; absent
	// when none does (requested from a project).
	Own *TreeOwn `json:"own,omitempty"`
}

// TreeTask is a task put in a group directly, with where it lives.
type TreeTask struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Weight float64 `json:"weight"`
	Spent  float64 `json:"spent,omitempty"`
	State  State   `json:"state"`
	Demand string  `json:"demand"`
	Stage  string  `json:"stage,omitempty"`
}

// TreeMember is a member of a group: its id, and whether it is a demand, a stage or a task.
type TreeMember struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// TreeDemand is a demand's summary row, the groups it is in, and its stages.
type TreeDemand struct {
	Row
	In     []string    `json:"groups"`
	Flags  []string    `json:"flags"`
	Stages []TreeStage `json:"stages"`
	// Own is the progress of the tasks the demand holds outside its stages; absent when it holds none.
	Own *TreeOwn `json:"own,omitempty"`
}

// TreeOwn is the progress of a demand's tasks of no stage: with its stages, it makes the
// demand's row (requested from a project).
type TreeOwn struct {
	Done      float64 `json:"done"`
	Total     float64 `json:"total"`
	Percent   string  `json:"percent"`
	Open      int     `json:"open"`
	Doing     int     `json:"doing"`
	Unplanned float64 `json:"unplanned,omitempty"`
}

// ownOf is the progress of a demand's tasks of no stage, or nil when it holds none.
func ownOf(d *Demand) *TreeOwn {
	if d == nil || len(d.Tasks) == 0 {
		return nil
	}
	r := summaryRow(d.Tasks)
	return &TreeOwn{Done: r.Done, Total: r.Total, Percent: r.Percent, Open: r.Open, Doing: r.Doing, Unplanned: r.Unplanned}
}

// TreeStage is a stage's summary row and the groups it is in.
type TreeStage struct {
	Row
	In    []string `json:"groups"`
	Flags []string `json:"flags"`
}

// Tree is the whole progress as anchors.progress/v1.
func Tree(f *File) TreeView {
	v := TreeView{Protocol: TreeProtocol, Unit: f.Unit, Groups: []*TreeGroup{}, Demands: []TreeDemand{}, In: map[string][]string{}, Flagged: map[string][]string{}}
	v.Flags = treeFlags(f)
	flagged := f.FlagsOf()
	for id, fs := range flagged {
		v.Flagged[id] = fs
	}
	flagsOf := func(id string) []string {
		if flagged[id] == nil {
			return []string{}
		}
		return flagged[id]
	}
	counted := f.CountedTasks()
	v.Total = treeTotal(counted)
	in := f.itemGroups()
	var loose []*Task
	for _, t := range counted {
		if len(in[t.ID]) == 0 {
			loose = append(loose, t)
		}
	}
	v.Ungrouped = treeTotal(loose)
	for id, gs := range in {
		v.In[id] = gs
	}
	byID := map[string]*TreeGroup{}
	for _, r := range GroupView(f, "") {
		g := &TreeGroup{ID: r.ID, Title: r.Title, Parent: r.Parent, Depth: r.Depth, Done: r.Done, Total: r.Total, Percent: r.Percent,
			Open: r.Open, Doing: r.Doing, Unplanned: r.Unplanned, Spent: r.Spent, SpentEstimate: r.SpentEstimate, Demands: []TreeGroupDemand{}, Tasks: []TreeTask{}, Members: []TreeMember{}, Groups: []*TreeGroup{}}
		own := map[*Task]bool{}
		for _, m := range f.Group(r.ID).Members {
			kind := f.kindOf(m)
			g.Members = append(g.Members, TreeMember{m, kind})
			for _, t := range f.memberTasks(m) {
				own[t] = true
			}
			if kind == "task" {
				if t := f.Task(m); t != nil {
					d, st := f.placeOf(t)
					g.Tasks = append(g.Tasks, TreeTask{ID: t.ID, Title: t.Title, Weight: t.Weight, Spent: t.Spent, State: t.State, Demand: d, Stage: st})
				}
			}
		}
		for _, part := range r.Demands {
			gd := TreeGroupDemand{GroupPart: part, Stages: []GroupPart{}}
			if d := f.Demand(part.ID); d != nil {
				var loose []*Task
				for _, t := range d.Tasks {
					if own[t] {
						loose = append(loose, t)
					}
				}
				gd.Own = ownOf(&Demand{Tasks: loose})
				for _, st := range d.Stages {
					var local []*Task
					for _, t := range st.Tasks {
						if own[t] {
							local = append(local, t)
						}
					}
					if len(local) == 0 {
						continue
					}
					ld, lt := Totals(local)
					sd, stt := Totals(st.Tasks)
					gd.Stages = append(gd.Stages, GroupPart{ID: st.ID, Title: st.Title, Done: ld, Total: lt, Percent: Percent(ld, lt),
						GlobalDone: sd, GlobalTotal: stt, GlobalPercent: Percent(sd, stt), Frozen: d.Frozen})
				}
			}
			g.Demands = append(g.Demands, gd)
		}
		byID[r.ID] = g
		if p := byID[r.Parent]; r.Parent != "" && p != nil {
			p.Groups = append(p.Groups, g)
		} else {
			v.Groups = append(v.Groups, g)
		}
	}
	groupsOf := func(id string) []string {
		if in[id] == nil {
			return []string{}
		}
		return in[id]
	}
	var cur *TreeDemand
	for _, r := range Summary(f) {
		if !r.Stage {
			v.Demands = append(v.Demands, TreeDemand{Row: r, In: groupsOf(r.ID), Flags: flagsOf(r.ID), Stages: []TreeStage{}, Own: ownOf(f.Demand(r.ID))})
			cur = &v.Demands[len(v.Demands)-1]
			continue
		}
		if cur != nil {
			cur.Stages = append(cur.Stages, TreeStage{Row: r, In: groupsOf(r.ID), Flags: flagsOf(r.ID)})
		}
	}
	return v
}

// GroupsOf gives each demand, stage and task that falls in a group every group it is in, in
// tree order (see itemGroups), for the views that filter by group: the roadmap, the board.
func (f *File) GroupsOf() map[string][]string { return f.itemGroups() }

// itemGroups gives each demand, stage and task the groups it is in, in tree order: a member's
// own groups, the groups of the demand or stage that holds it, and every group above those.
func (f *File) itemGroups() map[string][]string {
	direct := map[string]map[string]bool{}
	mark := func(id, g string) {
		if direct[id] == nil {
			direct[id] = map[string]bool{}
		}
		for x := f.Group(g); x != nil; x = f.Group(x.Parent) {
			direct[id][x.ID] = true
			if x.Parent == "" {
				break
			}
		}
	}
	for _, g := range f.Groups {
		for _, m := range g.Members {
			mark(m, g.ID)
		}
	}
	order := f.groupTree()
	out := map[string][]string{}
	put := func(id string, from ...string) {
		set := map[string]bool{}
		for _, s := range from {
			for g := range direct[s] {
				set[g] = true
			}
		}
		for _, g := range order {
			if set[g.ID] {
				out[id] = append(out[id], g.ID)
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

// placeOf is the demand and, when it has one, the stage that hold a task.
func (f *File) placeOf(t *Task) (string, string) {
	for _, d := range f.Demands {
		for _, x := range d.Tasks {
			if x == t {
				return d.ID, ""
			}
		}
		for _, st := range d.Stages {
			for _, x := range st.Tasks {
				if x == t {
					return d.ID, st.ID
				}
			}
		}
	}
	return "", ""
}

// kindOf says what an item of the file is: a demand, a stage or a task.
func (f *File) kindOf(id string) string {
	if f.Demand(id) != nil {
		return "demand"
	}
	for _, d := range f.Demands {
		for _, s := range d.Stages {
			if s.ID == id {
				return "stage"
			}
		}
	}
	return "task"
}
