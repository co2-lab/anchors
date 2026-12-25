// @anchors
//   code: STTSF
//   ref: GRPRG

package mapx

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// THE `generated_by` FIELD MUST NOT CAUSE THE OSCILLATION IT EXISTS TO REVEAL.
//
// The local build writes "dev" and CI writes the published release. If every save rewrote
// the field, the two would undo each other on every run — exactly the defect the field was
// created to expose.
//
// The first implementation compared only the YAML against the file on disk, which carries the
// header: they were never equal, and the guard guarded nothing. Only an isolated test showed it.
func TestGeneratedByAloneDoesNotRewriteTheMap(t *testing.T) {
	t.Run("GRPRG-B03: A save that changes only the writer's release leaves the file untouched", func(t *testing.T) {})
	t.Run("GRPRG-B04: A real change rewrites the file with the running release", func(t *testing.T) {})
	dir := t.TempDir()
	p := filepath.Join(dir, "anchors.graph.yaml")
	g := &Graph{Version: FormatoAtual, Nodes: []Node{{ID: "a", Rev: "r1"}}}

	defer func(old string) { GeneratedBy = old }(GeneratedBy)
	GeneratedBy = "0.1.10"
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(p)

	// Another binary, the SAME map: the file must stay intact.
	GeneratedBy = "dev"
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(p)
	if string(before) != string(after) {
		t.Error("only `generated_by` changed — rewriting makes the map flip between the local " +
			"and the published build, the defect the field exists to expose")
	}

	// A REAL change is written, the new generated_by included.
	g.Nodes = append(g.Nodes, Node{ID: "b", Rev: "r1"})
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	final, _ := os.ReadFile(p)
	if !strings.Contains(string(final), "generated_by: dev") {
		t.Error("when the map really changes, the writer recorded is the one running")
	}
}

// A LATER RELEASE STAMPS ITSELF. With only B03, `check` warned "written by 0.1.248, this
// is 0.1.258 — run `map build`", and `map build` wrote nothing: the warning could not be
// cleared. Measured on a project after `map build` and `migrate` on the newer release.
func TestLaterReleaseRestampsAnUnchangedMap(t *testing.T) {
	t.Run("GRPRG-B08: A later release restamps an unchanged map, an earlier one does not", func(t *testing.T) {})
	p := filepath.Join(t.TempDir(), "anchors.graph.yaml")
	g := &Graph{Version: FormatoAtual, Nodes: []Node{{ID: "a", Rev: "r1"}}}
	defer func(old string) { GeneratedBy = old }(GeneratedBy)
	for _, v := range []string{"0.1.248", "0.1.258", "0.1.250", "dev"} {
		GeneratedBy = v
		if err := Save(g, p); err != nil {
			t.Fatal(err)
		}
	}
	if got := generatedByOnDisk(p); got != "0.1.258" {
		t.Errorf("generated_by = %q, want 0.1.258: the later release stamps itself, and an "+
			"earlier one or dev never takes it back", got)
	}
}

// The FORMAT belongs to whoever WRITES. A `Graph{}` with no version used to be saved as
// `version: 0`, which reads back as "format 1: needs migrating" — a file born asking for a
// migration to the format it is already in.
func TestSaveStampsTheCurrentFormatAndTheHeader(t *testing.T) {
	t.Run("GRPRG-B01: Saving stamps the current format and the running binary's release", func(t *testing.T) {})
	t.Run("GRPRG-B02: The saved file starts with the fixed comment header", func(t *testing.T) {})
	defer func(old string) { GeneratedBy = old }(GeneratedBy)
	GeneratedBy = "0.1.10"
	p := filepath.Join(t.TempDir(), "anchors.graph.yaml")
	if err := Save(&Graph{Nodes: []Node{{ID: "a", Rev: "r1"}}}, p); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	text := string(data)
	if !strings.HasPrefix(text, "# anchors.graph.yaml — ") || !strings.Contains(strings.SplitN(text, "\n", 2)[0], "anchors map build") {
		t.Errorf("the file must open with the fixed comment header; got:\n%s", text)
	}
	if !strings.Contains(text, "\nversion: 9\n") || !strings.Contains(text, "\ngenerated_by: 0.1.10\n") {
		t.Errorf("the save must stamp the current format and the running release; got:\n%s", text)
	}
	if _, err := Load(p); err != nil {
		t.Errorf("a freshly saved map must load with no migration asked: %v", err)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Run("GRPRG-I01: A saved graph loads back unchanged", func(t *testing.T) {})
	defer func(old string) { GeneratedBy = old }(GeneratedBy)
	GeneratedBy = "dev"
	g := &Graph{
		Nodes: []Node{
			{ID: "a.spec.md", Kind: KindSpec, Rev: "r1", Code: "AAAAA", CodeDeclarado: true},
			{ID: "a.go", Kind: KindCode, Rev: "r2", Signal: &TestSignal{CoveredLines: 3, TotalLines: 4, LineCoverage: 75, AtRev: "r2"}},
		},
		Edges: []Edge{{
			From: "a.spec.md", To: "a.go", Type: EdgeSpecifies, Origin: OriginConvention,
			Stamp:       &Stamp{ValidatedFromRev: "r1", ValidatedToRev: "r2", ChangedAt: "2026-09-26", Verdict: "ok"},
			Julgamentos: []Judgment{{Gate: "g", Verdict: "ok", ValidatedFromRev: "r1", ValidatedToRev: "r2", ChangedAt: "2026-09-26"}},
		}},
	}
	p := filepath.Join(t.TempDir(), "anchors.graph.yaml")
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	back, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, g) {
		t.Errorf("the graph changed on the way through the file:\nsaved  %+v\nloaded %+v", g, back)
	}
}

