// @anchors
//   code: CFTCD
//   ref: CDFXC

package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

const fixYAML = `version: 8
layers:
  code:
    pattern: "src/*.go"
    kind: code
  spec:
    pattern: "src/*.spec.md"
    kind: spec
  feature:
    pattern: "src/*.feature"
    kind: feature
dialect:
  comments:
    - files: '**/*.go'
      line: ['//']
derived:
  anchor: spec
  files:
    spec: ["{{dir}}/{{name}}.spec.md"]
    code: ["{{dir}}/{{name}}.go"]
    feature: ["{{dir}}/{{name}}.feature"]
`

// fixProject writes a project whose spec owns the hand-made code PQRST and whose feature
// cites a malformed scenario code, and builds its map.
func fixProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("anchors.yaml", fixYAML)
	write("src/widget.spec.md", "<!-- @anchors\n  code: PQRST\n-->\n# Widget — a probe\n\n| `PQRST-B01` | one |\n| `PQRST-B02` | two |\n| `PQRST-B100` | past 99 |\n")
	write("src/widget.feature", "# @anchors\n#   code: "+code.Generate("widget feature")+"\n#   ref: PQRST\n@PQRST-B01#2\n@PQRST-B2\n")
	write("src/widget.go", "// @anchors\n//   code: "+code.Generate("widget code")+"\n//   ref: PQRST\n\npackage src\n")
	cfg, err := config.Load(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := scan.Walk(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := mapx.Save(mapx.Build(files, cfg, nil), filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	return root
}

func read(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCodeFix(t *testing.T) {
	unit := code.Generate("widget")
	t.Run("CDFXC-B01: --dry lists each wrong code with the code that replaces it, and what no rule fixes apart, writing nothing", func(t *testing.T) {
		root := fixProject(t)
		before := read(t, root, "src/widget.spec.md")
		err, out := runCmd(t, newCodeFixCmd(), "--root", root, "--dry")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"to fix (3)", "PQRST", unit, "PQRST-B01#2", "PQRST-B01#02", "PQRST-B2", "PQRST-B02",
			"no automatic fix (1)", "PQRST-B100", "two digits", "--dry"} {
			if !strings.Contains(out, want) {
				t.Errorf("want %q in:\n%s", want, out)
			}
		}
		if read(t, root, "src/widget.spec.md") != before {
			t.Error("--dry writes nothing")
		}
	})
	t.Run("CDFXC-B02: Without --dry every fix is written — an own code across the project, a sub-code where it is written — and the map is rebuilt", func(t *testing.T) {
		root := fixProject(t)
		if err, out := runCmd(t, newCodeFixCmd(), "--root", root); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		spec, feature, src := read(t, root, "src/widget.spec.md"), read(t, root, "src/widget.feature"), read(t, root, "src/widget.go")
		if !strings.Contains(spec, "code: "+unit) || !strings.Contains(spec, unit+"-B01") || strings.Contains(spec, "PQRST") {
			t.Errorf("the unit's code is renamed in its spec, rules included:\n%s", spec)
		}
		if !strings.Contains(feature, "ref: "+unit) || !strings.Contains(feature, "@"+unit+"-B01#02") || !strings.Contains(feature, "@"+unit+"-B02") {
			t.Errorf("the feature follows the unit, its sub-codes fixed:\n%s", feature)
		}
		if !strings.Contains(src, "ref: "+unit) {
			t.Errorf("the code file follows the unit:\n%s", src)
		}
		if !strings.Contains(spec, unit+"-B100") {
			t.Errorf("what no rule fixes is left as written, renamed with its unit:\n%s", spec)
		}
		g, err := mapx.Load(filepath.Join(root, mapx.DefaultPath))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, n := range g.Nodes {
			found = found || n.ID == "src/widget.spec.md" && n.Code == unit
		}
		if !found {
			t.Error("the map is rebuilt with the new code")
		}
	})
	t.Run("CDFXC-B03: --only fixes only what it names and --skip leaves what it names, codes, paths and globs alike", func(t *testing.T) {
		root := fixProject(t)
		if err, out := runCmd(t, newCodeFixCmd(), "--root", root, "--skip", "PQRST", "--skip", "src/*.feature"); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if !strings.Contains(read(t, root, "src/widget.spec.md"), "code: PQRST") || !strings.Contains(read(t, root, "src/widget.feature"), "@PQRST-B2") {
			t.Error("what --skip names is left as written")
		}
		root = fixProject(t)
		if err, out := runCmd(t, newCodeFixCmd(), "--root", root, "--only", "PQRST-B2"); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		feature := read(t, root, "src/widget.feature")
		if !strings.Contains(feature, "@PQRST-B02") || !strings.Contains(feature, "@PQRST-B01#2") || !strings.Contains(read(t, root, "src/widget.spec.md"), "code: PQRST") {
			t.Errorf("--only fixes only what it names:\n%s", feature)
		}
		f := gate.CodeFix{Kind: "sub", Path: "apps/web/src/a.ts", Old: "PQRST-B1", New: "PQRST-B01"}
		for _, e := range []string{"PQRST-B1", "apps/web/src/a.ts", "apps/**", "**/*.ts", "apps/*/src/a.ts"} {
			if !matchesAnyFix(f, []string{e}) {
				t.Errorf("%q must name the fix", e)
			}
		}
		for _, e := range []string{"PQRST", "apps/*.ts", "lib/**"} {
			if matchesAnyFix(f, []string{e}) {
				t.Errorf("%q must not name the fix", e)
			}
		}
		rep := planCodeFix([]gate.CodeFix{f, {Kind: "sub", Path: "b", Old: "X-B1"}}, []string{"PQRST-B1"}, []string{"PQRST-B1"})
		if len(rep.Skipped) != 1 || len(rep.Fixes) != 0 || len(rep.Manual) != 1 {
			t.Errorf("--skip wins over --only, and what has no fix stays apart: %+v", rep)
		}
	})
	t.Run("CDFXC-B04: --json writes the report as anchors.codefix/v1", func(t *testing.T) {
		root := fixProject(t)
		err, out := runCmd(t, newCodeFixCmd(), "--root", root, "--dry", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var rep CodeFixReport
		if err := json.Unmarshal([]byte(out), &rep); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if rep.Protocol != CodeFixProtocol || rep.Applied || len(rep.Fixes) != 3 || len(rep.Manual) != 1 || rep.Skipped == nil || rep.Bare == nil {
			t.Errorf("%+v", rep)
		}
		var unitFix *gate.CodeFix
		for i := range rep.Fixes {
			if rep.Fixes[i].Old == "PQRST" {
				unitFix = &rep.Fixes[i]
			}
		}
		if unitFix == nil || unitFix.New != unit || !unitFix.Unit || unitFix.Kind != "own" {
			t.Errorf("the unit's fix: %+v", unitFix)
		}
	})
	t.Run("CDFXC-B05: A project whose codes all follow the rules is said so", func(t *testing.T) {
		if got := codeFixText(CodeFixReport{}, true); !strings.Contains(got, "every code follows") {
			t.Errorf("%q", got)
		}
	})
	t.Run("CDFXC-E01: With no map the command says to build it", func(t *testing.T) {
		root := t.TempDir()
		os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\n"), 0o644)
		if err, _ := runCmd(t, newCodeFixCmd(), "--root", root, "--dry"); err == nil || !strings.Contains(err.Error(), "anchors map build") {
			t.Errorf("%v", err)
		}
	})
}
