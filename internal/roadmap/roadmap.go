// @anchors
//   code: RDMPR
//   ref: RDMPO

// Package roadmap builds the roadmap perspective, `anchors.roadmap/v1`: the plans, phases and
// tasks of a project with their planned, baseline and actual dates, the dependencies between
// them, the releases and milestones, the working calendar and a forecast. It composes the
// resource contracts the board shares (RSRCP) and stands alone: a reader of the roadmap needs no
// board.
//
// The dates come from where the project already keeps them: what is planned from the plans
// (`@start:`, `@target:`, `@release:`), the baseline from git — what the plan said when it first
// declared a date, or at a revision named —, what happened from the progress file.
package roadmap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

// Protocol is the name and version of the roadmap perspective.
const Protocol = "anchors.roadmap/v1"

// Document is the roadmap perspective.
type Document struct {
	Protocol     string                  `json:"protocol"`
	Contracts    map[string]string       `json:"contracts"`
	GeneratedAt  string                  `json:"generatedAt"`
	Today        string                  `json:"today"`
	Unit         string                  `json:"unit"`
	Plans        []boardproto.Plan       `json:"plans"`
	Phases       []boardproto.Phase      `json:"phases"`
	Tasks        []boardproto.WorkTask   `json:"tasks"`
	Dependencies []boardproto.Dependency `json:"dependencies"`
	Releases     []boardproto.Release    `json:"releases"`
	Milestones   []boardproto.Milestone  `json:"milestones"`
	Calendar     boardproto.Calendar     `json:"calendar"`
	Forecast     *boardproto.Forecast    `json:"forecast,omitempty"`
	Warnings     []string                `json:"warnings"`
	// frozen are the demands a freeze covers: their work leaves the forecast.
	frozen map[string]bool
	// releaseGroup is the progress group each release's work is, and groupWork that work.
	releaseGroup map[string]string
	groupWork    func(group string) (*boardproto.WorkTotal, *boardproto.Actual)
}

// Contracts are the resources the roadmap carries.
func Contracts() map[string]string {
	out := map[string]string{}
	for _, n := range []string{boardproto.PlanContract, boardproto.PhaseContract, boardproto.TaskContract,
		boardproto.DependencyContract, boardproto.ReleaseContract, boardproto.MilestoneContract,
		boardproto.CalendarContract, boardproto.ForecastContract, boardproto.DateContract} {
		out[n] = boardproto.ResourceVersion
	}
	return out
}

// Options are what a build reads besides the project: the revision the baseline is read at
// (empty: each date's first declaration) and the moment of the build.
type Options struct {
	Baseline string
	Now      time.Time
}

// Marks are the dates a plan or a phase declares.
type Marks struct{ Start, Target, Release string }

var markRE = regexp.MustCompile(`(?m)^[\s>*_-]*@(start|target|release)[^\S\n]*:[^\S\n]*(\S[^\n]*?)[\s*_]*$`)

// PlanMarks reads a plan's dates: the marks before its first phase are the plan's, the marks
// under a phase's heading are the phase's.
func PlanMarks(content string) (Marks, map[string]Marks) {
	codes := map[string]bool{}
	for _, p := range gate.PlanPhaseInfos(content) {
		codes[p.Code] = true
	}
	var plan Marks
	phases := map[string]Marks{}
	current := ""
	for _, sec := range regexp.MustCompile(`(?m)^#{2,4}\s+`).Split(content, -1) {
		head, _, _ := strings.Cut(sec, "\n")
		if f := strings.Fields(head); len(f) > 0 && codes[f[0]] {
			current = f[0]
		}
		for _, m := range markRE.FindAllStringSubmatch(sec, -1) {
			mk := plan
			if current != "" {
				mk = phases[current]
			}
			switch m[1] {
			case "start":
				mk.Start = firstOf(mk.Start, m[2])
			case "target":
				mk.Target = firstOf(mk.Target, m[2])
			case "release":
				mk.Release = firstOf(mk.Release, m[2])
			}
			if current != "" {
				phases[current] = mk
			} else {
				plan = mk
			}
		}
	}
	return plan, phases
}