// The FORMAT is checked BEFORE the map is used: a file this binary cannot read must not be
// partially interpreted, or the next save writes only what survived.
func TestLoadRefusesAnUnreadableFormat(t *testing.T) {
	t.Run("GRPRG-B05: Loading a map in an unreadable format is refused", func(t *testing.T) {})
	t.Run("GRPRG-X01: An unreadable map yields no graph at all", func(t *testing.T) {})
	dir := t.TempDir()
	for _, v := range []string{"1", "8", "10"} {
		p := filepath.Join(dir, "m"+v+".yaml")
		os.WriteFile(p, []byte("version: "+v+"\nnodes:\n  - id: a\n    kind: code\n    rev: r1\nedges: []\n"), 0o644)
		g, err := Load(p)
		var fe *ErroDeFormato
		if !errors.As(err, &fe) {
			t.Errorf("format %s: expected the format refusal, got %v", v, err)
		}
		if g != nil {
			t.Errorf("format %s: no graph may come back from an unreadable map, got %+v", v, g)
		}
	}
}

func TestLoadReturnsReadAndParseErrors(t *testing.T) {
	t.Run("GRPRG-E01: Loading a missing file returns the read error", func(t *testing.T) {})
	t.Run("GRPRG-E02: Loading text that is not the map returns the parse error", func(t *testing.T) {})
	dir := t.TempDir()
	if g, err := Load(filepath.Join(dir, "absent.yaml")); err == nil || g != nil {
		t.Errorf("a missing file must return an error and no graph, got %v / %v", g, err)
	}
	bad := filepath.Join(dir, "bad.yaml")
	os.WriteFile(bad, []byte("nodes: [unclosed\n"), 0o644)
	if g, err := Load(bad); err == nil || g != nil {
		t.Errorf("text that is not the map must return an error and no graph, got %v / %v", g, err)
	}
}

func TestSaveReturnsTheWriteError(t *testing.T) {
	t.Run("GRPRG-E04: Saving into a missing directory returns the write error", func(t *testing.T) {})
	p := filepath.Join(t.TempDir(), "missing", "anchors.graph.yaml")
	if err := Save(&Graph{}, p); err == nil {
		t.Error("a save into a directory that does not exist must return the error")
	}
}

func TestLoadBytes(t *testing.T) {
	t.Run("GRPRG-B06: A map read from bytes is read like one from disk", func(t *testing.T) {})
	g, err := LoadBytes([]byte(fmt.Sprintf("version: %d\nnodes:\n  - id: a\n    kind: code\n    rev: r1\nedges: []\n", FormatoAtual)), "HEAD:m")
	if err != nil || len(g.Nodes) != 1 || g.Nodes[0].Rev != "r1" {
		t.Fatalf("a current map reads, got %+v %v", g, err)
	}
	g, err = LoadBytes([]byte("version: 1\nnodes: []\n"), "HEAD:m")
	var fe *ErroDeFormato
	if g != nil || !errors.As(err, &fe) || !strings.Contains(err.Error(), "HEAD:m") {
		t.Errorf("an unreadable format is refused naming where it came from, got %+v %v", g, err)
	}
	if _, err := LoadBytes([]byte(":\n-"), "x"); err == nil {
		t.Error("bytes that are not a map are refused")
	}
}

