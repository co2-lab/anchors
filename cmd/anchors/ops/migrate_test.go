// @anchors
//   code: MGTSM
//   ref: MGCMM

package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/migra"
	"github.com/co2-lab/anchors/internal/scan"
)

const oldFormatMap = "version: 1\ngerado_por: anchors\nnodes: []\nedges: []\n"

// --dry-run says what would change, key by key, and writes nothing.
func TestMigrateDryRunReportsWithoutWriting(t *testing.T) {
	t.Run("MGCMM-B05: A dry run reports without writing", func(t *testing.T) {})
	root := t.TempDir()
	mapPath := writeFile(t, root, mapx.DefaultPath, oldFormatMap)
	err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
	if err != nil {
		t.Fatalf("migrate --dry-run: %v", err)
	}
	want := fmt.Sprintf("anchors.graph.yaml would be migrated: format 1 → %d", mapx.FormatoAtual)
	for _, w := range []string{want, "gerado_por  (1 occurrence(s))", "nothing was written"} {
		if !strings.Contains(out, w) {
			t.Errorf("the dry run does not say %q:\n%s", w, out)
		}
	}
	if b, _ := os.ReadFile(mapPath); string(b) != oldFormatMap {
		t.Errorf("--dry-run wrote the map:\n%s", b)
	}
}

// The migration rewrites the old keys and raises the version; the missing anchors.yaml
// is reported and does not stop the map from migrating. A second run changes nothing.
func TestMigrateRewritesTheMapAndIsIdempotent(t *testing.T) {
	t.Run("MGCMM-B02: A missing file is reported and the other still migrates", func(t *testing.T) {})
	t.Run("MGCMM-B03: A file already current is reported as such", func(t *testing.T) {})
	t.Run("MGCMM-B06: A real migration asks for the commit", func(t *testing.T) {})
	t.Run("MGCMM-I01: A second run changes nothing", func(t *testing.T) {})
	t.Run("MGCMM-X01: The keys renamed are the migration package's", func(t *testing.T) {})
	t.Run("MGCMM-X02: The command reminds of the commit and does not make it", func(t *testing.T) {})
	root := t.TempDir()
	mapPath := writeFile(t, root, mapx.DefaultPath, oldFormatMap)
	err, out := runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	b, _ := os.ReadFile(mapPath)
	// Format 9 reads the map and writes it back: the release that wrote it is the running one.
	if !strings.Contains(string(b), fmt.Sprintf("version: %d", mapx.FormatoAtual)) || strings.Contains(string(b), "gerado_por") {
		t.Errorf("the map was not migrated:\n%s", b)
	}
	if !strings.Contains(out, "· anchors.yaml:") {
		t.Errorf("the missing anchors.yaml is not reported:\n%s", out)
	}
	if !strings.Contains(out, "commit the migration") {
		t.Errorf("the output does not ask for the commit:\n%s", out)
	}

	err, out = runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, fmt.Sprintf("anchors.graph.yaml is already in format %d", mapx.FormatoAtual)) ||
		strings.Contains(out, "commit the migration") {
		t.Errorf("the second run is not a no-op:\n%s", out)
	}
	if b2, _ := os.ReadFile(filepath.Join(root, mapx.DefaultPath)); string(b2) != string(b) {
		t.Error("the second run changed the map")
	}
}

