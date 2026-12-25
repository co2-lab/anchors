// @anchors
//   code: RDTSD
//   ref: RDMPO

package roadmap

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

const planV1 = `# Billing

@target: 2027-02-15
@release: v2

## Phases

### BLLNG-W01 — Invoices

@target: 2027-01-31

### BLLNG-W02 — Refunds (depends on BLLNG-W01)

@target: 2027-02-15
`

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// project is a repository with the billing plan committed at a first target and then a later
// one, tracked in the progress, a second plan that needs it, and the map of both.
func project(t *testing.T) (string, *mapx.Graph, string) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	write(t, root, "plans/billing.md", planV1)
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "plan")
	first := git(t, root, "rev-parse", "--short", "HEAD")
	write(t, root, "plans/billing.md", strings.Replace(planV1, "@target: 2027-02-15\n@release", "@target: 2027-03-01\n@release", 1))
	write(t, root, "plans/portal.md", "# Portal\n\n@start: not-a-date\n@target: 2027-Q2\n@release: v3\n")
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "slip")
	if err := progress.Update(root, "", func(f *progress.File) error {
		body, _ := os.ReadFile(filepath.Join(root, "plans/billing.md"))
		d, err := f.PlanDemand("plans/billing.md", string(body), "")
		if err != nil {
			return err
		}
		stage := d + "-W01"
		a, _ := f.AddTask(stage, "invoice model", 3, false)
		b, _ := f.AddTask(stage, "invoice api", 2, false)
		c, _ := f.AddTask(stage, "fix a helper", 1, false)
		_ = f.MarkUnplanned(c, true)
		if err := f.Done(a, "agent:x", "2026-12-01", 0); err != nil {
			return err
		}
		return f.Start(b, "agent:y", "2026-12-03", false)
	}); err != nil {
		t.Fatal(err)
	}
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "plans/billing.md", Kind: mapx.KindPlan, Code: "BLLNG"},
		{ID: "plans/portal.md", Kind: mapx.KindPlan, Code: "PRTAL", Needs: []string{"plans/billing.md"}},
	}}
	return root, g, first
}

