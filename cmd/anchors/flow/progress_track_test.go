// @anchors
//   code: PCTPR
//   ref: LDCML

package flow

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/progress"
)

// progressProject is a project naming its unit, with a plan of two phases.
func progressProject(t *testing.T, unit string) string {
	t.Helper()
	root := t.TempDir()
	yaml := "version: 8\nlayers: {}\n"
	if unit != "" {
		yaml += "progress:\n  unit: " + unit + "\n"
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	plan := "<!-- @anchors\n  code: CHKPL\n-->\n# Checkout\n\n## CHKPL-W01 — Foundation\n\n## CHKPL-W02 — Payment\n"
	if err := os.WriteFile(filepath.Join(root, "plans", "0012.md"), []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// prog runs `anchors progress` with the args, in the project.
func prog(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	c := newProgressTrackCmd()
	c.SetArgs(append(args, "--root", root))
	c.SetOut(&out)
	c.SetErr(io.Discard)
	err := c.Execute()
	return out.String(), err
}

func mustProg(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := prog(t, root, args...)
	if err != nil {
		t.Fatalf("progress %v: %v", args, err)
	}
	return out
}

func TestProgressCmd_adds(t *testing.T) {
	t.Run("LDCML-B01: Demands, stages and tasks are added", func(t *testing.T) {})
	root := progressProject(t, "hours")
	if out := mustProg(t, root, "add", "demand", "Bug triage"); !strings.Contains(out, "demand BGTRB — Bug triage") {
		t.Errorf("%q", out)
	}
	if out := mustProg(t, root, "add", "demand", "--plan", "plans/0012.md"); !strings.Contains(out, "demand CHKPL — the plan plans/0012.md") {
		t.Errorf("%q", out)
	}
	mustProg(t, root, "add", "stage", "BGTRB", "Triage")
	if out := mustProg(t, root, "add", "task", "BGTRB-W01", "flaky login", "--weight", "2"); !strings.Contains(out, "task BGTRB-K01 — flaky login") {
		t.Errorf("%q", out)
	}
	f, _ := progress.Load(root)
	if d := f.Demand("CHKPL"); d == nil || d.Title != "Checkout" || len(d.Stages) != 2 {
		t.Errorf("the plan's demand: %+v", d)
	}
}

func TestProgressCmd_moves(t *testing.T) {
	t.Run("LDCML-B02: Tasks move by command", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "A")
	mustProg(t, root, "add", "task", "AXXXX", "x", "--weight", "3")
	mustProg(t, root, "start", "AXXXX-K01", "--by", "a1")
	if _, err := prog(t, root, "start", "AXXXX-K01", "--by", "a2"); err == nil || !strings.Contains(err.Error(), "held by a1") {
		t.Errorf("another agent: %v", err)
	}
	mustProg(t, root, "start", "AXXXX-K01", "--by", "a2", "--take")
	mustProg(t, root, "done", "AXXXX-K01", "--by", "a2")
	f, _ := progress.Load(root)
	if task := f.Task("AXXXX-K01"); task.State != progress.Done || task.By != "a2" || task.At == "" {
		t.Errorf("done: %+v", task)
	}
	mustProg(t, root, "reopen", "AXXXX-K01")
	mustProg(t, root, "cancel", "AXXXX-K01", "--reason", "dropped")
	mustProg(t, root, "weigh", "AXXXX-K01", "5")
	f, _ = progress.Load(root)
	if task := f.Task("AXXXX-K01"); task.State != progress.Cancelled || task.Reason != "dropped" || task.Weight != 5 {
		t.Errorf("after: %+v", task)
	}
}

func TestProgressCmd_summary(t *testing.T) {
	t.Run("LDCML-B03: The summary shows demands and stages", func(t *testing.T) {})
	root := progressProject(t, "hours")
	if out := mustProg(t, root, "summary"); !strings.Contains(out, "nothing in progress") {
		t.Errorf("empty: %q", out)
	}
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "cart", "--weight", "3")
	mustProg(t, root, "add", "task", "CHKPL-W02", "provider", "--weight", "5", "--estimate")
	mustProg(t, root, "done", "CHKPL-K01", "--by", "a")
	out := mustProg(t, root, "summary")
	for _, want := range []string{
		"Progress — 37% (3/8 hours)",
		"  CHKPL Checkout (plans/0012.md) — 37% (3/8) · 1 open, 1 weight(s) still estimates",
		"      CHKPL-W01 Foundation — 100% (3/3) · 0 open",
		"      CHKPL-W02 Payment — 0% (0/5) · 1 open",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "cart") || strings.Contains(out, "provider") {
		t.Errorf("no task in the summary:\n%s", out)
	}
	var rows []progress.Row
	if err := json.Unmarshal([]byte(mustProg(t, root, "summary", "--json")), &rows); err != nil || len(rows) != 3 {
		t.Errorf("json rows: %v %+v", err, rows)
	}
}

func TestProgressCmd_show(t *testing.T) {
	t.Run("LDCML-B04: Show prints the tasks", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "A")
	mustProg(t, root, "add", "task", "AXXXX", "alpha", "--weight", "1")
	mustProg(t, root, "add", "demand", "B")
	mustProg(t, root, "add", "task", "BXXXX", "beta", "--weight", "1")
	mustProg(t, root, "start", "AXXXX-K01", "--by", "a")
	all := mustProg(t, root, "show")
	// AXXXX is in motion, and shows its tasks; BXXXX is settled (none started), its line alone.
	if !strings.Contains(all, "AXXXX-K01 — alpha · 1") || !strings.Contains(all, "## BXXXX — B") || strings.Contains(all, "beta") || strings.Contains(all, "anchors:progress") {
		t.Errorf("all:\n%s", all)
	}
	if one := mustProg(t, root, "show", "BXXXX"); strings.Contains(one, "alpha") || !strings.Contains(one, "beta") {
		t.Errorf("one demand:\n%s", one)
	}
}

func TestProgressCmd_unit(t *testing.T) {
	t.Run("LDCML-B05: The unit is the project's", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "A")
	if b, _ := os.ReadFile(progress.Path(root)); !strings.Contains(string(b), "(0/0 points)") {
		t.Errorf("%s", b)
	}
}

func TestProgressCmd_refused(t *testing.T) {
	t.Run("LDCML-E01: A refused change writes nothing", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "A")
	before, _ := os.ReadFile(progress.Path(root))
	if _, err := prog(t, root, "done", "AXXXX-K09"); err == nil || !strings.Contains(err.Error(), "no task AXXXX-K09") {
		t.Errorf("unknown task: %v", err)
	}
	if _, err := prog(t, root, "add", "demand"); err == nil || !strings.Contains(err.Error(), "needs a title, or --plan") {
		t.Errorf("no title: %v", err)
	}
	if after, _ := os.ReadFile(progress.Path(root)); string(after) != string(before) {
		t.Error("a refused change writes nothing")
	}
}

func TestProgressCmd_rename(t *testing.T) {
	t.Run("LDCML-B06: A stage is renamed by command", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "Checkout")
	mustProg(t, root, "add", "stage", "CHCKT", "Sob demanda")
	mustProg(t, root, "add", "task", "CHCKT-W01", "x", "--weight", "2")
	if out := mustProg(t, root, "rename", "CHCKT-W01", "Não planejadas"); !strings.Contains(out, "✎ CHCKT-W01 — Não planejadas") {
		t.Errorf("said: %s", out)
	}
	mustProg(t, root, "start", "CHCKT-K01", "--by", "a") // in motion: its stages show
	if out := mustProg(t, root, "summary"); !strings.Contains(out, "CHCKT-W01 Não planejadas — 0% (0/2)") {
		t.Errorf("the new title, the same id and task: %s", out)
	}
}

func TestProgressCmd_unplanned(t *testing.T) {
	t.Run("LDCML-B07: Unplanned work is marked and shown", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "Checkout")
	mustProg(t, root, "add", "stage", "CHCKT", "Payment")
	mustProg(t, root, "add", "task", "CHCKT-W01", "refunds", "--weight", "8")
	mustProg(t, root, "add", "task", "CHCKT-W01", "fix the date parser", "--weight", "2", "--unplanned")
	if out := mustProg(t, root, "unplanned", "CHCKT-K01"); !strings.Contains(out, "◇ CHCKT-K01 unplanned") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "unplanned", "CHCKT-K01", "--undo"); !strings.Contains(out, "◇ CHCKT-K01 planned") {
		t.Errorf("said: %s", out)
	}
	mustProg(t, root, "start", "CHCKT-K01", "--by", "a") // in motion: its stages show
	out := mustProg(t, root, "summary")
	if !strings.Contains(out, "CHCKT Checkout — 0% (0/10) · 2 open, 1 in progress · 2 of 10 points unplanned") || !strings.Contains(out, "CHCKT-W01 Payment — 0% (0/10) · 2 open, 1 in progress · 2 of 10 points unplanned") {
		t.Errorf("the unplanned weight of the demand and the stage:\n%s", out)
	}
	if show := mustProg(t, root, "show"); !strings.Contains(show, "fix the date parser · 2 (unplanned)") || strings.Contains(show, "refunds · 8 (unplanned)") {
		t.Errorf("show marks the task:\n%s", show)
	}
}

func TestProgressCmd_moveAndDrop(t *testing.T) {
	t.Run("LDCML-B08: Found work moves into the stage it arose in", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "Checkout")
	mustProg(t, root, "add", "stage", "CHCKT", "Payment")
	mustProg(t, root, "add", "task", "CHCKT-W01", "refunds", "--weight", "8")
	mustProg(t, root, "add", "stage", "CHCKT", "Não planejadas")
	mustProg(t, root, "add", "task", "CHCKT-W02", "fix the parser", "--weight", "2", "--unplanned")
	if out := mustProg(t, root, "move", "CHCKT-K02", "CHCKT-W01"); !strings.Contains(out, "→ CHCKT-K02 now in CHCKT-W01") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "drop", "CHCKT-W02"); !strings.Contains(out, "✗ stage CHCKT-W02 removed") {
		t.Errorf("said: %s", out)
	}
	mustProg(t, root, "start", "CHCKT-K01", "--by", "a") // in motion: its stages show
	out := mustProg(t, root, "summary")
	if !strings.Contains(out, "CHCKT-W01 Payment — 0% (0/10) · 2 open, 1 in progress · 2 of 10 points unplanned") || strings.Contains(out, "Não planejadas") {
		t.Errorf("the found work inside its stage, the separate one gone:\n%s", out)
	}
}