// Both files move to the current format in one run, and each file's renamed keys are listed
// in alphabetical order with their counts, whatever order they appear in the file.
func TestMigrateBringsBothFilesAndListsTheKeysSorted(t *testing.T) {
	t.Run("MGCMM-B01: Both the map and the config reach the current format", func(t *testing.T) {})
	t.Run("MGCMM-B04: The renamed keys are listed in alphabetical order with their counts", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, mapx.DefaultPath,
		"version: 1\njulgamentos: []\ngerado_por: anchors\ncode_declarado: X\nnodes: []\nedges: []\n")
	cfgPath := writeFile(t, root, "anchors.yaml", "version: 1\ntrinca_opcional: true\n")
	err, out := runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, w := range []string{
		fmt.Sprintf("anchors.graph.yaml migrated: format 1 → %d", mapx.FormatoAtual),
		fmt.Sprintf("anchors.yaml migrated: format 1 → %d", mapx.FormatoAtual),
		"trinca_opcional  (1 occurrence(s))",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("the output does not say %q:\n%s", w, out)
		}
	}
	code, gerado, julg := strings.Index(out, "code_declarado  ("), strings.Index(out, "gerado_por  ("),
		strings.Index(out, "julgamentos  (")
	if code < 0 || gerado < 0 || julg < 0 || code > gerado || gerado > julg {
		t.Errorf("the map's keys are not listed in alphabetical order:\n%s", out)
	}
	if b, _ := os.ReadFile(cfgPath); !strings.Contains(string(b), "optional_unit_edges: true") ||
		!strings.Contains(string(b), fmt.Sprintf("version: %d", mapx.FormatoAtual)) {
		t.Errorf("anchors.yaml was not migrated:\n%s", b)
	}
}

// Format 5 renamed the letters of plans, flows and actions. They live in the project's own
// files, so the migration rewrites them there — only for the units of those kinds.
func TestMigrateRewritesTheCodeLettersOfPlansFlowsAndActions(t *testing.T) {
	t.Run("MGCMM-B07: Crossing format 5 rewrites the letters of plans, flows and actions", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, config.DefaultFile, "version: 4\nlayers:\n  plan:\n    pattern: \"plans/*.md\"\n    kind: plan\n  spec:\n    pattern: \"**/*.spec.md\"\n    kind: spec\n")
	writeFile(t, root, mapx.DefaultPath, "version: 4\nnodes: []\nedges: []\n")
	plan := "<!-- @anchors\n  code: PLANA\n-->\n# Plan\n\n### PLANA-F01 — tree\n\n### PLANA-F02 — rules (depende de PLANA-F01)\n"
	flow := "<!-- @anchors\n  code: FLOWA\n-->\n# Flow\n\n### FLOWA-P01 — confront\n\nFits: `ACTNA`\n\n- `ACTNA-R01` PROMOTABLE → `FLOWA-P02`\n\n### FLOWA-P02 — end\n\n> @terminal\n"
	action := "<!-- @anchors\n  code: ACTNA\n-->\n# Action\n\n### ACTNA-R01 — PROMOTABLE: ok\n"
	spec := "<!-- @anchors\n  code: LOGIN\n  needs: PLANA-F02\n-->\n# Login\n\n### LOGIN-R01 — only anonymous\n\nRevision LOGIN-R0001.\n"
	writeFile(t, root, "plans/0001-foundation.md", plan)
	writeFile(t, root, "process/work.process.md", flow)
	writeFile(t, root, "process/actions/check.action.md", action)
	writeFile(t, root, "src/login.spec.md", spec)
	read := func(rel string) string { b, _ := os.ReadFile(filepath.Join(root, rel)); return string(b) }

	err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "src/login.spec.md would be rewritten") || !strings.Contains(out, "PLANA-F02 → PLANA-W02  (1)") ||
		read("plans/0001-foundation.md") != plan {
		t.Fatalf("the dry run lists the rewrites and writes nothing:\n%s", out)
	}

	if err, out = runCmd(t, newMigrateCmd(), "--root", root); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for rel, want := range map[string]string{
		"plans/0001-foundation.md":        "### PLANA-W02 — rules (depende de PLANA-W01)",
		"process/work.process.md":         "- `ACTNA-O01` PROMOTABLE → `FLOWA-T02`",
		"process/actions/check.action.md": "### ACTNA-O01 — PROMOTABLE",
		"src/login.spec.md":               "needs: PLANA-W02",
	} {
		if !strings.Contains(read(rel), want) {
			t.Errorf("%s should read %q:\n%s", rel, want, read(rel))
		}
	}
	if !strings.Contains(out, "anchors doctor --fix") {
		t.Errorf("the migration points to the doctor for the installed pipelines:\n%s", out)
	}
	if s := read("src/login.spec.md"); !strings.Contains(s, "### LOGIN-R01 — only anonymous") || !strings.Contains(s, "LOGIN-R0001") {
		t.Errorf("the spec's own permission and revision stay:\n%s", s)
	}

	err, out = runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil || strings.Contains(out, "rewritten") {
		t.Errorf("a second run rewrites nothing: %v\n%s", err, out)
	}
}

