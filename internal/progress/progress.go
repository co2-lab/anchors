// @anchors
//   code: PRINP
//   ref: DMLDD

// Package progress keeps the project's progress file, anchors.progress.md: its demands, their
// optional stages and their weighted tasks, in a delimited format that only Anchors writes.
package progress

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// FileName is the progress file, at the project's root — the name the scan keeps out of the
// map (scan.ProgressFile).
const FileName = scan.ProgressFile

// DefaultUnit names the weight when the project names none.
const DefaultUnit = "points"

// headerLine opens the file and says who writes it.
const headerLine = "<!-- anchors:progress v2 — written by `anchors progress`; never edit by hand -->"

// State is where a task stands, written as the mark inside its box.
type State string

const (
	Todo      State = " "
	Doing     State = "~"
	Done      State = "x"
	Cancelled State = "-"
)

// Task is one piece of work, with its weight — an estimate of its effort.
type Task struct {
	ID  string `json:"id"`
	num int    // its number in the demand
	// elsewhere is a start read from another worktree of the repository: shown, never written
	// into this copy's marks — the worktree that started it keeps it, and drops it when done.
	elsewhere bool
	Title     string  `json:"title"`
	Weight    float64 `json:"weight"`
	Estimate  bool    `json:"estimate,omitempty"` // a weight nobody estimated yet (a migrated task)
	// Unplanned is work the plan did not list, done for it: kept where it arose, marked so it
	// is seen.
	Unplanned bool   `json:"unplanned,omitempty"`
	State     State  `json:"state"`
	At        string `json:"at,omitempty"`     // when it was started or done
	By        string `json:"by,omitempty"`     // who started or did it
	Reason    string `json:"reason,omitempty"` // why it was cancelled
	// Spent is the effort a done task took, in the file's unit, beside its weight — the
	// estimate. Zero: not recorded.
	Spent float64 `json:"spent,omitempty"`
	// Tally — of a task that counts many items instead of being one (see Tally).
	Tally *Tally `json:"tally,omitempty"`
}

// Stage is an optional step of a demand, holding some of its tasks.
type Stage struct {
	ID  string `json:"id"`
	num int    // its number in the demand
	// phase says the stage is a phase of its plan: written in v1, its title keeps the phase
	// code at its head, by which the next read places it.
	phase bool
	Title string  `json:"title"`
	Tasks []*Task `json:"tasks"`
}

// Demand is a piece of work the project tracks — a plan in development, or any other.
type Demand struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Plan   string   `json:"plan,omitempty"`
	Tasks  []*Task  `json:"tasks"` // the tasks of no stage
	Stages []*Stage `json:"stages"`
	// Frozen is the freeze that covers the demand's plan — its header's mark, or a frozen
	// folder of anchors.yaml —, read when the file is loaded and never written into it: a
	// frozen plan's work leaves the counted totals (FRUNF-D10).
	Frozen string `json:"frozen,omitempty"`
}

// File is the whole progress file.
type File struct {
	Unit    string    `json:"unit"`
	Groups  []*Group  `json:"groups,omitempty"`
	Flags   []*Flag   `json:"flags,omitempty"`
	Demands []*Demand `json:"demands"`

	root     string               // the project it was loaded from; empty when parsed alone
	taken    map[string]bool      // the codes the project's files hold, read when a code is generated
	legacy   bool                 // read in format v1, not converted yet
	keepV1   bool                 // converted when read, written back in v1 until Convert
	renamed  map[string]string    // the conversion's old → new, when it was converted
	v1Titles map[*Stage][2]string // a stage's title as read, and as the conversion left it
}

// ErrEdited is the error of a progress file whose content does not match its sum: it was
// changed by hand, and Anchors does not write over what it cannot read as its own.
var ErrEdited = errors.New(FileName + " was changed outside `anchors progress` (its sum does not match its content)")

// editedError is ErrEdited with the way out for this project: restore it from the last commit
// that holds it, or, in a project where no commit does, rebuild it through the commands —
// the error told a project with no commit yet to restore it from git (reported from a
// project). Both name the usual cause, a formatter that rewrote the file.
func editedError(root string) error {
	if _, ok := gitmeta.LastCommitDate(root, FileName); ok {
		return fmt.Errorf("%w\n%s", ErrEdited, i18n.T("progress.edited_restore", FileName))
	}
	return fmt.Errorf("%w\n%s", ErrEdited, i18n.T("progress.edited_rebuild", FileName))
}

var (
	sumRE    = regexp.MustCompile(`^<!-- anchors:progress sum=([0-9a-f]{12}) -->$`)
	totalRE  = regexp.MustCompile(`^# Progress — (?:\d+%|—) \([0-9.]+/[0-9.]+ (.+?)(?: · [0-9.]+ frozen)?\)$`)
	demandRE = regexp.MustCompile(`^## (` + idCode + `) — (.+?)(?: \(plan: ([^)]+)\))? — (?:\d+%|—) \([0-9.]+/[0-9.]+\)$`)
	stageRE  = regexp.MustCompile(`^### (` + idCode + `)-` + config.PhaseLetter + `(\d{2,}) — (.+) — (?:\d+%|—) \([0-9.]+/[0-9.]+\)$`)
	taskRE   = regexp.MustCompile(`^- \[([ ~x-])\] (` + idCode + `)-` + config.TaskLetter + `(\d{2,}) — (.+)$`)
	doingRE  = regexp.MustCompile(`^doing since (\d{4}-\d{2}-\d{2}(?: \d{2}:\d{2})?) by (\S+)$`)
	doneRE   = regexp.MustCompile(`^done (\S+) by (\S+)(?: · spent ([0-9.]+))?$`)
)

// sumOf is the sum the file carries of its content: of its text, less blank lines and the
// spaces that end a line. A markdown formatter that spaced the file out (a blank line after
// each heading) broke the sum, and in a project with no commit yet there was nothing to
// restore it from (reported from a project). A change to a demand, a stage or a task is a
// change to a line's text, and still breaks it.
func sumOf(content string) string {
	var b strings.Builder
	for _, l := range strings.Split(content, "\n") {
		if l = strings.TrimRight(l, " \t"); l != "" {
			b.WriteString(l)
			b.WriteByte('\n')
		}
	}
	return rawSumOf(b.String())
}

// rawSumOf is the sum of the text as it is: the one files written before 0.2.139 carry.
func rawSumOf(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])[:12]
}

