// @anchors
//   code: PRTSG
//   ref: DMLDD

package progress

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func sample(t *testing.T) *File {
	t.Helper()
	f := &File{Unit: "hours"}
	d, _ := f.AddDemand("Checkout", "plans/0012-checkout.md")
	must := func(_ string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(f.AddTask(d, "kick-off", 1, false))
	s, _ := f.AddStage(d, "Payment")
	must(f.AddTask(s, "cart spec", 3, false))
	must(f.AddTask(s, "cart code", 2, false))
	must(f.AddTask(s, "payment provider", 8, false))
	must(f.AddTask(s, "refund rules", 5, false))
	must(f.AddTask(s, "legacy docs", 1, true))
	if err := f.Done("CHCKT-K02", "agent-a", "2026-10-12", 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Done("CHCKT-K03", "agent-b", "2026-10-12", 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Start("CHCKT-K04", "agent-c", "2026-10-12", false); err != nil {
		t.Fatal(err)
	}
	if err := f.Cancel("CHCKT-K05", "the provider covers it"); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestRender_readsBack(t *testing.T) {
	t.Run("DMLDD-B01: The file is rendered and read back", func(t *testing.T) {})
	out := Render(sample(t))
	for _, want := range []string{
		headerLine + "\n# Progress — 33% (5/15 hours)\n",
		"## CHCKT — Checkout (plan: plans/0012-checkout.md) — 33% (5/15)\n- [ ] CHCKT-K01 — kick-off · 1\n### CHCKT-W01 — Payment — 35% (5/14)\n",
		"- [x] CHCKT-K02 — cart spec · 3 · done 2026-10-12 by agent-a\n",
		"- [~] CHCKT-K04 — payment provider · 8 · doing since 2026-10-12 by agent-c\n",
		"- [-] CHCKT-K05 — refund rules · 5 · cancelled: the provider covers it\n",
		"- [ ] CHCKT-K06 — legacy docs · 1 (estimate)\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if !sumRE.MatchString(strings.TrimRight(out[strings.LastIndex(strings.TrimRight(out, "\n"), "\n")+1:], "\n")) {
		t.Errorf("the last line is the sum:\n%s", out)
	}
	back, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if Render(back) != out {
		t.Errorf("parsing gives back the same file:\n%s\n---\n%s", out, Render(back))
	}
	if crlf, err := Parse(strings.ReplaceAll(out, "\n", "\r\n")); err != nil || Render(crlf) != out {
		t.Errorf("CRLF line endings read the same: %v", err)
	}
}

func TestTotals_weights(t *testing.T) {
	t.Run("DMLDD-B02: Progress counts the done weight over the weight not cancelled", func(t *testing.T) {})
	tasks := []*Task{{Weight: 3, State: Done}, {Weight: 2, State: Done}, {Weight: 8, State: Doing}, {Weight: 5, State: Cancelled}}
	done, total := Totals(tasks)
	if done != 5 || total != 13 || Percent(done, total) != "38%" {
		t.Errorf("%v/%v %s", done, total, Percent(done, total))
	}
	if Percent(0, 0) != "—" {
		t.Error("nothing counted is a dash")
	}
}

func TestIDs_inOrder(t *testing.T) {
	t.Run("DMLDD-B03: Records are numbered in order, under the demand's code", func(t *testing.T) {})
	f := &File{}
	d, _ := f.AddDemand("A", "")
	s1, _ := f.AddStage(d, "one")
	s2, _ := f.AddStage(d, "two")
	t1, _ := f.AddTask(s1, "a", 1, false)
	t2, _ := f.AddTask(d, "b", 1, false)
	t3, _ := f.AddTask(s2, "c", 1, false)
	if got := []string{d, s1, s2, t1, t2, t3}; !reflect.DeepEqual(got, []string{"AXXXX", "AXXXX-W01", "AXXXX-W02", "AXXXX-K01", "AXXXX-K02", "AXXXX-K03"}) {
		t.Errorf("ids %v", got)
	}
	if _, err := f.AddTask(d, "zero", 0, false); err == nil {
		t.Error("a task needs a positive weight")
	}
	if d2, _ := f.AddDemand("B", ""); d2 != "BXXXX" {
		t.Errorf("second demand %s", d2)
	}
	if d3, _ := f.AddDemand("A", ""); d3 == d || Kind(d3) != KindDemand {
		t.Errorf("a code the file holds is not given again: %s", d3)
	}
	for _, title := range []string{"(duplicate of another, opened by mistake)", "— · —", "ção"} {
		if id, _ := f.AddDemand(strings.ReplaceAll(title, " · ", " "), ""); Kind(id) != KindDemand {
			t.Errorf("a code from %q reads back: %q", title, id)
		}
	}
	for id, want := range map[string]string{"G-01": KindGroup, "CHKOP": KindDemand, "CHKOP-W01": KindStage, "CHKOP-K12": KindTask, "D01.T1": "", "chkop": ""} {
		if Kind(id) != want {
			t.Errorf("Kind(%s) = %q, want %q", id, Kind(id), want)
		}
	}
}

func TestTask_states(t *testing.T) {
	t.Run("DMLDD-B04: A task moves through its states", func(t *testing.T) {})
	f := &File{}
	d, _ := f.AddDemand("A", "")
	id, _ := f.AddTask(d, "x", 2, true)
	if err := f.Start(id, "a1", "2026-10-12", false); err != nil {
		t.Fatal(err)
	}
	if err := f.Start(id, "a2", "2026-10-12", false); err == nil || !strings.Contains(err.Error(), "held by a1") {
		t.Errorf("another agent is refused: %v", err)
	}
	if err := f.Start(id, "a2", "2026-10-13", true); err != nil || f.Task(id).By != "a2" {
		t.Errorf("taken over: %v", err)
	}
	if err := f.Done(id, "a2", "2026-10-14", 0); err != nil || f.Task(id).State != Done || f.Task(id).At != "2026-10-14" {
		t.Errorf("done: %v %+v", err, f.Task(id))
	}
	if err := f.Reopen(id); err != nil || f.Task(id).State != Todo || f.Task(id).By != "" {
		t.Errorf("reopened: %+v", f.Task(id))
	}
	if err := f.Cancel(id, "out of scope"); err != nil || f.Task(id).Reason != "out of scope" {
		t.Errorf("cancelled: %+v", f.Task(id))
	}
	if err := f.Done(id, "a", "x", 0); err == nil {
		t.Error("a cancelled task is reopened before it is done")
	}
	if err := f.Weigh(id, 5); err != nil || f.Task(id).Weight != 5 || f.Task(id).Estimate {
		t.Errorf("weighed: %+v", f.Task(id))
	}
	if len(f.AllTasks()) != 1 {
		t.Error("nothing is deleted")
	}
}

func TestUpdate_concurrentChangesAreKept(t *testing.T) {
	t.Run("DMLDD-B05: Changes made at once are all kept", func(t *testing.T) {})
	root := t.TempDir()
	if err := Update(root, "points", func(f *File) error { _, err := f.AddDemand("A", ""); return err }); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Update(root, "points", func(f *File) error { _, err := f.AddTask("AXXXX", "task", 1, false); return err })
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	f, err := Load(root)
	if err != nil || len(f.AllTasks()) != 20 {
		t.Errorf("kept %d of 20: %v", len(f.AllTasks()), err)
	}
	if empty, err := Load(t.TempDir()); err != nil || len(empty.Demands) != 0 {
		t.Error("an absent file is an empty one")
	}
}

func TestSummary_demandsAndStages(t *testing.T) {
	t.Run("DMLDD-B06: The summary shows demands and stages, not tasks", func(t *testing.T) {})
	f := sample(t)
	b, _ := f.AddDemand("Bugs", "")
	_, _ = f.AddTask(b, "flaky", 1, false)
	rows := Summary(f)
	if len(rows) != 3 || rows[0].ID != "CHCKT" || rows[1].ID != "CHCKT-W01" || !rows[1].Stage || rows[2].ID != b {
		t.Fatalf("rows %+v", rows)
	}
	if rows[0].Percent != "33%" || rows[0].Open != 3 || rows[0].Doing != 1 || rows[0].Estimate != 1 || rows[2].Open != 1 {
		t.Errorf("rows %+v", rows)
	}
}

func TestMerge_byID(t *testing.T) {
	t.Run("DMLDD-B07: Two branches merge by id", func(t *testing.T) {})
	base := &File{}
	d, _ := base.AddDemand("A", "")
	_, _ = base.AddTask(d, "first", 1, false)
	clone := func() *File { f, _ := Parse(Render(base)); return f }
	ours, theirs := clone(), clone()
	_ = ours.Done("AXXXX-K01", "a", "2026-10-12", 0)
	_, _ = ours.AddTask(d, "ours", 2, false)
	_, _ = theirs.AddTask(d, "theirs", 3, false)
	s, _ := theirs.AddStage(d, "later")
	_, _ = theirs.AddTask(s, "staged", 1, false)
	m := Merge(base, ours, theirs)
	if m.Task("AXXXX-K01").State != Done {
		t.Error("done beats open")
	}
	titles := map[string]string{}
	for _, task := range m.AllTasks() {
		titles[task.ID] = task.Title
	}
	if titles["AXXXX-K02"] != "ours" || titles["AXXXX-K03"] != "theirs" || len(m.Demand("AXXXX").Stages) != 1 {
		t.Errorf("both kept, theirs renumbered, their stage joined: %v", titles)
	}
	if _, err := Parse(Render(m)); err != nil {
		t.Errorf("the merge renders a readable file: %v", err)
	}
	if !IsFile(Render(m)) || IsFile("# Progress\n") {
		t.Error("the file is recognized by its header")
	}
}

func TestPlanDemand(t *testing.T) {
	t.Run("DMLDD-B08: A plan becomes a demand, under its code and its phases' codes", func(t *testing.T) {})
	f := &File{}
	plan := "<!-- @anchors\n  code: CHKPL\n-->\n# Checkout\n\n## CHKPL-W01 — Foundation\n\n## CHKPL-W02 — Payment\n"
	id, err := f.PlanDemand("plans/0012.md", plan, "")
	if err != nil {
		t.Fatal(err)
	}
	d := f.Demand(id)
	if id != "CHKPL" || d.Title != "Checkout" || d.Plan != "plans/0012.md" || len(d.Stages) != 2 || d.Stages[1].ID != "CHKPL-W02" || d.Stages[1].Title != "Payment" {
		t.Errorf("demand %s %+v %+v", id, d, d.Stages[1])
	}
	if s, _ := f.AddStage(id, "later"); s != "CHKPL-W03" {
		t.Errorf("a stage the plan does not declare takes the next number: %s", s)
	}
	if t1, _ := f.AddTask("CHKPL-W01", "x", 1, false); t1 != "CHKPL-K01" {
		t.Errorf("a task: %s", t1)
	}
	// A plan with no header code takes the code its phases carry.
	g := &File{}
	if id, _ := g.PlanDemand("plans/x.md", "# X\n\n## FNDTN-W01 — Base\n", ""); id != "FNDTN" || g.Demand(id).Stages[0].ID != "FNDTN-W01" {
		t.Errorf("phases' code: %s %+v", id, g.Demand(id))
	}
	if _, err := f.PlanDemand("plans/0012.md", plan, ""); err == nil {
		t.Error("a tracked plan is refused")
	}
}

func TestMigrateProject(t *testing.T) {
	t.Run("DMLDD-B09: Per-plan progress files are migrated", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(root, "plans", "0001-x.md"), []byte("# X\n"), 0o644)
	legacy := "<!-- anchors:progress -->\n\n# Progress — XXXXX\n\n## XXXXX-W01 — Base\n\n- [x] `a.spec.md` — done\n- [ ] `b.spec.md` — open\n- [ ] TODO: one item per spec\n"
	_ = os.WriteFile(filepath.Join(root, "plans", "0001-x-progress.md"), []byte(legacy), 0o644)
	if m, err := MigrateProject(root, "", "2026-10-12", true); err != nil || len(m) != 1 || m[0].Tasks != 2 {
		t.Fatalf("dry run: %+v %v", m, err)
	}
	if _, err := os.Stat(Path(root)); err == nil {
		t.Error("a dry run writes nothing")
	}
	m, err := MigrateProject(root, "", "2026-10-12", false)
	if err != nil || len(m) != 1 || m[0].Done != 1 {
		t.Fatalf("%+v %v", m, err)
	}
	f, _ := Load(root)
	d := f.Demands[0]
	if d.Plan != "plans/0001-x.md" || d.Title != "X" || len(d.Stages) != 1 || len(d.Stages[0].Tasks) != 2 || !d.Stages[0].Tasks[0].Estimate || d.Stages[0].Tasks[0].State != Done {
		t.Errorf("demand %+v", d)
	}
	if _, err := os.Stat(filepath.Join(root, "plans", "0001-x-progress.md")); err == nil {
		t.Error("the per-plan file is deleted")
	}
}

func TestParse_handEditRefused(t *testing.T) {
	t.Run("DMLDD-E01: A hand edit is refused", func(t *testing.T) {})
	root := t.TempDir()
	if err := Update(root, "", func(f *File) error { _, err := f.AddDemand("A", ""); return err }); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Path(root))
	edited := strings.Replace(string(b), "## AXXXX — A", "## AXXXX — B", 1)
	_ = os.WriteFile(Path(root), []byte(edited), 0o644)
	if _, err := Load(root); !errors.Is(err, ErrEdited) {
		t.Errorf("read: %v", err)
	}
	if err := Update(root, "", func(f *File) error { return nil }); !errors.Is(err, ErrEdited) {
		t.Errorf("change: %v", err)
	}
	if after, _ := os.ReadFile(Path(root)); string(after) != edited {
		t.Error("nothing is written over a hand edit")
	}
}

func TestChanges_refused(t *testing.T) {
	t.Run("DMLDD-E02: What the format cannot read back is refused", func(t *testing.T) {})
	f := &File{}
	if _, err := f.AddDemand("a · b", ""); err == nil {
		t.Error("the separator is refused")
	}
	d, _ := f.AddDemand("A", "")
	id, _ := f.AddTask(d, "x", 1, false)
	if err := f.Cancel(id, " "); err == nil {
		t.Error("an empty reason is refused")
	}
	if err := f.Done("ZZZZZ-K01", "a", "x", 0); err == nil || !strings.Contains(err.Error(), "no task ZZZZZ-K01") {
		t.Errorf("an unknown task: %v", err)
	}
}

func TestTask_since(t *testing.T) {
	t.Run("DMLDD-B10: A task in progress says when it was started", func(t *testing.T) {})
	f := &File{}
	id, _ := f.AddDemand("A", "")
	tid, _ := f.AddTask(id, "x", 1, false)
	if err := f.Start(tid, "a", "2026-10-12 21:31", false); err != nil {
		t.Fatal(err)
	}
	g, err := Parse(Render(f))
	if err != nil {
		t.Fatal(err)
	}
	at, ok := g.Task(tid).Since()
	if !ok || at.Format(StartedAt) != "2026-10-12 21:31" || !strings.Contains(Render(g), "doing since 2026-10-12 21:31 by a") {
		t.Errorf("the minute is kept: %v %v\n%s", at, ok, Render(g))
	}
	old := &Task{At: "2026-10-12"}
	if at, ok := old.Since(); !ok || at.Format(StartedAt) != "2026-10-12 00:00" {
		t.Errorf("a date alone counts from the start of its day: %v %v", at, ok)
	}
	text := strings.Replace(Render(g), "2026-10-12 21:31", "2026-10-12", 1)
	if _, err := Parse(fixSum(text)); err != nil {
		t.Errorf("a line with only the date still reads: %v", err)
	}
}

// fixSum gives a text edited by a test the sum Anchors would have written.
func fixSum(text string) string {
	i := strings.LastIndex(text, "<!-- anchors:progress sum=")
	content := text[:i]
	return content + "<!-- anchors:progress sum=" + sumOf(content) + " -->\n"
}

func TestRename(t *testing.T) {
	t.Run("DMLDD-B11: A demand, a stage or a task is renamed", func(t *testing.T) {})
	f := &File{}
	id, _ := f.AddDemand("A", "")
	sid, _ := f.AddStage(id, "Sob demanda")
	tid, _ := f.AddTask(sid, "x", 1, false)
	if err := f.Done(tid, "a", "2026-10-13", 0); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{id, "Checkout"}, {sid, "Não planejadas"}, {tid, "y"}} {
		if err := f.Rename(c[0], c[1]); err != nil {
			t.Fatalf("%s: %v", c[0], err)
		}
	}
	g, err := Parse(Render(f))
	if err != nil {
		t.Fatal(err)
	}
	d := g.Demand(id)
	task := g.Task(tid)
	if d.Title != "Checkout" || d.Stages[0].Title != "Não planejadas" || d.Stages[0].ID != sid || task.Title != "y" || task.State != Done || task.By != "a" {
		t.Errorf("renamed, the rest kept: %+v %+v", d, task)
	}
	if err := f.Rename("ZZZZZ", "z"); err == nil {
		t.Error("an id that names nothing is refused")
	}
	if err := f.Rename(tid, "a · b"); err == nil {
		t.Error("a title with the separator is refused, as a new one")
	}
}

func TestMarkUnplanned(t *testing.T) {
	t.Run("DMLDD-B12: A task is marked unplanned", func(t *testing.T) {})
	f := &File{}
	id, _ := f.AddDemand("A", "")
	sid, _ := f.AddStage(id, "S")
	t1, _ := f.AddTask(sid, "fix", 2, false)
	t2, _ := f.AddTask(sid, "helper", 3, true)
	t3, _ := f.AddTask(sid, "gone", 5, false)
	_, _ = f.AddTask(sid, "planned", 10, false)
	for _, x := range []string{t1, t2, t3} {
		if err := f.MarkUnplanned(x, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Cancel(t3, "no need"); err != nil {
		t.Fatal(err)
	}
	text := Render(f)
	if !strings.Contains(text, "fix · 2 (unplanned)") || !strings.Contains(text, "helper · 3 (estimate, unplanned)") {
		t.Errorf("the marks in the lines:\n%s", text)
	}
	g, err := Parse(text)
	if err != nil || !g.Task(t1).Unplanned || !g.Task(t2).Unplanned || !g.Task(t2).Estimate {
		t.Fatalf("read back: %v", err)
	}
	if rows := Summary(g); rows[0].Unplanned != 5 || rows[1].Unplanned != 5 {
		t.Errorf("the unplanned weight, cancelled left out: %+v", rows)
	}
	if err := g.MarkUnplanned(t1, false); err != nil || g.Task(t1).Unplanned {
		t.Errorf("the mark comes off: %v", err)
	}
	base, _ := Parse(text)
	ours, _ := Parse(text)
	theirs, _ := Parse(text)
	_ = theirs.MarkUnplanned(t1, false)
	merged := Merge(base, ours, theirs)
	if merged.Task(t1).Unplanned {
		t.Error("the merge keeps the side that changed the mark")
	}
	bad := strings.Replace(text, "fix · 2 (unplanned)", "fix · 2 (urgent)", 1)
	if _, err := Parse(fixSum(bad)); err == nil || !strings.Contains(err.Error(), `"urgent"`) {
		t.Errorf("an unknown mark is refused, named: %v", err)
	}
	if !strings.Contains(UnplannedAdvice, "--unplanned") {
		t.Error("the advice says the command")
	}
}

func TestMoveAndDropStage(t *testing.T) {
	t.Run("DMLDD-B13: A task moves within its demand, and an empty stage is removed", func(t *testing.T) {})
	f := &File{}
	id, _ := f.AddDemand("A", "")
	s1, _ := f.AddStage(id, "Payment")
	_, _ = f.AddTask(s1, "refunds", 5, false)
	found, _ := f.AddStage(id, "Found on the way")
	tid, _ := f.AddTask(found, "fix the parser", 2, false)
	_ = f.MarkUnplanned(tid, true)
	_ = f.Done(tid, "a", "2026-10-13", 0)
	other, _ := f.AddDemand("B", "")
	if err := f.Relocate(tid, s1); err != nil {
		t.Fatal(err)
	}
	g, err := Parse(Render(f))
	if err != nil {
		t.Fatalf("%v\n%s", err, Render(f))
	}
	st := g.Demand(id).Stages[0]
	if len(st.Tasks) != 2 || st.Tasks[1].ID != tid || st.Tasks[1].State != Done || !st.Tasks[1].Unplanned || len(g.Demand(id).Stages[1].Tasks) != 0 {
		t.Errorf("moved to the stage, kept: %+v", st.Tasks)
	}
	if err := f.Relocate(tid, id); err != nil || len(f.Demand(id).Tasks) != 1 {
		t.Errorf("to the demand itself: %v", err)
	}
	if err := f.Relocate(tid, other); err == nil {
		t.Error("another demand is refused")
	}
	if err := f.DropStage(s1); err == nil {
		t.Error("a stage still holding a task is refused")
	}
	if err := f.DropStage(found); err != nil || len(f.Demand(id).Stages) != 1 {
		t.Errorf("the empty stage goes: %v", err)
	}
	if _, err := Parse(Render(f)); err != nil {
		t.Errorf("the file still reads: %v", err)
	}
}

func TestLoad_frozenPlans(t *testing.T) {
	t.Run("DMLDD-B14: A frozen plan's demand is out of the count", func(t *testing.T) {})
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("anchors.yaml", "version: 8\nlayers: {}\nfrozen_paths:\n  - freeze: \"out of the plan\"\n    paths: [\"plans/ir/**\"]\n")
	write("plans/ir/tax.md", "# tax\n")
	write("plans/later.md", "<!-- @anchors\n  code: LATRP\n  frozen: the provider is not chosen\n-->\n# later\n")
	write("plans/now.md", "<!-- @anchors\n  code: NOWPL\n-->\n# now\n")
	f := &File{Unit: "hours"}
	for _, plan := range []string{"plans/ir/tax.md", "plans/later.md", "plans/now.md"} {
		d, _ := f.AddDemand(plan, plan)
		if _, err := f.AddTask(d, "work", 2, false); err != nil {
			t.Fatal(err)
		}
	}
	text := Render(f)
	write(FileName, text)
	got, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got.Demands[0].Frozen != "out of the plan" || got.Demands[1].Frozen != "the provider is not chosen" || got.Demands[2].Frozen != "" {
		t.Errorf("the freezes: %q %q %q", got.Demands[0].Frozen, got.Demands[1].Frozen, got.Demands[2].Frozen)
	}
	if _, total := Totals(got.CountedTasks()); total != 2 {
		t.Errorf("only the live demand counts: %v", total)
	}
	if rows := Summary(got); rows[0].Frozen == "" || rows[2].Frozen != "" {
		t.Errorf("the rows carry the freeze: %+v", rows)
	}
	body := func(s string) string {
		return regexp.MustCompile(`(?m)^(# Progress — |<!-- anchors:progress sum=).*$`).ReplaceAllString(s, "")
	}
	rendered := Render(got)
	if body(rendered) != body(text) || strings.Contains(rendered, "out of the plan") {
		t.Errorf("the freeze is never written into the file:\n%s\n---\n%s", rendered, text)
	}
	if !strings.Contains(rendered, "(0/2 hours · ") || !strings.Contains(rendered, " frozen)\n") {
		t.Errorf("the total counts as the views do, the frozen weight beside it:\n%s", rendered)
	}
	if back, err := Parse(rendered); err != nil || back.Unit != "hours" {
		t.Errorf("the total line reads back its unit: %v", err)
	}
}

func TestSettled(t *testing.T) {
	t.Run("DMLDD-B15: A demand with nothing in motion is settled", func(t *testing.T) {})
	f := &File{Unit: "hours"}
	mk := func(states ...State) *Demand {
		d, _ := f.AddDemand("d", "")
		for range states {
			if _, err := f.AddTask(d, "t", 1, false); err != nil {
				t.Fatal(err)
			}
		}
		dm := f.Demand(d)
		for i, st := range states {
			dm.Tasks[i].State = st
		}
		return dm
	}
	for _, c := range []struct {
		d    *Demand
		want bool
	}{
		{mk(Done, Done), true},
		{mk(Todo, Todo), true},
		{mk(Doing, Todo), false},
		{mk(Done, Todo), false},
	} {
		if got := c.d.Settled(); got != c.want {
			t.Errorf("%s settled = %v, want %v", c.d.ID, got, c.want)
		}
	}
	for _, r := range Summary(f) {
		if r.Settled() != f.Demand(r.ID).Settled() {
			t.Errorf("the row and the demand agree: %s", r.ID)
		}
	}
}

func TestReplanAndFollowMoves(t *testing.T) {
	t.Run("DMLDD-B16: A demand points at another plan, by hand or by the plan's move", func(t *testing.T) {})
	f := &File{}
	id, _ := f.AddDemand("Videos", "plans/review/videos.md")
	sid, _ := f.AddStage(id, "Fase 1")
	if _, err := f.AddTask(sid, "x", 1, false); err != nil {
		t.Fatal(err)
	}
	said := f.FollowMoves(map[string]string{"plans/review/videos.md": "plans/videos.md", "plans/other.md": "plans/x.md"})
	if d := f.Demand(id); d.Plan != "plans/videos.md" || len(said) != 1 || said[0] != id+": plans/review/videos.md → plans/videos.md" {
		t.Errorf("the demand follows its plan's move and says so: %+v %v", d, said)
	}
	if err := f.Replan(id, "plans/videos-v2.md"); err != nil || f.Demand(id).Plan != "plans/videos-v2.md" || len(f.Demand(id).Stages) != 1 {
		t.Errorf("replan points at the new plan and keeps the stages: %v %+v", err, f.Demand(id))
	}
	if err := f.Replan("ZZZZZ", "plans/x.md"); err == nil {
		t.Error("an unknown demand is refused")
	}
	if err := f.Replan(id, " "); err == nil {
		t.Error("an empty plan is refused")
	}
	again := Render(f)
	g, err := Parse(again)
	if err != nil || g.Demand(id).Plan != "plans/videos-v2.md" {
		t.Errorf("the new plan is written and read back: %v %+v", err, g)
	}
}

func TestDropDemand(t *testing.T) {
	t.Run("DMLDD-B17: A demand with no task is removed, and stays removed across a merge", func(t *testing.T) {})
	base := &File{}
	kept, _ := base.AddDemand("Kept", "plans/a.md")
	_, _ = base.AddTask(kept, "work", 1, false)
	empty, _ := base.AddDemand("Born by mistake", "plans/b.md")
	_, _ = base.AddStage(empty, "Phase 1")
	clone := func() *File { f, _ := Parse(Render(base)); return f }

	f := clone()
	if err := f.DropDemand(kept); err == nil || !strings.Contains(err.Error(), "task") {
		t.Errorf("a demand holding a task is refused, saying why: %v", err)
	}
	if err := f.DropDemand("ZZZZZ"); err == nil {
		t.Error("an unknown demand is refused")
	}
	if err := f.DropDemand(empty); err != nil || f.Demand(empty) != nil || f.Demand(kept) == nil {
		t.Errorf("an empty demand goes, its empty stages with it: %v %+v", err, f.Demands)
	}
	if g, err := Parse(Render(f)); err != nil || g.Demand(empty) != nil {
		t.Errorf("the removal is written and read back: %v", err)
	}

	// Ours dropped it, theirs left it as it was: it stays dropped — either way round.
	if m := Merge(clone(), f, clone()); m.Demand(empty) != nil || m.Demand(kept) == nil {
		t.Errorf("a demand ours dropped stays dropped: %+v", m.Demands)
	}
	ours := clone()
	if m := Merge(clone(), ours, f); m.Demand(empty) != nil || m.Demand(kept) == nil {
		t.Errorf("a demand theirs dropped stays dropped: %+v", m.Demands)
	}
	// Theirs gave it work meanwhile: the work is never lost to the drop.
	worked := clone()
	_, _ = worked.AddTask(empty, "found work", 2, false)
	if m := Merge(clone(), f, worked); m.Demand(empty) == nil || len(m.Demand(empty).AllTasks()) != 1 {
		t.Errorf("a demand given work on the other side comes back with it: %+v", m.Demands)
	}
	worked = clone()
	_, _ = worked.AddTask(empty, "found work", 2, false)
	if m := Merge(clone(), worked, f); m.Demand(empty) == nil || len(m.Demand(empty).AllTasks()) != 1 {
		t.Errorf("our work on a demand theirs dropped is kept: %+v", m.Demands)
	}
}

func TestOnePlanOneDemand(t *testing.T) {
	t.Run("DMLDD-B18: A plan is developed by one demand", func(t *testing.T) {})
	f := &File{}
	first, _ := f.AddDemand("Gates", "plans/18-gates.md")
	second, _ := f.AddDemand("Gates again", "")
	if err := f.Replan(second, "./plans//18-gates.md"); err == nil || !strings.Contains(err.Error(), first) {
		t.Errorf("a plan another demand develops is refused, naming it — the path compared as written clean: %v", err)
	}
	if err := f.Replan(second, "./plans/19-portal.md"); err != nil || f.Demand(second).Plan != "plans/19-portal.md" {
		t.Errorf("the plan is kept clean: %v %+v", err, f.Demand(second))
	}
	if err := f.Replan(first, "plans/18-gates.md"); err != nil {
		t.Errorf("a demand replanned to its own plan is no conflict: %v", err)
	}
	if _, err := f.PlanDemand("./plans/19-portal.md", "# Portal\n", ""); err == nil || !strings.Contains(err.Error(), second) {
		t.Errorf("a new plan already developed is refused however its path is written: %v", err)
	}
}

func TestLooseDemands(t *testing.T) {
	t.Run("DMLDD-B19: A demand whose plan is gone, or developed by another, is loose", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "plans", "here.md"), []byte("# Here\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := &File{}
	here, _ := f.AddDemand("Here", "plans/here.md")
	gone, _ := f.AddDemand("Gone", "plans/gone.md")
	_, _ = f.AddDemand("No plan", "")
	// A file written before this rule may hold two demands on one plan.
	twice, _ := f.AddDemand("Twice", "plans/here.md")
	got := LooseDemands(f, root)
	if len(got) != 2 || got[0].Demand != gone || got[0].Shared != "" || got[1].Demand != twice || got[1].Shared != here {
		t.Fatalf("the gone plan and the shared one are loose, nothing else: %+v", got)
	}
	if s := got[0].String(); !strings.Contains(s, "does not exist") || !strings.Contains(s, "progress drop "+gone) {
		t.Errorf("a gone plan says so, with the way out: %s", s)
	}
	if s := got[1].String(); !strings.Contains(s, here) || !strings.Contains(s, "progress drop "+twice) {
		t.Errorf("a shared plan names the first demand, with the way out: %s", s)
	}
}

func TestPlanClosed(t *testing.T) {
	t.Run("DMLDD-B20: A plan whose work is over, or frozen, is closed", func(t *testing.T) {})
	f := &File{}
	done, _ := f.AddDemand("Done", "plans/done.md")
	a, _ := f.AddTask(done, "first", 1, false)
	b, _ := f.AddTask(done, "dropped", 2, false)
	_ = f.Done(a, "agent:x", "2026-12-12", 0)
	_ = f.Cancel(b, "not needed")
	open, _ := f.AddDemand("Open", "plans/open.md")
	c, _ := f.AddTask(open, "first", 1, false)
	d, _ := f.AddTask(open, "second", 1, false)
	_ = f.Done(c, "agent:x", "2026-12-12", 0)
	_ = d
	_, _ = f.AddDemand("Empty", "plans/empty.md")
	frozen, _ := f.AddDemand("Frozen", "plans/frozen.md")
	_, _ = f.AddTask(frozen, "never", 1, false)
	f.Demand(frozen).Frozen = "frozen: paused"
	for plan, want := range map[string]bool{
		"plans/done.md": true, "plans/frozen.md": true,
		"plans/open.md": false, "plans/empty.md": false, "plans/none.md": false,
	} {
		if got := f.PlanClosed(plan); got != want {
			t.Errorf("PlanClosed(%s) = %v, want %v", plan, got, want)
		}
	}
	var none *File
	if none.PlanClosed("plans/done.md") {
		t.Error("no progress file closes no plan")
	}
}

func TestUpgrade_v1ToCodes(t *testing.T) {
	t.Run("DMLDD-B21: A file of format v1 is converted to the codes", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	plan := "<!-- @anchors\n  code: CHKOP\n-->\n# Checkout\n\n## CHKOP-W01 — Foundation\n"
	if err := os.WriteFile(filepath.Join(root, "plans", "chk.md"), []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	content := headerLineV1 + "\n# Progress — 50% (1/2 points)\n\n" +
		"## D01 — Checkout (plan: plans/chk.md) — 50% (1/2)\n" +
		"### D01.S1 — CHKOP-W01 — Foundation — 100% (1/1)\n- [x] D01.T1 — cart · 1 · done 2026-10-12 by a\n" +
		"### D01.S2 — Extra — 0% (0/1)\n- [ ] D01.T2 — more · 1\n" +
		"### D01.S3 — W04 — By number — — (0/0)\n\n" +
		"## D02 — Bugs — — (0/0)\n\n"
	if err := os.WriteFile(Path(root), []byte(content+"<!-- anchors:progress sum="+sumOf(content)+" -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if f.Legacy() || f.Demands[0].ID != "CHKOP" || f.Demands[1].ID != "BGSUX" {
		t.Fatalf("demands %s %s", f.Demands[0].ID, f.Demands[1].ID)
	}
	st := f.Demands[0].Stages
	if st[0].ID != "CHKOP-W01" || st[0].Title != "Foundation" || st[1].ID != "CHKOP-W05" || st[2].ID != "CHKOP-W04" || st[2].Title != "By number" || st[1].Tasks[0].ID != "CHKOP-K02" || f.Task("CHKOP-K01").State != Done {
		t.Errorf("stages %+v %+v", st[0], st[1])
	}
	// Any other command writes it back in v1, as it was read, its changes under the old ids.
	orig, _ := os.ReadFile(Path(root))
	if err := Update(root, "", func(*File) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(Path(root)); string(b) != string(orig) {
		t.Errorf("written back the same:\n%s\n---\n%s", orig, b)
	}
	if err := Update(root, "", func(f *File) error {
		if _, err := f.AddGroup("x", ""); err == nil {
			t.Error("a v1 file holds no group")
		}
		s, _ := f.AddStage("CHKOP", "Later")
		_, err := f.AddTask(s, "late", 1, false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(Path(root)); !strings.Contains(string(b), "### D01.S4 — Later — 0% (0/1)\n- [ ] D01.T3 — late · 1\n") || !IsLegacyFile(string(b)) {
		t.Errorf("a stage added under the old ids:\n%s", b)
	}
	if _, err := os.Stat(filepath.Join(root, RenamesFile)); err == nil {
		t.Error("nothing is recorded until the conversion")
	}
	if f, _ := Load(root); f.Task("CHKOP-K03") == nil || f.Demand("CHKOP").Stages[3].ID != "CHKOP-W06" {
		t.Errorf("read again, the same codes: %+v", f.Demand("CHKOP").Stages)
	}
	// The conversion writes the codes and records the way.
	if err := Convert(root, ""); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Path(root))
	if !strings.HasPrefix(string(b), headerLine) || strings.Contains(string(b), "D01") {
		t.Errorf("written in v2:\n%s", b)
	}
	rec := RecordedRenames(root)
	if rec["D01"] != "CHKOP" || rec["D01.S2"] != "CHKOP-W05" || rec["D02"] != "BGSUX" {
		t.Errorf("recorded %v", rec)
	}
	g, _ := Load(root)
	if id, ok := g.Resolve(root, "D01.T2"); !ok || id != "CHKOP-K02" {
		t.Errorf("an old task id resolves: %s %v", id, ok)
	}
	if id, ok := g.Resolve(root, "CHKOP-K02"); ok || id != "CHKOP-K02" {
		t.Errorf("a new id is left as it is: %s", id)
	}
	// The code renames of the same file never read the progress ids as codes.
	if s, _ := os.ReadFile(filepath.Join(root, RenamesFile)); !strings.Contains(string(s), `"D01": CHKOP`) {
		t.Errorf("quoted: %s", s)
	}
}

// grouped is a file with a demand of two stages and a demand of one task, and a group
// holding a group.
func grouped(t *testing.T) (*File, string, string) {
	t.Helper()
	f := &File{}
	d, _ := f.AddDemand("Checkout", "")
	s1, _ := f.AddStage(d, "one")
	s2, _ := f.AddStage(d, "two")
	a, _ := f.AddTask(s1, "a", 2, false)
	_, _ = f.AddTask(s1, "b", 2, false)
	_, _ = f.AddTask(s2, "c", 4, false)
	_ = f.Done(a, "x", "2026-12-23", 0)
	b, _ := f.AddDemand("Bugs", "")
	_, _ = f.AddTask(b, "flaky", 1, false)
	outer, err := f.AddGroup("Portal", "")
	if err != nil {
		t.Fatal(err)
	}
	inner, _ := f.AddGroup("v1.0.6", outer)
	return f, outer, inner
}

func TestGroups_countEachTaskOnce(t *testing.T) {
	t.Run("DMLDD-B22: A group gathers work at any level and counts each task once", func(t *testing.T) {})
	f, outer, inner := grouped(t)
	if outer != "G-01" || inner != "G-02" || f.Group(inner).Parent != outer || Kind(outer) != KindGroup {
		t.Fatalf("groups %s %s", outer, inner)
	}
	before, _ := Totals(f.AllTasks())
	if ch, err := f.Put(inner, "CHCKT-W01", "CHCKT-K01"); err != nil || len(ch) != 2 {
		t.Fatalf("put %v %v", ch, err)
	}
	if _, err := f.Put(outer, "CHCKT", "BGSUX-K01"); err != nil {
		t.Fatal(err)
	}
	// The outer holds the whole demand and the inner's stage: each task once.
	if done, total := Totals(f.GroupTasks(outer, true)); done != 2 || total != 9 {
		t.Errorf("outer %v/%v", done, total)
	}
	if done, total := Totals(f.GroupTasks(inner, true)); done != 2 || total != 4 {
		t.Errorf("inner %v/%v", done, total)
	}
	if after, _ := Totals(f.AllTasks()); after != before {
		t.Error("no sum across groups: the file's total stays")
	}
	if _, err := f.Take(outer, "BGSUX-K01"); err != nil || f.Task("BGSUX-K01") == nil {
		t.Errorf("taken out, the task stays: %v", err)
	}
	top, _ := f.AddGroup("App", "")
	if _, err := f.Put(top, inner); err != nil || f.Group(inner).Parent != top {
		t.Errorf("a group put in moves inside: %v", err)
	}
	if _, err := f.Take(top, inner); err != nil || f.Group(inner).Parent != "" {
		t.Errorf("a group taken out goes up a level: %+v", f.Group(inner))
	}
	_, _ = f.Put(outer, inner)
	if err := f.DropGroup(outer); err != nil || f.Group(inner).Parent != "" || f.Group(outer) != nil {
		t.Errorf("a removed group's groups go up: %v", err)
	}
	_ = f.Relocate("CHCKT-K03", "CHCKT-W01")
	if err := f.DropStage("CHCKT-W02"); err != nil {
		t.Fatal(err)
	}
	_, _ = f.Put(inner, "BGSUX")
	_ = f.Cancel("BGSUX-K01", "gone")
	if err := f.DropDemand("BGSUX"); err == nil {
		t.Error("a demand with a task is not dropped")
	}
	if err := f.Rename(inner, "v1.0.7"); err != nil || f.Group(inner).Title != "v1.0.7" {
		t.Errorf("a group is renamed: %v", err)
	}
}

func TestGroups_localBesideGlobal(t *testing.T) {
	t.Run("DMLDD-B23: The grouped view gives local beside global", func(t *testing.T) {})
	f, outer, inner := grouped(t)
	_, _ = f.Put(inner, "CHCKT-W01")
	rows := GroupView(f, "")
	if len(rows) != 2 || rows[0].ID != outer || rows[1].ID != inner || rows[1].Depth != 1 {
		t.Fatalf("rows %+v", rows)
	}
	r := rows[1]
	if r.Percent != "50%" || r.Done != 2 || r.Total != 4 || r.Open != 1 || len(r.Demands) != 1 {
		t.Fatalf("inner %+v", r)
	}
	p := r.Demands[0]
	if p.ID != "CHCKT" || p.Percent != "50%" || p.Total != 4 || p.GlobalPercent != "25%" || p.GlobalTotal != 8 {
		t.Errorf("local beside global %+v", p)
	}
	// The outer holds no member of its own: its progress is its group's, with no demand line.
	if rows[0].Total != 4 || len(rows[0].Demands) != 0 {
		t.Errorf("outer %+v", rows[0])
	}
	if only := GroupView(f, inner); len(only) != 1 || only[0].ID != inner {
		t.Errorf("one group: %+v", only)
	}
}

func TestGroups_renderAndMerge(t *testing.T) {
	t.Run("DMLDD-B24: Groups are written, read back and merged", func(t *testing.T) {})
	base, outer, inner := grouped(t)
	_, _ = base.Put(inner, "CHCKT-W01", "BGSUX")
	out := Render(base)
	for _, want := range []string{"\n## Groups\n- G-01 — Portal — 40% (2/5)\n  - G-02 — v1.0.6 — 40% (2/5) · BGSUX, CHCKT-W01\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	back, err := Parse(out)
	if err != nil || Render(back) != out {
		t.Fatalf("read back: %v\n%s", err, Render(back))
	}
	clone := func() *File { f, _ := Parse(out); return f }
	ours, theirs := clone(), clone()
	_, _ = ours.Put(outer, "CHCKT-K03")
	_, _ = theirs.Take(inner, "BGSUX")
	theirsNew, _ := theirs.AddGroup("App", "")
	oursNew, _ := ours.AddGroup("Admin", "")
	_ = theirs.Rename(outer, "Reseller portal")
	m := Merge(base, ours, theirs)
	if g := m.Group(outer); g == nil || g.Title != "Reseller portal" || !reflect.DeepEqual(g.Members, []string{"CHCKT-K03"}) {
		t.Errorf("outer %+v", g)
	}
	if g := m.Group(inner); g == nil || !reflect.DeepEqual(g.Members, []string{"CHCKT-W01"}) {
		t.Errorf("a member one side took out stays out: %+v", g)
	}
	if theirsNew != oursNew || len(m.Groups) != 4 || m.Group("G-03").Title != "Admin" || m.Group("G-04").Title != "App" {
		t.Errorf("both created G-03: theirs renumbered: %+v", m.Groups)
	}
	if _, err := Parse(Render(m)); err != nil {
		t.Errorf("the merge reads back: %v", err)
	}
}

func TestGroups_refused(t *testing.T) {
	t.Run("DMLDD-E03: A group in a loop or a member that names nothing is refused", func(t *testing.T) {})
	f, outer, inner := grouped(t)
	if _, err := f.Put(inner, outer); err == nil || !strings.Contains(err.Error(), "inside itself") {
		t.Errorf("a loop: %v", err)
	}
	if _, err := f.Put(inner, "ZZZZZ-K09"); err == nil || !strings.Contains(err.Error(), "no demand, stage, task or group ZZZZZ-K09") {
		t.Errorf("an unknown item: %v", err)
	}
	if _, err := f.Take(inner, "CHCKT"); err == nil || !strings.Contains(err.Error(), "is not in") {
		t.Errorf("not a member: %v", err)
	}
	if _, err := f.AddGroup("x", "G-09"); err == nil {
		t.Error("an unknown parent")
	}
	_, _ = f.Put(inner, "BGSUX")
	bad := strings.Replace(Render(f), "· BGSUX", "· ZZZZZ", 1)
	body := bad[:strings.LastIndex(strings.TrimRight(bad, "\n"), "\n")+1]
	if _, err := Parse(body + "<!-- anchors:progress sum=" + sumOf(body) + " -->\n"); err == nil || !strings.Contains(err.Error(), "holds ZZZZZ") {
		t.Errorf("a file whose group names nothing: %v", err)
	}
}

func TestTree(t *testing.T) {
	t.Run("DMLDD-B25: The tree is the whole progress as anchors.progress/v1", func(t *testing.T) {})
	f, outer, inner := grouped(t)
	if _, err := f.Put(inner, "CHCKT-W01"); err != nil {
		t.Fatal(err)
	}
	bugs := f.Demands[1].ID
	if _, err := f.Put(outer, bugs); err != nil {
		t.Fatal(err)
	}
	v := Tree(f)
	if v.Protocol != "anchors.progress/v1" || v.Total.Done != 2 || v.Total.Total != 9 || v.Total.Open != 3 {
		t.Fatalf("the total: %+v", v.Total)
	}
	if len(v.Groups) != 1 || v.Groups[0].ID != outer || len(v.Groups[0].Groups) != 1 || v.Groups[0].Groups[0].ID != inner {
		t.Fatalf("the groups nest: %+v", v.Groups)
	}
	o, i := v.Groups[0], v.Groups[0].Groups[0]
	if len(o.Members) != 1 || o.Members[0] != (TreeMember{bugs, "demand"}) || o.Total != 5 {
		t.Errorf("the outer holds the demand and the inner's work: %+v", o)
	}
	if len(i.Members) != 1 || i.Members[0] != (TreeMember{"CHCKT-W01", "stage"}) || i.Percent != "50%" || i.Parent != outer || len(i.Groups) != 0 {
		t.Errorf("the inner holds the stage: %+v", i)
	}
	if len(v.Demands) != 2 || len(v.Demands[0].Stages) != 2 || strings.Join(v.Demands[0].Stages[0].In, ",") != outer+","+inner || len(v.Demands[0].In) != 0 || v.Demands[1].In[0] != outer {
		t.Errorf("the demands with their stages and groups, the inherited ones counted: %+v", v.Demands)
	}
	if strings.Contains(string(mustJSON(t, v.Demands)), `"tasks"`) {
		t.Error("the demands carry no tasks")
	}
	// A stage's part in a group, beside the whole stage's.
	if gd := i.Demands; len(gd) != 1 || len(gd[0].Stages) != 1 || gd[0].Stages[0].ID != "CHCKT-W01" || gd[0].Stages[0].Total != 4 || gd[0].GlobalTotal != 8 {
		t.Errorf("the group's stages of each demand: %+v", gd)
	}
	// A task put in a group directly; what falls in no group.
	task := f.Demands[0].Stages[1].Tasks[0]
	if _, err := f.Put(inner, task.ID); err != nil {
		t.Fatal(err)
	}
	v = Tree(f)
	i = v.Groups[0].Groups[0]
	if len(i.Tasks) != 1 || i.Tasks[0].ID != task.ID || i.Tasks[0].Stage != "CHCKT-W02" || i.Tasks[0].Demand != "CHCKT" {
		t.Errorf("the loose task: %+v", i.Tasks)
	}
	if strings.Join(v.In[task.ID], ",") != outer+","+inner || v.Ungrouped.Total != 0 {
		t.Errorf("the task's groups, and nothing left out: %v %+v", v.In[task.ID], v.Ungrouped)
	}
	if _, err := f.Take(inner, task.ID); err != nil {
		t.Fatal(err)
	}
	if v = Tree(f); v.Ungrouped.Total != 4 || v.Ungrouped.Open != 1 || v.In[task.ID] != nil {
		t.Errorf("a task in no group counts in ungrouped: %+v", v.Ungrouped)
	}
	b, _ := json.Marshal(Tree(&File{}))
	if !strings.Contains(string(b), `"groups":[]`) || !strings.Contains(string(b), `"demands":[]`) || !strings.Contains(string(b), `"in":{}`) {
		t.Errorf("an empty file answers empty lists, never null: %s", b)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSpent(t *testing.T) {
	t.Run("DMLDD-B26: A done task records the effort it took beside its estimate", func(t *testing.T) {})
	f := &File{Unit: "hours"}
	d, _ := f.AddDemand("Checkout", "")
	a, _ := f.AddTask(d, "a", 4, false)
	b, _ := f.AddTask(d, "b", 2, false)
	if err := f.Done(a, "x", "2026-12-23", 5); err != nil {
		t.Fatal(err)
	}
	if err := f.SetSpent(b, 1); err == nil || !strings.Contains(err.Error(), "--spent") {
		t.Errorf("a task not done records no effort: %v", err)
	}
	_ = f.Done(b, "x", "2026-12-23", 0)
	if err := f.SetSpent(b, 0); err == nil {
		t.Error("the effort must be positive")
	}
	back, err := Parse(Render(f))
	if err != nil {
		t.Fatal(err)
	}
	if back.Task(a).Spent != 5 || back.Task(b).Spent != 0 || !strings.Contains(Render(f), " · done 2026-12-23 by x · spent 5\n") {
		t.Errorf("written and read back:\n%s", Render(f))
	}
	rows := Summary(back)
	if rows[0].Spent != 5 || rows[0].SpentEstimate != 4 {
		t.Errorf("estimate against spent over the tasks that say both: %+v", rows[0])
	}
	_ = back.Reopen(a)
	if back.Task(a).Spent != 0 {
		t.Error("a reopened task keeps no effort")
	}
	// Across a merge, the side that recorded the effort is kept.
	base, _ := Parse(Render(f))
	ours, _ := Parse(Render(f))
	theirs, _ := Parse(Render(f))
	_ = theirs.SetSpent(a, 6)
	if m := Merge(base, ours, theirs); m.Task(a).Spent != 6 {
		t.Errorf("the merge keeps the effort one side corrected: %v", m.Task(a).Spent)
	}
}

func TestSetRelease(t *testing.T) {
	t.Run("DMLDD-B27: A group is tied to the release its work ships in", func(t *testing.T) {})
	f := &File{Unit: "hours"}
	a, _ := f.AddGroup("1.0.1", "")
	b, _ := f.AddGroup("1.0.2", "")
	if err := f.SetRelease(a, "1.0.1"); err != nil {
		t.Fatal(err)
	}
	if err := f.SetRelease(b, "1.0.1"); err == nil || !strings.Contains(err.Error(), a) {
		t.Errorf("a release ties to one group: %v", err)
	}
	if err := f.SetRelease(b, "two words"); err == nil {
		t.Error("a release is named without spaces")
	}
	if err := f.SetRelease("G-09", "x"); err == nil {
		t.Error("no such group")
	}
	out := Render(f)
	if !strings.Contains(out, "- G-01 — 1.0.1 — — (0/0) · release: 1.0.1\n") {
		t.Errorf("written on the group's line:\n%s", out)
	}
	back, err := Parse(out)
	if err != nil || back.ReleaseGroup("1.0.1") == nil || back.ReleaseGroup("1.0.1").ID != a {
		t.Fatalf("read back: %v", err)
	}
	theirs, _ := Parse(out)
	_ = theirs.SetRelease(a, "1.1")
	if m := Merge(back, back, theirs); m.Group(a).Release != "1.1" {
		t.Errorf("the merge keeps the release one side changed: %+v", m.Group(a))
	}
	_ = back.SetRelease(a, "")
	if back.Group(a).Release != "" {
		t.Error("an empty release unties it")
	}
}

func TestMissing(t *testing.T) {
	t.Run("DMLDD-B28: The items that lack what the project requires of new ones are listed", func(t *testing.T) {})
	f := &File{Unit: "hours"}
	d, _ := f.AddDemand("Loose", "")
	a, _ := f.AddTask(d, "a", 1, true)
	b, _ := f.AddTask(d, "b", 1, false)
	c, _ := f.AddTask(d, "c", 1, false)
	_ = f.Done(b, "x", "2026-12-23", 0)
	_ = f.Cancel(c, "dropped")
	all := func(string, string) bool { return true }
	got := map[string]bool{}
	for _, it := range Missing(f, all, nil) {
		got[it.ID+" "+it.Need] = it.Fix != ""
	}
	for _, want := range []string{d + " add_demand.plan_dates", a + " add_task.weight", a + " add_task.group", b + " add_task.group", b + " done.spent"} {
		if !got[want] {
			t.Errorf("%s is listed with its fix: %v", want, got)
		}
	}
	for k := range got {
		if strings.HasPrefix(k, c+" ") {
			t.Errorf("a cancelled task is history: %s", k)
		}
	}
	u, _ := f.AddDemand("Unplanned judgments", "")
	_, _ = f.SetTally(u, "judgment", 0, 2, 0.5)
	_, _ = f.SetTally(d, "judgment", 0, 2, 0.5)
	for _, it := range Missing(f, all, nil) {
		if it.ID == u || strings.HasPrefix(it.ID, u+"-") || it.ID == d+"-K04" {
			t.Errorf("a count asks nothing: %+v", it)
		}
	}
	if n := Missing(f, func(string, string) bool { return false }, nil); len(n) != 0 {
		t.Errorf("nothing required, nothing listed: %v", n)
	}
}

func TestUpdate_doingStaysOnThisMachine(t *testing.T) {
	t.Run("DMLDD-B29: A task in progress is kept on this machine, the file changing only when it is done", func(t *testing.T) {})
	root := t.TempDir()
	var id string
	if err := Update(root, "", func(f *File) error {
		d, err := f.AddDemand("Checkout", "")
		if err != nil {
			return err
		}
		id, err = f.AddTask(d, "pay", 2, false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(Path(root))
	if err := Update(root, "", func(f *File) error { return f.Start(id, "a1", "2026-12-24 10:00", false) }); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(Path(root))
	if string(before) != string(after) {
		t.Errorf("a start leaves the versioned file as it was:\n%s", after)
	}
	f, _ := Load(root)
	if tk, _ := f.task(id); tk.State != Doing || tk.By != "a1" {
		t.Errorf("the task is read in progress, held by a1: %+v", tk)
	}
	if err := Update(root, "", func(f *File) error { return f.Done(id, "a1", "2026-12-24", 0) }); err != nil {
		t.Fatal(err)
	}
	done, _ := os.ReadFile(Path(root))
	marks, _ := os.ReadFile(filepath.Join(root, DoingFile))
	if !strings.Contains(string(done), "[x] "+id) || strings.Contains(string(marks), id) {
		t.Errorf("done is written in the file and its mark dropped:\n%s\n%s", done, marks)
	}
}

func TestPlanPhases_followThePlan(t *testing.T) {
	t.Run("DMLDD-B30: A plan's stages follow its phases, the template's left out", func(t *testing.T) {})
	root := t.TempDir()
	plan := "# Foundation\n\n### FNDTN-W01 — TODO name of the first phase\n\n### FNDTN-W02 — TODO name of the second phase\n"
	os.MkdirAll(filepath.Join(root, "plans"), 0o755)
	os.WriteFile(filepath.Join(root, "plans", "f.md"), []byte(plan), 0o644)
	if err := Update(root, "", func(f *File) error {
		_, err := f.PlanDemand("plans/f.md", plan, "")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	f, _ := Load(root)
	if d := f.Demands[0]; len(d.Stages) != 0 {
		t.Errorf("no stage for a phase the template still names: %+v", d.Stages)
	}
	os.WriteFile(filepath.Join(root, "plans", "f.md"), []byte(strings.Replace(plan, "TODO name of the first phase", "Workspace", 1)), 0o644)
	f, _ = Load(root)
	d := f.Demands[0]
	if len(d.Stages) != 1 || d.Stages[0].ID != "FNDTN-W01" || d.Stages[0].Title != "Workspace" {
		t.Errorf("the phase the plan names is its stage, under its code: %+v", d.Stages)
	}
	if id, _ := f.AddStage(d.ID, "Next"); id != "FNDTN-W02" {
		t.Errorf("a stage added by hand takes the next number: %s", id)
	}
}

func TestParse_sumIgnoresSpacing(t *testing.T) {
	t.Run("DMLDD-B31: The sum ignores blank lines and the spaces that end a line", func(t *testing.T) {})
	f := &File{Unit: DefaultUnit}
	d, _ := f.AddDemand("Checkout", "")
	if _, err := f.AddTask(d, "pay", 2, false); err != nil {
		t.Fatal(err)
	}
	text := Render(f)
	spaced := strings.ReplaceAll(text, "\n## ", "\n\n## ")
	spaced = strings.Replace(spaced, " · 2\n", " · 2   \n\n", 1)
	if _, err := Parse(spaced); err != nil {
		t.Errorf("a formatter's spacing keeps the sum: %v\n%s", err, spaced)
	}
	if _, err := Parse(strings.Replace(text, " · 2\n", " · 3\n", 1)); err != ErrEdited {
		t.Errorf("a changed weight breaks it: %v", err)
	}
	b := strings.TrimRight(text, "\n")
	content := b[:strings.LastIndex(b, "\n")+1]
	old := content + "<!-- anchors:progress sum=" + rawSumOf(content) + " -->\n"
	if _, err := Parse(old); err != nil {
		t.Errorf("a file sealed before keeps parsing: %v", err)
	}
}

func TestFlags_labelWork(t *testing.T) {
	t.Run("DMLDD-B32: A flag labels work, and a task carries its stage's and demand's", func(t *testing.T) {})
	f, _, _ := grouped(t)
	desc := "the admin panel"
	if isNew, err := f.DeclareFlag("admin", &desc); err != nil || !isNew {
		t.Fatalf("declare %v %v", isNew, err)
	}
	if isNew, _ := f.DeclareFlag("admin", nil); isNew || f.Flag("admin").Description != desc {
		t.Error("a nil description keeps the one it has")
	}
	if ch, err := f.FlagItems("admin", "CHCKT-W01", "BGSUX-K01"); err != nil || len(ch) != 2 {
		t.Fatalf("flag %v %v", ch, err)
	}
	if _, err := f.FlagItems("site", "CHCKT"); err != nil || f.Flag("site") == nil {
		t.Fatalf("a new flag is listed: %v", err)
	}
	if ch, _ := f.FlagItems("site", "CHCKT"); len(ch) != 0 {
		t.Error("an item already flagged is left as it is")
	}
	of := f.FlagsOf()
	if !reflect.DeepEqual(of["CHCKT-K01"], []string{"admin", "site"}) || !reflect.DeepEqual(of["CHCKT-K03"], []string{"site"}) ||
		!reflect.DeepEqual(of["BGSUX-K01"], []string{"admin"}) || of["BGSUX"] != nil {
		t.Errorf("flags of %v", of)
	}
	if done, total := Totals(f.FlagTasks("admin", true)); done != 2 || total != 5 {
		t.Errorf("admin %v/%v", done, total)
	}
	if _, err := f.UnflagItems("admin", "BGSUX-K01"); err != nil || f.Flag("admin") == nil || len(f.FlagTasks("admin", false)) != 2 {
		t.Errorf("unflagged, the flag stays listed: %v", err)
	}
	_ = f.Relocate("CHCKT-K03", "CHCKT-W01")
	_, _ = f.FlagItems("site", "CHCKT-W02")
	if err := f.DropStage("CHCKT-W02"); err != nil || contains(f.Flag("site").Members, "CHCKT-W02") {
		t.Errorf("a removed stage leaves every flag: %v %+v", err, f.Flag("site"))
	}
	if err := f.DropFlag("site"); err != nil || f.Flag("site") != nil || !reflect.DeepEqual(f.FlagsOf()["CHCKT-K02"], []string{"admin"}) {
		t.Errorf("a dropped flag is off every item: %v", err)
	}
	if !IsFlagName("web/admin-2") || IsFlagName("CHCKT") || IsFlagName("-x") {
		t.Error("flag names")
	}
}

func TestFlags_renderAndMerge(t *testing.T) {
	t.Run("DMLDD-B33: Flags are written, read back and merged", func(t *testing.T) {})
	base, _, _ := grouped(t)
	d := "the admin panel"
	_, _ = base.DeclareFlag("admin", &d)
	_, _ = base.FlagItems("admin", "CHCKT-W01")
	_, _ = base.FlagItems("bare", "BGSUX")
	out := Render(base)
	want := "\n## Flags\n- admin — the admin panel — 50% (2/4) · CHCKT-W01\n- bare — 0% (0/1) · BGSUX\n\n## CHCKT"
	if !strings.Contains(out, want) {
		t.Fatalf("missing %q in:\n%s", want, out)
	}
	back, err := Parse(out)
	if err != nil || Render(back) != out {
		t.Fatalf("read back: %v\n%s", err, Render(back))
	}
	clone := func() *File { f, _ := Parse(out); return f }
	ours, theirs := clone(), clone()
	_, _ = ours.FlagItems("admin", "BGSUX-K01")
	_, _ = ours.FlagItems("ops", "CHCKT")
	_, _ = theirs.UnflagItems("admin", "CHCKT-W01")
	nd := "back office"
	_, _ = theirs.DeclareFlag("admin", &nd)
	_ = theirs.DropFlag("bare")
	m := Merge(base, ours, theirs)
	if x := m.Flag("admin"); x == nil || x.Description != "back office" || !reflect.DeepEqual(x.Members, []string{"BGSUX-K01"}) {
		t.Errorf("admin %+v", x)
	}
	if m.Flag("ops") == nil || m.Flag("bare") != nil {
		t.Errorf("a flag one side added is kept, one dropped stays dropped: %+v", m.Flags)
	}
	if _, err := Parse(Render(m)); err != nil {
		t.Errorf("the merge reads back: %v", err)
	}
}

func TestFlags_tree(t *testing.T) {
	t.Run("DMLDD-B34: The tree lists the flags and what each item carries", func(t *testing.T) {})
	f, _, _ := grouped(t)
	_, _ = f.FlagItems("site", "CHCKT")
	_, _ = f.FlagItems("admin", "BGSUX-K01")
	v := Tree(f)
	if len(v.Flags) != 2 || v.Flags[0].Name != "site" || v.Flags[0].Total != 8 || v.Flags[0].Open != 2 || len(v.Flags[0].Tasks) != 3 ||
		v.Flags[0].Members[0] != (TreeMember{"CHCKT", "demand"}) {
		t.Fatalf("flags %+v", v.Flags)
	}
	if tk := v.Flags[1].Tasks[0]; tk.ID != "BGSUX-K01" || tk.Demand != "BGSUX" {
		t.Errorf("a flag's task says where it lives: %+v", tk)
	}
	if !reflect.DeepEqual(v.Flagged["CHCKT-W02"], []string{"site"}) || !reflect.DeepEqual(v.Flagged["BGSUX-K01"], []string{"admin"}) {
		t.Errorf("flagged %v", v.Flagged)
	}
	if !reflect.DeepEqual(v.Demands[0].Flags, []string{"site"}) || v.Demands[1].Flags == nil || len(v.Demands[1].Flags) != 0 {
		t.Errorf("demand flags %+v / %+v", v.Demands[0].Flags, v.Demands[1].Flags)
	}
	if e := Tree(&File{}); e.Flags == nil || e.Flagged == nil {
		t.Error("empty, never null")
	}
}

func TestFlags_refused(t *testing.T) {
	t.Run("DMLDD-E04: A flag that reads as a code or names nothing is refused", func(t *testing.T) {})
	f, _, _ := grouped(t)
	_, _ = f.FlagItems("admin", "BGSUX-K01")
	if _, err := f.DeclareFlag("Admin", nil); err == nil || !strings.Contains(err.Error(), "lowercase") {
		t.Errorf("capitals: %v", err)
	}
	if _, err := f.FlagItems("admin", "ZZZZZ-K09"); err == nil || !strings.Contains(err.Error(), "no demand, stage or task ZZZZZ-K09") {
		t.Errorf("an unknown item: %v", err)
	}
	if _, err := f.UnflagItems("admin", "CHCKT"); err == nil || !strings.Contains(err.Error(), "is not flagged admin") {
		t.Errorf("not on it: %v", err)
	}
	if err := f.DropFlag("nope"); err == nil {
		t.Error("an unknown flag dropped")
	}
	bad := strings.Replace(Render(f), "· BGSUX-K01\n", "· ZZZZZ-K01\n", 1)
	body := bad[:strings.LastIndex(strings.TrimRight(bad, "\n"), "\n")+1]
	if _, err := Parse(body + "<!-- anchors:progress sum=" + sumOf(body) + " -->\n"); err == nil || !strings.Contains(err.Error(), "flag admin is on ZZZZZ-K01") {
		t.Errorf("a file whose flag names nothing: %v", err)
	}
}

func TestUpgrade_v1PhaseStagesStayPut(t *testing.T) {
	t.Run("DMLDD-B35: A v1 file keeps its phases' stages across writes, and the empty copies are dropped", func(t *testing.T) {})
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "plans"), 0o755)
	plan := "<!-- @anchors\n  code: CHKOP\n-->\n# Checkout\n\n## CHKOP-W01 — Foundation (depends on BLLNG-W02)\n\n## CHKOP-W02 — Payment\n\n## CHKOP-W03 — Refunds\n"
	_ = os.WriteFile(filepath.Join(root, "plans", "chk.md"), []byte(plan), 0o644)
	seal := func(content string) {
		_ = os.WriteFile(Path(root), []byte(content+"<!-- anchors:progress sum="+sumOf(content)+" -->\n"), 0o644)
	}
	head := headerLineV1 + "\n# Progress — 50% (1/2 points)\n\n## D01 — Checkout (plan: plans/chk.md) — 50% (1/2)\n"
	// The plan's heading grew a dependency since: the stage takes it, and keeps its place.
	seal(head + "### D01.S1 — CHKOP-W01 — Foundation — 100% (1/1)\n- [x] D01.T1 — cart · 1 · done 2026-10-12 by a\n" +
		"### D01.S2 — CHKOP-W02 — Payment — 0% (0/1)\n- [ ] D01.T2 — card · 1\n" +
		"### D01.S3 — CHKOP-W03 — Refunds — — (0/0)\n\n")
	count := func() int {
		b, _ := os.ReadFile(Path(root))
		return strings.Count(string(b), "\n### ")
	}
	for i := 0; i < 3; i++ {
		if err := Update(root, "", func(f *File) error { _, err := f.AddTask("CHKOP", "x", 1, false); return err }); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(Path(root))
	if count() != 3 || !strings.Contains(string(b), "### D01.S1 — CHKOP-W01 — Foundation (depends on BLLNG-W02) — 100% (1/1)\n") || !IsLegacyFile(string(b)) {
		t.Errorf("three writes keep three stages, the retitled one with its code:\n%s", b)
	}
	// A file an earlier version left: the stage retitled without its code, its phase added
	// again empty, and a title moved to another stage of work.
	seal(head + "### D01.S1 — Refunds — 100% (1/1)\n- [x] D01.T1 — cart · 1 · done 2026-10-12 by a\n" +
		"### D01.S2 — CHKOP-W02 — Payment — 0% (0/1)\n- [ ] D01.T2 — card · 1\n" +
		"### D01.S3 — Refunds — 100% (1/1)\n- [x] D01.T3 — back · 1 · done 2026-10-12 by a\n" +
		"### D01.S4 — Foundation (depends on BLLNG-W02) — — (0/0)\n### D01.S5 — Foundation (depends on BLLNG-W02) — — (0/0)\n### D01.S6 — Refunds — — (0/0)\n\n")
	f, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	st := f.Demands[0].Stages
	if len(st) != 3 || f.Task("CHKOP-K01") == nil || f.Task("CHKOP-K03") == nil {
		t.Fatalf("the empty copies are dropped, the work kept: %+v", st)
	}
	where := map[string]string{}
	for _, s := range st {
		for _, x := range s.Tasks {
			where[x.ID] = s.ID
		}
	}
	if where["CHKOP-K01"] != "CHKOP-W01" || where["CHKOP-K03"] != "CHKOP-W03" || where["CHKOP-K02"] != "CHKOP-W02" {
		t.Errorf("each stage of work back on its phase: %v", where)
	}
	_ = Update(root, "", func(*File) error { return nil })
	n := count()
	_ = Update(root, "", func(f *File) error { _, err := f.AddTask("CHKOP", "y", 1, false); return err })
	if count() != n || n != 3 {
		t.Errorf("repaired, the file stays as it is: %d then %d", n, count())
	}
}

func TestTally_aPlanCountsItsJudgments(t *testing.T) {
	t.Run("DMLDD-B36: A plan counts its judgments in one line", func(t *testing.T) {})
	f := &File{Unit: "points"}
	d, _ := f.AddDemand("Base", "plans/base.md")
	a, _ := f.AddTask(d, "first", 2, false)
	_ = f.Done(a, "w", "2026-12-03", 0)
	if ch, err := f.SetTally(d, "judgment", 3, 1, 0.5); err != nil || !ch {
		t.Fatalf("created: %v", err)
	}
	out := Render(f)
	if !strings.Contains(out, "- [ ] "+d+"-K02 — judgments · 0.5 each · 3 open · 1 answered\n") {
		t.Fatalf("the line:\n%s", out)
	}
	back, err := Parse(out)
	if err != nil || Render(back) != out {
		t.Fatalf("read back: %v\n%s", err, out)
	}
	if done, total := Totals(back.Demand(d).AllTasks()); done != 2.5 || total != 4 {
		t.Errorf("2 done + 0.5 answered of 2 + 2: %v/%v", done, total)
	}
	if ch, _ := f.SetTally(d, "judgment", 3, 1, 0.5); ch {
		t.Error("the same count changes nothing")
	}
	_, _ = f.SetTally(d, "judgment", 0, 4, 0.5)
	if tl := f.Tallies()[d]["judgment"]; tl == nil || tl.State != Done {
		t.Errorf("none open: done: %+v", tl)
	}
	if err := f.Done(d+"-K02", "w", "2026-12-04", 0); err == nil || !strings.Contains(err.Error(), "counts the judgments") {
		t.Errorf("moved by the count, not by hand: %v", err)
	}
	_, _ = f.SetTally(d, "judgment", 0, 0, 0.5)
	if len(f.Tallies()) != 0 {
		t.Error("counting none, the line is dropped")
	}
	side := func(open, answered int) *File {
		x := &File{Unit: "points"}
		dd, _ := x.AddDemand("Base", "plans/base.md")
		_, _ = x.SetTally(dd, "judgment", open, answered, 0.5)
		return x
	}
	if m := Merge(side(3, 1), side(2, 2), side(1, 5)); len(m.Tallies()) != 1 {
		t.Fatalf("merged: %+v", m.Tallies())
	}
	for _, tl := range Merge(side(3, 1), side(2, 2), side(1, 5)).Tallies() {
		if tl["judgment"].Tally.Answered != 5 {
			t.Errorf("the side that answered more: %+v", tl["judgment"].Tally)
		}
	}
	for _, tl := range Merge(side(3, 1), side(2, 6), side(1, 5)).Tallies() {
		if tl["judgment"].Tally.Answered != 6 {
			t.Errorf("ours answered more: %+v", tl["judgment"].Tally)
		}
	}
}

func TestTallyInAV1File(t *testing.T) {
	t.Run("DMLDD-B36: A plan counts its judgments in one line", func(t *testing.T) {})
	root := t.TempDir()
	v1 := headerLineV1 + "\n# Progress — 0% (0/1 points)\n\n## D01 — Checkout (plan: plans/chk.md) — 0% (0/1)\n" +
		"### D01.S1 — CHKOP-W01 — Foundation — 0% (0/1)\n- [ ] D01.T1 — cart · 1\n\n"
	if err := os.WriteFile(Path(root), []byte(v1+"<!-- anchors:progress sum="+sumOf(v1)+" -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Update(root, "", func(f *File) error {
		_, err := f.SetTally(f.Demands[0].ID, "judgment", 2, 1, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(Path(root))
	out := string(b)
	if !IsLegacyFile(out) || !strings.Contains(out, "judgments · 0 each · 2 open · 1 answered") {
		t.Fatalf("the v1 file stays v1, carrying the line:\n%s", out)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatalf("and reads it back (progress-intact): %v\n%s", err, out)
	}
	if tl := back.Tallies()[back.Demands[0].ID]["judgment"]; tl == nil || tl.Tally.Open != 2 {
		t.Errorf("as a count: %+v", back.Tallies())
	}
	_ = Update(root, "", func(f *File) error { return f.Done(f.Demands[0].Stages[0].Tasks[0].ID, "a", "2026-12-25", 0) })
	back, _ = Load(root)
	if !back.Demands[0].Closed() || Summary(back)[0].Open != 0 {
		t.Errorf("open judgments neither keep a plan open nor count as an open task: %+v", Summary(back)[0])
	}
}

func TestTreeOwn(t *testing.T) {
	t.Run("DMLDD-B37: The tree says the progress of a demand's tasks outside its stages", func(t *testing.T) {})
	f := &File{}
	d, _ := f.AddDemand("Checkout", "")
	s, _ := f.AddStage(d, "one")
	_, _ = f.AddTask(s, "a", 4, false)
	k, _ := f.AddTask(d, "loose", 1, false)
	u, _ := f.AddTask(d, "found", 2, false)
	f.Task(u).Unplanned = true
	_ = f.Done(k, "x", "2026-12-26", 0)
	o, _ := f.AddDemand("Staged", "")
	os, _ := f.AddStage(o, "one")
	_, _ = f.AddTask(os, "b", 1, false)
	v := Tree(f)
	own := v.Demands[0].Own
	if own == nil || own.Done != 1 || own.Total != 3 || own.Open != 1 || own.Unplanned != 2 || own.Percent != Percent(1, 3) {
		t.Fatalf("own: %+v", own)
	}
	if v.Demands[1].Own != nil {
		t.Fatalf("a demand of stages only carries no own: %+v", v.Demands[1].Own)
	}
}

func TestTreeGroupOwn(t *testing.T) {
	t.Run("DMLDD-B38: A group's part of a plan says the progress of its tasks outside the stages", func(t *testing.T) {})
	f := &File{}
	d, _ := f.AddDemand("Checkout", "")
	s, _ := f.AddStage(d, "one")
	_, _ = f.AddTask(s, "a", 4, false)
	k, _ := f.AddTask(d, "loose", 1, false)
	_, _ = f.AddTask(d, "other", 2, false)
	_ = f.Done(k, "x", "2026-12-26", 0)
	g1, _ := f.AddGroup("Here", "")
	g2, _ := f.AddGroup("There", "")
	if _, err := f.Put(g1, k); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Put(g2, s); err != nil {
		t.Fatal(err)
	}
	v := Tree(f)
	parts := map[string]TreeGroupDemand{}
	for _, g := range v.Groups {
		if len(g.Demands) != 1 {
			t.Fatalf("group %s demands: %+v", g.ID, g.Demands)
		}
		parts[g.ID] = g.Demands[0]
	}
	if o := parts[g1].Own; o == nil || o.Done != 1 || o.Total != 1 || o.Open != 0 {
		t.Fatalf("the part with a loose task: %+v", o)
	}
	if parts[g2].Own != nil {
		t.Fatalf("the part of a stage only carries no own: %+v", parts[g2].Own)
	}
}

func TestMerge_tallyByKind(t *testing.T) {
	t.Run("DMLDD-B39: A tally is merged by its kind", func(t *testing.T) {})
	base := &File{}
	d, _ := base.AddDemand("A", "")
	_, _ = base.AddTask(d, "first", 1, false)
	_, _ = base.SetTally(d, "judgment", 3, 1, 0)
	ours, _ := Parse(Render(base))
	theirs := &File{}
	td, _ := theirs.AddDemand("A", "")
	_, _ = theirs.AddTask(td, "first", 1, false)
	_, _ = theirs.AddTask(td, "found on the way", 3, false)
	_ = theirs.Done(td+"-K02", "a", "2026-12-25", 0)
	_, _ = theirs.SetTally(td, "judgment", 3, 1, 0)
	m := Merge(base, ours, theirs)
	tallies, found := 0, 0
	for _, task := range m.Demand(d).AllTasks() {
		switch {
		case task.Tally != nil:
			tallies++
			if task.Weight != 0 || task.State == Done {
				t.Errorf("the tally keeps its weight and state: %+v", task)
			}
		case task.Title == "found on the way":
			found++
			if task.Weight != 3 || task.State != Done || task.ID == d+"-K02" {
				t.Errorf("the task stays, under another id: %+v", task)
			}
		}
	}
	if tallies != 1 || found != 1 {
		t.Errorf("one tally and the task: %d %d\n%s", tallies, found, Render(m))
	}
	if _, err := Parse(Render(m)); err != nil {
		t.Error(err)
	}
}

func TestMerge_sameIDOtherWork(t *testing.T) {
	t.Run("DMLDD-B40: Two tasks under one id of the base are both kept", func(t *testing.T) {})
	side := func(second, third string) *File {
		f := &File{}
		d, _ := f.AddDemand("A", "")
		_, _ = f.AddTask(d, "first", 1, false)
		_, _ = f.AddTask(d, second, 2, false)
		if third != "" {
			_, _ = f.AddTask(d, third, 2, false)
		}
		return f
	}
	base := side("moved", "")
	m := Merge(base, side("ours new", "moved"), side("theirs new", "moved"))
	titles := map[string]int{}
	for _, task := range m.AllTasks() {
		titles[task.Title]++
	}
	if titles["ours new"] != 1 || titles["theirs new"] != 1 || titles["moved"] != 1 {
		t.Errorf("both kept, the moved task once: %v\n%s", titles, Render(m))
	}
	renamed := Merge(base, side("moved, renamed", ""), side("moved", ""))
	if n := len(renamed.AllTasks()); n != 2 || renamed.Task("AXXXX-K02").Title != "moved, renamed" {
		t.Errorf("a rename on one side is the same task:\n%s", Render(renamed))
	}
}

func TestDoing_otherWorktrees(t *testing.T) {
	t.Run("DMLDD-B41: A task started in another worktree is seen in progress", func(t *testing.T) {})
	main, wt := t.TempDir(), t.TempDir()
	meta := filepath.Join(main, ".git", "worktrees", "wt")
	if err := os.MkdirAll(meta, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(meta, "gitdir"), []byte(filepath.Join(wt, ".git")+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(meta, "commondir"), []byte("../..\n"), 0o644)
	_ = os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+meta+"\n"), 0o644)
	var id string
	for _, root := range []string{main, wt} {
		if err := Update(root, "", func(f *File) error {
			d, err := f.AddDemand("Checkout", "")
			if err == nil {
				id, err = f.AddTask(d, "pay", 2, false)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := Update(wt, "", func(f *File) error { return f.Start(id, "agent", "2026-12-27", false) }); err != nil {
		t.Fatal(err)
	}
	f, _ := Load(main)
	if task := f.Task(id); task.State != Doing || task.By != "agent" {
		t.Fatalf("seen in progress from the worktree: %+v", task)
	}
	if f.Start(id, "other", "2026-12-27", false) == nil {
		t.Error("held in another worktree: a start here asks for --take")
	}
	if err := Update(main, "", func(f *File) error {
		_, err := f.AddTask(f.Demands[0].ID, "ship", 1, false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(main, filepath.FromSlash(DoingFile))); strings.Contains(string(b), id) {
		t.Errorf("the worktree's mark is not kept here: %s", b)
	}
	if err := Update(wt, "", func(f *File) error { return f.Done(id, "agent", "2026-12-27", 0) }); err != nil {
		t.Fatal(err)
	}
	if f, _ := Load(main); f.Task(id).State != Todo {
		t.Errorf("done there, its mark gone: %+v", f.Task(id))
	}
	if got := otherWorktrees(t.TempDir()); got != nil {
		t.Errorf("no git repository, no worktree: %v", got)
	}
}