// Crossing format 7, a four-character code is widened to five wherever it is written — in
// the files, in their names, in the config and the map —, every governed file without a
// code of its own gets one, the map carries each file's measurement to its new revision,
// and the renames are recorded. A second run changes nothing.
func TestMigrateCrossingSevenGivesEveryFileACode(t *testing.T) {
	t.Run("MGCMM-B08: Crossing format 7 widens the four-character codes and renames the files named by them", func(t *testing.T) {})
	t.Run("MGCMM-B09: Crossing format 7 gives every governed file a code of its own", func(t *testing.T) {})
	t.Run("MGCMM-B10: Crossing format 7 carries what each file was measured at to its new revision", func(t *testing.T) {})
	t.Run("MGCMM-B12: Crossing format 7 turns a file carrying its spec's code into a ref with a code of its own", func(t *testing.T) {})
	t.Run("MGCMM-B11: Crossing format 7 records each renamed code in anchors.renames.yaml", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, config.DefaultFile, "version: 6\ncode_lengths: [4, 5]\nlayers:\n"+
		"  spec:\n    pattern: \"src/*.spec.md\"\n    kind: spec\n"+
		"  logic:\n    pattern: \"src/*.ts\"\n    kind: code\n"+
		"  test:\n    pattern: \"src/*.test.ts\"\n    kind: test\n"+
		"  feature:\n    pattern: \"src/*.feature\"\n    kind: feature\n"+
		"derived:\n  anchor: logic\n  files:\n    spec: [\"{{dir}}/{{name}}.spec.md\"]\n")
	writeFile(t, root, "src/Login.spec.md", "<!-- @anchors\n  code: LOGI\n-->\n# Login\n\n### LOGI-B01 — only anonymous\n")
	t.Run("MGCMM-B13: Crossing format 7 refreshes the stamps a widened code broke", func(t *testing.T) {})
	t.Run("MGCMM-B14: Crossing format 7 dates every file it rewrote", func(t *testing.T) {})
	writeFile(t, root, "src/Login.ts", "// @anchors\n//   ref: LOGI\n//   updated_at: 2026-01-01\n\nexport const login = 1 // LOGI-B01\n"+
		"export const LOGI_URL = process.env.LOGI_URL\nexport const label = 'LOGI'\n")
	writeFile(t, root, "src/Login.test.ts", "// @anchors\n//   ref: LOGI\n\n"+
		"// @contract: src/Login.ts | export const login = 1 // LOGI-B01 | 1 | "+hash8("export const login = 1 // LOGI-B01")+"\n"+
		"// @contract: src/Login.ts | export const login = 1 // LOGI-B01 | 1 | deadbeef\n"+
		"test('LOGI-B01: only anonymous', () => {})\n")
	writeFile(t, root, "baselines/LOGI-B01.txt", "a capture\n")
	writeFile(t, root, "scripts/run.sh", "# runs LOGI-B01 and LOGI-VR-S01; LOGI alone and LOGI_URL stay\n")
	writeFile(t, root, "src/Login.feature", "# @anchors\n#   code: LOGI\n\nFeature: Login\n")
	read := func(rel string) string { b, _ := os.ReadFile(filepath.Join(root, rel)); return string(b) }

	cfg, err := config.Load(filepath.Join(root, config.DefaultFile))
	if err != nil {
		t.Fatal(err)
	}
	prev := config.CodeLengths
	config.SetCodeLengths([]int{4, 5})
	files, err := scan.Walk(root, cfg)
	config.SetCodeLengths(prev)
	if err != nil {
		t.Fatal(err)
	}
	var nodes strings.Builder
	for _, f := range files {
		fmt.Fprintf(&nodes, "  - id: %s\n    kind: %s\n    rev: %s\n    mutation_score: 0.9\n", f.Path, f.Kind, f.Rev)
	}
	writeFile(t, root, mapx.DefaultPath, "version: 6\nnodes:\n"+nodes.String()+"edges: []\n")

	err, out := runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	t.Log(out)
	spec := read("src/Login.spec.md")
	m := regexp.MustCompile(`code: (LOGI[A-Z0-9])\n`).FindStringSubmatch(spec)
	if m == nil {
		t.Fatalf("the spec's code is widened keeping the old one as prefix:\n%s", spec)
	}
	newCode := m[1]
	if !strings.Contains(spec, "### "+newCode+"-B01") || !strings.Contains(read("src/Login.test.ts"), "'"+newCode+"-B01:") {
		t.Errorf("the rule and the test that cite the code speak the new one:\n%s\n%s", spec, read("src/Login.test.ts"))
	}
	if _, err := os.Stat(filepath.Join(root, "baselines", newCode+"-B01.txt")); err != nil {
		t.Errorf("the file named by the code is renamed with it: %v", err)
	}
	t.Run("MGCMM-B15: Crossing format 7 rewrites the rule codes cited in files the project does not govern", func(t *testing.T) {})
	if got, want := read("scripts/run.sh"), "# runs "+newCode+"-B01 and "+newCode+"-VR-S01; LOGI alone and LOGI_URL stay\n"; got != want {
		t.Errorf("an ungoverned file has its rule codes rewritten and nothing else:\n%s", got)
	}
	t.Run("MGCMM-B16: Crossing format 7 rewrites a code only where it is cited as one, and lists the bare words it left", func(t *testing.T) {})
	if l := read("src/Login.ts"); !strings.Contains(l, "export const LOGI_URL = process.env.LOGI_URL\nexport const label = 'LOGI'\n") {
		t.Errorf("an identifier and a bare word keep the old letters:\n%s", l)
	}
	if !strings.Contains(out, "bare mention(s) of an old code") || !strings.Contains(out, "src/Login.ts:7  LOGI") {
		t.Errorf("the bare word left is listed for review:\n%s", out)
	}
	if !strings.Contains(read(config.DefaultFile), "code_lengths: [5]") {
		t.Errorf("the config reads five-character codes only:\n%s", read(config.DefaultFile))
	}
	for _, rel := range []string{"src/Login.ts", "src/Login.test.ts"} {
		s := read(rel)
		c := regexp.MustCompile(`(?m)^//   code: ([A-Z0-9]{5})$`).FindStringSubmatch(s)
		if c == nil || c[1] == newCode || !strings.Contains(s, "ref: "+newCode) {
			t.Errorf("%s gets a code of its own and keeps its unit's ref:\n%s", rel, s)
		}
	}
	if f := read("src/Login.feature"); !strings.Contains(f, "#   ref: "+newCode+"\n") ||
		!regexp.MustCompile(`#   code: [A-Z0-9]{5}\n`).MatchString(f) || strings.Contains(f, "code: "+newCode) {
		t.Errorf("the feature that carried the spec's code refs it and gets its own:\n%s", f)
	}
	if tst := read("src/Login.test.ts"); !strings.Contains(tst, "| 1 | "+hash8("export const login = 1 // "+newCode+"-B01")+"\n") ||
		!strings.Contains(tst, "| 1 | deadbeef") {
		t.Errorf("the stamp that held follows the widened code, the stale one stays:\n%s", tst)
	}
	if !strings.Contains(read("src/Login.ts"), "updated_at: "+time.Now().Format("2006-01-02")) {
		t.Errorf("a rewritten file carries the day of the migration:\n%s", read("src/Login.ts"))
	}
	if !strings.Contains(read(migra.RenamesFile), "LOGI: "+newCode) {
		t.Errorf("the rename is recorded:\n%s", read(migra.RenamesFile))
	}
	g, err := mapx.Load(filepath.Join(root, mapx.DefaultPath))
	if err != nil {
		t.Fatal(err)
	}
	config.SetCodeLengths([]int{5})
	defer config.SetCodeLengths(prev)
	now, err := scan.Walk(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range now {
		if n := g.Node(f.Path); n != nil && n.Rev != f.Rev {
			t.Errorf("%s: the map still has the revision before the migration (%s, now %s)", f.Path, n.Rev, f.Rev)
		}
	}

	before := map[string]string{}
	for _, rel := range []string{"src/Login.spec.md", "src/Login.ts", "src/Login.test.ts", "src/Login.feature", migra.RenamesFile} {
		before[rel] = read(rel)
	}
	if err, out = runCmd(t, newMigrateCmd(), "--root", root); err != nil {
		t.Fatal(err)
	}
	for rel, s := range before {
		if read(rel) != s {
			t.Errorf("the second run changed %s", rel)
		}
	}
}

// A file the migration cannot write stops it with the write error; run again after the
// cause is fixed, it codes only what is left.
func TestMigrateCrossingSevenFailsOnAFileItCannotWrite(t *testing.T) {
	t.Run("MGCMM-E02: Crossing format 7, a file that cannot be written fails the command, and a second run finishes it", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, config.DefaultFile, "version: 6\nlayers:\n  logic:\n    pattern: \"src/*.ts\"\n    kind: code\n")
	writeFile(t, root, mapx.DefaultPath, "version: 6\nnodes: []\nedges: []\n")
	locked := writeFile(t, root, "src/a.ts", "// @anchors\n//   layer: logic\n\nexport const a = 1\n")
	if err := os.Chmod(locked, 0o444); err != nil {
		t.Fatal(err)
	}
	if f, err := os.OpenFile(locked, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("this user writes read-only files")
	}
	if err, out := runCmd(t, newMigrateCmd(), "--root", root); err == nil {
		t.Fatalf("a file that cannot be written must fail the migration:\n%s", out)
	}
	if err := os.Chmod(locked, 0o644); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, mapx.DefaultPath)); !strings.Contains(string(b), "version: 6") {
		t.Errorf("the map goes back to its format, so the next run crosses the step again:\n%s", b)
	}
	if err, out := runCmd(t, newMigrateCmd(), "--root", root); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if b, _ := os.ReadFile(locked); !regexp.MustCompile(`//   code: [A-Z0-9]{5}\n`).Match(b) {
		t.Errorf("the second run gives the file its code:\n%s", b)
	}
}