// Parse reads a progress file. Its content must match its sum (ErrEdited otherwise), and
// every line must be one Anchors writes.
func Parse(text string) (*File, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	body := strings.TrimRight(text, "\n")
	cut := strings.LastIndex(body, "\n")
	if cut < 0 {
		return nil, fmt.Errorf("%s: no sum line", FileName)
	}
	m := sumRE.FindStringSubmatch(body[cut+1:])
	if m == nil {
		return nil, ErrEdited
	}
	content := body[:cut+1]
	if sumOf(content) != m[1] && rawSumOf(content) != m[1] {
		return nil, ErrEdited
	}
	f := &File{Unit: DefaultUnit}
	var d *Demand
	var st *Stage
	inGroups, inFlags := false, false
	var stack []string
	for i, line := range strings.Split(strings.TrimRight(content, "\n"), "\n") {
		n := i + 1
		line = strings.TrimRight(line, " \t")
		switch {
		case line == "" || (n == 1 && line == headerLine):
		case n == 1 && line == headerLineV1:
			f.legacy = true
		case totalRE.MatchString(line):
			f.Unit = totalRE.FindStringSubmatch(line)[1]
		case line == groupsHeading && d == nil && !inGroups:
			inGroups = true
		case line == flagsHeading && d == nil && !inFlags:
			inFlags = true
		case inFlags && d == nil && flagRE.MatchString(line):
			f.Flags = append(f.Flags, parseFlag(line))
		case inGroups && !inFlags && d == nil && groupRE.MatchString(line):
			g, next, err := parseGroup(line, stack)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", FileName, n, err)
			}
			stack = next
			f.Groups = append(f.Groups, g)
		case !f.legacy && demandRE.MatchString(line):
			m := demandRE.FindStringSubmatch(line)
			d = &Demand{ID: m[1], Title: m[2], Plan: m[3]}
			st = nil
			f.Demands = append(f.Demands, d)
		case f.legacy && v1DemandRE.MatchString(line):
			m := v1DemandRE.FindStringSubmatch(line)
			num, _ := strconv.Atoi(m[1])
			d = &Demand{ID: fmt.Sprintf("D%02d", num), Title: m[2], Plan: m[3]}
			st = nil
			f.Demands = append(f.Demands, d)
		case !f.legacy && stageRE.MatchString(line):
			m := stageRE.FindStringSubmatch(line)
			sn, _ := strconv.Atoi(m[2])
			if d == nil || d.ID != m[1] {
				return nil, fmt.Errorf("%s:%d: stage %s outside its demand", FileName, n, m[0])
			}
			st = &Stage{ID: stageID(m[1], sn), num: sn, Title: m[3]}
			d.Stages = append(d.Stages, st)
		case f.legacy && v1StageRE.MatchString(line):
			m := v1StageRE.FindStringSubmatch(line)
			dn, _ := strconv.Atoi(m[1])
			sn, _ := strconv.Atoi(m[2])
			if d == nil || d.ID != fmt.Sprintf("D%02d", dn) {
				return nil, fmt.Errorf("%s:%d: stage %s outside its demand", FileName, n, m[0])
			}
			st = &Stage{ID: fmt.Sprintf("D%02d.S%d", dn, sn), num: sn, Title: m[3]}
			d.Stages = append(d.Stages, st)
		case (!f.legacy && taskRE.MatchString(line)) || (f.legacy && v1TaskRE.MatchString(line)):
			t, dn, err := parseTask(line, f.legacy)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", FileName, n, err)
			}
			if d == nil || d.ID != dn {
				return nil, fmt.Errorf("%s:%d: task %s outside its demand", FileName, n, t.ID)
			}
			if st != nil {
				st.Tasks = append(st.Tasks, t)
			} else {
				d.Tasks = append(d.Tasks, t)
			}
		default:
			return nil, fmt.Errorf("%s:%d: a line Anchors does not write: %q", FileName, n, line)
		}
	}
	if err := checkGroups(f); err != nil {
		return nil, err
	}
	if err := checkFlags(f); err != nil {
		return nil, err
	}
	return f, nil
}

// parseTask reads a task's line, and gives the demand its id names.
func parseTask(line string, legacy bool) (*Task, string, error) {
	re := taskRE
	if legacy {
		re = v1TaskRE
	}
	m := re.FindStringSubmatch(line)
	dn := m[2]
	tn, _ := strconv.Atoi(m[3])
	id := taskID(dn, tn)
	if legacy {
		id = fmt.Sprintf("%s.T%d", dn, tn)
	}
	parts := strings.Split(m[4], " · ")
	if len(parts) < 2 {
		return nil, "", fmt.Errorf("task %s has no weight", id)
	}
	t := &Task{ID: id, num: tn, Title: parts[0], State: State(m[1])}
	if parseTally(t, strings.Join(parts[1:], " · ")) {
		return t, dn, nil
	}
	w := parts[1]
	// The weight's marks, in parentheses: `2 (estimate)`, `2 (unplanned)`, `2 (estimate, unplanned)`.
	if i := strings.Index(w, " ("); i >= 0 && strings.HasSuffix(w, ")") {
		for _, mark := range strings.Split(w[i+2:len(w)-1], ", ") {
			switch mark {
			case "estimate":
				t.Estimate = true
			case "unplanned":
				t.Unplanned = true
			default:
				return nil, "", fmt.Errorf("task %s: the weight's mark %q is neither estimate nor unplanned", t.ID, mark)
			}
		}
		w = w[:i]
	}
	weight, err := strconv.ParseFloat(w, 64)
	if err != nil || weight <= 0 {
		return nil, "", fmt.Errorf("task %s: weight %q is not a positive number", t.ID, w)
	}
	t.Weight = weight
	if len(parts) > 2 {
		rest := strings.Join(parts[2:], " · ")
		switch {
		case t.State == Doing && doingRE.MatchString(rest):
			mm := doingRE.FindStringSubmatch(rest)
			t.At, t.By = mm[1], mm[2]
		case t.State == Done && doneRE.MatchString(rest):
			mm := doneRE.FindStringSubmatch(rest)
			t.At, t.By = mm[1], mm[2]
			if mm[3] != "" {
				sp, err := strconv.ParseFloat(mm[3], 64)
				if err != nil || sp <= 0 {
					return nil, "", fmt.Errorf("task %s: spent %q is not a positive number", t.ID, mm[3])
				}
				t.Spent = sp
			}
		case t.State == Cancelled && strings.HasPrefix(rest, "cancelled: "):
			t.Reason = strings.TrimPrefix(rest, "cancelled: ")
		default:
			return nil, "", fmt.Errorf("task %s: %q does not match its state", t.ID, rest)
		}
	}
	return t, dn, nil
}

func weightText(w float64) string { return strconv.FormatFloat(w, 'f', -1, 64) }

