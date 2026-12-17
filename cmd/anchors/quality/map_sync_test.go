// @anchors
//   code: MSTMA
//   ref: MPSYN

package quality

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/co2-lab/anchors/internal/testkit"
)

type syncRepo struct {
	root string
	cfg  *config.Config
	git  func(args ...string) string
}

func newSyncRepo(t *testing.T, trackMap bool) syncRepo {
	t.Helper()
	root := t.TempDir()
	past := false // the base commits are dated in the past, as a real project's are
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if past {
			c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_DATE=2026-09-01T12:00:00", "GIT_COMMITTER_DATE=2026-09-01T12:00:00")
		}
		out, err := c.CombinedOutput()
		if err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q")
	yaml := "version: 6\nlayers:\n  spec:\n    pattern: \"src/*.spec.md\"\n    kind: spec\n  code:\n    pattern: \"src/*.ts\"\n    kind: code\nderived:\n  anchor: code\n  files:\n    spec: [\"{{dir}}/{{name}}.spec.md\"]\n"
	touchWrite(t, root, "anchors.yaml", yaml)
	touchWrite(t, root, "src/pay.spec.md", "<!-- @anchors\n  code: PAYMX\n  updated_at: 2026-09-01\n-->\n# Pay\n\n### PAYMX-B01 — charges\n")
	touchWrite(t, root, "src/pay.ts", "export const pay = 1\n")
	touchWrite(t, root, "src/other.ts", "export const other = 1\n")
	git("add", ".")
	past = true
	git("commit", "-qm", "base")
	cfg, err := config.Load(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	files, _ := scan.Walk(root, cfg)
	g := mapx.Build(files, cfg, gitmeta.AllCommitDates(root))
	for i := range g.Nodes {
		if g.Nodes[i].ID == "src/pay.spec.md" {
			g.Nodes[i].Signal = &mapx.TestSignal{ProvenCodes: []string{"PAYMX-B01"}, AtRev: g.Nodes[i].Rev}
		}
	}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	if trackMap {
		git("add", mapx.DefaultPath, mapx.SignalsFile)
		git("commit", "-qm", "map")
	}
	past = false
	return syncRepo{root, cfg, git}
}

// the edit the tests commit: the spec staged, other.ts edited and not staged, new.ts untracked
func (r syncRepo) change(t *testing.T) []touchDecision {
	t.Helper()
	touchWrite(t, r.root, "src/pay.spec.md", "<!-- @anchors\n  code: PAYMX\n  updated_at: 2026-09-01\n-->\n# Pay\n\n### PAYMX-B01 — charges the amount\n")
	r.git("add", "src/pay.spec.md")
	touchWrite(t, r.root, "src/other.ts", "export const other = 2 // not staged\n")
	touchWrite(t, r.root, "src/new.ts", "export const fresh = 1\n")
	bumped, _, err := touchRun(r.root, true, false, gitmeta.Today(), nil, nil)
	if err != nil || len(bumped) != 1 {
		t.Fatalf("the hook dates the staged spec, got %+v %v", bumped, err)
	}
	return bumped
}

// stagedMap is the map the commit will record: the index's.
func (r syncRepo) stagedMap(t *testing.T) *mapx.Graph {
	t.Helper()
	g := stagedMap(r.root, filepath.Join(r.root, mapx.DefaultPath))
	if g == nil {
		t.Fatal("no map in the index")
	}
	return g
}

func nodeOf(g *mapx.Graph, id string) *mapx.Node {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

func TestSyncMap_theCommittedMapIsTheBuildsMap(t *testing.T) {
	t.Run("MPSYN-B01: The committed map is the one a build of the commit makes", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	bumped := r.change(t)
	if msg, err := syncMapForCommit(r.root, r.cfg, bumped); err != nil || !strings.Contains(msg, "staged") {
		t.Fatalf("the map is synced and staged, got %q %v", msg, err)
	}
	r.git("commit", "-qm", "change")
	committed := r.git("show", "HEAD:"+mapx.DefaultPath)
	// what the CI does: build the commit's files, keeping what the committed map holds
	files, err := scan.WalkStaged(r.root, r.cfg)
	if err != nil {
		t.Fatal(err)
	}
	built := mapx.Build(files, r.cfg, gitmeta.AllCommitDates(r.root))
	tmp := filepath.Join(t.TempDir(), "committed.yaml")
	if err := os.WriteFile(tmp, []byte(committed), 0o644); err != nil {
		t.Fatal(err)
	}
	was, err := mapx.Load(tmp)
	if err != nil {
		t.Fatal(err)
	}
	mapx.PreserveStamps(built, was)
	built.Flow = was.Flow
	if !reflect.DeepEqual(built.Nodes, was.Nodes) || !reflect.DeepEqual(built.Edges, was.Edges) {
		t.Fatalf("a build of the commit differs from the committed map:\nbuilt %+v\ncommitted %+v", built.Nodes, was.Nodes)
	}
}

func TestSyncMap_aDatedFileKeepsItsProofs(t *testing.T) {
	t.Run("MPSYN-B02: A dated file keeps its proofs", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	bumped := r.change(t)
	// the proof was measured at the staged content BEFORE the date: re-measure it there
	g, _ := mapx.Load(filepath.Join(r.root, mapx.DefaultPath))
	if n := nodeOf(g, "src/pay.spec.md"); n != nil {
		n.Rev = scan.ShortHash([]byte(bumped[0].Old))
		n.Signal.AtRev = n.Rev
	}
	if err := mapx.Save(g, filepath.Join(r.root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := syncMapForCommit(r.root, r.cfg, bumped); err != nil {
		t.Fatal(err)
	}
	g = r.stagedMap(t)
	n := nodeOf(g, "src/pay.spec.md")
	if n == nil || n.Signal == nil || n.Signal.AtRev != n.Rev || n.Rev != scan.ShortHash([]byte(bumped[0].Content)) {
		t.Fatalf("the proof moves to the dated revision, got %+v", n)
	}
}

func TestSyncMap_theIndexNotTheTree(t *testing.T) {
	t.Run("MPSYN-B03: The index, not the tree", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	bumped := r.change(t)
	if _, err := syncMapForCommit(r.root, r.cfg, bumped); err != nil {
		t.Fatal(err)
	}
	g := r.stagedMap(t)
	if n := nodeOf(g, "src/other.ts"); n == nil || n.Rev != scan.ShortHash([]byte("export const other = 1\n")) {
		t.Errorf("the unstaged edit is not in the map, got %+v", n)
	}
	if nodeOf(g, "src/new.ts") != nil {
		t.Error("the untracked file is not in the map")
	}
}

func TestSyncMap_anUntrackedMapIsLeftAlone(t *testing.T) {
	t.Run("MPSYN-B04: An untracked map is left alone", func(t *testing.T) {})
	r := newSyncRepo(t, false)
	before, _ := os.ReadFile(filepath.Join(r.root, mapx.DefaultPath))
	if msg, err := syncMapForCommit(r.root, r.cfg, r.change(t)); err != nil || msg != "" {
		t.Fatalf("nothing to sync, got %q %v", msg, err)
	}
	if after, _ := os.ReadFile(filepath.Join(r.root, mapx.DefaultPath)); string(after) != string(before) {
		t.Error("an untracked map is not written")
	}
}

func TestSyncMap_aMapThatCannotBeWritten(t *testing.T) {
	t.Run("MPSYN-E01: A map that cannot be written gives the error back", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	bumped := r.change(t)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	if err := os.Remove(mapPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(mapPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := syncMapForCommit(r.root, r.cfg, bumped); err == nil {
		t.Fatal("a map that cannot be written gives the error back")
	}
}

func TestSyncMap_untouchedFilesKeepHeadsProofs(t *testing.T) {
	t.Run("MPSYN-B05: A file the commit does not change keeps the proofs HEAD had", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	// another session edits the proven spec outside its rules and does not stage it; a map
	// build drops its proof
	touchWrite(t, r.root, "src/pay.spec.md", "<!-- @anchors\n  code: PAYMX\n  updated_at: 2026-09-01\n-->\n# Pay, edited elsewhere\n\n### PAYMX-B01 — charges\n")
	old, _ := mapx.Load(mapPath)
	files, _ := scan.Walk(r.root, r.cfg)
	g := mapx.Build(files, r.cfg, gitmeta.AllCommitDates(r.root))
	mapx.PreserveStamps(g, old)
	if n := nodeOf(g, "src/pay.spec.md"); n.Signal != nil {
		t.Fatal("the rebuild must have dropped the edited spec's proof")
	}
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	// this commit only carries other.ts
	touchWrite(t, r.root, "src/other.ts", "export const other = 3\n")
	r.git("add", "src/other.ts")
	if msg, err := syncMapForCommit(r.root, r.cfg, nil); err != nil || !strings.Contains(msg, "staged apart") {
		t.Fatalf("the tree is ahead: the commit's map is staged apart, got %q %v", msg, err)
	}
	if n := nodeOf(r.stagedMap(t), "src/pay.spec.md"); n == nil || n.Signal == nil || n.Signal.ProvenCodes[0] != "PAYMX-B01" {
		t.Errorf("the committed map keeps the spec's proof from HEAD, got %+v", n)
	}
}

func TestSyncMap_theTreeKeepsItsMap(t *testing.T) {
	t.Run("MPSYN-B06: With the tree ahead of the commit, the map on disk stays the tree's", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	g, _ := mapx.Load(mapPath)
	nodeOf(g, "src/other.ts").Signal = &mapx.TestSignal{TotalLines: 1, CoveredLines: 1, AtRev: "tree-rev"}
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	bumped := r.change(t)
	if _, err := syncMapForCommit(r.root, r.cfg, bumped); err != nil {
		t.Fatal(err)
	}
	disk, _ := mapx.Load(mapPath)
	if n := nodeOf(disk, "src/other.ts"); n.Signal == nil || n.Signal.AtRev != "tree-rev" {
		t.Errorf("the map on disk keeps what was measured of the tree, got %+v", n.Signal)
	}
	if n := nodeOf(r.stagedMap(t), "src/pay.spec.md"); n == nil || n.Rev != scan.ShortHash([]byte(bumped[0].Content)) {
		t.Errorf("the staged map is the commit's, got %+v", n)
	}

	clean := newSyncRepo(t, true)
	touchWrite(t, clean.root, "src/pay.spec.md", "<!-- @anchors\n  code: PAYMX\n  updated_at: 2026-09-01\n-->\n# Pay\n\n### PAYMX-B01 — charges clean\n")
	clean.git("add", "src/pay.spec.md")
	if msg, err := syncMapForCommit(clean.root, clean.cfg, nil); err != nil || strings.Contains(msg, "apart") {
		t.Fatalf("a clean tree writes the map as usual, got %q %v", msg, err)
	}
	onDisk, _ := os.ReadFile(filepath.Join(clean.root, mapx.DefaultPath))
	if staged := clean.git("show", ":"+mapx.DefaultPath); staged != string(onDisk) {
		t.Error("with a clean tree the map on disk is the one staged")
	}
	signals, _ := os.ReadFile(filepath.Join(clean.root, mapx.SignalsFile))
	if staged := clean.git("show", ":"+mapx.SignalsFile); len(signals) == 0 || staged != string(signals) {
		t.Errorf("its signals file is staged with it: %q", staged)
	}
}

func TestSyncMap_stagedApartBelowTheTop(t *testing.T) {
	t.Run("MPSYN-B06: With the tree ahead of the commit, the map on disk stays the tree's", func(t *testing.T) {})
	top := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", top, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "base")
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Signal: &mapx.TestSignal{Passed: 1}}}}
	if err := os.MkdirAll(filepath.Join(top, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := stageMapBlob(filepath.Join(top, "app"), g); err != nil {
		t.Fatal(err)
	}
	if staged := strings.Fields(git("ls-files", "--cached")); strings.Join(staged, " ") != "app/"+mapx.DefaultPath+" app/"+mapx.SignalsFile {
		t.Errorf("the map and its signals file are staged in the project's own directory, got %q", staged)
	}
}

func TestSyncMap_keepsWhatWasMeasuredSinceHead(t *testing.T) {
	t.Run("MPSYN-B07: What was measured after the last commit survives the next one", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	// a new file, measured before it is staged, and an unchanged one measured after HEAD
	touchWrite(t, r.root, "src/new.ts", "export const fresh = 1\n")
	files, _ := scan.Walk(r.root, r.cfg)
	g := mapx.Build(files, r.cfg, gitmeta.AllCommitDates(r.root))
	for i := range g.Nodes {
		switch g.Nodes[i].ID {
		case "src/new.ts", "src/other.ts":
			g.Nodes[i].Signal = &mapx.TestSignal{CoveredLines: 1, TotalLines: 1, LineCoverage: 100, AtRev: g.Nodes[i].Rev, CoverageRev: g.Nodes[i].Rev}
		}
	}
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	r.git("add", "src/new.ts")
	if _, err := syncMapForCommit(r.root, r.cfg, nil); err != nil {
		t.Fatal(err)
	}
	for _, m := range []*mapx.Graph{r.stagedMap(t), loadedMap(t, mapPath)} {
		for _, id := range []string{"src/new.ts", "src/other.ts"} {
			if n := nodeOf(m, id); n == nil || n.Signal == nil || n.Signal.TotalLines != 1 {
				t.Errorf("%s keeps what was measured of its content since HEAD, got %+v", id, n)
			}
		}
	}
}

func loadedMap(t *testing.T, path string) *mapx.Graph {
	t.Helper()
	g, err := mapx.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestSyncMap_aFileAsHeadHasItTakesHeadsMeasurement(t *testing.T) {
	t.Run("MPSYN-B08: A file the commit leaves as HEAD has it takes HEAD's measurement over one carried from the tree's edit", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	// another session edits the proven rule and does not stage it; a map build carries the
	// spec's evidence with the rule's scenarios stale
	touchWrite(t, r.root, "src/pay.spec.md", "<!-- @anchors\n  code: PAYMX\n  updated_at: 2026-09-01\n-->\n# Pay\n\n### PAYMX-B01 — charges, edited elsewhere\n")
	old, _ := mapx.Load(mapPath)
	files, _ := scan.Walk(r.root, r.cfg)
	g := mapx.Build(files, r.cfg, gitmeta.AllCommitDates(r.root))
	mapx.PreserveStamps(g, old)
	if n := nodeOf(g, "src/pay.spec.md"); n.Signal == nil || len(n.Signal.StaleCodes) != 1 {
		t.Fatalf("the rebuild carries the spec with its rule stale, got %+v", n.Signal)
	}
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	touchWrite(t, r.root, "src/other.ts", "export const other = 3\n")
	r.git("add", "src/other.ts")
	if _, err := syncMapForCommit(r.root, r.cfg, nil); err != nil {
		t.Fatal(err)
	}
	if n := nodeOf(r.stagedMap(t), "src/pay.spec.md"); n == nil || n.Signal == nil || len(n.Signal.StaleCodes) != 0 || n.Signal.ProvenCodes[0] != "PAYMX-B01" {
		t.Errorf("the committed map has HEAD's proof of HEAD's content, got %+v", n)
	}
}

func TestSyncMapForCommit_aMovedFileKeepsItsProof(t *testing.T) {
	t.Run("MPSYN-B09: A file the commit moves is the same node at its new path in the committed map, its proof with it", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	r.git("mv", "src/pay.spec.md", "src/payment.spec.md")
	if _, err := syncMapForCommit(r.root, r.cfg, nil); err != nil {
		t.Fatal(err)
	}
	m := r.stagedMap(t)
	if nodeOf(m, "src/pay.spec.md") != nil {
		t.Error("the old path is gone from the committed map")
	}
	if n := nodeOf(m, "src/payment.spec.md"); n == nil || n.Signal == nil || n.Signal.ProvenCodes[0] != "PAYMX-B01" || n.SignalStale() {
		t.Errorf("the moved spec keeps its proof, fresh, got %+v", n)
	}
}

// The tree's map stays the tree's: a file edited in the tree with comments alone, and not staged,
// keeps on disk the revisions of its content and what was measured of it. Measured on a project: the
// hook carried the disk map's node to the index's revision, and wrote it back — the node read
// the tree's revision with the line revision of HEAD's content, and no ingestion cleared the
// stale coverage of 64 files.
func TestSyncMap_aCommentEditInTheTreeKeepsItsRevisionsOnDisk(t *testing.T) {
	t.Run("MPSYN-B10: A file edited in the tree with comments alone keeps on disk its revisions and its measurement", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	r.cfg = testkit.WithComments(r.cfg)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	edited := "// Stryker disable next-line all: the literal is the contract\nexport const other = 1\n"
	touchWrite(t, r.root, "src/other.ts", edited)
	files, _ := scan.Walk(r.root, r.cfg)
	old, _ := mapx.Load(mapPath)
	g := mapx.Build(files, r.cfg, gitmeta.AllCommitDates(r.root))
	mapx.PreserveStamps(g, old)
	tree := nodeOf(g, "src/other.ts")
	treeRev, treeLine := tree.Rev, tree.LineRev
	tree.Signal = &mapx.TestSignal{TotalLines: 1, CoveredLines: 1, AtRev: treeRev}
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	touchWrite(t, r.root, "src/pay.ts", "export const pay = 2\n")
	r.git("add", "src/pay.ts")
	if msg, err := syncMapForCommit(r.root, r.cfg, nil); err != nil || !strings.Contains(msg, "apart") {
		t.Fatalf("the tree is ahead: the commit's map is staged apart, got %q %v", msg, err)
	}
	disk, _ := mapx.Load(mapPath)
	n := nodeOf(disk, "src/other.ts")
	if n.Rev != treeRev || n.LineRev != treeLine || n.Signal == nil || n.Signal.AtRev != treeRev || n.SignalStale() {
		t.Errorf("the map on disk keeps the tree's revisions and coverage: rev %s/%s line %s/%s signal %+v", n.Rev, treeRev, n.LineRev, treeLine, n.Signal)
	}
}

func TestSyncProgress_aMovedPlanTakesItsDemandAlong(t *testing.T) {
	t.Run("MPSYN-B11: A plan the commit moves takes its demand along, and the progress file is staged when nothing else of it is unstaged", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	touchWrite(t, r.root, "plans/review/videos.md", "# Videos\n")
	if err := progress.Update(r.root, "", func(f *progress.File) error {
		_, err := f.AddDemand("Videos", "plans/review/videos.md")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	r.git("add", "plans/review/videos.md", progress.FileName)
	r.git("commit", "-qm", "plan")
	r.git("mv", "plans/review/videos.md", "plans/videos.md")
	msg, err := syncProgressForCommit(r.root)
	if err != nil || !strings.Contains(msg, "plans/review/videos.md → plans/videos.md (staged)") {
		t.Fatalf("the demand follows the move and the file is staged, got %q %v", msg, err)
	}
	f, _ := progress.Load(r.root)
	if f.Demands[0].Plan != "plans/videos.md" {
		t.Errorf("the demand points at the new path, got %+v", f.Demands[0])
	}
	if staged := r.git("diff", "--cached", "--name-only"); !strings.Contains(staged, progress.FileName) {
		t.Errorf("the progress file goes with the commit, got %q", staged)
	}
}

func TestSyncMap_signalsGoToADeltaOfTheirOwn(t *testing.T) {
	t.Run("MPSYN-B12: What a commit measured goes to a delta of its own, and the base the branches share stays as HEAD has it", func(t *testing.T) {})
	r := newSyncRepo(t, true)
	mapPath := filepath.Join(r.root, mapx.DefaultPath)
	headBase := r.git("show", "HEAD:"+mapx.SignalsFile)
	g := loadedMap(t, mapPath)
	for i := range g.Nodes {
		if g.Nodes[i].ID == "src/other.ts" {
			g.Nodes[i].Signal = &mapx.TestSignal{CoveredLines: 1, TotalLines: 1, LineCoverage: 100, AtRev: g.Nodes[i].Rev, CoverageRev: g.Nodes[i].Rev}
		}
	}
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	r.git("add", "src/other.ts")
	if _, err := syncMapForCommit(r.root, r.cfg, nil); err != nil {
		t.Fatal(err)
	}
	staged := r.git("diff", "--cached", "--name-only")
	if strings.Contains(staged, mapx.SignalsFile) || !strings.Contains(staged, mapx.SignalsDir+"/") {
		t.Errorf("the commit carries a delta and leaves the base alone, staged:\n%s", staged)
	}
	if got := r.git("show", ":"+mapx.SignalsFile); got != headBase {
		t.Error("the base in the index changed")
	}
	if n := nodeOf(r.stagedMap(t), "src/other.ts"); n == nil || n.Signal == nil || n.Signal.TotalLines != 1 {
		t.Errorf("the staged map reads the delta over the base: %+v", n)
	}

	// The map staged apart writes its own delta over the index.
	for i := range g.Nodes {
		if g.Nodes[i].ID == "src/other.ts" {
			g.Nodes[i].Signal.TotalLines = 2
		}
	}
	if err := stageMapBlob(r.root, g); err != nil {
		t.Fatal(err)
	}
	if got := r.git("show", ":"+mapx.SignalsFile); got != headBase {
		t.Error("staged apart, the base in the index changed")
	}
	if n := nodeOf(r.stagedMap(t), "src/other.ts"); n == nil || n.Signal == nil || n.Signal.TotalLines != 2 {
		t.Errorf("staged apart, the delta holds the new measurement: %+v", n)
	}
	if deltas := strings.Fields(r.git("ls-files", "--", mapx.SignalsDir)); len(deltas) != 1 {
		t.Errorf("the open delta is rewritten, not doubled: %v", deltas)
	}
}