// hash8 is a stamp's hash: the first eight hex digits of the snippet's SHA-256.
func hash8(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:8]
}

func TestMigrateTakesTheDependenciesOutOfTheSpecs(t *testing.T) {
	t.Run("MGCMM-B17: The migration removes every section whose rows open with a DEPn, and the DEPn from what the rules use, naming what it leaves to the author", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src/models"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src/models/profile.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := "# Pay\n\n## Data Contract\n\n| Field | Origin |\n| --- | --- |\n| `amount` | DEP1 |\n\n" +
		"## Dependências\n\n| Cód | Arquivo | Método |\n| --- | --- | --- |\n| DEP1 | `src/models/profile.ts` | `getProfile` |\n| DEP2 | Stripe API | charges |\n\n" +
		"## Rule uses\n\n| Rule | Uses |\n| --- | --- |\n| `PAYMT-B01` | `amount`, DEP1 |\n| `PAYMT-B02` | `DEP2` |\n| `PAYMT-B03` | `amount` |\n\n" +
		"## Open Decisions\n\nnone\n"
	got, r := withoutSpecDependencies(spec, root, "src", nil)
	if strings.Contains(got, "## Dependências") || strings.Contains(got, "getProfile") || strings.Contains(got, "\n\n\n") {
		t.Errorf("the table's section is gone, with no blank run left:\n%s", got)
	}
	for _, want := range []string{"| `PAYMT-B01` | `amount` |", "| `PAYMT-B03` | `amount` |", "## Open Decisions"} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in:\n%s", want, got)
		}
	}
	if r.Dropped != 2 || strings.Join(r.Emptied, ",") != "PAYMT-B02" || len(r.Sections) != 1 {
		t.Errorf("two DEPn left the uses, B02 now says nothing, one table removed: %+v", r)
	}
	if len(r.External) != 1 || !strings.Contains(r.External[0], "Stripe") {
		t.Errorf("the row naming no file of the project is named for the author: %+v", r.External)
	}
	if len(r.Mentions) != 1 || !strings.Contains(strings.Split(got, "\n")[r.Mentions[0]-1], "`amount` | DEP1") {
		t.Errorf("the data origin still citing DEP1 is named by its line: %+v", r.Mentions)
	}
	if again, r2 := withoutSpecDependencies(got, root, "src", nil); again != got || r2.Dropped != 0 || len(r2.Sections) != 0 {
		t.Errorf("a second run changes nothing: %+v", r2)
	}
	spaced := "# Other\n\n\n\n## Rules\n\n| `OTHRS-B01` | x |\n"
	if same, _ := withoutSpecDependencies(spaced, root, "src", nil); same != spaced {
		t.Errorf("a spec with no table is left exactly as it was, its own spacing included:\n%q", same)
	}
}