// Totals are the done weight and the weight that counts — every task not cancelled.
func Totals(tasks []*Task) (done, total float64) {
	for _, t := range tasks {
		if t.Tally != nil {
			d, w := tallyWeights(t)
			done, total = done+d, total+w
			continue
		}
		if t.State == Cancelled {
			continue
		}
		total += t.Weight
		if t.State == Done {
			done += t.Weight
		}
	}
	return done, total
}

// summaryRow counts tasks as a summary row does: their progress, the open and in-progress
// tasks, the estimates, the unplanned weight and the effort spent. A judgments line weighs in
// the progress only.
func summaryRow(tasks []*Task) Row {
	done, total := Totals(tasks)
	r := Row{Done: done, Total: total, Percent: Percent(done, total)}
	r.Spent, r.SpentEstimate = SpentTotals(tasks)
	for _, t := range planned(tasks) {
		switch t.State {
		case Todo:
			r.Open++
		case Doing:
			r.Open++
			r.Doing++
		}
		if t.Estimate && t.State != Cancelled {
			r.Estimate++
		}
		if t.Unplanned && t.State != Cancelled {
			r.Unplanned += t.Weight
		}
	}
	return r
}

// AllTasks are a demand's tasks, its stages' included.
func (d *Demand) AllTasks() []*Task {
	out := append([]*Task{}, d.Tasks...)
	for _, s := range d.Stages {
		out = append(out, s.Tasks...)
	}
	return out
}

// AllTasks are every task of the file.
func (f *File) AllTasks() []*Task {
	var out []*Task
	for _, d := range f.Demands {
		out = append(out, d.AllTasks()...)
	}
	return out
}

// Percent is the done share of the total, rounded down; "—" when nothing counts.
func Percent(done, total float64) string {
	if total == 0 {
		return "—"
	}
	return fmt.Sprintf("%d%%", int(math.Floor(done*100/total+1e-9)))
}

// totalLine is the file's total: the counted tasks' (CountedTasks), as every view counts, and
// the weight a freeze leaves out beside it, when there is any.
func totalLine(f *File, unit string) string {
	done, total := Totals(f.CountedTasks())
	_, all := Totals(f.AllTasks())
	frozen := ""
	if all-total > 1e-9 {
		frozen = " · " + weightText(all-total) + " frozen"
	}
	return "# Progress — " + ratio(done, total) + " " + unit + frozen + ")\n"
}

func ratio(done, total float64) string {
	return Percent(done, total) + " (" + weightText(done) + "/" + weightText(total)
}

// Render writes the file: the percentages computed from the weights, and the sum of the
// content on the last line.
func Render(f *File) string {
	if f.keepV1 {
		return renderV1(f)
	}
	unit := f.Unit
	if unit == "" {
		unit = DefaultUnit
	}
	var b strings.Builder
	b.WriteString(headerLine + "\n")
	b.WriteString(totalLine(f, unit))
	renderGroups(&b, f)
	renderFlags(&b, f)
	for _, d := range f.Demands {
		b.WriteString("\n")
		dd, dt := Totals(d.AllTasks())
		plan := ""
		if d.Plan != "" {
			plan = " (plan: " + d.Plan + ")"
		}
		b.WriteString("## " + d.ID + " — " + d.Title + plan + " — " + ratio(dd, dt) + ")\n")
		for _, t := range d.Tasks {
			b.WriteString(taskLine(t) + "\n")
		}
		for _, s := range d.Stages {
			sd, stt := Totals(s.Tasks)
			b.WriteString("### " + s.ID + " — " + s.Title + " — " + ratio(sd, stt) + ")\n")
			for _, t := range s.Tasks {
				b.WriteString(taskLine(t) + "\n")
			}
		}
	}
	b.WriteString("\n")
	content := b.String()
	return content + "<!-- anchors:progress sum=" + sumOf(content) + " -->\n"
}

func taskLine(t *Task) string {
	if t.Tally != nil {
		return "- [" + string(t.State) + "] " + t.ID + " — " + t.Title + " · " + tallyLine(t)
	}
	line := "- [" + string(t.State) + "] " + t.ID + " — " + t.Title + " · " + weightText(t.Weight)
	var marks []string
	if t.Estimate {
		marks = append(marks, "estimate")
	}
	if t.Unplanned {
		marks = append(marks, "unplanned")
	}
	if len(marks) > 0 {
		line += " (" + strings.Join(marks, ", ") + ")"
	}
	switch t.State {
	case Doing:
		line += " · doing since " + t.At + " by " + t.By
	case Done:
		line += " · done " + t.At + " by " + t.By
		if t.Spent > 0 {
			line += " · spent " + weightText(t.Spent)
		}
	case Cancelled:
		line += " · cancelled: " + t.Reason
	}
	return line
}

// --- reading and writing it, one writer at a time ---

// Path is the progress file of a project.
func Path(root string) string { return filepath.Join(root, FileName) }

// Load reads the project's progress file; an absent one is an empty file.
func Load(root string) (*File, error) {
	b, err := os.ReadFile(Path(root))
	if errors.Is(err, os.ErrNotExist) {
		return &File{Unit: DefaultUnit}, nil
	}
	if err != nil {
		return nil, err
	}
	f, err := Parse(string(b))
	if errors.Is(err, ErrEdited) {
		return nil, editedError(root)
	}
	if err != nil {
		return nil, err
	}
	f.root = root
	f.Upgrade(root)
	markFrozen(root, f)
	syncPhases(root, f)
	applyDoing(root, f)
	return f, nil
}

// DoingFile keeps, on this machine, the tasks in progress: who holds each and since when. The
// versioned file changes only when a task is done or changes otherwise — a start rewrote it
// every time an agent took a task, a change in git for each step of the work (reported from a
// project). Another clone learns a task is under way when its work is delivered.
const DoingFile = ".anchors/progress-doing.json"

type doingMark struct {
	By string `json:"by"`
	At string `json:"at"`
}

// applyDoing lays the tasks in progress over the file's open tasks: the marks kept in this
// copy, then those of the repository's other worktrees on this machine — an agent starts work
// in its own worktree, and the board of another copy sees it under way (reported from a
// project). A mark whose task is no longer open is stale and ignored; the next write drops it.
func applyDoing(root string, f *File) {
	apply := func(dir string, elsewhere bool) {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(DoingFile)))
		if err != nil {
			return
		}
		var marks map[string]doingMark
		if json.Unmarshal(b, &marks) != nil {
			return
		}
		for _, d := range f.Demands {
			for _, t := range d.AllTasks() {
				if m, ok := marks[t.ID]; ok && t.State == Todo {
					t.State, t.By, t.At, t.elsewhere = Doing, m.By, m.At, elsewhere
				}
			}
		}
	}
	apply(root, false)
	for _, dir := range otherWorktrees(root) {
		apply(dir, true)
	}
}

