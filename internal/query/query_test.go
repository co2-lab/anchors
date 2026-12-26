// @anchors
//   code: QRYTS
//   ref: QRYUA

package query

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/lookup"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/progress"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func inputs(t *testing.T) Inputs {
	t.Helper()
	root := t.TempDir()
	write(t, root, "a/a.spec.md", "# A\n\n| `AAAAA-B01` | The rule. |\n")
	write(t, root, "a/a_test.go", "func TestA(t *testing.T) { t.Run(\"AAAAA-B01: x\", nil) }\n")
	write(t, root, "issues/todo/2026-12-26--violation--g--a-a.go.md", "# VIOLATION: a/a.go\n\n- **kind:** violation\n- **target (ruled):** a/a.go\n- **gate:** g\n- **owner:** agent\n")
	g := &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "a/a.spec.md", Kind: mapx.KindSpec, Code: "AAAAA", Rev: "r1", Layer: "domain"},
			{ID: "a/a_test.go", Kind: mapx.KindTest, Code: "AAAAA", Rev: "r2", Signal: &mapx.TestSignal{Passed: 3, Failed: 1}},
			{ID: "a/a.go", Kind: mapx.KindCode, Code: "AAAAA", Rev: "r3", Judgments: []mapx.Judgment{{Gate: "clear", Verdict: "pass", ValidatedFromRev: "r3"}, {Gate: "old", Verdict: "pass", ValidatedFromRev: "r0"}}},
		},
		Edges: []mapx.Edge{{From: "a/a_test.go", To: "a/a.go", Type: mapx.EdgeType("tests")}},
	}
	f := &progress.File{Unit: "points"}
	d, _ := f.AddDemand("Base", "")
	s, _ := f.AddStage(d, "one")
	_, _ = f.AddTask(s, "build", 2, false)
	_, _ = f.AddTask(d, "loose", 1, false)
	cfg := &config.Config{Gates: []config.Gate{{Name: "clear", Measures: config.MeasuresJudgment, On: []string{"code"}}}}
	return Inputs{
		Lookup:   lookup.Inputs{Root: root, Graph: g, Config: cfg, Findings: []lookup.Finding{{Gate: "g", Target: "a/a.go", Verdict: "fail", Blocks: true}}},
		Progress: f,
	}
}

func one(t *testing.T, in Inputs, q string) [][]any {
	t.Helper()
	db, err := Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r, err := Run(db, q, nil)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return r.Rows
}

func TestOpenFillsTables(t *testing.T) {
	t.Run("QRYUA-B01: The tables are built from the map, the check, the issues, the progress and the gates", func(t *testing.T) {})
	in := inputs(t)
	counts := map[string]int64{"nodes": 3, "edges": 1, "judgments": 2, "evidence": 1, "findings": 1, "issues": 1, "tasks": 2, "gates": 1, "rules": 1}
	for table, want := range counts {
		rows := one(t, in, "SELECT count(*) FROM "+table)
		if got := rows[0][0].(int64); got != want {
			t.Errorf("%s: %d rows, want %d", table, got, want)
		}
	}
	if r := one(t, in, "SELECT gate FROM judgments WHERE current = 1"); len(r) != 1 || r[0][0] != "clear" {
		t.Errorf("the judgment at the node's revision is current: %v", r)
	}
	if r := one(t, in, "SELECT kind, gate, target, owner, state FROM issues"); r[0][0] != "violation" || r[0][1] != "g" || r[0][2] != "a/a.go" || r[0][3] != "agent" || r[0][4] != "todo" {
		t.Errorf("the issue's header: %v", r)
	}
	if r := one(t, in, "SELECT stage FROM tasks WHERE title = 'loose'"); r[0][0] != "" {
		t.Errorf("a task of no stage: %v", r)
	}
	if r := one(t, in, "SELECT code, spec, line FROM rules"); r[0][0] != "AAAAA-B01" || r[0][1] != "a/a.spec.md" || r[0][2].(int64) != 3 {
		t.Errorf("the rule with its line: %v", r)
	}
}