func TestProgressCmd_frozenPlanOutOfTheTotal(t *testing.T) {
	t.Run("LDCML-B09: The summary leaves a frozen plan out of the total", func(t *testing.T) {})
	root := progressProject(t, "hours")
	frozen := "<!-- @anchors\n  code: LATRP\n  frozen: the provider is not chosen\n-->\n# Later\n"
	if err := os.WriteFile(filepath.Join(root, "plans", "later.md"), []byte(frozen), 0o644); err != nil {
		t.Fatal(err)
	}
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "cart", "--weight", "3")
	mustProg(t, root, "done", "CHKPL-K01", "--by", "a")
	mustProg(t, root, "add", "demand", "Later", "--plan", "plans/later.md")
	mustProg(t, root, "add", "task", "LATRP", "provider", "--weight", "5")
	out := mustProg(t, root, "summary")
	if !strings.Contains(out, "Progress — 100% (3/3 hours)") || !strings.Contains(out, "❄ frozen (the provider is not chosen), out of the total") {
		t.Errorf("the frozen plan is out of the total:\n%s", out)
	}
}

func TestProgressCmd_settledDemandIsOneLine(t *testing.T) {
	t.Run("LDCML-B10: A settled demand is one line", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "Shipped")
	mustProg(t, root, "add", "stage", "SHPPD", "Done stage")
	mustProg(t, root, "add", "task", "SHPPD-W01", "built", "--weight", "1")
	mustProg(t, root, "done", "SHPPD-K01", "--by", "a")
	mustProg(t, root, "add", "demand", "Later")
	mustProg(t, root, "add", "stage", "LTRAE", "Idle stage")
	mustProg(t, root, "add", "task", "LTRAE-W01", "waiting", "--weight", "1")
	mustProg(t, root, "add", "demand", "Now")
	mustProg(t, root, "add", "stage", "NWOXX", "Busy stage")
	mustProg(t, root, "add", "task", "NWOXX-W01", "working", "--weight", "1")
	mustProg(t, root, "start", "NWOXX-K01", "--by", "a")
	sum := mustProg(t, root, "summary")
	if !strings.Contains(sum, "SHPPD Shipped") || !strings.Contains(sum, "LTRAE Later") || strings.Contains(sum, "Done stage") || strings.Contains(sum, "Idle stage") || !strings.Contains(sum, "Busy stage") {
		t.Errorf("the summary:\n%s", sum)
	}
	show := mustProg(t, root, "show")
	if strings.Contains(show, "built") || strings.Contains(show, "waiting") || !strings.Contains(show, "working") || !strings.Contains(show, "## LTRAE — Later") {
		t.Errorf("show of the file:\n%s", show)
	}
	if one := mustProg(t, root, "show", "LTRAE"); !strings.Contains(one, "waiting") {
		t.Errorf("show of a settled demand details it:\n%s", one)
	}
}