// otherWorktrees are the same project's folder in the repository's other worktrees on this
// machine, read from git's own files — no git process for each load. A folder that is no git
// repository has none.
func otherWorktrees(root string) []string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil
	}
	top := abs
	for {
		if _, err := os.Stat(filepath.Join(top, ".git")); err == nil {
			break
		}
		up := filepath.Dir(top)
		if up == top {
			return nil
		}
		top = up
	}
	rel, _ := filepath.Rel(top, abs)
	common := filepath.Join(top, ".git")
	if st, err := os.Stat(common); err == nil && !st.IsDir() {
		b, err := os.ReadFile(common)
		if err != nil {
			return nil
		}
		gitdir := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(b)), "gitdir:"))
		if !filepath.IsAbs(gitdir) {
			gitdir = filepath.Join(top, gitdir)
		}
		common = gitdir
		if c, err := os.ReadFile(filepath.Join(gitdir, "commondir")); err == nil {
			cd := strings.TrimSpace(string(c))
			if !filepath.IsAbs(cd) {
				cd = filepath.Join(gitdir, cd)
			}
			common = cd
		}
	}
	var tops []string
	if filepath.Base(common) == ".git" {
		tops = append(tops, filepath.Dir(common))
	}
	entries, _ := os.ReadDir(filepath.Join(common, "worktrees"))
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(common, "worktrees", e.Name(), "gitdir"))
		if err != nil {
			continue
		}
		tops = append(tops, filepath.Dir(strings.TrimSpace(string(b))))
	}
	same := func(a, b string) bool {
		ra, err1 := filepath.EvalSymlinks(a)
		rb, err2 := filepath.EvalSymlinks(b)
		if err1 != nil || err2 != nil {
			return filepath.Clean(a) == filepath.Clean(b)
		}
		return ra == rb
	}
	var out []string
	for _, t := range tops {
		if same(t, top) {
			continue
		}
		out = append(out, filepath.Join(t, rel))
	}
	return out
}

// splitDoing takes the tasks in progress out of the file, as open, and gives them to keep on
// this machine.
func splitDoing(f *File) map[string]doingMark {
	marks := map[string]doingMark{}
	for _, d := range f.Demands {
		for _, t := range d.AllTasks() {
			if t.State == Doing {
				if !t.elsewhere {
					marks[t.ID] = doingMark{By: t.By, At: t.At}
				}
				t.State, t.By, t.At, t.elsewhere = Todo, "", "", false
			}
		}
	}
	return marks
}

// MarkFrozen reads the freezes of the repository at root into a file parsed alone — as a merge
// does —, so its total counts what Load would.
func MarkFrozen(root string, f *File) { markFrozen(root, f) }

// markFrozen reads, for each demand with a plan, the freeze that covers the plan: a folder of
// anchors.yaml, or the plan's own header. A plan that cannot be read is not frozen.
func markFrozen(root string, f *File) {
	var cfg *config.Config
	loaded := false
	for _, d := range f.Demands {
		if d.Plan == "" {
			continue
		}
		if !loaded {
			cfg, _ = config.Load(filepath.Join(root, config.DefaultFile))
			loaded = true
		}
		if v := cfg.FrozenPathOf(d.Plan); v != "" {
			d.Frozen = v
			continue
		}
		if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Plan))); err == nil {
			d.Frozen = scan.FrozenOf(b, cfg.CommentsFor(d.Plan))
		}
	}
}

// CountedTasks are the tasks that count toward the progress: those of every demand whose plan
// no freeze covers.
func (f *File) CountedTasks() []*Task {
	var out []*Task
	for _, d := range f.Demands {
		if d.Frozen == "" {
			out = append(out, d.AllTasks()...)
		}
	}
	return out
}

// Update changes the progress file under its lock: it reads the file as it is on disk now,
// applies the change, and writes it whole and atomically — so two agents changing it at
// once lose nothing of each other's. The unit is the project's.
func Update(root, unit string, change func(*File) error) error {
	return update(root, unit, false, change)
}

// Convert writes a file of format v1 with the codes, and records old → new for each demand
// and stage in anchors.renames.yaml: the conversion `anchors migrate` makes, and only it. Until
// then the other commands write the file back in v1.
func Convert(root, unit string) error {
	return update(root, unit, true, func(*File) error { return nil })
}

func update(root, unit string, convert bool, change func(*File) error) error {
	if err := os.MkdirAll(filepath.Join(root, ".anchors"), 0o755); err != nil {
		return err
	}
	unlock, err := mapx.LockNamed(filepath.Join(root, ".anchors", "progress"), "the progress file")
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
	if unit != "" {
		f.Unit = unit
	}
	recorded := convert && f.keepV1
	if convert {
		f.keepV1 = false
	}
	marks := splitDoing(f)
	if err := writeAtomic(filepath.Join(root, filepath.FromSlash(DoingFile)), marshalDoing(marks)); err != nil {
		return err
	}
	// The file is written only when its text changed: a start or a take changes the marks
	// kept on this machine alone.
	text := Render(f)
	if old, err := os.ReadFile(Path(root)); err != nil || string(old) != text {
		if err := writeAtomic(Path(root), []byte(text)); err != nil {
			return err
		}
	}
	// The conversion records the way from the old ids to the new.
	if !recorded {
		return nil
	}
	return recordRenames(root, f.renamed)
}

// --- the changes ---

// checkText refuses a title or a reason the format could not read back.
func checkText(what, s string) error {
	switch {
	case strings.TrimSpace(s) == "":
		return fmt.Errorf("the %s is empty", what)
	case strings.ContainsAny(s, "\n\r"):
		return fmt.Errorf("the %s spans lines", what)
	case strings.Contains(s, " · "):
		return fmt.Errorf("the %s holds ` · `, the format's separator", what)
	}
	return nil
}

// AddDemand adds a demand, optionally tied to a plan, and gives its id: a code generated
// from its title, free in the file and in the project.
func (f *File) AddDemand(title, plan string) (string, error) {
	return f.addDemand("", title, plan)
}

// addDemand adds a demand under the code wanted (its plan's) when it is free, else under one
// generated from its title.
func (f *File) addDemand(want, title, plan string) (string, error) {
	if err := checkText("title", title); err != nil {
		return "", err
	}
	if strings.ContainsAny(plan, "()") {
		return "", fmt.Errorf("the plan path holds a parenthesis")
	}
	if f.taken == nil && f.root != "" {
		f.taken = projectCodes(f.root)
	}
	d := &Demand{ID: f.newDemandCode(want, title), Title: strings.TrimSpace(title), Plan: plan}
	f.Demands = append(f.Demands, d)
	return d.ID, nil
}