func TestMigrateKeepsTheSpecsEvidence(t *testing.T) {
	t.Run("MGCMM-B18: Taking the table out keeps what each spec proved: its evidence moves, in the map, to the content without the table", func(t *testing.T) {})
	root := t.TempDir()
	spec := "# Pay\n\n## Dependencies\n\n| Code | File |\n| --- | --- |\n| DEP1 | `x.ts` |\n\n## Rules\n\n| `PAYMT-B01` | charges |\n"
	if err := os.WriteFile(filepath.Join(root, "pay.spec.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	old := scan.ShortHash([]byte(spec))
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "pay.spec.md", Kind: mapx.KindSpec, Rev: old,
		Signal: &mapx.TestSignal{AtRev: old, ProvenRevBySuite: map[string]string{"unit": old}}}}}
	if err := mapx.Save(g, filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	reports, err := migrateSpecDependencies(root, nil, false)
	if err != nil || len(reports) != 1 {
		t.Fatalf("one spec migrated: %v %+v", err, reports)
	}
	b, _ := os.ReadFile(filepath.Join(root, "pay.spec.md"))
	now := scan.ShortHash(b)
	got, err := mapx.Load(filepath.Join(root, mapx.DefaultPath))
	if err != nil {
		t.Fatal(err)
	}
	n := got.Node("pay.spec.md")
	if n == nil || n.Rev != now || n.Signal.ProvenRevBySuite["unit"] != now {
		t.Errorf("the spec's proofs follow its new content: %+v", n)
	}
}

