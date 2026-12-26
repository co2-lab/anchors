// @anchors
//   code: QRYGO
//   ref: QRYUE

package quality

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/query"
)

func queryProject(t *testing.T) string {
	t.Helper()
	dir := lookupProject(t)
	if err := os.MkdirAll(filepath.Join(dir, "queries"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "queries", "nodes-by-kind.sql"), []byte("SELECT kind, count(*) AS n FROM nodes GROUP BY kind ORDER BY kind"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "queries", "open-tasks.sql"), []byte("SELECT 'mine' AS whose"), 0o644)
	return dir
}

func TestQueryResolve(t *testing.T) {
	t.Run("QRYUE-B01: A statement is given, read from a file or named", func(t *testing.T) {})
	dir := queryProject(t)
	out, err := runQ(t, newQueryCmd(), "SELECT count(*) AS n FROM nodes WHERE code = 'LOGIN'", "--root", dir)
	if err != nil || !strings.Contains(out, "4") {
		t.Errorf("text: %v\n%s", err, out)
	}
	f := filepath.Join(t.TempDir(), "x.sql")
	_ = os.WriteFile(f, []byte("SELECT id FROM nodes WHERE kind = 'feature'"), 0o644)
	if out, err := runQ(t, newQueryCmd(), "-f", f, "--root", dir); err != nil || !strings.Contains(out, "src/login.feature") {
		t.Errorf("-f: %v\n%s", err, out)
	}
	if out, err := runQ(t, newQueryCmd(), "nodes-by-kind", "--root", dir); err != nil || !strings.Contains(out, "spec") {
		t.Errorf("named: %v\n%s", err, out)
	}
	if out, _ := runQ(t, newQueryCmd(), "open-tasks", "--root", dir); !strings.Contains(out, "mine") {
		t.Errorf("the project's query wins over the recipe:\n%s", out)
	}
	if out, err := runQ(t, newQueryCmd(), "blocking-findings", "--root", dir); err != nil || !strings.Contains(out, "code-conforms") {
		t.Errorf("a recipe: %v\n%s", err, out)
	}
}

func TestQueryPrint(t *testing.T) {
	t.Run("QRYUE-B02: The rows print as columns, or as anchors.query/v1", func(t *testing.T) {})
	dir := queryProject(t)
	out, _ := runQ(t, newQueryCmd(), "nodes-by-kind", "--root", dir)
	if !strings.HasPrefix(out, "kind     n") || !strings.Contains(out, "(4 row(s))") {
		t.Errorf("aligned, counted:\n%s", out)
	}
	out, _ = runQ(t, newQueryCmd(), "nodes-by-kind", "--root", dir, "--json")
	var r query.Result
	if json.Unmarshal([]byte(out), &r) != nil || r.Protocol != "anchors.query/v1" || len(r.Columns) != 2 || len(r.Rows) != 4 {
		t.Errorf("anchors.query/v1:\n%s", out)
	}
}

func TestQueryListSchema(t *testing.T) {
	t.Run("QRYUE-B03: The named queries and the schema are listed", func(t *testing.T) {})
	dir := queryProject(t)
	out, _ := runQ(t, newQueryCmd(), "--list", "--root", dir)
	if !strings.Contains(out, "nodes-by-kind") || !strings.Contains(out, "the project's — queries/open-tasks.sql") || !strings.Contains(out, "unproven-rules") || strings.Count(out, "open-tasks ") != 1 {
		t.Errorf("the list:\n%s", out)
	}
	out, _ = runQ(t, newQueryCmd(), "--schema")
	if !strings.Contains(out, "rules — ") || !strings.Contains(out, "grep(pattern, glob)") {
		t.Errorf("the schema:\n%s", out)
	}
	out, _ = runQ(t, newQueryCmd(), "--schema", "--json")
	if !strings.Contains(out, `"tables"`) {
		t.Errorf("the schema as JSON:\n%s", out)
	}
}

func TestQueryParam(t *testing.T) {
	t.Run("QRYUE-B04: A parameter reaches the statement", func(t *testing.T) {})
	dir := queryProject(t)
	out, err := runQ(t, newQueryCmd(), "SELECT id FROM nodes WHERE kind = :kind", "--param", "kind=spec", "--root", dir)
	if err != nil || !strings.Contains(out, "src/login.spec.md") || strings.Contains(out, "login.go") {
		t.Errorf("kind=spec: %v\n%s", err, out)
	}
}

func TestQueryRefusals(t *testing.T) {
	t.Run("QRYUE-E01: An unknown name, a bad parameter or no statement is refused", func(t *testing.T) {})
	dir := queryProject(t)
	if _, err := runQ(t, newQueryCmd(), "no-such", "--root", dir); err == nil || !strings.Contains(err.Error(), "--list") || !strings.Contains(err.Error(), "queries/no-such.sql") {
		t.Errorf("unknown name: %v", err)
	}
	if _, err := runQ(t, newQueryCmd(), "SELECT 1", "--param", "x", "--root", dir); err == nil || !strings.Contains(err.Error(), "name=value") {
		t.Errorf("bad param: %v", err)
	}
	if _, err := runQ(t, newQueryCmd(), "--root", dir); err == nil || !strings.Contains(err.Error(), "--list") {
		t.Errorf("nothing: %v", err)
	}
}

func TestQueryCache(t *testing.T) {
	t.Run("QRYUE-B05: The answer comes from the cache while nothing changed", func(t *testing.T) {})
	dir := queryProject(t)
	q := "SELECT count(*) AS n FROM nodes"
	if _, cached, err := RunQuery(dir, q, nil, false); err != nil || cached {
		t.Fatalf("first: %v %v", cached, err)
	}
	if _, cached, _ := RunQuery(dir, q, nil, false); !cached {
		t.Error("asked again: from the cache")
	}
	if _, cached, _ := RunQuery(dir, q, nil, true); cached {
		t.Error("--fresh asks again")
	}
	mp := filepath.Join(dir, "anchors.graph.yaml")
	b, _ := os.ReadFile(mp)
	_ = os.WriteFile(mp, append(b, '\n'), 0o644)
	if _, cached, _ := RunQuery(dir, q, nil, false); cached {
		t.Error("the map changed: asked again")
	}
	if _, err := runQ(t, newQueryCmd(), "nodes-by-kind", "--save", "kinds", "--root", dir); err != nil {
		t.Fatal(err)
	}
	out, err := runQ(t, newQueryCmd(), "SELECT kind FROM saved_kinds ORDER BY kind LIMIT 1", "--root", dir)
	if err != nil || !strings.Contains(out, "code") {
		t.Errorf("saved: %v\n%s", err, out)
	}
	last, _ := os.ReadFile(filepath.Join(dir, ".anchors", "query-last.txt"))
	if !strings.Contains(string(last), "(1 row(s))") {
		t.Errorf("the last answer is kept as text:\n%s", last)
	}
}