// Demand is the demand of that id, or nil.
func (f *File) Demand(id string) *Demand {
	for _, d := range f.Demands {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// AddStage adds a stage to a demand, and gives its id.
func (f *File) AddStage(demand, title string) (string, error) {
	d := f.Demand(demand)
	if d == nil {
		return "", fmt.Errorf("no demand %s", demand)
	}
	if err := checkText("title", title); err != nil {
		return "", err
	}
	n := 0
	for _, s := range d.Stages {
		n = max(n, s.num)
	}
	s := &Stage{ID: stageID(d.ID, n+1), num: n + 1, Title: strings.TrimSpace(title)}
	d.Stages = append(d.Stages, s)
	return s.ID, nil
}

// AddTask adds a task to a demand or to one of its stages, with its weight, and gives its id.
func (f *File) AddTask(parent, title string, weight float64, estimate bool) (string, error) {
	if err := checkText("title", title); err != nil {
		return "", err
	}
	if weight <= 0 {
		return "", fmt.Errorf("a task needs a positive weight, even a rough estimate")
	}
	demand := demandPart(parent)
	d := f.Demand(demand)
	if d == nil {
		return "", fmt.Errorf("no demand %s", demand)
	}
	n := 0
	for _, t := range d.AllTasks() {
		n = max(n, t.num)
	}
	t := &Task{ID: taskID(d.ID, n+1), num: n + 1, Title: strings.TrimSpace(title), Weight: weight, Estimate: estimate, State: Todo}
	if parent == demand {
		d.Tasks = append(d.Tasks, t)
		return t.ID, nil
	}
	for _, s := range d.Stages {
		if s.ID == parent {
			s.Tasks = append(s.Tasks, t)
			return t.ID, nil
		}
	}
	return "", fmt.Errorf("no stage %s", parent)
}

// Task is the task of that id, or nil.
func (f *File) Task(id string) *Task {
	for _, t := range f.AllTasks() {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (f *File) task(id string) (*Task, error) {
	if t := f.Task(id); t != nil {
		if t.Tally != nil {
			return nil, fmt.Errorf("%s counts the %ss of its demand: its state and weight follow the count, which `anchors check` and `anchors judge` keep — answer the items, not the line", id, t.Tally.Kind)
		}
		return t, nil
	}
	return nil, fmt.Errorf("no task %s", id)
}

// StartedAt is the form of the moment a task is started: the date and the minute, so the
// monitor can tell how long a held task has gone without activity.
const StartedAt = "2006-01-02 15:04"

// Since is when a task in progress was started, in local time: a file written before the
// minute was recorded holds only the date, which counts from the start of that day.
func (t *Task) Since() (time.Time, bool) {
	if at, err := time.ParseInLocation(StartedAt, t.At, time.Local); err == nil {
		return at, true
	}
	at, err := time.ParseInLocation("2006-01-02", t.At, time.Local)
	return at, err == nil
}

// Start marks a task in progress, held by who, kept in this copy's marks. A task another agent
// holds — in this copy or another worktree — is refused unless take.
func (f *File) Start(id, who, date string, take bool) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	switch {
	case t.State == Done || t.State == Cancelled:
		return fmt.Errorf("%s is %s — reopen it first", id, stateName(t.State))
	case t.State == Doing && t.By != who && !take:
		return fmt.Errorf("%s is held by %s since %s — take it over with --take", id, t.By, t.At)
	}
	t.State, t.By, t.At, t.Reason, t.elsewhere = Doing, who, date, "", false
	return nil
}

// Done marks a task done by who; spent, when positive, is the effort it took, in the file's unit.
func (f *File) Done(id, who, date string, spent float64) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	if t.State == Cancelled {
		return fmt.Errorf("%s is cancelled — reopen it first", id)
	}
	if spent < 0 {
		return fmt.Errorf("the effort spent must be positive")
	}
	t.State, t.By, t.At, t.Reason, t.Spent = Done, who, date, "", spent
	return nil
}

// SetSpent records, or corrects, the effort a done task took, in the file's unit.
func (f *File) SetSpent(id string, spent float64) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	if t.State != Done {
		return fmt.Errorf("%s is not done — the effort spent is recorded when it is: `anchors progress done %s --spent <n>`", id, id)
	}
	if spent <= 0 {
		return fmt.Errorf("the effort spent must be positive")
	}
	t.Spent = spent
	return nil
}

// SpentTotals are the effort spent on the done tasks and the weight those tasks were
// estimated at, over the tasks whose effort was recorded.
func SpentTotals(tasks []*Task) (spent, estimated float64) {
	for _, t := range tasks {
		if t.State == Done && t.Spent > 0 {
			spent += t.Spent
			estimated += t.Weight
		}
	}
	return spent, estimated
}

// Reopen puts a task back to do.
func (f *File) Reopen(id string) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	t.State, t.By, t.At, t.Reason, t.Spent = Todo, "", "", "", 0
	return nil
}

// Cancel takes a task out of the count, with the reason. Done work is never deleted.
func (f *File) Cancel(id, reason string) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	if err := checkText("reason", reason); err != nil {
		return err
	}
	t.State, t.By, t.At, t.Reason, t.Spent = Cancelled, "", "", strings.TrimSpace(reason), 0
	return nil
}

// Weigh sets a task's weight; it is an estimate no longer.
func (f *File) Weigh(id string, weight float64) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	if weight <= 0 {
		return fmt.Errorf("the weight must be positive")
	}
	t.Weight, t.Estimate = weight, false
	return nil
}

// UnplannedAdvice is what the flow tells an agent about work the plan does not list, in the
// plan guide, the work prompt and the generated CONTRIBUTING.md and AGENTS.md: recorded
// where it arises, marked, before it is done — unrecorded, it never enters the progress.
const UnplannedAdvice = "Work the plan does not list, found on the way and done for it — a fix, a missing helper, " +
	"a test the plan forgot — is recorded before it is done: " +
	"`anchors progress add task <demand|stage> \"<what>\" --weight <n> --unplanned`. " +
	"The plan is not rewritten for it; the progress counts it, marked so it is seen."

// MarkUnplanned marks a task as work the plan did not list, or, with on false, takes the
// mark off.
func (f *File) MarkUnplanned(id string, on bool) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	t.Unplanned = on
	return nil
}