func TestProgressCmd_replan(t *testing.T) {
	t.Run("LDCML-B11: replan points a demand at another plan file", func(t *testing.T) {})
	root := progressProject(t, "hours")
	mustProg(t, root, "add", "demand", "Videos")
	if err := os.MkdirAll(filepath.Join(root, "plans"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "plans", "videos.md"), []byte("# Videos\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := mustProg(t, root, "replan", "VDSIE", "plans/videos.md"); !strings.Contains(out, "VDSIE plan: plans/videos.md") {
		t.Errorf("replan says the new plan: %s", out)
	}
	if _, err := prog(t, root, "replan", "VDSIE", "plans/ghost.md"); err == nil || !strings.Contains(err.Error(), "no plan file plans/ghost.md") {
		t.Errorf("a plan that is no file is refused: %v", err)
	}
}

func TestProgressCmd_dropDemandAndLoose(t *testing.T) {
	t.Run("LDCML-B12: A demand born by mistake is dropped, and a loose one is warned", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "demand", "Again")
	if _, err := prog(t, root, "replan", "GNAIX", "plans/0012.md"); err == nil || !strings.Contains(err.Error(), "CHKPL") {
		t.Errorf("a plan another demand develops is refused, naming it: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "plans", "gone.md"), []byte("# Gone\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustProg(t, root, "add", "demand", "Gone", "--plan", "plans/gone.md")
	if err := os.Remove(filepath.Join(root, "plans", "gone.md")); err != nil {
		t.Fatal(err)
	}
	for _, read := range []string{"summary", "show"} {
		var out, errs strings.Builder
		c := newProgressTrackCmd()
		c.SetArgs([]string{read, "--root", root})
		c.SetOut(&out)
		c.SetErr(&errs)
		if err := c.Execute(); err != nil {
			t.Fatal(err)
		}
		if w := errs.String(); !strings.Contains(w, "GNOEX develops plans/gone.md, which does not exist") || !strings.Contains(w, "progress drop GNOEX") {
			t.Errorf("%s warns of the gone plan with the way out: %q", read, w)
		}
	}
	if out := mustProg(t, root, "drop", "GNOEX"); !strings.Contains(out, "✗ demand GNOEX removed") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "show"); strings.Contains(out, "GNOEX") {
		t.Errorf("the demand is gone:\n%s", out)
	}
}

func TestProgressCmd_groups(t *testing.T) {
	t.Run("LDCML-B13: Groups are managed by command", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "cart", "--weight", "3")
	mustProg(t, root, "add", "task", "CHKPL-W02", "provider", "--weight", "5")
	mustProg(t, root, "done", "CHKPL-K01", "--by", "a")
	if out := mustProg(t, root, "add", "group", "Reseller portal"); !strings.Contains(out, "✓ group G-01 — Reseller portal") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "add", "group", "1.0.6", "--in", "G-01"); !strings.Contains(out, "✓ group G-02 — 1.0.6 (in G-01)") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "put", "G-02", "CHKPL-W01", "CHKPL-K02"); !strings.Contains(out, "⊕ CHKPL-W01, CHKPL-K02 in G-02") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "take", "G-02", "CHKPL-K02"); !strings.Contains(out, "⊖ CHKPL-K02 out of G-02") {
		t.Errorf("said: %s", out)
	}
	out := mustProg(t, root, "groups")
	for _, want := range []string{
		"G-01 Reseller portal — 100% (3/3) · 0 open",
		"  G-02 1.0.6 — 100% (3/3) · 0 open",
		"      CHKPL Checkout — here 100% (3/3) · whole 37% (3/8)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if sum := mustProg(t, root, "summary"); !strings.Contains(sum, "Groups:\nG-01 Reseller portal") {
		t.Errorf("the summary ends with the groups:\n%s", sum)
	}
	var rows []progress.GroupRow
	if err := json.Unmarshal([]byte(mustProg(t, root, "groups", "G-02", "--json")), &rows); err != nil || len(rows) != 1 || rows[0].Demands[0].GlobalTotal != 8 {
		t.Errorf("json rows: %v %+v", err, rows)
	}
	mustProg(t, root, "rename", "G-02", "1.0.7")
	if out := mustProg(t, root, "drop", "G-01"); !strings.Contains(out, "✗ group G-01 removed") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "groups"); !strings.HasPrefix(out, "G-02 1.0.7") {
		t.Errorf("the inner group went up a level:\n%s", out)
	}
}