func TestMigrateMovesThePlanProgressFiles(t *testing.T) {
	t.Run("MGCMM-B19: The per-plan progress files are moved into anchors.progress.md", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, config.DefaultFile, "version: 7\nlayers: {}\n")
	writeFile(t, root, "plans/0001-x.md", "# X\n")
	writeFile(t, root, "plans/0001-x-progress.md", "# Progress — XXXXX\n\n## XXXXX-W01 — Base\n\n- [x] `a.spec.md`\n- [ ] `b.spec.md`\n")
	err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
	if err != nil || !strings.Contains(out, "plans/0001-x-progress.md would be moved into demand XXXXX: 2 task(s), 1 done") {
		t.Fatalf("dry run: %v\n%s", err, out)
	}
	if _, serr := os.Stat(filepath.Join(root, "anchors.progress.md")); serr == nil {
		t.Error("the dry run wrote the progress file")
	}
	err, out = runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil || !strings.Contains(out, "plans/0001-x-progress.md moved into demand XXXXX") {
		t.Fatalf("migrate: %v\n%s", err, out)
	}
	if _, serr := os.Stat(filepath.Join(root, "plans", "0001-x-progress.md")); serr == nil {
		t.Error("the per-plan file is deleted")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "anchors.progress.md")); !strings.Contains(string(b), "(plan: plans/0001-x.md)") {
		t.Errorf("the demand: %s", b)
	}
}