func TestReadOnly(t *testing.T) {
	t.Run("QRYUA-B02: A statement that writes is refused", func(t *testing.T) {})
	db, err := Open(inputs(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{"DELETE FROM nodes", "UPDATE nodes SET kind = 'x'", "/* x */ DROP TABLE nodes", "-- SELECT\nINSERT INTO nodes VALUES (1)"} {
		if _, err := Run(db, q, nil); !errors.Is(err, ErrWrite) {
			t.Errorf("%q: %v", q, err)
		}
	}
	if _, err := Run(db, "WITH x AS (SELECT 1) SELECT * FROM x", nil); err != nil {
		t.Errorf("WITH reads: %v", err)
	}
}

func TestParams(t *testing.T) {
	t.Run("QRYUA-B03: Named parameters take their values", func(t *testing.T) {})
	db, err := Open(inputs(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r, err := Run(db, "SELECT id FROM nodes WHERE kind = :kind", map[string]string{"kind": "spec"})
	if err != nil || len(r.Rows) != 1 || r.Rows[0][0] != "a/a.spec.md" || r.Columns[0] != "id" || r.Protocol != Protocol {
		t.Errorf("the spec's row: %+v %v", r, err)
	}
}

func TestGrep(t *testing.T) {
	t.Run("QRYUA-B04: grep reads the files' lines with their named groups", func(t *testing.T) {})
	root := t.TempDir()
	write(t, root, "src/a.go", "x\n// TODO(ana): one\n")
	write(t, root, "src/deep/b.go", "// TODO(bia): two\n")
	write(t, root, "src/c.md", "// TODO(cai): not go\n")
	write(t, root, "node_modules/d.go", "// TODO(dan): skipped\n")
	write(t, root, "src/e.go", "\x00// TODO(eva): binary\n")
	out, err := grep(root, `TODO\((?P<who>\w+)\)`, "src/**/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["file"] != "src/a.go" || rows[0]["line"].(float64) != 2 || rows[0]["who"] != "ana" || rows[1]["file"] != "src/deep/b.go" {
		t.Errorf("the two go files' lines, with the group: %v", rows)
	}
	if out, _ := grep(root, "TODO", "src/{a,c}.*"); strings.Count(out, `"file"`) != 2 {
		t.Errorf("{a,c} takes either: %s", out)
	}
	in := inputs(t)
	write(t, in.Lookup.Root, "x/y.txt", "v1.2\n")
	if r := one(t, in, `SELECT j.value->>'v' FROM json_each(grep('v(?P<v>[0-9.]+)', 'x/*.txt')) j`); len(r) != 1 || r[0][0] != "1.2" {
		t.Errorf("grep from SQL: %v", r)
	}
}

func TestNeeds(t *testing.T) {
	t.Run("QRYUA-B05: The rules are built only when named", func(t *testing.T) {})
	if n := Needs("SELECT * FROM nodes -- rules"); n["rules"] || !n["nodes"] {
		t.Errorf("a comment names no table: %v", n)
	}
	if n := Needs("SELECT code FROM RULES"); !n["rules"] {
		t.Errorf("the rules are named: %v", n)
	}
	in := inputs(t)
	in.Need = Needs("SELECT count(*) FROM nodes")
	if r := one(t, in, "SELECT count(*) FROM rules"); r[0][0].(int64) != 0 {
		t.Errorf("not named, not built: %v", r)
	}
}

func TestSchemaText(t *testing.T) {
	t.Run("QRYUA-B06: The schema names every table and column", func(t *testing.T) {})
	s := SchemaText()
	for _, tb := range Schema {
		if !strings.Contains(s, tb.Name+" — ") {
			t.Errorf("table %s", tb.Name)
		}
		for _, c := range tb.Columns {
			if !strings.Contains(s, "  "+c.Name+" ") {
				t.Errorf("column %s.%s", tb.Name, c.Name)
			}
		}
	}
	if !strings.Contains(s, "grep(pattern, glob)") {
		t.Error("grep")
	}
}

func TestGrepBadPattern(t *testing.T) {
	t.Run("QRYUA-E01: A pattern that does not compile fails the statement", func(t *testing.T) {})
	db, err := Open(inputs(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := Run(db, "SELECT grep('(', '**')", nil); err == nil || !strings.Contains(err.Error(), "grep") {
		t.Errorf("unbalanced: %v", err)
	}
}

func TestCache(t *testing.T) {
	t.Run("QRYUA-B07: An answer is kept while its inputs stand", func(t *testing.T) {})
	root := t.TempDir()
	write(t, root, "m.yaml", "a")
	fp := func() string { return Fingerprint(root, []string{"m.yaml", "gone.yaml"}, []string{"issues"}) }
	k1 := CacheKey("SELECT 1", nil, fp())
	r := Result{Protocol: Protocol, Columns: []string{"x"}, Rows: [][]any{{float64(1)}}}
	Keep(root, k1, r)
	if got, ok := Cached(root, k1); !ok || len(got.Rows) != 1 {
		t.Fatalf("kept: %+v %v", got, ok)
	}
	if CacheKey("SELECT 1", nil, fp()) != k1 {
		t.Error("the same inputs, the same key")
	}
	write(t, root, "issues/todo/x.md", "x")
	k2 := CacheKey("SELECT 1", nil, fp())
	if k2 == k1 {
		t.Error("a file in an input folder changes the key")
	}
	write(t, root, "m.yaml", "abc")
	if CacheKey("SELECT 1", nil, fp()) == k2 {
		t.Error("an input file that changed changes the key")
	}
	if CacheKey("SELECT 1", map[string]string{"a": "1"}, "f") == CacheKey("SELECT 1", map[string]string{"a": "2"}, "f") {
		t.Error("a parameter changes the key")
	}
	if _, ok := Cached(root, "nokey"); ok {
		t.Error("no answer under an unknown key")
	}
	if Cacheable("SELECT * FROM json_each(grep('x', '**'))") || !Cacheable("SELECT 1 -- grep(") {
		t.Error("grep is never kept; a comment does not count")
	}
}

func TestSaved(t *testing.T) {
	t.Run("QRYUA-B08: A saved answer is read as a table", func(t *testing.T) {})
	in := inputs(t)
	root := in.Lookup.Root
	if err := Save(root, "kinds", Result{Protocol: Protocol, Columns: []string{"kind", "n"}, Rows: [][]any{{"spec", float64(1)}, {"code", float64(2)}}}); err != nil {
		t.Fatal(err)
	}
	if Save(root, "Bad-Name", Result{}) == nil {
		t.Error("a name of lowercase letters, digits and _")
	}
	q := "SELECT kind FROM saved_kinds WHERE n > 1"
	if got := SavedNames(q + " UNION SELECT kind FROM SAVED_KINDS"); len(got) != 1 || got[0] != "kinds" {
		t.Errorf("named once: %v", got)
	}
	in.Saved = SavedNames(q)
	if r := one(t, in, q); len(r) != 1 || r[0][0] != "code" {
		t.Errorf("read as a table: %v", r)
	}
	in.Saved = []string{"none"}
	if _, err := Open(in); err == nil || !strings.Contains(err.Error(), "--save none") {
		t.Errorf("never saved: %v", err)
	}
}
