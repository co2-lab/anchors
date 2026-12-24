// @anchors
//   code: CFTCD
//   ref: CDFXC

package ops

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/shell"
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
	write("src/widget.spec.md", "<!-- @anchors\n  code: PQRST\n-->\n# Widget — a probe\n\n| `PQRST-B01` | one |\n| `PQRST-B02` | two |\n| `PQRST-B1000` | past 999 |\n")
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
			"no automatic fix (1)", "PQRST-B1000", "three digits", "--dry"} {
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
		if !strings.Contains(spec, unit+"-B1000") {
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
	t.Run("CDFXC-B07: An applied fix keeps the proofs and the evidence", func(t *testing.T) {
		root := fixProject(t)
		mp := filepath.Join(root, mapx.DefaultPath)
		g, err := mapx.Load(mp)
		if err != nil {
			t.Fatal(err)
		}
		f := g.Node("src/widget.feature")
		if f == nil {
			t.Fatal("the fixture has no feature node")
		}
		f.Signal = &mapx.TestSignal{ProvenCodes: []string{"PQRST-B01"},
			ProvenBySuite: map[string][]string{"j": {"PQRST-B01"}}, ProvenRevBySuite: map[string]string{"j": f.Rev}}
		if err := mapx.Save(g, mp); err != nil {
			t.Fatal(err)
		}
		if err, out := runCmd(t, newCodeFixCmd(), "--root", root); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		after, err := mapx.Load(mp)
		if err != nil {
			t.Fatal(err)
		}
		n := after.Node("src/widget.feature")
		if n == nil || n.Signal == nil || len(n.Signal.ProvenCodes) != 1 || n.Signal.ProvenCodes[0] != unit+"-B01" {
			t.Fatalf("the proof follows the renamed code: %+v", n)
		}
		if n.Signal.ProvenRevBySuite["j"] != n.Rev {
			t.Errorf("the rewritten feature keeps its evidence: proven at %q, node at %q", n.Signal.ProvenRevBySuite["j"], n.Rev)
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
	t.Run("CDFXC-B06: A renamed code follows into the configuration and the tracked files the map does not govern, never into an untracked one", func(t *testing.T) {
		root := fixProject(t)
		cfgText := read(t, root, "anchors.yaml") + "# the probe unit is `PQRST`\n"
		os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(cfgText), 0o644)
		os.WriteFile(filepath.Join(root, "anchors.progress.md"), []byte("## PQRST-W01 — first phase\nthe word PQRST alone\n"), 0o644)
		os.WriteFile(filepath.Join(root, "runner.sh"), []byte("# runs PQRST-B01 and the word PQRST\n"), 0o644)
		git := func(args ...string) {
			cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
			cmd.Env = shell.WithoutRepoEnv(os.Environ())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		git("init", "-q")
		git("add", "-A")
		git("commit", "-qm", "base")
		os.WriteFile(filepath.Join(root, "notes.md"), []byte("PQRST-B01 in a draft\n"), 0o644)
		if err, out := runCmd(t, newCodeFixCmd(), "--root", root); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if r := read(t, root, "runner.sh"); !strings.Contains(r, unit+"-B01") || !strings.Contains(r, "word PQRST\n") {
			t.Errorf("a tracked script follows in its rule codes, a bare word stays:\n%s", r)
		}
		if p := read(t, root, "anchors.progress.md"); !strings.Contains(p, "PQRST-W01") {
			t.Errorf("the progress file is history, never rewritten:\n%s", p)
		}
		if c := read(t, root, "anchors.yaml"); !strings.Contains(c, "`"+unit+"`") {
			t.Errorf("the configuration follows where it cites the code:\n%s", c)
		}
		if n := read(t, root, "notes.md"); !strings.Contains(n, "PQRST-B01") {
			t.Errorf("an untracked file is never rewritten:\n%s", n)
		}
	})
	t.Run("CDFXC-B08: A file --skip names and the history are never written, and their mentions are listed, in --dry too", func(t *testing.T) {
		root := fixProject(t)
		os.WriteFile(filepath.Join(root, "src", "notes.md"), []byte("see PQRST-B01\n"), 0o644)
		os.WriteFile(filepath.Join(root, "anchors.progress.md"), []byte("- task citing PQRST-B01\n"), 0o644)
		os.MkdirAll(filepath.Join(root, "reviews"), 0o755)
		os.WriteFile(filepath.Join(root, "reviews", "old.md"), []byte("reviewed PQRST-B02\n"), 0o644)
		os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(fixYAML+"push_review:\n  dir: reviews/\n# the probe `PQRST-B01`\n"), 0o644)
		os.WriteFile(filepath.Join(root, "src", "user.go"), []byte("// @used-by: ABCDE, PQRST\npackage src\n"), 0o644)
		git := func(args ...string) {
			cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
			cmd.Env = shell.WithoutRepoEnv(os.Environ())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		git("init", "-q")
		git("add", "-A")
		git("commit", "-qm", "base")
		skip := "--skip=src/notes.md,anchors.yaml"
		err, dry := runCmd(t, newCodeFixCmd(), "--root", root, "--dry", skip)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"src/notes.md:1", "anchors.progress.md  — history, 1 line", "reviews/old.md  — history", "anchors.yaml:"} {
			if !strings.Contains(dry, want) {
				t.Errorf("--dry lists the kept mention %s:\n%s", want, dry)
			}
		}
		if err, out := runCmd(t, newCodeFixCmd(), "--root", root, skip); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		for rel, want := range map[string]string{"src/notes.md": "PQRST-B01", "anchors.progress.md": "PQRST-B01", "reviews/old.md": "PQRST-B02", "anchors.yaml": "`PQRST-B01`"} {
			if !strings.Contains(read(t, root, rel), want) {
				t.Errorf("%s is kept as written:\n%s", rel, read(t, root, rel))
			}
		}
		if u := read(t, root, "src/user.go"); !strings.Contains(u, "@used-by: ABCDE, "+unit+"\n") {
			t.Errorf("a code @used-by lists follows:\n%s", u)
		}
	})
	t.Run("CDFXC-B09: The report lists the files the fix writes, in --dry too", func(t *testing.T) {
		root := fixProject(t)
		os.WriteFile(filepath.Join(root, "src", "notes.md"), []byte("see PQRST-B01\n"), 0o644)
		os.WriteFile(filepath.Join(root, "anchors.progress.md"), []byte("- task citing PQRST-B01\n"), 0o644)
		os.WriteFile(filepath.Join(root, "src", "user.go"), []byte("// @used-by: ABCDE, PQRST\npackage src\n"), 0o644)
		for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-qm", "base"}} {
			cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
			cmd.Env = shell.WithoutRepoEnv(os.Environ())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		writes := func(args ...string) map[string]CodeFixWrite {
			err, out := runCmd(t, newCodeFixCmd(), append([]string{"--root", root, "--json", "--skip=src/notes.md"}, args...)...)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			var rep CodeFixReport
			if err := json.Unmarshal([]byte(out), &rep); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			got := map[string]CodeFixWrite{}
			for _, w := range rep.Writes {
				got[w.Path] = w
			}
			return got
		}
		dry := writes("--dry")
		if w, ok := dry["src/user.go"]; !ok || w.Lines != 1 {
			t.Errorf("the file the @used-by follows into is written, one line: %+v", dry)
		}
		for _, kept := range []string{"src/notes.md", "anchors.progress.md", mapx.DefaultPath} {
			if _, ok := dry[kept]; ok {
				t.Errorf("%s is not written: %+v", kept, dry)
			}
		}
		real := writes()
		for p := range dry {
			if _, ok := real[p]; !ok {
				t.Errorf("--dry listed %s, the fix did not write it: %+v", p, real)
			}
		}
		if len(real) != len(dry) {
			t.Errorf("--dry lists what the fix writes: dry %+v, real %+v", dry, real)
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