func TestMigrateCrossingEightDeclaresTheSyntax(t *testing.T) {
	t.Run("MGCMM-B20: Crossing format 8 writes the families' examples before the file codes", func(t *testing.T) {})
	root := t.TempDir()
	yaml := "version: 6\nlayers:\n" +
		"  spec:\n    pattern: \"src/*.spec.md\"\n    kind: spec\n" +
		"  logic:\n    pattern: \"src/*.ts\"\n    kind: code\n" +
		"  baseline:\n    pattern: \"src/*.png\"\n    kind: test\n" +
		"derived:\n  anchor: logic\n  files:\n    spec: [\"{{dir}}/{{name}}.spec.md\"]\n" +
		"gates:\n  - name: route-exists\n"
	writeFile(t, root, config.DefaultFile, yaml)
	writeFile(t, root, "src/Pay.spec.md", "<!-- @anchors\n  code: PAYXX\n-->\n# Pay\n")
	writeFile(t, root, "src/Pay.ts", "export const pay = 1\n")
	writeFile(t, root, "src/Pay.png", "\x89PNG\x00\x00binary") // a binary baseline: no comments asked for it
	writeFile(t, root, mapx.DefaultPath, "version: 6\nnodes: []\nedges: []\n")

	err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"would be written", "dialect.comments (**/*.{ts,tsx,js,jsx,mjs,cjs,mts,cts})", "dialect.set_promise", "derived.route_pattern"} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run names %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "by hand") {
		t.Errorf("a binary needs no comments:\n%s", out)
	}
	if b, _ := os.ReadFile(filepath.Join(root, config.DefaultFile)); string(b) != yaml {
		t.Errorf("the dry run wrote anchors.yaml:\n%s", b)
	}

	if err, out = runCmd(t, newMigrateCmd(), "--root", root); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cfg, err := config.Load(filepath.Join(root, config.DefaultFile))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CommentsFor("src/Pay.ts") == nil || cfg.Derived.RoutePattern == "" {
		t.Errorf("the examples are written:\n%s", out)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "src/Pay.ts")); !strings.HasPrefix(string(b), "// @anchors\n") {
		t.Errorf("the code file gets its header in its own comments:\n%s", b)
	}
}