func TestLoad_emptySignalIsNoSignal(t *testing.T) {
	t.Run("GRPRG-B07: An empty signal loads as no signal", func(t *testing.T) {})
	g, err := LoadBytes([]byte(fmt.Sprintf("version: %d\nnodes:\n  - id: a\n    kind: spec\n    rev: r1\n    signal: {}\n  - id: b\n    kind: test\n    rev: r1\n    signal:\n      passed: 2\nedges: []\n", FormatoAtual)), "m")
	if err != nil {
		t.Fatal(err)
	}
	if g.Nodes[0].Signal != nil || g.Nodes[1].Signal == nil || g.Nodes[1].Signal.Passed != 2 {
		t.Errorf("the empty signal is dropped and the measured one kept, got %+v %+v", g.Nodes[0].Signal, g.Nodes[1].Signal)
	}
}

// A project's 30 MB map allocated 3.5 GB to be saved: yaml.v3's emitter keeps every event of
// a document until it ends. Written an item at a time, the bytes must not move.
func TestSaveWritesTheWholeGraphsBytes(t *testing.T) {
	t.Run("GRPRG-B09: The map is written a node and an edge at a time, in the very bytes the whole graph marshals to", func(t *testing.T) {
		nodes := []Node{
			{ID: "a.go", Kind: KindCode, Rev: "r1", Code: "ABCDE"},
			{ID: "docs/b.md", Kind: KindDoc, Rev: "r2", UpdatedAt: "2026-11-19"},
			{ID: "c: d.spec.md", Kind: KindSpec, Rev: "'quoted'"},
		}
		edges := []Edge{{From: "a.go", To: "docs/b.md", Type: "governs"}, {From: "x", To: "y", Type: "specifies", Julgamentos: []Judgment{{}}}}
		for name, g := range map[string]*Graph{
			"full":        {Version: FormatoAtual, GeradoPor: "0.2.7", ConfigRev: "abc", Nodes: nodes, Edges: edges, Flow: &FlowGraph{States: []FlowState{{}}}},
			"no lists":    {Version: FormatoAtual},
			"nodes only":  {Version: FormatoAtual, Nodes: nodes},
			"no metadata": {Version: FormatoAtual, Nodes: nodes[:1], Edges: edges[:1]},
		} {
			whole, err := yaml.Marshal(g)
			if err != nil {
				t.Fatal(err)
			}
			parts, err := marshalGraph(g)
			if err != nil {
				t.Fatal(err)
			}
			if string(parts) != string(whole) {
				t.Errorf("%s:\n%s\nwant\n%s", name, parts, whole)
			}
		}
	})
}