// Relocate takes a task to another stage of its demand, or to the demand itself; its id, its
// state and its history stay. Work found on the way belongs with the stage it arose in:
// without it, a task added to the wrong stage could only be
// cancelled and added again (reported from a project). Another demand is refused: the task's id
// names its demand.
func (f *File) Relocate(id, to string) error {
	t, err := f.task(id)
	if err != nil {
		return err
	}
	demand := demandPart(id)
	if demandPart(to) != demand {
		return fmt.Errorf("%s belongs to %s: a task moves within its demand only", id, demand)
	}
	d := f.Demand(demand)
	var target *[]*Task
	if to == demand {
		target = &d.Tasks
	}
	for _, s := range d.Stages {
		if s.ID == to {
			target = &s.Tasks
		}
	}
	if target == nil {
		return fmt.Errorf("no stage %s", to)
	}
	remove := func(list *[]*Task) {
		for i, x := range *list {
			if x == t {
				*list = append((*list)[:i:i], (*list)[i+1:]...)
				return
			}
		}
	}
	remove(&d.Tasks)
	for _, s := range d.Stages {
		remove(&s.Tasks)
	}
	*target = append(*target, t)
	return nil
}

// DropStage removes a stage left with no task; one that still holds a task is refused, so
// no work is lost with it.
func (f *File) DropStage(id string) error {
	d := f.Demand(demandPart(id))
	if d == nil {
		return fmt.Errorf("no stage %s", id)
	}
	for i, s := range d.Stages {
		if s.ID != id {
			continue
		}
		if len(s.Tasks) > 0 {
			return fmt.Errorf("%s still holds %d task(s) — move them first (`anchors progress move`)", id, len(s.Tasks))
		}
		d.Stages = append(d.Stages[:i:i], d.Stages[i+1:]...)
		f.forget(id)
		f.forgetFlags(id)
		return nil
	}
	return fmt.Errorf("no stage %s", id)
}

// Rename gives a group, a demand, a stage or a task a new title; its id, its tasks and their history
// stay. Without it, the only way to change a name was to cancel the tasks and add them again
// (reported from a project).
func (f *File) Rename(id, title string) error {
	if err := checkText("title", title); err != nil {
		return err
	}
	title = strings.TrimSpace(title)
	if d := f.Demand(id); d != nil {
		d.Title = title
		return nil
	}
	if g := f.Group(id); g != nil {
		g.Title = title
		return nil
	}
	for _, d := range f.Demands {
		for _, s := range d.Stages {
			if s.ID == id {
				s.Title = title
				return nil
			}
		}
	}
	if t := f.Task(id); t != nil {
		t.Title = title
		return nil
	}
	return fmt.Errorf("no group, demand, stage or task %s", id)
}

// DropDemand removes a demand that holds no task, its empty stages with it: one born by
// mistake — a plan tracked twice, a plan deleted before it was committed — had no way out
// but a hand edit, which `progress-intact` refuses (reported from a project). One that still
// holds a task is refused, so no work is lost with it.
func (f *File) DropDemand(id string) error {
	for i, d := range f.Demands {
		if d.ID != id {
			continue
		}
		if n := len(d.AllTasks()); n > 0 {
			return fmt.Errorf("%s still holds %d task(s) — move them first (`anchors progress move`), or cancel them", id, n)
		}
		f.Demands = append(f.Demands[:i:i], f.Demands[i+1:]...)
		f.forget(id)
		f.forgetFlags(id)
		return nil
	}
	return fmt.Errorf("no demand %s", id)
}

// cleanPlan is a plan path as the file keeps it: slashes, no `./`, no doubled separator.
func cleanPlan(plan string) string {
	plan = strings.TrimSpace(filepath.ToSlash(plan))
	if plan == "" {
		return ""
	}
	return path.Clean(plan)
}

// Replan points a demand at another plan; its title, stages and tasks stay. Measured on a project: a
// plan moved out of `plans/review/` once approved left its demand naming the old path, and
// no command could change it. A plan another demand already develops is refused: two demands
// on one plan split its work in two counts (reported from a project).
func (f *File) Replan(id, plan string) error {
	if err := checkText("plan", plan); err != nil {
		return err
	}
	d := f.Demand(id)
	if d == nil {
		return fmt.Errorf("no demand %s", id)
	}
	plan = cleanPlan(plan)
	for _, o := range f.Demands {
		if o != d && o.Plan != "" && cleanPlan(o.Plan) == plan {
			return fmt.Errorf("%s is already developed by %s — move its tasks there (`anchors progress move`) and drop this demand (`anchors progress drop %s`), or replan %s first", plan, o.ID, id, o.ID)
		}
	}
	d.Plan = plan
	return nil
}

// Loose is a demand whose plan does not hold: the plan file is gone, or another demand
// develops the same plan.
type Loose struct {
	Demand string `json:"demand"`
	Plan   string `json:"plan"`
	// Shared is the demand that develops the same plan before this one; empty when the plan
	// file is gone.
	Shared string `json:"shared,omitempty"`
}

// LooseDemands are the demands whose plan does not hold, in the file's order: a plan file
// that is not on disk under root, and a plan an earlier demand already develops. A demand
// with no plan is never loose.
func LooseDemands(f *File, root string) []Loose {
	var out []Loose
	first := map[string]string{}
	for _, d := range f.Demands {
		if d.Plan == "" {
			continue
		}
		p := cleanPlan(d.Plan)
		if o, ok := first[p]; ok {
			out = append(out, Loose{Demand: d.ID, Plan: d.Plan, Shared: o})
			continue
		}
		first[p] = d.ID
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			out = append(out, Loose{Demand: d.ID, Plan: d.Plan})
		}
	}
	return out
}

// String is the loose demand for a person, with the way out.
func (l Loose) String() string {
	if l.Shared != "" {
		return fmt.Sprintf("%s develops %s, as %s does — move its tasks to %s and `anchors progress drop %s`", l.Demand, l.Plan, l.Shared, l.Shared, l.Demand)
	}
	return fmt.Sprintf("%s develops %s, which does not exist — `anchors progress replan %s <plan>`, or `anchors progress drop %s` when it holds no task", l.Demand, l.Plan, l.Demand, l.Demand)
}

// FollowMoves points each demand whose plan was moved (old path → new) at the plan's new path,
// and says which, as "D11: old → new".
func (f *File) FollowMoves(moves map[string]string) []string {
	var said []string
	for _, d := range f.Demands {
		if to, ok := moves[d.Plan]; ok && d.Plan != "" {
			said = append(said, fmt.Sprintf("%s: %s → %s", d.ID, d.Plan, to))
			d.Plan = to
		}
	}
	return said
}

func stateName(s State) string {
	switch s {
	case Doing:
		return "in progress"
	case Done:
		return "done"
	case Cancelled:
		return "cancelled"
	}
	return "to do"
}