// Build is the project's roadmap.
func Build(root string, cfg *config.Config, g *mapx.Graph, opt Options) (*Document, error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	today := opt.Now.Format(time.DateOnly)
	d := &Document{Protocol: Protocol, Contracts: Contracts(), GeneratedAt: opt.Now.UTC().Format(time.RFC3339), Today: today,
		Plans: []boardproto.Plan{}, Phases: []boardproto.Phase{}, Tasks: []boardproto.WorkTask{},
		Dependencies: []boardproto.Dependency{}, Releases: []boardproto.Release{}, Milestones: []boardproto.Milestone{},
		Warnings: []string{}}
	f, err := progress.Load(root)
	if err != nil {
		d.Warnings = append(d.Warnings, "progress: "+err.Error())
		f = &progress.File{Unit: progress.DefaultUnit}
	}
	d.Unit = f.Unit
	d.Calendar = calendarOf(cfg)

	releasePlans := map[string][]string{}
	var planPaths []string
	for _, n := range g.Nodes {
		if n.Kind == mapx.KindPlan {
			planPaths = append(planPaths, n.ID)
		}
	}
	dateRevs := map[string][]string{}
	if opt.Baseline == "" {
		dateRevs = dateCommits(root, planPaths)
	}
	for _, n := range g.Nodes {
		if n.Kind != mapx.KindPlan {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.ID)))
		if err != nil {
			continue
		}
		content := string(body)
		pm, phm := PlanMarks(content)
		needs := n.Needs
		if needs == nil {
			needs = []string{}
		}
		plan := boardproto.Plan{Code: n.Code, Path: n.ID, Title: firstHeading(content), Needs: needs}
		plan.Dates = d.dates(n.ID, pm)
		if pm.Release != "" {
			releasePlans[pm.Release] = append(releasePlans[pm.Release], n.ID)
		}
		base := baselines(root, n.ID, opt.Baseline, dateRevs[n.ID])
		applyBaseline(&plan.Dates, base[""])
		for _, need := range needs {
			d.Dependencies = append(d.Dependencies, boardproto.Dependency{From: need, To: n.ID, Type: "FS"})
		}
		for _, p := range gate.PlanPhaseInfos(content) {
			ph := boardproto.Phase{Code: p.Code, Plan: n.ID, Title: p.Title, DependsOn: p.DependsOn}
			ph.Dates = d.dates(n.ID+"#"+p.Code, phm[p.Code])
			applyBaseline(&ph.Dates, base[p.Code])
			for _, dep := range p.DependsOn {
				d.Dependencies = append(d.Dependencies, boardproto.Dependency{From: dep, To: p.Code, Type: "FS"})
			}
			d.Phases = append(d.Phases, ph)
		}
		d.Plans = append(d.Plans, plan)
	}
	d.tasksAndActuals(f)
	d.releases(cfg, releasePlans)
	if cfg != nil && cfg.Roadmap != nil {
		for _, m := range cfg.Roadmap.Milestones {
			d.Milestones = append(d.Milestones, boardproto.Milestone{Name: m.Name, Date: m.Date, Release: m.Release, Kind: m.Kind})
		}
	}
	d.Forecast = forecast(d, cfg.ForecastWindow(), opt.Now)
	sort.Slice(d.Plans, func(i, j int) bool { return d.Plans[i].Path < d.Plans[j].Path })
	sort.Slice(d.Phases, func(i, j int) bool { return d.Phases[i].Code < d.Phases[j].Code })
	sort.SliceStable(d.Dependencies, func(i, j int) bool {
		if d.Dependencies[i].To != d.Dependencies[j].To {
			return d.Dependencies[i].To < d.Dependencies[j].To
		}
		return d.Dependencies[i].From < d.Dependencies[j].From
	})
	return d, nil
}