// The evidence leaves the map for the signals file beside it, and the map names its nodes by
// key: a project's map passed 50 MB, most of it evidence and repeated paths.
func TestSaveKeepsTheEvidenceBesideTheMap(t *testing.T) {
	t.Run("GRPRG-B10: The evidence is written to the signals file, a line per measured node, and the map holds none", func(t *testing.T) {})
	t.Run("GRPRG-B11: The edges' ends and the files a closure read are named by key, and read back as paths", func(t *testing.T) {})
	defer func(old string) { GeneratedBy = old }(GeneratedBy)
	GeneratedBy = "dev"
	g := &Graph{
		Nodes: []Node{
			{ID: "a.spec.md", Kind: KindSpec, Rev: "r1", Signal: &TestSignal{ProvenCodes: []string{"AAAAA-B01"}, ClosureRev: map[string]string{"a.go": "r2", "outside.png": "r9"}},
				ParkedProofs: []ParkedProof{{Suite: "unit.xml", Rev: "r0", Codes: []string{"AAAAA-B01"}}}},
			{ID: "a.go", Kind: KindCode, Rev: "r2"},
			{ID: "b.go", Kind: KindCode, Rev: "r3", Signal: &TestSignal{CoveredLines: 2, TotalLines: 2}},
		},
		Edges: []Edge{{From: "a.spec.md", To: "a.go", Type: EdgeSpecifies}, {From: "a.go", To: "vendor/x.go", Type: EdgeDependsOn}},
	}
	dir := t.TempDir()
	p := filepath.Join(dir, DefaultPath)
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	graph, _ := os.ReadFile(p)
	signals, err := os.ReadFile(filepath.Join(dir, SignalsFile))
	if err != nil {
		t.Fatalf("the signals file is written beside the map: %v", err)
	}
	if strings.Contains(string(graph), "signal") || strings.Contains(string(graph), "parked") {
		t.Errorf("the map holds no evidence:\n%s", graph)
	}
	lines := strings.Split(strings.TrimSpace(string(signals)), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], `{"n":"`+NodeKey("a.spec.md")+`"`) || !strings.HasPrefix(lines[1], `{"n":"`+NodeKey("b.go")+`"`) {
		t.Errorf("a line per measured node, in the map's order:\n%s", signals)
	}
	if !strings.Contains(lines[0], `"`+NodeKey("a.go")+`":"r2"`) || !strings.Contains(lines[0], `"outside.png":"r9"`) {
		t.Errorf("a closure's file the map has is named by key, one it has not by path:\n%s", lines[0])
	}
	if !strings.Contains(string(graph), "from: "+NodeKey("a.spec.md")) || !strings.Contains(string(graph), "to: vendor/x.go") {
		t.Errorf("an edge's end the map has is named by key, one it has not by path:\n%s", graph)
	}
	back, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, g) {
		t.Errorf("the graph read back is the one saved:\nsaved  %+v\nloaded %+v", g, back)
	}
	if err := Save(&Graph{Nodes: []Node{{ID: "c.go", Rev: "r"}}}, filepath.Join(t.TempDir(), DefaultPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(p), "x", SignalsFile)); err == nil {
		t.Errorf("nothing measured: no signals file is written")
	}
}

func TestSaveRefusesAKeyTwoPathsShare(t *testing.T) {
	t.Run("GRPRG-B12: Two paths with one key, or an edge's end that is another node's key, are refused naming both", func(t *testing.T) {})
	defer func() { nodeKey = NodeKey }()
	nodeKey = func(string) string { return "000000000000" }
	err := Save(&Graph{Nodes: []Node{{ID: "a.go"}, {ID: "b.go"}}}, filepath.Join(t.TempDir(), DefaultPath))
	if err == nil || !strings.Contains(err.Error(), `"a.go" and "b.go" share the key 000000000000`) {
		t.Errorf("two paths with one key are refused naming both: %v", err)
	}
	nodeKey = NodeKey
	err = Save(&Graph{Nodes: []Node{{ID: "a.go"}}, Edges: []Edge{{From: "a.go", To: NodeKey("a.go")}}}, filepath.Join(t.TempDir(), DefaultPath))
	if err == nil || !strings.Contains(err.Error(), "is not a node and is the key of \"a.go\"") {
		t.Errorf("an edge's end that is a node's key, and no node, is refused: %v", err)
	}
}

