// @anchors
//   code: BJTBR
//   ref: BRJSB

package ops

import (
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/queue"
)

// boardProject is a local project with a plan of two phases, one queued task, one finding and
// a progress demand with one task of two done.
func boardProject(t *testing.T, yaml string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "anchors.yaml", yaml)
	writeFile(t, root, "plans/01-base.md", "<!-- @anchors\n  code: PLANX\n-->\n# Base plan\n\n## PLANX-W01 — The tree\n\n## PLANX-W02 — The ruler (depends on PLANX-W01)\n")
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "plans/01-base.md", Kind: mapx.KindPlan, Code: "PLANX", Needs: []string{"OTHER-W01"}}}}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "a.spec.md", "# a\n")
	if _, err := queue.Enqueue(root, queue.Task{ID: "1-spec-a", Changed: "a.spec.md", Kind: "spec", Origin: "watch", SuggestedNext: "code", CreatedAt: "2026-12-04T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "issues/todo/2026-12-01--violation--dep-honored--a.md", "# VIOLATION: a.ts\n\n- **kind:** violation\n- **target (ruled):** a.ts\n- **gate:** dep-honored\n- **owner:** agente\n- **detected on:** 2026-12-01\n")
	f := &progress.File{Unit: "points"}
	d, _ := f.AddDemand("Base", "plans/01-base.md")
	a, _ := f.AddTask(d, "first", 2, false)
	_, _ = f.AddTask(d, "second", 2, false)
	_ = f.Done(a, "w", "2026-12-03", 0)
	if err := os.WriteFile(progress.Path(root), []byte(progress.Render(f)), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBoardJSON_local(t *testing.T) {
	t.Run("BRJSB-B01: In local or manual mode the board holds the queue's tasks and the issue folders' findings, the map's plans and their phases, and the weighted progress", func(t *testing.T) {})
	root := boardProject(t, "version: 8\nlayers: {}\nworkflow:\n  mode: manual\n")
	b, err := buildBoard(root, time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if b.Protocol != "anchors.board/v1" || b.Mode != "manual" || b.GeneratedAt != "2026-12-04T12:00:00Z" {
		t.Errorf("the envelope: %+v", b)
	}
	kinds := map[string]bool{}
	for _, tk := range b.Tickets {
		kinds[strings.SplitN(tk.ID, ":", 2)[0]+"/"+tk.Kind] = true
	}
	if !kinds["task/change"] || !kinds["issue/finding"] || !kinds["progress/progress"] || len(b.Tickets) != 4 {
		t.Errorf("the task, the finding and the two progress tasks: %+v", b.Tickets)
	}
	if len(b.Plans) != 1 || b.Plans[0].Title != "Base plan" || strings.Join(b.Plans[0].Needs, ",") != "OTHER-W01" {
		t.Errorf("the plan: %+v", b.Plans)
	}
	if len(b.Phases) != 2 || b.Phases[1].Code != "PLANX-W02" || b.Phases[1].Title != "The ruler" || strings.Join(b.Phases[1].DependsOn, ",") != "PLANX-W01" || b.Phases[1].Plan != "plans/01-base.md" {
		t.Errorf("the phases: %+v", b.Phases)
	}
	if b.Progress == nil || b.Progress.Unit != "points" || b.Progress.Done != 2 || b.Progress.Total != 4 || b.Progress.Percent != 50 || len(b.Progress.Demands) != 1 {
		t.Errorf("the progress: %+v", b.Progress)
	}
	if empty, err := buildBoard(boardProjectEmpty(t), time.Now()); err != nil || empty.Mode != "local" || len(empty.Tickets) != 0 || empty.Progress != nil {
		t.Errorf("a project with no mode, no work and no progress: %+v %v", empty, err)
	}
}

func boardProjectEmpty(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "anchors.yaml", "version: 8\nlayers: {}\n")
	return root
}

func TestBoardJSON_github(t *testing.T) {
	t.Run("BRJSB-B02: In github mode the board holds the repository's cards, as the GitHub collection reads them", func(t *testing.T) {})
	root := boardProject(t, "version: 8\nlayers: {}\nworkflow:\n  mode: github\n  repo: o/r\n  labels: [anchors]\n")
	prev := collectGitHub
	defer func() { collectGitHub = prev }()
	asked := ""
	collectGitHub = func(repo string) ([]byte, error) {
		asked = repo
		return []byte(`{"items":[{"number":7,"title":"[ABCDE] x","state":"anchors:in-review","owner":"h/s"}]}`), nil
	}
	b, err := buildBoard(root, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if asked != "o/r" || b.Repo != "o/r" || len(b.Tickets) != 1 || b.Tickets[0].ID != "github:#7" || b.Tickets[0].Execution.State != "working" {
		t.Errorf("the repository's cards, not the local queue: %+v", b.Tickets)
	}
}

func TestBoardJSON_refusals(t *testing.T) {
	t.Run("BRJSB-E01: A configuration that does not load, or a GitHub board that cannot be read, is an error", func(t *testing.T) {})
	if _, err := buildBoard(t.TempDir(), time.Now()); err == nil {
		t.Error("no anchors.yaml")
	}
	root := boardProject(t, "version: 8\nlayers: {}\nworkflow:\n  mode: github\n  repo: o/r\n  labels: [anchors]\n")
	prev := collectGitHub
	defer func() { collectGitHub = prev }()
	collectGitHub = func(string) ([]byte, error) { return []byte("not json"), nil }
	if _, err := buildBoard(root, time.Now()); err == nil || !strings.Contains(err.Error(), "GitHub board") {
		t.Errorf("an unreadable board: %v", err)
	}
}

func TestBoardJSON_fromTheCollectedBoard(t *testing.T) {
	t.Run("BRJSB-B03: --from reads the cards of a board.json the collection already wrote, collecting nothing", func(t *testing.T) {})
	root := boardProject(t, "version: 8\nlayers: {}\nworkflow:\n  mode: github\n  repo: o/r\n  labels: [anchors]\n")
	writeFile(t, root, "_board/board.json", `{"takenAt":"t","repo":"o/r","items":[{"number":3,"title":"[ABCDE] x","state":"anchors:to-do","needs":["PLANX-W01"],"parent":"PLANX-W02"}]}`)
	prev := collectGitHub
	defer func() { collectGitHub = prev }()
	collectGitHub = func(string) ([]byte, error) { t.Error("no collection when --from is given"); return nil, nil }
	b, err := buildBoardFrom(root, filepath.Join(root, "_board/board.json"), time.Now())
	if err != nil || len(b.Tickets) != 1 || b.Tickets[0].Phase != "PLANX-W02" || strings.Join(b.Tickets[0].Needs, ",") != "PLANX-W01" || len(b.Phases) != 2 {
		t.Errorf("the collected cards, with the map's phases: %v %+v", err, b)
	}
}

func TestBoardServe_protocol(t *testing.T) {
	t.Run("BRJSB-B04: board serve serves the live read in the protocol at /board.v1.json, and a failed read as the error", func(t *testing.T) {})
	root := boardProject(t, "version: 8\nlayers: {}\nworkflow:\n  mode: github\n  repo: o/r\n  labels: [anchors]\n")
	h := boardV1Handler(root, func() ([]byte, error) {
		return []byte(`{"items":[{"number":9,"title":"t","state":"anchors:in-test"}]}`), nil
	})
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", "/board.v1.json", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"protocol": "anchors.board/v1"`) || !strings.Contains(rec.Body.String(), `"github:#9"`) {
		t.Errorf("served: %d %s", rec.Code, rec.Body.String())
	}
	bad := boardV1Handler(root, func() ([]byte, error) { return nil, errors.New("rate limited") })
	rec = httptest.NewRecorder()
	bad(rec, httptest.NewRequest("GET", "/board.v1.json", nil))
	if rec.Code != 502 || !strings.Contains(rec.Body.String(), "rate limited") {
		t.Errorf("a failed read: %d %s", rec.Code, rec.Body.String())
	}
}

func TestBoardJSON_groups(t *testing.T) {
	t.Run("BRJSB-B05: The phases, the demands and the cards that work a phase carry their progress groups", func(t *testing.T) {})
	root := t.TempDir()
	plan := "<!-- @anchors\n  code: PLANX\n-->\n# Base plan\n\n## PLANX-W01 — The tree\n\n## PLANX-W02 — The ruler\n"
	f := &progress.File{Unit: "points"}
	d, err := f.PlanDemand("plans/01-base.md", plan, "")
	if err != nil {
		t.Fatal(err)
	}
	outer, _ := f.AddGroup("Portal", "")
	inner, _ := f.AddGroup("1.0.1", outer)
	if _, err := f.Put(inner, d+"-W01"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(progress.Path(root), []byte(progress.Render(f)), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &boardproto.Board{
		Phases:   []boardproto.Phase{{Code: "PLANX-W01"}, {Code: "PLANX-W02"}},
		Progress: &boardproto.Progress{Demands: []boardproto.Demand{{ID: d}}},
		Tickets:  []boardproto.Ticket{{ID: "github:#1", Phase: "PLANX-W01"}, {ID: "github:#2", Phase: "PLANX-W02"}},
	}
	boardGroups(root, b)
	want := outer + "," + inner // in tree order
	if strings.Join(b.Phases[0].Groups, ",") != want || len(b.Phases[1].Groups) != 0 ||
		strings.Join(b.Tickets[0].Groups, ",") != want || len(b.Tickets[1].Groups) != 0 {
		t.Errorf("the phase in the inner group and the card that works it carry both groups, the other none: %+v %+v", b.Phases, b.Tickets)
	}
	if len(b.Progress.Demands[0].Groups) != 0 {
		t.Errorf("a demand only one of whose stages is grouped falls in no group: %+v", b.Progress.Demands[0])
	}
}

func TestBoardJSON_progressTasks(t *testing.T) {
	t.Run("BRJSB-B06: The progress file's tasks are on the board", func(t *testing.T) {})
	root := boardProject(t, "version: 8\nlayers: {}\nworkflow:\n  mode: manual\n")
	b, err := buildBoard(root, time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tk := range b.Tickets {
		if tk.Kind != "progress" {
			continue
		}
		if tk.Task == nil || tk.Task.Plan != "plans/01-base.md" || tk.Task.Weight != 2 || tk.ID != "progress:"+tk.Task.ID {
			t.Errorf("the ticket carries its task: %+v", tk)
		}
		got = append(got, tk.Name+"/"+tk.State+"/"+tk.Resolved)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != "first/done/2026-12-03 second/to-do/" {
		t.Errorf("one done on its day, one to do: %v", got)
	}
}