// dates are a plan's or phase's planned dates, each checked for its precision: a text that is
// no roadmap date is left out and said in the warnings.
func (d *Document) dates(where string, m Marks) boardproto.Dates {
	var out boardproto.Dates
	for _, f := range []struct {
		name string
		v    string
		to   *string
	}{{"start", m.Start, &out.Start}, {"target", m.Target, &out.Target}} {
		if f.v == "" {
			continue
		}
		if config.DatePrecision(f.v) == "" {
			d.Warnings = append(d.Warnings, fmt.Sprintf("%s: @%s %q is no date — a day (2027-03-15), a month (2027-03), a quarter (2027-Q1), a half (2027-H1) or a year (2027)", where, f.name, f.v))
			continue
		}
		*f.to = f.v
	}
	out.Release = m.Release
	return out
}

// applyBaseline sets the baseline of planned dates and the slip of the target against it.
func applyBaseline(dt *boardproto.Dates, b *boardproto.Baseline) {
	if b == nil {
		return
	}
	dt.Baseline = b
	now, ok1 := config.DateEnd(dt.Target)
	was, ok2 := config.DateEnd(b.Target)
	if ok1 && ok2 {
		slip := int(now.Sub(was).Hours() / 24)
		dt.SlipDays = &slip
	}
}

// baselines are what a plan said at the baseline, by phase code ("" for the plan): at the
// revision named, or, for each date, the first commit that declared it. A plan git does not
// know has none.
func baselines(root, plan, ref string, revs []string) map[string]*boardproto.Baseline {
	out := map[string]*boardproto.Baseline{}
	read := func(rev string) (Marks, map[string]Marks, bool) {
		b, err := exec.Command("git", "-C", root, "show", rev+":"+plan).Output()
		if err != nil {
			return Marks{}, nil, false
		}
		pm, phm := PlanMarks(string(b))
		return pm, phm, true
	}
	set := func(key, rev string, m Marks) {
		if m.Start == "" && m.Target == "" {
			return
		}
		if _, ok := out[key]; ok {
			return
		}
		out[key] = &boardproto.Baseline{Ref: rev, Start: m.Start, Target: m.Target}
	}
	if ref != "" {
		if pm, phm, ok := read(ref); ok {
			set("", ref, pm)
			for c, m := range phm {
				set(c, ref, m)
			}
		}
		return out
	}
	for _, rev := range revs {
		pm, phm, ok := read(rev)
		if !ok {
			continue
		}
		set("", rev, pm)
		for c, m := range phm {
			set(c, rev, m)
		}
	}
	return out
}

// dateCommits are, by plan, the commits whose diff touched a date line, oldest first — read in
// one walk of the history for every plan: reading every revision of each plan took 18 s on a
// repository of 5,000 commits and 160 plans.
func dateCommits(root string, plans []string) map[string][]string {
	out := map[string][]string{}
	if len(plans) == 0 {
		return out
	}
	args := append([]string{"-C", root, "log", "--reverse", "--format=@%h", "--name-only", "-G", `@(start|target)[[:space:]]*:`, "--"}, plans...)
	b, err := exec.Command("git", args...).Output()
	if err != nil {
		return out
	}
	rev := ""
	for _, l := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(l, "@"):
			rev = l[1:]
		case strings.TrimSpace(l) != "" && rev != "":
			out[l] = append(out[l], rev)
		}
	}
	return out
}