func build(t *testing.T, root string, g *mapx.Graph, cfg *config.Config, ref string) *Document {
	t.Helper()
	d, err := Build(root, cfg, g, Options{Baseline: ref, Now: time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func planOf(d *Document, path string) boardproto.Plan {
	for _, p := range d.Plans {
		if p.Path == path {
			return p
		}
	}
	return boardproto.Plan{}
}

func TestPlanMarks(t *testing.T) {
	t.Run("RDMPO-B01: The marks of a plan and of its phases", func(t *testing.T) {})
	pm, phm := PlanMarks(planV1 + "\n@target: 2099-01-01\n")
	if pm.Target != "2027-02-15" || pm.Release != "v2" {
		t.Errorf("the plan's marks: %+v", pm)
	}
	if phm["BLLNG-W01"].Target != "2027-01-31" || phm["BLLNG-W02"].Target != "2027-02-15" {
		t.Errorf("each phase's marks, the first value kept: %+v", phm)
	}
	quoted, _ := PlanMarks("# P\n\n- **@target: 2027-05**\n")
	if quoted.Target != "2027-05" {
		t.Errorf("a mark after list and emphasis marks: %+v", quoted)
	}
}

func TestBuild_plannedDates(t *testing.T) {
	t.Run("RDMPO-B02: A plan carries its planned dates, a date of no precision is warned", func(t *testing.T) {})
	root, g, _ := project(t)
	d := build(t, root, g, &config.Config{}, "")
	p := planOf(d, "plans/portal.md")
	if p.Target != "2027-Q2" || p.Start != "" || p.Release != "v3" {
		t.Errorf("the target goes out, the start does not: %+v", p.Dates)
	}
	if !strings.Contains(strings.Join(d.Warnings, "\n"), `@start "not-a-date" is no date`) {
		t.Errorf("the start is warned: %v", d.Warnings)
	}
}

func TestBuild_baselineAndSlip(t *testing.T) {
	t.Run("RDMPO-B03: The baseline is the first declared date, and the slip its difference", func(t *testing.T) {})
	root, g, first := project(t)
	p := planOf(build(t, root, g, &config.Config{}, ""), "plans/billing.md")
	if p.Baseline == nil || p.Baseline.Target != "2027-02-15" || p.Baseline.Ref != first || p.SlipDays == nil || *p.SlipDays != 14 {
		t.Fatalf("the first declared target and 14 days of slip: %+v %v", p.Baseline, p.SlipDays)
	}
	at := planOf(build(t, root, g, &config.Config{}, first), "plans/billing.md")
	if at.Baseline == nil || at.Baseline.Ref != first || *at.SlipDays != 14 {
		t.Errorf("the same at the revision named: %+v", at.Baseline)
	}
}

func TestBuild_tasks(t *testing.T) {
	t.Run("RDMPO-B04: The tasks of the progress go out with their dates", func(t *testing.T) {})
	root, g, _ := project(t)
	d := build(t, root, g, &config.Config{}, "")
	got := map[string]boardproto.WorkTask{}
	for _, tk := range d.Tasks {
		got[tk.Title] = tk
	}
	if tk := got["invoice model"]; tk.State != "done" || tk.DoneAt != "2026-12-01" || tk.Phase != "BLLNG-W01" || tk.Plan != "plans/billing.md" || tk.Weight != 3 {
		t.Errorf("the done task: %+v", tk)
	}
	if tk := got["invoice api"]; tk.State != "doing" || tk.StartedAt != "2026-12-03" || tk.By != "agent:y" {
		t.Errorf("the task in progress: %+v", tk)
	}
	if tk := got["fix a helper"]; !tk.Unplanned || tk.State != "todo" {
		t.Errorf("the unplanned task: %+v", tk)
	}
}

func TestBuild_actuals(t *testing.T) {
	t.Run("RDMPO-B05: A plan's work and actual dates come from its tasks", func(t *testing.T) {})
	root, g, _ := project(t)
	d := build(t, root, g, &config.Config{}, "")
	p := planOf(d, "plans/billing.md")
	if p.Work == nil || p.Work.Done != 3 || p.Work.Total != 6 || p.Actual == nil || p.Actual.Start != "2026-12-01" || p.Actual.End != "" {
		t.Errorf("work 3/6, started, not ended: %+v %+v", p.Work, p.Actual)
	}
	d.frozen = map[string]bool{d.Tasks[0].Demand: true}
	if fc := forecast(d, 6, time.Now()); fc.Remaining != 0 {
		t.Errorf("a frozen demand's work leaves the forecast: %+v", fc)
	}
}

func TestBuild_dependencies(t *testing.T) {
	t.Run("RDMPO-B06: Needs and phase dependencies are finish-to-start", func(t *testing.T) {})
	root, g, _ := project(t)
	d := build(t, root, g, &config.Config{}, "")
	want := map[string]bool{"plans/billing.md→plans/portal.md": false, "BLLNG-W01→BLLNG-W02": false}
	for _, dep := range d.Dependencies {
		k := dep.From + "→" + dep.To
		if _, ok := want[k]; ok && dep.Type == "FS" && dep.LagDays == 0 {
			want[k] = true
		}
	}
	for k, ok := range want {
		if !ok {
			t.Errorf("%s is finish-to-start with no lag: %+v", k, d.Dependencies)
		}
	}
}

func TestBuild_releasesMilestonesCalendar(t *testing.T) {
	t.Run("RDMPO-B07: Releases, milestones and the calendar", func(t *testing.T) {})
	root, g, _ := project(t)
	cfg := &config.Config{Roadmap: &config.Roadmap{
		Releases:   []config.RoadmapRelease{{Name: "v2", Target: "2027-03"}},
		Milestones: []config.RoadmapMilestone{{Name: "beta", Date: "2027-02-01", Release: "v2"}},
	}}
	d := build(t, root, g, cfg, "")
	if len(d.Releases) != 2 || d.Releases[0].Name != "v2" || len(d.Releases[0].Plans) != 1 || d.Releases[1].Name != "v3" {
		t.Errorf("the declared release with its plan, then the undeclared one: %+v", d.Releases)
	}
	if !strings.Contains(strings.Join(d.Warnings, "\n"), `release "v3"`) {
		t.Errorf("the undeclared release is warned: %v", d.Warnings)
	}
	if len(d.Milestones) != 1 || d.Milestones[0].Name != "beta" || strings.Join(d.Calendar.Workdays, ",") != "mon,tue,wed,thu,fri" {
		t.Errorf("the milestone and the default calendar: %+v %+v", d.Milestones, d.Calendar)
	}
}

func TestForecast(t *testing.T) {
	t.Run("RDMPO-B08: The forecast walks the remaining work over the working days", func(t *testing.T) {})
	d := &Document{Today: "2026-12-11", Unit: "points", Calendar: boardproto.Calendar{
		Workdays: []string{"mon", "tue", "wed", "thu", "fri"},
		Blocked:  []boardproto.Window{{From: "2026-12-14", To: "2026-12-18"}},
	}}
	d.Tasks = []boardproto.WorkTask{
		{Demand: "D01", State: "done", Weight: 4, DoneAt: "2026-12-10"},
		{Demand: "D01", State: "done", Weight: 4, DoneAt: "2026-12-03"},
		{Demand: "D01", State: "todo", Weight: 10},
	}
	fc := forecast(d, 2, time.Now())
	if fc.Velocity != 4 || fc.Remaining != 10 || fc.Method != ForecastMethod || len(fc.Done) != 2 {
		t.Fatalf("velocity 4 over 10 remaining: %+v", fc)
	}
	// 10 points at 0.8 a working day are 13 working days; the blocked week moves them on.
	if fc.Expected != "2027-01-06" {
		t.Errorf("the expected day walks around the blocked week: %s", fc.Expected)
	}
	empty := forecast(&Document{Today: "2026-12-11", Calendar: d.Calendar, Tasks: []boardproto.WorkTask{{State: "todo", Weight: 5}}}, 2, time.Now())
	if empty.Expected != "" || empty.Remaining != 5 {
		t.Errorf("with nothing done no day is given: %+v", empty)
	}
}

func TestBuild_contracts(t *testing.T) {
	t.Run("RDMPO-B09: The document names what it carries", func(t *testing.T) {})
	root, g, _ := project(t)
	d := build(t, root, g, &config.Config{}, "")
	if d.Protocol != "anchors.roadmap/v1" || d.Contracts["anchors.task"] != "v1" || d.Contracts["anchors.forecast"] != "v1" || len(d.Contracts) != 9 {
		t.Errorf("the protocol and its contracts: %s %v", d.Protocol, d.Contracts)
	}
}

func TestBuild_progressUnreadable(t *testing.T) {
	t.Run("RDMPO-E01: A progress file edited by hand leaves the roadmap with no task and a warning", func(t *testing.T) {})
	root, g, _ := project(t)
	p := progress.Path(root)
	b, _ := os.ReadFile(p)
	if err := os.WriteFile(p, append(b, []byte("edited\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	d := build(t, root, g, &config.Config{}, "")
	if len(d.Tasks) != 0 || len(d.Plans) != 2 || !strings.Contains(strings.Join(d.Warnings, "\n"), "progress:") {
		t.Errorf("no task, the plans, a warning: %d %d %v", len(d.Tasks), len(d.Plans), d.Warnings)
	}
}

func TestBuild_noHistory(t *testing.T) {
	t.Run("RDMPO-E02: A plan with no history has no baseline, an unreadable one is skipped", func(t *testing.T) {})
	root := t.TempDir()
	write(t, root, "plans/a.md", "# A\n\n@target: 2027-05\n")
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "plans/a.md", Kind: mapx.KindPlan}, {ID: "plans/gone.md", Kind: mapx.KindPlan}}}
	d := build(t, root, g, &config.Config{}, "")
	if len(d.Plans) != 1 || d.Plans[0].Target != "2027-05" || d.Plans[0].Baseline != nil {
		t.Errorf("the plan with its target and no baseline, the gone one skipped: %+v", d.Plans)
	}
	r2, g2, _ := project(t)
	if p := planOf(build(t, r2, g2, &config.Config{}, "no-such-rev"), "plans/billing.md"); p.Baseline != nil {
		t.Errorf("an unknown revision gives no baseline: %+v", p.Baseline)
	}
}

func TestBuild_releaseGroup(t *testing.T) {
	t.Run("RDMPO-B10: A release reads its work through its group, and tasks and phases carry their groups", func(t *testing.T) {})
	root, g, _ := project(t)
	if err := progress.Update(root, "", func(f *progress.File) error {
		gid, err := f.AddGroup("1.0.1", "")
		if err != nil {
			return err
		}
		if err := f.SetRelease(gid, "v2"); err != nil {
			return err
		}
		d := f.Demands[0]
		if _, err := f.Put(gid, d.ID+"-W01"); err != nil {
			return err
		}
		return f.SetSpent(d.Stages[0].Tasks[0].ID, 4)
	}); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Roadmap: &config.Roadmap{Releases: []config.RoadmapRelease{{Name: "v2", Target: "2027-03"}}}}
	d := build(t, root, g, cfg, "")
	r := d.Releases[0]
	if r.Group != "G-01" || r.Work == nil || r.Work.Done != 3 || r.Work.Total != 6 || r.Work.Spent != 4 || r.Work.SpentEstimate != 3 ||
		r.Actual == nil || r.Actual.Start != "2026-12-01" || r.Actual.End != "" {
		t.Errorf("the release's work, effort and real dates through its group: %+v %+v %+v", r, r.Work, r.Actual)
	}
	for _, tk := range d.Tasks {
		if tk.Title == "invoice model" && (tk.Spent != 4 || len(tk.Groups) != 1 || tk.Groups[0] != "G-01") {
			t.Errorf("the task carries its effort and its group: %+v", tk)
		}
	}
	for _, ph := range d.Phases {
		if ph.Code == "BLLNG-W01" && (len(ph.Groups) != 1 || ph.Groups[0] != "G-01") {
			t.Errorf("the phase carries its stage's group: %+v", ph)
		}
		if ph.Code == "BLLNG-W02" && len(ph.Groups) != 0 {
			t.Errorf("a phase in no group carries none: %+v", ph)
		}
	}
}

func TestWorkTasksOneWay(t *testing.T) {
	t.Run("RDMPO-B11: The progress tasks are read one way", func(t *testing.T) {})
	f := &progress.File{Unit: "points"}
	d, _ := f.AddDemand("Base", "plans/01-base.md")
	a, _ := f.AddTask(d, "first", 2, false)
	_ = f.Done(a, "w", "2026-12-03", 0)
	got := WorkTasks(f)
	if len(got) != 1 || got[0].Plan != "plans/01-base.md" || got[0].State != "done" || got[0].DoneAt != "2026-12-03" || got[0].Weight != 2 {
		t.Errorf("the task as the roadmap lists it: %+v", got)
	}
	if WorkTasks(nil) != nil {
		t.Error("no file, no task")
	}
}

func TestTallyInTheRoadmap(t *testing.T) {
	t.Run("RDMPO-B12: A plan's judgments weigh in the roadmap as in the progress", func(t *testing.T) {})
	f := &progress.File{Unit: "points"}
	d, _ := f.AddDemand("Base", "plans/base.md")
	_, _ = f.SetTally(d, "judgment", 3, 1, 0.5)
	got := WorkTasks(f)
	if len(got) != 1 || got[0].Weight != 2 || got[0].Tally == nil || got[0].Tally.Open != 3 || got[0].Tally.Each != 0.5 || got[0].DoneWeight() != 0.5 {
		t.Errorf("weight 2, half a point done: %+v %+v", got, got[0].Tally)
	}
}