// --- the summary ---

// Row is one line of the summary: a demand, or one of its stages.
type Row struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Plan     string  `json:"plan,omitempty"`
	Stage    bool    `json:"stage,omitempty"`
	Done     float64 `json:"done"`
	Total    float64 `json:"total"`
	Percent  string  `json:"percent"`
	Open     int     `json:"open"`               // tasks to do or in progress
	Doing    int     `json:"doing"`              // tasks in progress
	Estimate int     `json:"estimate,omitempty"` // tasks whose weight is still an estimate
	// Unplanned is the weight of the work the plan did not list, cancelled tasks left out.
	Unplanned float64 `json:"unplanned,omitempty"`
	// Frozen is the freeze that covers the demand's plan: the row is out of the counted total.
	Frozen string `json:"frozen,omitempty"`
	// Spent is the effort recorded on its done tasks, and SpentEstimate the weight those same
	// tasks were estimated at: estimate against spent, over the tasks that say both.
	Spent         float64 `json:"spent,omitempty"`
	SpentEstimate float64 `json:"spent_estimate,omitempty"`
}

// Settled says whether a row has nothing in motion to detail: all of it done, or none of it
// started — no task in progress either way. A view shows a settled demand as one line.
func (r Row) Settled() bool {
	return r.Doing == 0 && (r.Done == 0 || (r.Total > 0 && r.Done >= r.Total))
}

// Settled says whether a demand has nothing in motion to detail (see Row.Settled).
func (d *Demand) Settled() bool {
	done, total := Totals(planned(d.AllTasks()))
	for _, t := range d.AllTasks() {
		if t.State == Doing {
			return false
		}
	}
	return done == 0 || (total > 0 && done >= total)
}

// Closed says whether a demand's work is over: it holds work, and every task that counts is
// done — a cancelled task does not count.
func (d *Demand) Closed() bool {
	done, total := Totals(planned(d.AllTasks()))
	return total > 0 && done >= total
}

// PlanClosed says whether a plan is history rather than work to do: its demand is closed, or a
// freeze covers it. A plan with no demand is not closed — nothing says its work is over.
func (f *File) PlanClosed(plan string) bool {
	if f == nil {
		return false
	}
	for _, d := range f.Demands {
		if d.Plan == plan && (d.Frozen != "" || d.Closed()) {
			return true
		}
	}
	return false
}

// Summary is the short view of what is in progress: one row per demand, and one per stage
// when the demand has stages — never the tasks.
func Summary(f *File) []Row {
	var out []Row
	row := func(id, title, plan, frozen string, stage bool, tasks []*Task) Row {
		r := summaryRow(tasks)
		r.ID, r.Title, r.Plan, r.Stage, r.Frozen = id, title, plan, stage, frozen
		return r
	}
	for _, d := range f.Demands {
		out = append(out, row(d.ID, d.Title, d.Plan, d.Frozen, false, d.AllTasks()))
		for _, s := range d.Stages {
			out = append(out, row(s.ID, s.Title, "", d.Frozen, true, s.Tasks))
		}
	}
	return out
}

// --- the merge of two branches ---

// stateRank orders the states for a merge where both sides moved a task: work done is never
// undone by a merge, and work cancelled stays out of the count.
func stateRank(s State) int {
	switch s {
	case Done:
		return 3
	case Cancelled:
		return 2
	case Doing:
		return 1
	}
	return 0
}

// Merge unites two branches' progress over their common base. What one side added is kept;
// a task both sides changed takes the further state (done beats cancelled beats in
// progress beats to do), and a weight changed on one side only takes that side's. An id
// both sides created for different work — two agents adding the next task on two branches
// — is renumbered on their side, so both tasks stay.
func Merge(base, ours, theirs *File) *File {
	if base == nil {
		base = &File{}
	}
	out := ours
	renamed := map[string]string{}
	for _, td := range theirs.Demands {
		od := out.Demand(td.ID)
		bd := base.Demand(td.ID)
		if od != nil && bd == nil && od.Title != td.Title && (od.Plan == "" || cleanPlan(od.Plan) != cleanPlan(td.Plan)) {
			// Both sides gave this code to different demands: theirs takes another.
			used := map[string]bool{}
			for _, d := range out.Demands {
				used[d.ID] = true
			}
			for _, d := range theirs.Demands {
				used[d.ID] = true
			}
			old := td.ID
			renumberDemand(td, code.GenerateUnique(td.Title, used))
			renamed[old] = td.ID
			od = nil
		}
		if od == nil {
			// Ours dropped a demand of the base: it stays dropped unless their side gave it
			// work since — a task is never lost to a drop.
			if bd != nil && len(td.AllTasks()) == 0 {
				continue
			}
			out.Demands = append(out.Demands, td)
			continue
		}
		mergeDemand(bd, od, td)
	}
	// Theirs dropped a demand of the base that ours left with no task: it stays dropped.
	kept := out.Demands[:0]
	for _, od := range out.Demands {
		if base.Demand(od.ID) != nil && theirs.Demand(od.ID) == nil && len(od.AllTasks()) == 0 {
			continue
		}
		kept = append(kept, od)
	}
	out.Demands = kept
	if theirs.Unit != "" && ours.Unit == "" {
		out.Unit = theirs.Unit
	}
	renameMembers(theirs, renamed)
	renameFlagMembers(theirs, renamed)
	mergeGroups(base, out, theirs)
	mergeFlags(base, out, theirs)
	settleGroups(out)
	settleFlags(out)
	return out
}

// renumberDemand gives a demand of one side another code; its stages and tasks keep their numbers.
func renumberDemand(d *Demand, id string) {
	d.ID = id
	for _, s := range d.Stages {
		s.ID = stageID(id, s.num)
	}
	for _, t := range d.AllTasks() {
		t.ID = taskID(id, t.num)
	}
}