// tasksAndActuals lists the progress's tasks and gives each plan and phase its actual dates and
// work: the first task started or done, the last one done once every task is.
func (d *Document) tasksAndActuals(f *progress.File) {
	type span struct {
		start, end         string
		open               bool
		done, all          float64
		spent, spentWeight float64
	}
	in := f.GroupsOf()
	spans := map[string]*span{}
	note := func(key string, t *progress.Task, at string) {
		s := spans[key]
		if s == nil {
			s = &span{}
			spans[key] = s
		}
		if t.State == progress.Cancelled {
			return
		}
		if t.Tally != nil {
			done, all := progress.Totals([]*progress.Task{t})
			s.all, s.done = s.all+all, s.done+done
			s.open = s.open || t.Tally.Open > 0
			return
		}
		s.all += t.Weight
		switch t.State {
		case progress.Done:
			s.done += t.Weight
			if t.Spent > 0 {
				s.spent += t.Spent
				s.spentWeight += t.Weight
			}
			if at > s.end {
				s.end = at
			}
		default:
			s.open = true
		}
		if at != "" && (s.start == "" || at < s.start) {
			s.start = at
		}
	}
	for _, dm := range f.Demands {
		add := func(t *progress.Task, phase string) {
			at := dayOf(t.At)
			d.Tasks = append(d.Tasks, workTaskOf(dm, t, phase, in[t.ID]))
			if dm.Frozen != "" {
				if d.frozen == nil {
					d.frozen = map[string]bool{}
				}
				d.frozen[dm.ID] = true
				return
			}
			for _, g := range in[t.ID] {
				note("group:"+g, t, at)
			}
			if dm.Plan != "" {
				note(dm.Plan, t, at)
				if phase != "" {
					note(dm.Plan+"#"+phase, t, at)
				}
			}
		}
		for _, t := range dm.Tasks {
			add(t, "")
		}
		for _, st := range dm.Stages {
			phase := st.Phase()
			for _, t := range st.Tasks {
				add(t, phase)
			}
		}
	}
	measure := func(key string) (*boardproto.WorkTotal, *boardproto.Actual) {
		s := spans[key]
		if s == nil {
			return nil, nil
		}
		w := &boardproto.WorkTotal{Done: s.done, Total: s.all, Spent: s.spent, SpentEstimate: s.spentWeight}
		if s.start == "" && s.end == "" {
			return w, nil
		}
		a := &boardproto.Actual{Start: s.start}
		if !s.open && s.all > 0 {
			a.End = s.end
		}
		return w, a
	}
	apply := func(key string, dt *boardproto.Dates) {
		dt.Work, dt.Actual = measure(key)
	}
	d.groupWork = func(group string) (*boardproto.WorkTotal, *boardproto.Actual) { return measure("group:" + group) }
	d.releaseGroup = map[string]string{}
	for _, g := range f.Groups {
		if g.Release != "" {
			d.releaseGroup[g.Release] = g.ID
		}
	}
	// A phase falls in the groups of the stage that develops it.
	stageOf := map[string]string{}
	for _, dm := range f.Demands {
		for _, st := range dm.Stages {
			if dm.Plan != "" && st.Phase() != "" {
				stageOf[dm.Plan+"#"+st.Phase()] = st.ID
			}
		}
	}
	for i := range d.Phases {
		d.Phases[i].Groups = in[stageOf[d.Phases[i].Plan+"#"+d.Phases[i].Code]]
	}
	for i := range d.Plans {
		apply(d.Plans[i].Path, &d.Plans[i].Dates)
	}
	for i := range d.Phases {
		apply(d.Phases[i].Plan+"#"+d.Phases[i].Code, &d.Phases[i].Dates)
	}
}

// WorkTasks are the progress file's tasks as `anchors.task/v1` — each demand's own, then each
// stage's with the stage's phase —, as the roadmap lists them: what a board shows as tickets.
func WorkTasks(f *progress.File) []boardproto.WorkTask {
	if f == nil {
		return nil
	}
	in := f.GroupsOf()
	var out []boardproto.WorkTask
	for _, dm := range f.Demands {
		for _, t := range dm.Tasks {
			out = append(out, workTaskOf(dm, t, "", in[t.ID]))
		}
		for _, st := range dm.Stages {
			for _, t := range st.Tasks {
				out = append(out, workTaskOf(dm, t, st.Phase(), in[t.ID]))
			}
		}
	}
	return out
}