func TestProgressCmd_oldID(t *testing.T) {
	t.Run("LDCML-B14: An old id still works", func(t *testing.T) {})
	root := progressProject(t, "")
	content := "<!-- anchors:progress v1 — written by `anchors progress`; never edit by hand -->\n# Progress — 0% (0/1 points)\n\n" +
		"## D01 — Bugs — 0% (0/1)\n- [ ] D01.T1 — flaky · 1\n\n"
	h := sha256.Sum256([]byte(content))
	if err := os.WriteFile(progress.Path(root), []byte(content+"<!-- anchors:progress sum="+hex.EncodeToString(h[:])[:12]+" -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errs strings.Builder
	c := newProgressTrackCmd()
	c.SetArgs([]string{"done", "D01.T1", "--by", "a", "--root", root})
	c.SetOut(&out)
	c.SetErr(&errs)
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errs.String(), "D01.T1 is now BGSUX-K01") || !strings.Contains(out.String(), "✓ BGSUX-K01 done") {
		t.Errorf("said: %q %q", out.String(), errs.String())
	}
	if f, _ := progress.Load(root); f.Task("BGSUX-K01").State != progress.Done {
		t.Error("the task it names now is done")
	}
	if b, _ := os.ReadFile(progress.Path(root)); !progress.IsLegacyFile(string(b)) || !strings.Contains(string(b), "- [x] D01.T1 — flaky") {
		t.Errorf("written back in v1 until anchors migrate:\n%s", b)
	}
	if out := mustProg(t, root, "reopen", "D01.T1"); !strings.Contains(out, "BGSUX-K01 reopened") {
		t.Errorf("said: %s", out)
	}
}

func TestProgressCmd_tree(t *testing.T) {
	t.Run("LDCML-B15: progress --json answers anchors.progress/v1", func(t *testing.T) {})
	root := progressProject(t, "hours")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "cart", "--weight", "3")
	mustProg(t, root, "add", "group", "Portal")
	mustProg(t, root, "put", "G-01", "CHKPL-W01")
	out := mustProg(t, root, "--json")
	var v struct {
		Protocol string `json:"protocol"`
		Unit     string `json:"unit"`
		Groups   []struct {
			ID      string `json:"id"`
			Demands []struct {
				ID     string                `json:"id"`
				Stages []struct{ ID string } `json:"stages"`
			} `json:"demands"`
		} `json:"groups"`
		In map[string][]string `json:"in"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil || v.Protocol != "anchors.progress/v1" || v.Unit != "hours" ||
		len(v.Groups) != 1 || v.Groups[0].Demands[0].Stages[0].ID != "CHKPL-W01" || v.In["CHKPL-K01"][0] != "G-01" {
		t.Errorf("anchors.progress/v1: %v\n%s", err, out)
	}
	if out := mustProg(t, root); !strings.Contains(out, "Usage:") {
		t.Errorf("with no flag, the help: %s", out)
	}
}

func TestProgressCmd_spent(t *testing.T) {
	t.Run("LDCML-B16: done --spent and spent record the effort, and the summary shows it", func(t *testing.T) {})
	root := progressProject(t, "hours")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "cart", "--weight", "3")
	if out := mustProg(t, root, "done", "CHKPL-K01", "--by", "a", "--spent", "4"); !strings.Contains(out, "✓ CHKPL-K01 done by a · spent 4 hours") {
		t.Errorf("done --spent: %s", out)
	}
	if out := mustProg(t, root, "summary"); !strings.Contains(out, "· spent 4 hours on work estimated at 3") {
		t.Errorf("the summary: %s", out)
	}
	if out := mustProg(t, root, "spent", "CHKPL-K01", "2.5"); !strings.Contains(out, "✓ CHKPL-K01 spent 2.5 hours") {
		t.Errorf("spent corrects it: %s", out)
	}
	if _, err := prog(t, root, "spent", "CHKPL-K01", "lots"); err == nil {
		t.Error("an effort that is not a number is refused")
	}
}

func TestProgressCmd_require(t *testing.T) {
	t.Run("LDCML-B17: progress.require refuses a change that lacks what it asks, and missing lists the older items", func(t *testing.T) {})
	root := progressProject(t, "hours")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "old", "--weight", "2", "--estimate")
	mustProg(t, root, "done", "CHKPL-K01", "--by", "a")
	yaml := "version: 8\nlayers: {}\nprogress:\n  unit: hours\n  require:\n    add_task: [weight, group]\n    done: [spent]\n    add_demand: [plan_dates]\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"add", "task", "CHKPL-W01", "new", "--weight", "1"}, "needs --group <G-nn>"},
		{[]string{"add", "task", "CHKPL-W01", "new", "--weight", "1", "--estimate", "--group", "G-01"}, "real --weight"},
		{[]string{"done", "CHKPL-K01", "--by", "a"}, "--spent <n>"},
		{[]string{"add", "demand", "loose"}, "needs --plan"},
		{[]string{"add", "demand", "--plan", "plans/0012.md"}, "@start:"},
	} {
		_, err := prog(t, root, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "progress.require.") {
			t.Errorf("%v is refused naming %q and the requirement: %v", c.args, c.want, err)
		}
	}
	mustProg(t, root, "add", "group", "1.0.1")
	if out := mustProg(t, root, "add", "task", "CHKPL-W01", "new", "--weight", "1", "--group", "G-01"); !strings.Contains(out, "(in G-01)") {
		t.Errorf("--group puts the task in as it is born: %s", out)
	}
	out := mustProg(t, root, "missing")
	for _, want := range []string{"add_task.weight", "anchors progress weigh CHKPL-K01", "add_task.group", "anchors progress put <G-nn> CHKPL-K01",
		"done.spent", "anchors progress spent CHKPL-K01", "add_demand.plan_dates", "@start:"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing lists %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "CHKPL-K02") {
		t.Errorf("the task born with what is required is not listed:\n%s", out)
	}
	if out := mustProg(t, root, "missing", "--json"); !strings.Contains(out, `"need": "done.spent"`) {
		t.Errorf("missing --json: %s", out)
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\nlayers: {}\nprogress:\n  require:\n    done: [hours]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := prog(t, root, "missing"); err == nil || !strings.Contains(err.Error(), `"hours" is not one of spent`) {
		t.Errorf("an unknown requirement refuses the file: %v", err)
	}
}

func TestProgressCmd_release(t *testing.T) {
	t.Run("LDCML-B18: A group ships in a release roadmap.releases declares", func(t *testing.T) {})
	root := progressProject(t, "hours")
	if _, err := prog(t, root, "add", "group", "1.0.1", "--release", "1.0.1"); err == nil || !strings.Contains(err.Error(), "declares none") {
		t.Errorf("with no release declared, it says where to declare it: %v", err)
	}
	yaml := "version: 8\nlayers: {}\nprogress:\n  unit: hours\nroadmap:\n  releases:\n    - name: 1.0.1\n      target: 2027-01\n    - name: 1.0.2\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := mustProg(t, root, "add", "group", "1.0.1", "--release", "1.0.1"); !strings.Contains(out, "✓ group G-01 — 1.0.1 · release 1.0.1") {
		t.Errorf("add group --release: %s", out)
	}
	if _, err := prog(t, root, "release", "G-01", "2.0"); err == nil || !strings.Contains(err.Error(), "declared: 1.0.1, 1.0.2") {
		t.Errorf("an undeclared release names the declared: %v", err)
	}
	if out := mustProg(t, root, "release", "G-01", "1.0.2"); !strings.Contains(out, "✓ G-01 ships in 1.0.2") {
		t.Errorf("release: %s", out)
	}
	if out := mustProg(t, root, "release", "G-01", "-"); !strings.Contains(out, "tied to no release") {
		t.Errorf("release -: %s", out)
	}
}

func TestProgressCmd_weighFromFile(t *testing.T) {
	t.Run("LDCML-B19: weigh --from-file weighs many tasks at once, or none", func(t *testing.T) {})
	root := progressProject(t, "hours")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "a", "--weight", "1", "--estimate")
	mustProg(t, root, "add", "task", "CHKPL-W01", "b", "--weight", "1")
	mustProg(t, root, "done", "CHKPL-K02", "--by", "x")
	csv := filepath.Join(t.TempDir(), "w.csv")
	os.WriteFile(csv, []byte("task,weight,spent\n# converted from points\nCHKPL-K01, 6\nCHKPL-K02,3,4\n"), 0o644)
	if out := mustProg(t, root, "weigh", "--from-file", csv); !strings.Contains(out, "⚖ 2 task(s) weighed, 1 with the effort spent") {
		t.Errorf("weigh --from-file: %s", out)
	}
	body, _ := os.ReadFile(filepath.Join(root, progress.FileName))
	if !strings.Contains(string(body), "— a · 6\n") || !strings.Contains(string(body), "— b · 3 · done") || !strings.Contains(string(body), "· spent 4") {
		t.Errorf("the weights and the effort written:\n%s", body)
	}
	os.WriteFile(csv, []byte("CHKPL-K01,9\nCHKPL-K01,2,5\n"), 0o644)
	if _, err := prog(t, root, "weigh", "--from-file", csv); err == nil || !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("a line that fails refuses the whole file: %v", err)
	}
	if body2, _ := os.ReadFile(filepath.Join(root, progress.FileName)); string(body2) != string(body) {
		t.Error("nothing was written")
	}
	os.WriteFile(csv, []byte("CHKPL-K01;9\n"), 0o644)
	if _, err := prog(t, root, "weigh", "--from-file", csv); err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("a line that does not read is refused with its number: %v", err)
	}
}

func TestProgressCmd_flags(t *testing.T) {
	t.Run("LDCML-B20: Flags are managed by command", func(t *testing.T) {})
	root := progressProject(t, "")
	mustProg(t, root, "add", "demand", "--plan", "plans/0012.md")
	mustProg(t, root, "add", "task", "CHKPL-W01", "cart", "--weight", "3")
	mustProg(t, root, "done", "CHKPL-K01", "--by", "a")
	if out := mustProg(t, root, "flag", "admin", "--describe", "the admin panel"); !strings.Contains(out, "⚑ admin listed · the admin panel") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "flag", "admin", "CHKPL-W01"); !strings.Contains(out, "⚑ admin on CHKPL-W01") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "add", "task", "CHKPL-W02", "provider", "--weight", "5", "--flag", "admin,site"); !strings.Contains(out, "✓ task CHKPL-K02 — provider ⚑ admin ⚑ site") {
		t.Errorf("said: %s", out)
	}
	mustProg(t, root, "flag", "ops")
	if out := mustProg(t, root, "unflag", "site", "CHKPL-K02"); !strings.Contains(out, "⚐ site off CHKPL-K02") {
		t.Errorf("said: %s", out)
	}
	if out := mustProg(t, root, "drop", "ops"); !strings.Contains(out, "✗ flag ops removed") {
		t.Errorf("said: %s", out)
	}
	out := mustProg(t, root, "flags")
	for _, want := range []string{"⚑ admin — the admin panel — 37% (3/8) · 1 open", "⚑ site — — (0/0) · 0 open"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "ops") {
		t.Errorf("a dropped flag is gone:\n%s", out)
	}
	if out := mustProg(t, root, "flags", "admin"); !strings.Contains(out, "  - [x] CHKPL-K01 — cart · 3 · CHKPL-W01\n  - [ ] CHKPL-K02 — provider · 5 · CHKPL-W02") {
		t.Errorf("a flag lists its tasks:\n%s", out)
	}
	var rows []progress.TreeFlag
	if err := json.Unmarshal([]byte(mustProg(t, root, "flags", "--json")), &rows); err != nil || len(rows) != 2 || rows[0].Name != "admin" || len(rows[0].Tasks) != 2 {
		t.Errorf("json rows: %v %+v", err, rows)
	}
}