func TestMigrateSplitsTheMap(t *testing.T) {
	t.Run("MGCMM-B21: Crossing format 9 moves the map's evidence to its signals file and names its nodes by key", func(t *testing.T) {})
	root := t.TempDir()
	old := "version: 8\nnodes:\n  - id: a.go\n    kind: code\n    rev: r1\n    signal:\n      passed: 2\n  - id: b.go\n    kind: code\n    rev: r2\nedges:\n  - from: a.go\n    to: b.go\n    type: depends-on\n"
	mapPath := writeFile(t, root, mapx.DefaultPath, old)
	err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
	if err != nil || !strings.Contains(out, "would keep its evidence in "+mapx.SignalsFile) {
		t.Fatalf("the dry run says it: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(mapPath); string(b) != old {
		t.Errorf("the dry run writes nothing:\n%s", b)
	}
	if err, out = runCmd(t, newMigrateCmd(), "--root", root); err != nil || !strings.Contains(out, "commit both files") {
		t.Fatalf("migrate: %v\n%s", err, out)
	}
	graph, _ := os.ReadFile(mapPath)
	signals, _ := os.ReadFile(filepath.Join(root, mapx.SignalsFile))
	if strings.Contains(string(graph), "signal") || !strings.Contains(string(graph), "from: "+mapx.NodeKey("a.go")) || !strings.Contains(string(graph), "version: 9") {
		t.Errorf("the map holds no evidence and names its nodes by key:\n%s", graph)
	}
	if !strings.Contains(string(signals), `{"n":"`+mapx.NodeKey("a.go")+`","signal":{"passed":2}}`) {
		t.Errorf("the evidence is in the signals file:\n%s", signals)
	}
	if g, err := mapx.Load(mapPath); err != nil || g.Nodes[0].Signal == nil || g.Edges[0].To != "b.go" {
		t.Errorf("the migrated map reads back whole: %+v %v", g, err)
	}
}

func TestMigrateConvertsTheProgressFile(t *testing.T) {
	t.Run("MGCMM-B22: A progress file of format v1 is converted", func(t *testing.T) {})
	root := t.TempDir()
	writeFile(t, root, config.DefaultFile, "version: 9\nlayers: {}\n")
	writeFile(t, root, "plans/chk.md", "<!-- @anchors\n  code: CHKOP\n-->\n# Checkout\n")
	content := "<!-- anchors:progress v1 — written by `anchors progress`; never edit by hand -->\n# Progress — 0% (0/1 points)\n\n" +
		"## D01 — Checkout (plan: plans/chk.md) — 0% (0/1)\n- [ ] D01.T1 — cart · 1\n\n"
	h := sha256.Sum256([]byte(content))
	writeFile(t, root, "anchors.progress.md", content+"<!-- anchors:progress sum="+hex.EncodeToString(h[:])[:12]+" -->\n")
	err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
	if err != nil || !strings.Contains(out, "anchors.progress.md would be converted to the codes: 1 demand(s)") {
		t.Fatalf("dry run: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "anchors.progress.md")); !strings.Contains(string(b), "D01") {
		t.Error("the dry run wrote nothing")
	}
	err, out = runCmd(t, newMigrateCmd(), "--root", root)
	if err != nil || !strings.Contains(out, "anchors.progress.md converted to the codes: 1 demand(s)") || !strings.Contains(out, "anchors.renames.yaml") {
		t.Fatalf("migrate: %v\n%s", err, out)
	}
	b, _ := os.ReadFile(filepath.Join(root, "anchors.progress.md"))
	if !strings.Contains(string(b), "- [ ] CHKOP-K01 — cart · 1") {
		t.Errorf("converted:\n%s", b)
	}
	if r, _ := os.ReadFile(filepath.Join(root, "anchors.renames.yaml")); !strings.Contains(string(r), `"D01": CHKOP`) {
		t.Errorf("recorded:\n%s", r)
	}
	if _, out = runCmd(t, newMigrateCmd(), "--root", root); strings.Contains(out, "converted to the codes") {
		t.Errorf("a file of the codes is left alone:\n%s", out)
	}
}

func TestMigrateMovesTheProcessFlows(t *testing.T) {
	t.Run("MGCMM-B23: The migration moves the process flows to their new place", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, root, "flows/work.flow.md", "w")
		err, out := runCmd(t, newMigrateCmd(), "--root", root, "--dry-run")
		if err != nil || !strings.Contains(out, "flows/work.flow.md would be moved to process/work.process.md") {
			t.Fatalf("dry run: %v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(root, "flows", "work.flow.md")); err != nil {
			t.Fatal("the dry run moved it")
		}
		err, out = runCmd(t, newMigrateCmd(), "--root", root)
		if err != nil || !strings.Contains(out, "flows/work.flow.md moved to process/work.process.md") {
			t.Fatalf("run: %v\n%s", err, out)
		}
		if b, err := os.ReadFile(filepath.Join(root, "process", "work.process.md")); err != nil || string(b) != "w" {
			t.Errorf("moved: %q %v", b, err)
		}
	})
}
