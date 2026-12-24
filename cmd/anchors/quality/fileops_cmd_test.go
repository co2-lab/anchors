// @anchors
//   code: FLPCT
//   ref: FLPCS

package quality

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/fileops"
	"github.com/co2-lab/anchors/internal/gitmeta"
)

const fileopsYAML = "version: 9\ndialects:\n  go:\n    family: go\n    loop: '\\bfor\\b'\n    comments:\n      - files: \"**/*.go\"\n        line: [\"//\"]\n" +
	"managed:\n  - files: [go.sum]\n    by: go\n    ask: \"go mod why <module>\"\nfiles:\n  max_write: 200\n"

const goFile = "// @anchors\n//   code: ABCDE\n//   updated_at: 2020-01-01\n\npackage a\n\nfunc A() int { return 1 }\n"

func jsonOf(t *testing.T, out string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return m
}

func TestReadCmd(t *testing.T) {
	t.Run("FLPCS-B01: read prints the hashes, then the lines numbered", func(t *testing.T) {})
	t.Run("FLPCS-B05: --json prints the result as the MCP tool gives it", func(t *testing.T) {})
	dir := qProject(t, fileopsYAML, map[string]string{"a.go": goFile}, nil)
	out, err := runQ(t, newReadCmd(), "--root", dir, "a.go", "--offset", "7", "--limit", "1")
	if err != nil || !strings.Contains(out, "hash "+fileops.Hash([]byte(goFile))) || !strings.Contains(out, "7\tfunc A() int { return 1 }") || !strings.Contains(out, "L7-7:") {
		t.Errorf("%v\n%s", err, out)
	}
	out, _ = runQ(t, newReadCmd(), "--root", dir, "a.go", "--hash-only", "--json")
	m := jsonOf(t, out)
	st := m["structuredContent"].(map[string]any)
	if st["protocol"] != "anchors.read/v1" || st["hash"] != fileops.Hash([]byte(goFile)) || len(m["content"].([]any)) != 1 || m["isError"] != false {
		t.Errorf("hash only, as JSON: %v", m)
	}
}

func TestWriteCmd(t *testing.T) {
	t.Run("FLPCS-B02: write takes its content from a file or the flag, creating or overwriting", func(t *testing.T) {})
	t.Run("FLPCS-E01: write with no content is refused", func(t *testing.T) {})
	dir := qProject(t, fileopsYAML, map[string]string{"in.txt": "from a file\n"}, nil)
	if _, err := runQ(t, newWriteCmd(), "--root", dir, "b.txt"); err == nil {
		t.Error("no content, an error")
	}
	if _, err := runQ(t, newWriteCmd(), "--root", dir, "b.txt", "--content-file", filepath.Join(dir, "in.txt")); err != nil || readQ(t, filepath.Join(dir, "b.txt")) != "from a file\n" {
		t.Errorf("from a file: %v", err)
	}
	if _, err := runQ(t, newWriteCmd(), "--root", dir, "b.txt", "--content", "x"); err == nil {
		t.Error("exists with no hash: exit 1")
	}
	h := fileops.Hash([]byte("from a file\n"))
	if _, err := runQ(t, newWriteCmd(), "--root", dir, "b.txt", "--content", "y\n", "--hash", h); err != nil || readQ(t, filepath.Join(dir, "b.txt")) != "y\n" {
		t.Errorf("overwrite: %v", err)
	}
}

func TestEditCmd(t *testing.T) {
	t.Run("FLPCS-B03: edit takes pairs for one file, or --file for each of several", func(t *testing.T) {})
	t.Run("FLPCS-B04: The project's own and managed files are refused; the header date is set", func(t *testing.T) {})
	dir := qProject(t, fileopsYAML, map[string]string{"a.go": goFile, "b.go": goFile, "go.sum": "x\n", "anchors.progress.md": "p\n"}, nil)
	h := fileops.Hash([]byte(goFile))
	if _, err := runQ(t, newEditCmd(), "--root", dir, "a.go", "--hash", h, "--old", "return 1"); err == nil {
		t.Error("an --old with no --new is refused")
	}
	out, err := runQ(t, newEditCmd(), "--root", dir, "a.go", "--hash", h, "--old", "return 1", "--new", "return 2")
	got := readQ(t, filepath.Join(dir, "a.go"))
	if err != nil || !strings.Contains(got, "return 2") || !strings.Contains(got, "updated_at: "+gitmeta.Today()) || !strings.Contains(out, "✓ applied a.go") {
		t.Errorf("one file, dated: %v\n%s\n%s", err, out, got)
	}
	for _, f := range []string{"go.sum", "anchors.progress.md"} {
		out, err := runQ(t, newEditCmd(), "--root", dir, f, "--hash", "0000000000000000", "--old", "x", "--new", "y", "--json")
		m := jsonOf(t, out)
		r := m["structuredContent"].(map[string]any)["results"].([]any)[0].(map[string]any)
		if err == nil || m["isError"] != true || r["outcome"] != "refused" || !strings.Contains(r["reason"].(string), "never by hand") {
			t.Errorf("%s refused: %v %v", f, err, m)
		}
	}
	edits := filepath.Join(dir, "e.json")
	os.WriteFile(edits, []byte(`[{"file":"b.go","old_text":"return 1","new_text":"return 3"},{"file":"c.go","old_text":"x","new_text":"y"}]`), 0o644)
	hashes := filepath.Join(dir, "h.json")
	os.WriteFile(hashes, []byte(`{"b.go":"`+h+`"}`), 0o644)
	out, err = runQ(t, newEditCmd(), "--root", dir, "--file", "b.go", "--hashes-file", hashes, "--edits-file", edits)
	if err == nil || !strings.Contains(out, "c.go is not one --file names") || strings.Contains(readQ(t, filepath.Join(dir, "b.go")), "return 3") {
		t.Errorf("a file the command line does not name refuses the call: %v\n%s", err, out)
	}
	req := filepath.Join(dir, "r.json")
	os.WriteFile(req, []byte(`{"hashes":{"b.go":"`+h+`"},"edits":[{"file":"b.go","old_text":"return 1","new_text":"return 4"}]}`), 0o644)
	if _, err := runQ(t, newEditCmd(), "--root", dir, "--file", "b.go", "--request-file", req); err != nil || !strings.Contains(readQ(t, filepath.Join(dir, "b.go")), "return 4") {
		t.Errorf("the request file: %v", err)
	}
	if _, err := runQ(t, newEditCmd(), "--root", dir, "a.go", "--file", "b.go"); err == nil {
		t.Error("an argument and --file together are refused")
	}
	if _, err := runQ(t, newWriteCmd(), "--root", dir, "big.txt", "--content", strings.Repeat("x", 201)); err == nil {
		t.Error("over files.max_write: refused")
	}
	if log := readQ(t, filepath.Join(dir, ".anchors", "edits.jsonl")); strings.Count(log, "\n") < 5 {
		t.Errorf("each call logged:\n%s", log)
	}
}