// mergeDemand brings their side of one demand into ours.
func mergeDemand(bd, od, td *Demand) {
	// A tally is matched by its kind, never by its id: a tally takes the next number when it is
	// first written, so two branches give it different ids — and the id one side gave a tally
	// may be a task's on the other, once a side of format v1 is converted.
	tallyOf := func(d *Demand, kind string) *Task {
		if d == nil {
			return nil
		}
		for _, t := range d.Tasks {
			if t.Tally != nil && t.Tally.Kind == kind {
				return t
			}
		}
		return nil
	}
	baseTask := func(tt *Task) *Task {
		if bd == nil {
			return nil
		}
		if tt.Tally != nil {
			return tallyOf(bd, tt.Tally.Kind)
		}
		for _, t := range bd.AllTasks() {
			if t.ID == tt.ID && t.Tally == nil {
				return t
			}
		}
		return nil
	}
	ourTask := func(tt *Task) *Task {
		if tt.Tally != nil {
			return tallyOf(od, tt.Tally.Kind)
		}
		for _, t := range od.AllTasks() {
			if t.ID == tt.ID && t.Tally == nil {
				return t
			}
		}
		return nil
	}
	idTaken := func(id string) bool {
		for _, t := range od.AllTasks() {
			if t.ID == id {
				return true
			}
		}
		return false
	}
	nextTask := func() int {
		n := 0
		for _, t := range od.AllTasks() {
			n = max(n, t.num)
		}
		return n + 1
	}
	stageOf := func(ts *Stage) *Stage {
		if ts == nil {
			return nil
		}
		for _, s := range od.Stages {
			if s.ID == ts.ID {
				if s.Title == ts.Title {
					return s
				}
				break
			}
		}
		// A stage only their side has — or the same id for another stage — joins ours.
		n := 0
		for _, s := range od.Stages {
			n = max(n, s.num)
			if s.Title == ts.Title {
				return s
			}
		}
		ns := &Stage{ID: stageID(od.ID, n+1), num: n + 1, Title: ts.Title}
		od.Stages = append(od.Stages, ns)
		return ns
	}
	add := func(ts *Stage, t *Task) {
		if s := stageOf(ts); s != nil {
			s.Tasks = append(s.Tasks, t)
			return
		}
		od.Tasks = append(od.Tasks, t)
	}
	visit := func(ts *Stage, tt *Task) {
		ot := ourTask(tt)
		bt := baseTask(tt)
		switch {
		case ot == nil:
			if idTaken(tt.ID) {
				// Their id is ours for other work — a tally, or a task under another kind.
				tt.num = nextTask()
				tt.ID = taskID(od.ID, tt.num)
			}
			add(ts, tt)
		case ot.Title != tt.Title && (bt == nil || (bt.Title != ot.Title && bt.Title != tt.Title)):
			// Both sides gave this id to different tasks — new on both, or each moved the base's
			// task away and put its own here: theirs takes the next one. A title only one side
			// changed from the base's is a rename, and stays the same task.
			tt.num = nextTask()
			tt.ID = taskID(od.ID, tt.num)
			add(ts, tt)
		default:
			mergeTask(bt, ot, tt)
		}
	}
	for _, t := range td.Tasks {
		visit(nil, t)
	}
	for _, s := range td.Stages {
		for _, t := range s.Tasks {
			visit(s, t)
		}
		stageOf(s) // a stage their side added with no task yet
	}
}

// mergeTask brings their change of one task into ours.
func mergeTask(bt, ot, tt *Task) {
	// A tally is a count the next check derives again: the side that answered more is kept,
	// and the next check writes what the merged map says.
	if ot.Tally != nil && tt.Tally != nil {
		if tt.Tally.Answered > ot.Tally.Answered {
			ot.Tally, ot.State, ot.Weight = tt.Tally, tt.State, tt.Weight
		}
		return
	}
	theirsMoved := bt == nil || tt.State != bt.State || tt.By != bt.By || tt.Reason != bt.Reason || tt.Spent != bt.Spent
	oursMoved := bt == nil || ot.State != bt.State || ot.By != bt.By || ot.Reason != bt.Reason || ot.Spent != bt.Spent
	if theirsMoved && (!oursMoved || stateRank(tt.State) > stateRank(ot.State)) {
		ot.State, ot.By, ot.At, ot.Reason, ot.Spent = tt.State, tt.By, tt.At, tt.Reason, tt.Spent
	}
	if bt != nil && (tt.Weight != bt.Weight || tt.Estimate != bt.Estimate) && ot.Weight == bt.Weight && ot.Estimate == bt.Estimate {
		ot.Weight, ot.Estimate = tt.Weight, tt.Estimate
	}
	if bt != nil && tt.Unplanned != bt.Unplanned && ot.Unplanned == bt.Unplanned {
		ot.Unplanned = tt.Unplanned
	}
}

// IsFile says whether a text is a progress file Anchors wrote: it opens with its header.
func IsFile(text string) bool {
	return strings.HasPrefix(strings.ReplaceAll(text, "\r\n", "\n"), headerLine+"\n") || IsLegacyFile(text)
}

// --- what the project's requirements find missing ---

// MissingItem is an item of the file that lacks a fact the project requires of new ones: the
// item, what it lacks, and the command that fills it.
type MissingItem struct {
	ID   string `json:"id"`
	Need string `json:"need"` // the requirement, as progress.require names it: add_task.weight, done.spent…
	Fix  string `json:"fix"`
}

// Missing lists the items that predate the project's requirements: requires says whether a
// command's fact is required, dated whether a plan's path declares its start and target. A
// cancelled task and a frozen demand are history, and are left alone.
func Missing(f *File, requires func(command, fact string) bool, dated func(string) bool) []MissingItem {
	var out []MissingItem
	in := f.itemGroups()
	for _, d := range f.Demands {
		if d.Frozen != "" {
			continue
		}
		// A demand that only counts judgments — those of no plan — is no work anyone planned:
		// nothing is asked of it, nor of a count's line anywhere.
		if requires("add_demand", "plan_dates") && !onlyTallies(d) {
			switch {
			case d.Plan == "":
				out = append(out, MissingItem{d.ID, "add_demand.plan_dates", "anchors progress replan " + d.ID + " <plan with @start: and @target:>"})
			case dated != nil && !dated(d.Plan):
				out = append(out, MissingItem{d.ID, "add_demand.plan_dates", "add `@start: <date>` and `@target: <date>` before the first phase of " + d.Plan})
			}
		}
		for _, t := range d.AllTasks() {
			if t.State == Cancelled || t.Tally != nil {
				continue
			}
			if requires("add_task", "weight") && t.Estimate {
				out = append(out, MissingItem{t.ID, "add_task.weight", "anchors progress weigh " + t.ID + " <n>"})
			}
			if requires("add_task", "group") && len(in[t.ID]) == 0 {
				out = append(out, MissingItem{t.ID, "add_task.group", "anchors progress put <G-nn> " + t.ID})
			}
			if requires("done", "spent") && t.State == Done && t.Spent <= 0 {
				out = append(out, MissingItem{t.ID, "done.spent", "anchors progress spent " + t.ID + " <n>"})
			}
		}
	}
	return out
}

func marshalDoing(marks map[string]doingMark) []byte {
	b, _ := json.MarshalIndent(marks, "", "  ")
	return append(b, '\n')
}

// writeAtomic writes a file whole, through a temporary one renamed over it.
func writeAtomic(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