// workTaskOf is one task of a demand as `anchors.task/v1`, with the phase of its stage.
func workTaskOf(dm *progress.Demand, t *progress.Task, phase string, groups []string) boardproto.WorkTask {
	at := dayOf(t.At)
	wt := boardproto.WorkTask{ID: t.ID, Demand: dm.ID, Plan: dm.Plan, Phase: phase, Title: t.Title, Weight: t.Weight,
		Estimate: t.Estimate, Unplanned: t.Unplanned, State: stateName(t.State), By: t.By, Spent: t.Spent, Groups: groups}
	switch t.State {
	case progress.Doing:
		wt.StartedAt = at
	case progress.Done:
		wt.DoneAt = at
	}
	if t.Tally != nil {
		_, all := progress.Totals([]*progress.Task{t})
		wt.Weight = all
		wt.Tally = &boardproto.TaskTally{Kind: t.Tally.Kind, Open: t.Tally.Open, Answered: t.Tally.Answered, Each: t.Weight}
	}
	return wt
}

// dayOf is the day of a task's mark, or nothing.
func dayOf(at string) string { return at[:min(10, len(at))] }

func stateName(s progress.State) string {
	switch s {
	case progress.Doing:
		return "doing"
	case progress.Done:
		return "done"
	case progress.Cancelled:
		return "cancelled"
	}
	return "todo"
}

// releases are the declared releases with the plans that name them, and a release a plan names
// that is not declared — said in the warnings, kept so the plan is not lost from the roadmap.
func (d *Document) releases(cfg *config.Config, plans map[string][]string) {
	declared := map[string]bool{}
	if cfg != nil && cfg.Roadmap != nil {
		for _, r := range cfg.Roadmap.Releases {
			declared[r.Name] = true
			ps := plans[r.Name]
			if ps == nil {
				ps = []string{}
			}
			sort.Strings(ps)
			rel := boardproto.Release{Name: r.Name, Start: r.Start, Target: r.Target, Shipped: r.Shipped, Plans: ps}
			if g := d.releaseGroup[r.Name]; g != "" {
				rel.Group = g
				rel.Work, rel.Actual = d.groupWork(g)
			}
			d.Releases = append(d.Releases, rel)
		}
	}
	var names []string
	for name := range plans {
		if !declared[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		ps := plans[name]
		sort.Strings(ps)
		d.Releases = append(d.Releases, boardproto.Release{Name: name, Plans: ps})
		d.Warnings = append(d.Warnings, fmt.Sprintf("release %q is named by %s and not declared in `roadmap.releases`", name, strings.Join(ps, ", ")))
	}
}

// calendarOf is the project's working calendar, mon to fri with no blocked window by default.
func calendarOf(cfg *config.Config) boardproto.Calendar {
	c := boardproto.Calendar{Workdays: []string{"mon", "tue", "wed", "thu", "fri"}, Blocked: []boardproto.Window{}}
	if cfg == nil || cfg.Roadmap == nil || cfg.Roadmap.Calendar == nil {
		return c
	}
	if len(cfg.Roadmap.Calendar.Workdays) > 0 {
		c.Workdays = cfg.Roadmap.Calendar.Workdays
	}
	for _, w := range cfg.Roadmap.Calendar.Blocked {
		c.Blocked = append(c.Blocked, boardproto.Window{From: w.From, To: w.To, Label: w.Label, Kind: w.Kind})
	}
	return c
}

// firstOf keeps the first value a plan declares for a date.
func firstOf(had, v string) string {
	if had != "" {
		return had
	}
	return v
}

func firstHeading(content string) string {
	for _, l := range strings.Split(content, "\n") {
		if strings.HasPrefix(l, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(l, "# "))
		}
	}
	return ""
}