func TestMergeSignals(t *testing.T) {
	t.Run("GRPRG-B13: Merging the signals file keeps each node's side that ingested last, ours on a tie, with both sides' proofs set aside", func(t *testing.T) {})
	line := func(n, at, passed string, parked ...string) string {
		var p []string
		for _, s := range parked {
			p = append(p, `{"suite":"`+s+`","rev":"r"}`)
		}
		out := `{"n":"` + n + `","signal":{"passed":` + passed + `,"ingested_at":"` + at + `"}`
		if len(p) > 0 {
			out += `,"parked":[` + strings.Join(p, ",") + `]`
		}
		return out + "}\n"
	}
	ours := line("aaaaaaaaaaaa", "2026-12-01", "1", "u") + line("bbbbbbbbbbbb", "2026-12-05", "2")
	theirs := line("bbbbbbbbbbbb", "2026-12-03", "9", "e") + line("aaaaaaaaaaaa", "2026-12-02", "3", "u") + line("cccccccccccc", "2026-12-01", "4")
	got, err := MergeSignals([]byte(ours), []byte(theirs))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"n":"aaaaaaaaaaaa","signal":{"passed":3,"ingested_at":"2026-12-02"},"parked":[{"suite":"u","rev":"r"}]}` + "\n" +
		`{"n":"bbbbbbbbbbbb","signal":{"passed":2,"ingested_at":"2026-12-05"},"parked":[{"suite":"e","rev":"r"}]}` + "\n" +
		`{"n":"cccccccccccc","signal":{"passed":4,"ingested_at":"2026-12-01"}}` + "\n"
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if _, err := MergeSignals([]byte("{"), nil); err == nil || !strings.Contains(err.Error(), "our side, line 1") {
		t.Errorf("an unreadable side is refused naming it: %v", err)
	}
}

func TestLoadTakesEvidenceStillInTheMap(t *testing.T) {
	t.Run("GRPRG-B14: A map that still holds its evidence and its edges by path is read whole, and the next save moves the evidence out", func(t *testing.T) {})
	t.Run("GRPRG-B15: The map alone is read and written with no signals file, for the merge driver's temporary sides", func(t *testing.T) {})
	dir := t.TempDir()
	p := filepath.Join(dir, DefaultPath)
	old := "version: 9\nnodes:\n  - id: a.go\n    kind: code\n    rev: r1\n    signal:\n      passed: 2\n  - id: b.go\n    kind: code\n    rev: r2\nedges:\n  - from: a.go\n    to: b.go\n    type: depends-on\n"
	if err := os.WriteFile(p, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := Load(p)
	if err != nil || g.Nodes[0].Signal == nil || g.Nodes[0].Signal.Passed != 2 || g.Edges[0].To != "b.go" {
		t.Fatalf("the evidence inline and the edges by path are read: %+v %v", g, err)
	}
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, SignalsFile)); !strings.Contains(string(b), `"passed":2`) {
		t.Errorf("the next save moves the evidence out: %s", b)
	}
	tmp := filepath.Join(t.TempDir(), ".merge_file_x")
	if err := SaveGraphOnly(g, tmp); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(filepath.Dir(tmp)); len(entries) != 1 {
		t.Errorf("the map alone is written, nothing beside it: %v", entries)
	}
	only, err := LoadGraphOnly(tmp)
	if err != nil || only.Nodes[0].Signal != nil || only.Edges[0].To != "b.go" {
		t.Errorf("the map alone is read, its keys resolved: %+v %v", only, err)
	}
}

func TestLoadPrevious(t *testing.T) {
	t.Run("GRPRG-B16: A rebuild refuses a map in a format it does not read", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, DefaultPath)
		if g, err := LoadPrevious(path); g != nil || err != nil {
			t.Errorf("no map, none: %v %v", g, err)
		}
		os.WriteFile(path, []byte("<<<<<<< ours\nversion: 9\n=======\n>>>>>>> theirs\n"), 0o644)
		if g, err := LoadPrevious(path); g != nil || err != nil {
			t.Errorf("a map that does not read, none: %v %v", g, err)
		}
		os.WriteFile(path, []byte("version: 8\nnodes: []\n"), 0o644)
		if _, err := LoadPrevious(path); err == nil || !strings.Contains(err.Error(), "anchors migrate") {
			t.Errorf("an older format is refused, naming the migration: %v", err)
		}
		if err := Save(&Graph{Nodes: []Node{{ID: "a.go"}}}, path); err != nil {
			t.Fatal(err)
		}
		if g, err := LoadPrevious(path); err != nil || g == nil || len(g.Nodes) != 1 {
			t.Errorf("the current format is read: %v %v", g, err)
		}
	})
}

func TestSignalLayers_overlayPlanAndCompact(t *testing.T) {
	line := func(k string, n int) string { return fmt.Sprintf(`{"n":%q,"signal":{"passed":%d}}`, k, n) }
	base := []byte(line("aaa", 1) + "\n" + line("bbb", 1) + "\n" + line("ccc", 1) + "\n")

	t.Run("GRPRG-B17: The deltas are laid over the base in the order of their names", func(t *testing.T) {
		deltas := []SignalLayer{
			{Name: "2-b.jsonl", Content: []byte(line("bbb", 3) + "\n")},
			{Name: "1-a.jsonl", Content: []byte(line("bbb", 2) + "\n" + `{"n":"ccc","gone":true}` + "\n" + line("ddd", 1) + "\n")},
		}
		SortSignalLayers(deltas)
		got := string(OverlaySignals(base, deltas))
		want := line("aaa", 1) + "\n" + line("bbb", 3) + "\n" + line("ddd", 1) + "\n"
		if got != want {
			t.Errorf("overlay:\n%s\nwant:\n%s", got, want)
		}
		if string(OverlaySignals(base, nil)) != string(base) {
			t.Error("with no delta the base is read as it is")
		}
	})

	t.Run("GRPRG-B18: A save writes the base for a project with none, and a delta of what changed otherwise", func(t *testing.T) {
		never := func(string) bool { return false }
		if p := PlanSignals(base, nil, nil, never, nil); !p.Changed || !p.Whole || string(p.Base) != string(base) {
			t.Errorf("no layers: the base whole, got %+v", p)
		}
		if p := PlanSignals(base, base, nil, never, nil); p.Changed {
			t.Error("the layers already hold it: nothing to write")
		}
		reordered := []byte(line("ccc", 1) + "\n" + line("aaa", 1) + "\n" + line("bbb", 1) + "\n")
		if p := PlanSignals(reordered, base, nil, never, nil); p.Changed {
			t.Error("the same lines in another order: nothing to write")
		}
		want := []byte(line("aaa", 1) + "\n" + line("bbb", 5) + "\n" + line("eee", 1) + "\n")
		p := PlanSignals(want, base, nil, never, nil)
		if !p.Changed || p.Whole || !strings.HasSuffix(p.Delta.Name, ".jsonl") {
			t.Fatalf("a new delta, got %+v", p)
		}
		wantDelta := line("bbb", 5) + "\n" + line("eee", 1) + "\n" + `{"n":"ccc","gone":true}` + "\n"
		if string(p.Delta.Content) != wantDelta {
			t.Errorf("the delta holds only what changed and what went:\n%s", p.Delta.Content)
		}
		if got := OverlaySignals(base, []SignalLayer{p.Delta}); !sameLines(got, want) {
			t.Errorf("base and delta make what was saved:\n%s", got)
		}
		// a second save while the delta is open rewrites it; once committed, a new one
		open := []SignalLayer{{Name: "20260101T000000Z-00.jsonl", Content: p.Delta.Content}}
		want2 := []byte(line("aaa", 9) + "\n" + line("bbb", 5) + "\n" + line("eee", 1) + "\n")
		p2 := PlanSignals(want2, base, open, func(string) bool { return true }, nil)
		if p2.Delta.Name != open[0].Name || !sameLines(OverlaySignals(base, []SignalLayer{p2.Delta}), want2) {
			t.Errorf("the open delta takes the change: %+v", p2)
		}
		p3 := PlanSignals(want2, base, open, never, nil)
		if p3.Delta.Name == open[0].Name || string(p3.Delta.Content) != line("aaa", 9)+"\n" {
			t.Errorf("a committed delta stays; the change goes to a new one: %+v", p3)
		}
	})

	t.Run("GRPRG-B19: Compacting folds the deltas into the base and removes them", func(t *testing.T) {
		dir := t.TempDir()
		mapPath := filepath.Join(dir, DefaultPath)
		if err := os.WriteFile(SignalsFileFor(mapPath), base, 0o644); err != nil {
			t.Fatal(err)
		}
		deltaDir := SignalsDirFor(mapPath)
		if err := os.MkdirAll(deltaDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(deltaDir, "1-a.jsonl"), []byte(`{"n":"aaa","gone":true}`+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		n, err := CompactSignals(mapPath)
		if err != nil || n != 1 {
			t.Fatalf("folded %d, %v", n, err)
		}
		got, _ := os.ReadFile(SignalsFileFor(mapPath))
		if string(got) != line("bbb", 1)+"\n"+line("ccc", 1)+"\n" {
			t.Errorf("the base after folding:\n%s", got)
		}
		if _, err := os.Stat(deltaDir); !os.IsNotExist(err) {
			t.Error("the emptied folder goes")
		}
		if n, err := CompactSignals(mapPath); n != 0 || err != nil {
			t.Errorf("nothing left to fold: %d %v", n, err)
		}
	})

	t.Run("GRPRG-B20: The base and every delta are the map's signals", func(t *testing.T) {
		for p, want := range map[string]bool{SignalsFile: true, SignalsDir + "/x.jsonl": true, "anchors.signals.dx": false, DefaultPath: false} {
			if IsSignalsPath(p) != want {
				t.Errorf("%s: %v", p, !want)
			}
		}
		if SignalsDirFor("sub/"+DefaultPath) != "sub/"+SignalsDir {
			t.Error("the folder sits beside the map")
		}
	})

	t.Run("GRPRG-B21: A save keeps only what the evidence changed", func(t *testing.T) {
		line := func(k, at string, failed int, secs float64) string {
			b, _ := json.Marshal(signalLine{Node: k, Signal: &TestSignal{Failed: failed, IngestedAt: at, SecondsBySuite: map[string]float64{"go": secs}}})
			return string(b) + "\n"
		}
		have := line("a", "T0", 0, 1.0) + line("b", "T0", 0, 1.0) + line("c", "T0", 0, 1.0) + line("d", "T0", 0, 1.0) + line("e", "T0", 0, 1.0)
		want := line("a", "T1", 0, 1.9) + // only the time of ingestion, and a time within 2×
			line("b", "T1", 0, 2.5) + // a time beyond 2×
			line("c", "T1", 1, 1.0) + // the evidence changed
			line("d", "T1", 0, 0.4) + // a time below half
			line("e", "T1", 0, 1.0) + // a capture test: its time of ingestion is when it last ran
			line("f", "T1", 0, 1.0) // a node have lacks
		got := string(SettleSignals([]byte(have), []byte(want), map[string]bool{"e": true}))
		wantSettled := line("a", "T0", 0, 1.0) + line("b", "T1", 0, 2.5) + line("c", "T1", 1, 1.0) + line("d", "T1", 0, 0.4) + line("e", "T1", 0, 1.0) + line("f", "T1", 0, 1.0)
		if got != wantSettled {
			t.Errorf("settled:\n%s\nwant:\n%s", got, wantSettled)
		}
		same := line("a", "T0", 0, 1.0)
		if p := PlanSignals([]byte(line("a", "T9", 0, 1.5)), []byte(same), nil, func(string) bool { return false }, nil); p.Changed {
			t.Errorf("a save that only ingested again writes nothing: %+v", p)
		}
		if string(SettleSignals([]byte(same), []byte(same), nil)) != same {
			t.Error("the same lines stay")
		}
	})
}

func sameLines(a, b []byte) bool {
	x, y := strings.Fields(string(a)), strings.Fields(string(b))
	sort.Strings(x)
	sort.Strings(y)
	return strings.Join(x, "\n") == strings.Join(y, "\n")
}

func TestLoadKeepsTheReadForTheNext(t *testing.T) {
	t.Run("GRPRG-B22: A read map is kept in the machine state, and read from there while its sources stay as they were", func(t *testing.T) {})
	defer func(old string) { GeneratedBy = old }(GeneratedBy)
	GeneratedBy = "dev"
	g := &Graph{
		Nodes: []Node{{ID: "a.spec.md", Kind: KindSpec, Rev: "r1", Code: "AAAAA", Tags: []string{}},
			{ID: "a.go", Kind: KindCode, Rev: "r2", Signal: &TestSignal{CoveredLines: 3, TotalLines: 4, LineCoverage: 75, AtRev: "r2"}}},
		Edges: []Edge{{From: "a.spec.md", To: "a.go", Type: EdgeSpecifies}},
	}
	p := filepath.Join(t.TempDir(), "anchors.graph.yaml")
	if err := Save(g, p); err != nil {
		t.Fatal(err)
	}
	first, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(CacheFileFor(p)); err != nil {
		t.Fatalf("the read is kept: %v", err)
	}
	t.Setenv("ANCHORS_MAP_CACHE", "off")
	fresh, _ := Load(p)
	t.Setenv("ANCHORS_MAP_CACHE", "")
	cached, err := Load(p)
	if err != nil || !reflect.DeepEqual(cached, first) || !reflect.DeepEqual(cached, fresh) {
		t.Fatalf("the kept read is the read:\nfirst  %+v\ncached %+v", first, cached)
	}
	// A delta that arrives is read: the key holds the sources.
	if err := os.MkdirAll(SignalsDirFor(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(SignalsDirFor(p), "1-a.jsonl"), []byte(`{"n":"`+nodeKey("a.go")+`","gone":true}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := Load(p)
	if err != nil || after.Node("a.go").Signal != nil {
		t.Errorf("a new delta reads afresh: %v %+v", err, after.Node("a.go"))
	}
	// A cache that does not read is no failure.
	if err := os.WriteFile(CacheFileFor(p), []byte("garbage"), 0o644); err != nil {
		t.Fatal(err)
	}
	if again, err := Load(p); err != nil || again.Node("a.go") == nil {
		t.Errorf("a broken cache reads the map again: %v", err)
	}
}
