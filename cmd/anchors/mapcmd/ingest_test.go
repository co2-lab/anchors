// @anchors
//   code: INTSN
//   ref: NGSTI

package mapcmd

import (
	"github.com/co2-lab/anchors/internal/oldlexicon"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/co2-lab/anchors/internal/testlist"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/testsig"
)

const junitReport = `<?xml version="1.0"?>
<testsuites>
  <testsuite name="login" file="src/login.test.ts">
    <testcase name="LOGIN-B01: checks the password" file="src/login.test.ts"/>
    <testcase name="LOGIN-B02: locks after three tries" file="src/login.test.ts"><failure>boom</failure></testcase>
    <testcase name="later" file="src/login.test.ts"><skipped/></testcase>
  </testsuite>
</testsuites>
`

const lcovReport = "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,0\nDA:3,1\nDA:4,1\nLF:4\nLH:3\nend_of_record\n"

const mutationReport = `{"schemaVersion":"1","thresholds":{"high":80,"low":60},"files":{
  "src/login.ts":{"mutants":[{"status":"Killed","location":{"start":{"line":1}}},
                             {"status":"Killed","location":{"start":{"line":3}}},
                             {"status":"Survived","location":{"start":{"line":4}}}]}}}`

func node(t *testing.T, root, id string) mapx.Node {
	t.Helper()
	for _, n := range loadMap(t, root).Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("node %s not in the map", id)
	return mapx.Node{}
}

// The three reports in one pass: execution binds to the test node and proves the
// scenario the spec declares; coverage and mutation bind to the code node.
func TestIngest_junitLcovAndMutationReachTheMap(t *testing.T) {
	t.Run("NGSTI-B01: The three reports in one pass reach the test, spec and code nodes", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "reports/junit.xml", junitReport)
	writeProjectFile(t, root, "reports/lcov.info", lcovReport)
	writeProjectFile(t, root, "reports/mutation.json", mutationReport)

	out := runCmd(t, newIngestCmd(), "--root", root,
		"--junit", filepath.Join(root, "reports/junit.xml"),
		"--lcov", filepath.Join(root, "reports/lcov.info"),
		"--mutation", filepath.Join(root, "reports/mutation.json"))
	for _, want := range []string{
		"execution: 3 case(s), 1 test file(s) matched, 1 scenario(s) proven",
		"coverage: 1 file(s) in the lcov, 1 code node(s) matched",
		"1 surviving mutant(s)",
		"signals written into the map",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	test := node(t, root, "src/login.test.ts").Signal
	if test == nil || test.Passed != 1 || test.Failed != 1 || test.Skipped != 1 {
		t.Errorf("the execution did not reach the test node: %+v", test)
	}
	spec := node(t, root, "src/login.spec.md").Signal
	if spec == nil || strings.Join(spec.ProvenCodes, ",") != "LOGIN-B01" {
		t.Errorf("LOGIN-B01 passed and must be the one proven code: %+v", spec)
	}
	code := node(t, root, "src/login.ts").Signal
	if code == nil || code.CoveredLines != 3 || code.TotalLines != 4 {
		t.Errorf("the lcov did not reach the code node: %+v", code)
	}
	if code.MutantsKilled != 2 || code.MutantsSurvived != 1 {
		t.Errorf("the mutation report did not reach the code node: %+v", code)
	}
}

// A report that names no file of the map says so, instead of silently proving nothing.
func TestIngest_junitThatMatchesNothingWarns(t *testing.T) {
	t.Run("NGSTI-B02: A JUnit report that matches no test node warns", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "reports/junit.xml", strings.ReplaceAll(junitReport, "src/login.test.ts", "elsewhere/x.test.ts"))
	out := runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	if !strings.Contains(out, "no test file matched") {
		t.Errorf("a report matching no node must warn:\n%s", out)
	}
}

// A full run of a suite INSIDE the repository replaces what an ad-hoc report from outside
// it left in the map.
func TestIngest_fullRunDropsTheExternalSuite(t *testing.T) {
	t.Run("NGSTI-B08: A full run of a suite inside the repository drops the suites ingested from outside it", func(t *testing.T) {})
	root := fixtureProject(t)
	external := filepath.Join(t.TempDir(), "junit.xml")
	if err := os.WriteFile(external, []byte(junitReport), 0o644); err != nil {
		t.Fatal(err)
	}
	runCmd(t, newIngestCmd(), "--root", root, "--junit", external)

	writeProjectFile(t, root, "reports/junit.xml", junitReport)
	out := runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	if !strings.Contains(out, "dropped, from 1 report(s) ingested from outside the repository or declared by no suite, what this run measured again") {
		t.Errorf("the external suite was not dropped:\n%s", out)
	}
	spec := node(t, root, "src/login.spec.md").Signal
	for suite := range spec.ProvenBySuite {
		if strings.HasPrefix(suite, mapx.ExternalSuitePrefix) {
			t.Errorf("the external suite is still in the map: %v", spec.ProvenBySuite)
		}
	}
}

// A report no suite declares — a run of a few tests under a name of its own — is superseded
// by a full run of the declared suite; it supersedes nothing itself.
func TestIngest_declaredSuiteSupersedesUndeclaredReports(t *testing.T) {
	t.Run("NGSTI-B31: A full run of a declared suite drops what reports no suite declares measured again", func(t *testing.T) {})
	root := fixtureProjectWith(t, "tests:\n  - layer: unit\n    run: \"true\"\n    junit: reports/junit.xml\n", fixtureSpec)
	writeProjectFile(t, root, "reports/junit-task1.xml", junitReport)
	if out := runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit-task1.xml")); !strings.Contains(out, "reports/junit-task1.xml is no suite's report") || !strings.Contains(out, "--suite") {
		t.Errorf("an undeclared report is told it is kept apart, and how to replace:\n%s", out)
	}
	writeProjectFile(t, root, "reports/junit-task2.xml", junitReport)
	if out := runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit-task2.xml")); strings.Contains(out, "dropped") {
		t.Errorf("an undeclared report supersedes nothing:\n%s", out)
	}
	writeProjectFile(t, root, "reports/junit.xml", junitReport)
	out := runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	if !strings.Contains(out, "dropped, from 2 report(s)") {
		t.Errorf("the declared suite's full run drops the two undeclared reports:\n%s", out)
	}
	spec := node(t, root, "src/login.spec.md").Signal
	if len(spec.ProvenBySuite) != 1 || spec.ProvenBySuite["reports/junit.xml"] == nil {
		t.Errorf("only the declared suite's proof stays: %v", spec.ProvenBySuite)
	}
}

// A full run of one layer does not replace the proof of another layer ingested from outside
// the repository: on a project, `anchors test unit --all` dropped the visual suite's junit, and 118
// specs read their visual scenarios as never run.
func TestIngest_fullRunKeepsWhatItDidNotName(t *testing.T) {
	t.Run("NGSTI-B21: A full run keeps the external proof of the scenarios it does not name", func(t *testing.T) {})
	root := fixtureProjectWith(t, "", "<!-- @anchors\n  code: LOGIN\n-->\n# Login\n\nLOGIN-B01 — the password is checked.\nLOGIN-V01 — the screen looks right.\n")
	visual := filepath.Join(t.TempDir(), "vr.xml")
	if err := os.WriteFile(visual, []byte(`<?xml version="1.0"?>
<testsuites><testsuite name="vr" file="src/login.test.ts">
  <testcase name="LOGIN-V01: the screen looks right" file="src/login.test.ts"/>
</testsuite></testsuites>`), 0o644); err != nil {
		t.Fatal(err)
	}
	runCmd(t, newIngestCmd(), "--root", root, "--junit", visual)

	writeProjectFile(t, root, "reports/junit.xml", junitReport)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	spec := node(t, root, "src/login.spec.md").Signal
	if got := spec.ProvenBySuite[mapx.ExternalSuitePrefix+"vr.xml"]; len(got) != 1 || got[0] != "LOGIN-V01" {
		t.Errorf("the visual proof must stay, the suites are %v", spec.ProvenBySuite)
	}
	if !slices.Contains(spec.ProvenCodes, "LOGIN-V01") || !slices.Contains(spec.ProvenCodes, "LOGIN-B01") {
		t.Errorf("both layers prove the spec, proven %v", spec.ProvenCodes)
	}
}

func TestIngest_badReportsAreErrors(t *testing.T) {
	t.Run("NGSTI-E04: A missing or malformed report fails naming the report's format", func(t *testing.T) {})
	t.Run("NGSTI-E05: Ingesting a report without a map fails and asks for the map build", func(t *testing.T) {})
	root := fixtureProject(t)
	bad := filepath.Join(root, "bad.txt")
	writeProjectFile(t, root, "bad.txt", "{ not a report")
	for flag, want := range map[string]string{"--junit": "parse JUnit", "--lcov": "parse lcov", "--mutation": "parse mutation"} {
		if _, err := runCmdErr(newIngestCmd(), t, "--root", root, flag, bad+".missing"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s with a missing file: expected %q, got %v", flag, want, err)
		}
	}
	if _, err := runCmdErr(newIngestCmd(), t, "--root", t.TempDir(), "--junit", bad); err == nil ||
		!strings.Contains(err.Error(), "anchors map build") {
		t.Errorf("no map: got %v", err)
	}
}

// A project that declares its code length has its JUnit cases read with it: a `[6]`
// project names its rules `LOGINX-B01`, and the permissive default (4 and 5) never read
// one of them — the rule showed no green test with its test passing.
func TestIngest_readsTheDeclaredCodeLength(t *testing.T) {
	t.Run("NGSTI-B03: A project's declared code length governs how JUnit case names are read", func(t *testing.T) {})
	prevLen := config.CodeLengths
	t.Cleanup(func() {
		config.SetCodeLengths(prevLen)
		testsig.SetCodeLenPattern("{4,5}")
	})
	useEnglish(t)
	root := t.TempDir()
	for p, c := range map[string]string{
		"anchors.yaml":      strings.Replace(fixtureYAML, "version: 4\n", "version: 4\ncode_lengths: [6]\n", 1),
		"src/login.spec.md": "<!-- @anchors\n  code: LOGINX\n-->\n# Login\n\nLOGINX-B01 — the password is checked.\n",
		"src/login.ts":      "export const login = () => true\n",
		"src/login.test.ts": "test('LOGINX-B01: checks the password', () => {})\n",
		"guides/CODE.md":    "# Code guide\n",
	} {
		writeProjectFile(t, root, p, c)
	}
	runCmd(t, newMapCmd(), "build", "--root", root)
	writeProjectFile(t, root, "reports/junit.xml", `<?xml version="1.0"?>
<testsuites><testsuite name="login" file="src/login.test.ts">
  <testcase name="LOGINX-B01: checks the password" file="src/login.test.ts"/>
</testsuite></testsuites>
`)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	spec := node(t, root, "src/login.spec.md").Signal
	if spec == nil || strings.Join(spec.ProvenCodes, ",") != "LOGINX-B01" {
		t.Fatalf("a [6] project's passing case must prove its rule: %+v", spec)
	}
}

func projectWith(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

const withSuite = `derived:
  anchor: spec
tests:
  - layer: unit
    run: pnpm test
    junit: .test-results/junit.xml
`

// `anchors test` runs the suite AND ingests in one operation — that is what guarantees
// the signal in the map matches the run that just happened.
//
// Calling `ingest` directly breaks the guarantee unnoticed: one can run the suite, edit
// the code, ingest the old report, and the map asserts a coverage that no longer holds.
func TestIngestManual_warnsButDoesNotBlock(t *testing.T) {
	t.Run("NGSTI-B04: Manual ingestion warns and proceeds by default", func(t *testing.T) {})
	ViaAnchorsTest = false
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	prev := os.Stderr
	os.Stderr = w
	err = warnIfManualIngest(projectWith(t, withSuite))
	os.Stderr = prev
	w.Close()
	warned, _ := io.ReadAll(r)
	if err != nil {
		t.Errorf("the default WARNS and lets it through: there are legitimate uses (a CI that "+
			"ran the suite in another job), and blocking them would leave no way out; got: %v", err)
	}
	if !strings.Contains(string(warned), "MANUAL ingestion") {
		t.Errorf("the manual ingestion must be warned about on stderr, got %q", warned)
	}
}

// When the project declares it, manual ingestion is REFUSED — and the message must say
// what to use instead, or whoever was refused does not know how to go on.
func TestIngestManual_blocksWhenTheProjectAsks(t *testing.T) {
	t.Run("NGSTI-E02: Manual ingestion is refused when the project declares manual ingestion blocks", func(t *testing.T) {})
	ViaAnchorsTest = false
	yaml := strings.Replace(withSuite, "derived:", "workflow:\n  manual_ingest_blocks: true\nderived:", 1)
	err := warnIfManualIngest(projectWith(t, yaml))
	if err == nil {
		t.Fatal("with `manual_ingest_blocks: true` manual ingestion must be refused")
	}
	if !strings.Contains(err.Error(), "anchors test") {
		t.Errorf("the error must say WHAT TO USE instead; got: %v", err)
	}
}

// Coming from `anchors test`, it never complains — not even when the project declares
// the block. If it did, the right command would be barred by the rule that exists to
// promote it.
func TestIngestManual_viaAnchorsTestNeverComplains(t *testing.T) {
	t.Run("NGSTI-B05: Ingestion run by anchors test never complains", func(t *testing.T) {})
	ViaAnchorsTest = true
	defer func() { ViaAnchorsTest = false }()
	yaml := strings.Replace(withSuite, "derived:", "workflow:\n  manual_ingest_blocks: true\nderived:", 1)
	if err := warnIfManualIngest(projectWith(t, yaml)); err != nil {
		t.Errorf("`anchors test` is the RIGHT path — it cannot be barred: %v", err)
	}
}

// WITHOUT `tests:` declared, `anchors test` does not run, and demanding what does not
// exist would leave the project nowhere to go: `ingest` is the only way the signal
// reaches the map. Without a config there is nothing to demand either.
func TestIngestManual_noDeclaredSuiteDemandsNothing(t *testing.T) {
	t.Run("NGSTI-B06: A project with no declared suite or no config is not asked to use anchors test", func(t *testing.T) {})
	ViaAnchorsTest = false
	noSuite := "derived:\n  anchor: spec\nworkflow:\n  manual_ingest_blocks: true\n"
	if err := warnIfManualIngest(projectWith(t, noSuite)); err != nil {
		t.Errorf("with no declared suite there is no alternative to demand; got: %v", err)
	}
	if err := warnIfManualIngest(t.TempDir()); err != nil {
		t.Errorf("with no config there is nothing to demand; got: %v", err)
	}
}

// The report's mtime against the file's: a file changed after the report was written is
// not the file the report measured. The old integration lcov ingested today was stamped
// fresh, and its old line numbers diluted the fresh unit coverage (97% read as 69%).
func TestMarkPredating_fileEditedAfterTheReport(t *testing.T) {
	t.Run("NGSTI-B11: An lcov entry for a file edited after the report was written is marked as predating it", func(t *testing.T) {})
	root := t.TempDir()
	report := filepath.Join(root, "lcov.info")
	edited := filepath.Join(root, "edited.ts")
	untouched := filepath.Join(root, "untouched.ts")
	for _, p := range []string{report, edited, untouched} {
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t0 := time.Now().Add(-2 * time.Hour)
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Chtimes(untouched, t0, t0))
	must(os.Chtimes(report, t0.Add(time.Minute), t0.Add(time.Minute)))
	must(os.Chtimes(edited, t0.Add(time.Hour), t0.Add(time.Hour)))

	byFile := map[string]mapx.FileCov{"edited.ts": {Total: 1}, "untouched.ts": {Total: 1}, "gone.ts": {Total: 1}}
	markPredating(byFile, root, report)
	if !byFile["edited.ts"].Predates {
		t.Error("a file edited after the report was not flagged")
	}
	if byFile["untouched.ts"].Predates {
		t.Error("a file older than the report was flagged")
	}
	if byFile["gone.ts"].Predates {
		t.Error("a file that is not on disk was flagged")
	}
}

// The suite key must be the same on every machine. A report OUTSIDE the repository
// (CI writing `/tmp/junit.xml`) used to become `../../../../tmp/junit.xml`, whose depth
// depends on where the runner checked the repository out — so each machine wrote its own
// entry and none ever replaced another.
func TestSuiteKey_stableAcrossMachines(t *testing.T) {
	t.Run("NGSTI-B07: The suite key is the report path from the root, or the file name for a report outside the repository", func(t *testing.T) {})
	a := suiteKey("/home/runner/work/anchors/anchors", "/tmp/junit.xml")
	b := suiteKey("/Users/dev/code/anchors", "/tmp/junit.xml")
	if a != b {
		t.Errorf("the same external report got two keys: %q and %q", a, b)
	}
	if a != "external/junit.xml" {
		t.Errorf("external report key = %q, want external/junit.xml", a)
	}

	root := t.TempDir()
	in := suiteKey(root, filepath.Join(root, "apps", "mobile", "junit.xml"))
	if in != "apps/mobile/junit.xml" {
		t.Errorf("a report inside the repo should be keyed by its path from the root, got %q", in)
	}
}

// Two report paths resolving to the SAME node: the result must not depend on map order.
func TestResolveByFile_collisionIsDeterministic(t *testing.T) {
	t.Run("NGSTI-B10: When two report paths name the same node the path equal to the node id wins", func(t *testing.T) {})
	// The workspace-relative path SORTS FIRST here ("src/…" < "web/…"), so the rule that
	// the exact node ID wins is what decides — not alphabetical luck.
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "web/src/x.tsx", Kind: mapx.KindCode}}}
	byFile := map[string]int{
		"src/x.tsx":     1, // workspace-relative
		"web/src/x.tsx": 2, // already the node ID
	}
	for i := 0; i < 50; i++ {
		out := resolveByFile(g, mapx.KindCode, byFile, "/r", "/r/web/lcov.info")
		if out["web/src/x.tsx"] != 2 {
			t.Fatalf("run %d: the path that IS the node ID must win, got %d", i, out["web/src/x.tsx"])
		}
	}
}

// The external proof is dropped only by a FULL run of a suite inside the repository: a
// partial run measured only its cut, and an external report does not drop its own kind.
func TestDropExternal(t *testing.T) {
	t.Run("NGSTI-B09: A partial run or another external report drops no external suite", func(t *testing.T) {})
	graph := func() *mapx.Graph {
		g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "r1"}}}
		g.IngestExecutionSuite(nil, map[string]bool{"AAAAA-B01": true}, nil,
			map[string][]string{"a.spec.md": {"AAAAA-B01"}}, "", "external/report.xml", "t")
		return g
	}
	for _, c := range []struct {
		name    string
		key     string
		partial bool
		drops   bool
	}{
		{"full in-repo run", ".anchors/junit.xml", false, true},
		{"partial in-repo run", ".anchors/junit.xml", true, false},
		{"another external report", "external/other.xml", false, false},
	} {
		g := graph()
		dropExternal(g, c.key, "", c.partial, map[string]bool{"AAAAA-B01": true})
		_, kept := g.Nodes[0].Signal.ProvenBySuite["external/report.xml"]
		if kept == c.drops {
			t.Errorf("%s: external suite kept=%v, want dropped=%v", c.name, kept, c.drops)
		}
	}
}

// The occurrences are bound to the spec that declares them; a code no spec declares is
// reported, and left out of the map.
func TestIngestLogs_bindsOccurrencesToTheSpec(t *testing.T) {
	t.Run("NGSTI-B12: Log occurrences are bound to the spec that declares the failure, stamped with its revision", func(t *testing.T) {})
	t.Run("NGSTI-B13: Failure codes no spec declares are reported after the log ingestion", func(t *testing.T) {})
	t.Run("NGSTI-X01: A failure code no spec declares is bound to no spec", func(t *testing.T) {})
	root, out := logsProject(t)
	if !strings.Contains(out, "logs: 1 file(s), 7 line(s) — 3 occurrence(s) bound to 3 spec rule(s)") {
		t.Errorf("unexpected summary:\n%s", out)
	}
	if !strings.Contains(out, "GHOST-E07") || !strings.Contains(out, "NO spec declares") {
		t.Errorf("the undeclared failure code was not reported:\n%s", out)
	}
	var spec *mapx.Node
	g := loadMap(t, root)
	for i := range g.Nodes {
		if g.Nodes[i].ID == "src/login.spec.md" {
			spec = &g.Nodes[i]
		}
		for _, f := range g.Nodes[i].Failures {
			if f.Rule == "GHOST-E07" {
				t.Errorf("the undeclared code was bound to %s", g.Nodes[i].ID)
			}
		}
	}
	if spec == nil || len(spec.Failures) != 3 {
		t.Fatalf("expected 3 failures on the spec node, got %+v", spec)
	}
	for _, f := range spec.Failures {
		if f.Rev != spec.Rev {
			t.Errorf("%s was not stamped with the spec's rev (%q vs %q)", f.Rule, f.Rev, spec.Rev)
		}
		if f.Rule == "LOGIN-E01" && f.Count != 3 {
			t.Errorf("LOGIN-E01 happened 3 times, map says %d", f.Count)
		}
	}
}

// Each log ingestion replaces what the previous one bound: the same log ingested twice
// must not double the occurrences.
func TestIngestLogs_replacesInsteadOfAdding(t *testing.T) {
	t.Run("NGSTI-I01: Ingesting the same logs again replaces the earlier occurrences instead of adding to them", func(t *testing.T) {})
	root, _ := logsProject(t)
	runCmd(t, newIngestCmd(), "--logs", "--root", root)
	spec := node(t, root, "src/login.spec.md")
	if len(spec.Failures) != 3 {
		t.Fatalf("a second ingestion must leave 3 failures, got %+v", spec.Failures)
	}
	for _, f := range spec.Failures {
		if f.Rule == "LOGIN-E01" && f.Count != 3 {
			t.Errorf("LOGIN-E01 happened 3 times, a second ingestion made it %d", f.Count)
		}
	}
}

func TestIngestLogs_errors(t *testing.T) {
	t.Run("NGSTI-E03: Log ingestion without declared log paths is refused", func(t *testing.T) {})
	t.Run("NGSTI-E01: Ingest with no report flag refuses with the usage", func(t *testing.T) {})
	root := fixtureProject(t) // no `logs:` declared
	if _, err := runCmdErr(newIngestCmd(), t, "--logs", "--root", root); err == nil ||
		!strings.Contains(err.Error(), "logs.paths") {
		t.Errorf("no log declared: expected an error naming logs.paths, got %v", err)
	}
	if _, err := runCmdErr(newIngestCmd(), t, "--root", root); err == nil ||
		!strings.Contains(err.Error(), "--junit") {
		t.Errorf("nothing to ingest: expected the usage error, got %v", err)
	}
}

func TestIngest_runTimeIsTheSumOfTheCases(t *testing.T) {
	t.Run("NGSTI-B14: A test file's run time is the sum of its cases", func(t *testing.T) {})
	root := fixtureProject(t)
	timed := strings.Replace(strings.Replace(junitReport,
		`name="LOGIN-B01: checks the password" file="src/login.test.ts"`, `name="LOGIN-B01: checks the password" file="src/login.test.ts" time="0.5"`, 1),
		`name="later" file="src/login.test.ts"`, `name="later" file="src/login.test.ts" time="0.75"`, 1)
	writeProjectFile(t, root, "reports/junit.xml", timed)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	if s := node(t, root, "src/login.test.ts").Signal; s == nil || s.SecondsBySuite["reports/junit.xml"] != 1.25 {
		t.Fatalf("the test file must record 1.25s under its suite, got %+v", s)
	}
}

func TestSuiteKey(t *testing.T) {
	t.Run("NGSTI-B15: A report's signals are kept under its path from the root", func(t *testing.T) {})
	root := t.TempDir()
	if got := SuiteKey(root, filepath.Join(root, "out", "junit.xml")); got != "out/junit.xml" {
		t.Errorf("a report inside the repository is keyed by its path from the root, got %q", got)
	}
	if got := SuiteKey(root, filepath.Join(filepath.Dir(root), "elsewhere", "report.xml")); got != "external/report.xml" {
		t.Errorf("a report outside it is keyed under external/, got %q", got)
	}
}

// The case that lost proofs: a spec edited, `anchors test`, then `map build`. The run
// proved the new text, but the proof was stamped with the map's old rev of the spec, and
// the rebuilt map read it as stale — scenario-coverage said "no execution ingested".
func TestIngest_aRunStampsTheTreesRevs(t *testing.T) {
	t.Run("NGSTI-B16: A run's proofs are stamped with the tree's revs", func(t *testing.T) {})
	for _, viaRun := range []bool{true, false} {
		root := fixtureProject(t)
		writeProjectFile(t, root, "src/login.spec.md", fixtureSpec+"\nEdited after the map build.\n")
		writeProjectFile(t, root, "reports/junit.xml", junitReport)
		ViaAnchorsTest = viaRun
		err := IngestArtifacts(root, "", filepath.Join(root, "reports/junit.xml"), "", "", "unit", "", "", false)
		ViaAnchorsTest = false
		if err != nil {
			t.Fatal(err)
		}
		runCmd(t, newMapCmd(), "build", "--root", root)
		n := node(t, root, "src/login.spec.md")
		fresh := n.Signal != nil && n.Signal.AtRev == n.Rev
		if viaRun && !fresh {
			t.Errorf("after a run, the spec's proof must be fresh once the map is rebuilt, got %+v (rev %s)", n.Signal, n.Rev)
		}
		if !viaRun && fresh {
			t.Errorf("a manual ingestion must keep the map's revs, so the proof stays stale")
		}
	}
}

// The case that blocked a spec whose tests passed: created after the last `map build`, it
// had no node, and the proof of its first run was dropped.
func TestIngest_aNewSpecKeepsItsFirstProof(t *testing.T) {
	t.Run("NGSTI-B17: A spec created after the map build keeps its first proof", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "src/pay.spec.md", "<!-- @anchors\n  code: PAYMX\n-->\n# Pay\n\nPAYMX-B01 — the amount is charged.\n")
	writeProjectFile(t, root, "src/pay.ts", "export const pay = () => true\n")
	writeProjectFile(t, root, "src/pay.test.ts", "test('PAYMX-B01: charges', () => {})\n")
	writeProjectFile(t, root, "reports/junit.xml", `<?xml version="1.0"?>
<testsuites><testsuite name="pay" file="src/pay.test.ts">
<testcase name="PAYMX-B01: charges" file="src/pay.test.ts"/>
</testsuite></testsuites>
`)
	ViaAnchorsTest = true
	err := IngestArtifacts(root, "", filepath.Join(root, "reports/junit.xml"), "", "", "unit", "", "", false)
	ViaAnchorsTest = false
	if err != nil {
		t.Fatal(err)
	}
	n := node(t, root, "src/pay.spec.md")
	if n.Signal == nil || !strings.Contains(strings.Join(n.Signal.ProvenCodes, ","), "PAYMX-B01") {
		t.Fatalf("the new spec is in the map with its rule proven, got %+v", n.Signal)
	}
	node(t, root, "src/pay.test.ts")
}

// A report in another working copy — a worktree of the project, outside the repository — is
// keyed by its path in that copy: two workspaces' reports of one run share a file name, and
// keyed by it the second erased the first's proof.
func TestIngest_reportsOfAnotherWorkingCopyKeepEachOthersProof(t *testing.T) {
	t.Run("NGSTI-B24: Reports from another working copy are kept apart by their path in it", func(t *testing.T) {})
	root := fixtureProject(t)
	worktree := t.TempDir()
	writeProjectFile(t, worktree, ".git", "gitdir: /elsewhere/.git/worktrees/wt\n")
	writeProjectFile(t, worktree, "ws-a/out/junit.xml", junitReport)
	writeProjectFile(t, worktree, "ws-b/out/junit.xml", `<?xml version="1.0"?>
<testsuites><testsuite name="x" file="src/other.test.ts">
  <testcase name="OTHER-B01: x" file="src/other.test.ts"/>
</testsuite></testsuites>`)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(worktree, "ws-a/out/junit.xml"))
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(worktree, "ws-b/out/junit.xml"))
	spec := node(t, root, "src/login.spec.md").Signal
	if spec == nil || !slices.Contains(spec.ProvenCodes, "LOGIN-B01") {
		t.Fatalf("the second workspace's report erased the first's proof: %+v", spec)
	}
	if _, ok := spec.ProvenBySuite[mapx.ExternalSuitePrefix+"ws-a/out/junit.xml"]; !ok {
		t.Errorf("the report is keyed by its path in its working copy, the suites are %v", spec.ProvenBySuite)
	}
}

// A report on another drive has no path relative to the root: it is external, keyed by its
// name, the same on every machine.
func TestSuiteKey_anotherDrive(t *testing.T) {
	t.Run("NGSTI-B07: The suite key is the report path from the root, or the file name for a report outside the repository", func(t *testing.T) {})
	if runtime.GOOS != "windows" {
		t.Skip("drives exist only on Windows")
	}
	if got := suiteKey(`C:\work\repo`, `D:\reports\junit.xml`); got != "external/junit.xml" {
		t.Errorf("a report on another drive is external, got %q", got)
	}
}

func TestIngest_suiteCoverageMarksOmitted(t *testing.T) {
	t.Run("NGSTI-B18: A suite's whole coverage run marks the files it left out", func(t *testing.T) {})
	suite := "tests:\n  - layer: test\n    run: \"true\"\n    lcov: reports/lcov.info\n    paths: [\"src/**\"]\n"
	setup := func() string {
		root := fixtureProjectWith(t, suite, fixtureSpec)
		writeProjectFile(t, root, "src/types.ts", "export interface Payload { id: string }\n")
		runCmd(t, newMapCmd(), "build", "--root", root)
		writeProjectFile(t, root, "reports/lcov.info", lcovReport)
		return root
	}
	root := setup()
	out := runCmd(t, newIngestCmd(), "--root", root, "--lcov", filepath.Join(root, "reports/lcov.info"), "--whole")
	if s := node(t, root, "src/types.ts").Signal; s == nil || s.CoverageOmitted == "" || !strings.Contains(out, "not in its report") {
		t.Errorf("the whole run marks the file of types as omitted and says so, got %+v\n%s", s, out)
	}
	root = setup()
	runCmd(t, newIngestCmd(), "--root", root, "--lcov", filepath.Join(root, "reports/lcov.info"), "--partial")
	if s := node(t, root, "src/types.ts").Signal; s != nil && s.CoverageOmitted != "" {
		t.Errorf("a partial run marks nothing, got %+v", s)
	}
}

// Go's JUnit reporters write the package import path as the class and no `file`: the case
// reaches its test file by the class's folder and the one test file defining its top-level
// test (reported from a project: "0 test file(s) matched" over a green suite).
func TestIngest_junitWithNoFileFindsTheTestByClassAndName(t *testing.T) {
	t.Run("NGSTI-B19: A JUnit case with no file finds its test by its class's folder and the one file defining its test", func(t *testing.T) {})
	useEnglish(t)
	root := t.TempDir()
	for p, c := range map[string]string{
		"anchors.yaml": "version: 6\ndialect:\n  family: go\n  definition: " + strconv.Quote(oldlexicon.FamilyLexicon("go").Definition) + "\nlayers:\n" +
			"  spec: {pattern: \"src/**/*.spec.md\", kind: spec}\n" +
			"  code: {pattern: \"src/**/*.go\", kind: code, exclude: [\"**/*_test.go\"]}\n" +
			"  test: {pattern: \"src/**/*_test.go\", kind: test}\n" +
			"derived:\n  anchor: code\n  files:\n    spec: [\"{{dir}}/{{name}}.spec.md\"]\n    test: [\"{{dir}}/{{name}}_test.go\"]\n",
		"src/handlers/probes.spec.md": "<!-- @anchors\n  code: READY\n-->\n# Ready\n\nREADY-B01 — ready answers 200.\n",
		"src/handlers/probes.go":      "package handlers\n\nfunc Ready() int { return 200 }\n",
		"src/handlers/probes_test.go": "package handlers\n\nfunc TestReady(t *testing.T) {\n\tt.Run(\"READY-B01: ready answers 200\", func(t *testing.T) {})\n}\n",
		"src/handlers/other_test.go":  "package handlers\n\nfunc TestOther(t *testing.T) {}\n",
		"reports/junit.xml": `<?xml version="1.0"?>
<testsuites><testsuite name="github.com/acme/app/src/handlers">
  <testcase name="TestReady" classname="github.com/acme/app/src/handlers"/>
  <testcase name="TestReady/READY-B01:_ready_answers_200" classname="github.com/acme/app/src/handlers"/>
  <testcase name="TestNowhere" classname="github.com/acme/app/src/handlers"/>
  <testcase name="TestReady" classname="github.com/acme/app/src/missing"/>
</testsuite></testsuites>
`,
	} {
		writeProjectFile(t, root, p, c)
	}
	runCmd(t, newMapCmd(), "build", "--root", root)
	out := runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/junit.xml"))
	if !strings.Contains(out, "1 test file(s) matched") {
		t.Errorf("the case should reach probes_test.go by its class and name:\n%s", out)
	}
	if s := node(t, root, "src/handlers/probes_test.go").Signal; s == nil || s.Passed != 2 {
		t.Errorf("both TestReady cases of the handlers folder land on probes_test.go, got %+v", s)
	}
	if s := node(t, root, "src/handlers/other_test.go").Signal; s != nil && s.Passed+s.Failed > 0 {
		t.Errorf("no case of TestOther ran, and a name no file defines lands nowhere: %+v", s)
	}
}

func TestIngest_aTargetedFileWithNoMutantIsMeasured(t *testing.T) {
	t.Run("NGSTI-B20: A targeted file that gave no mutant is measured with nothing to mutate", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "reports/mutation.json", `{"schemaVersion":"1.0","thresholds":{"high":80,"low":60},"files":{}}`)
	MutationTargets = []string{"src/login.ts"}
	err := IngestArtifacts(root, "", "", "", filepath.Join(root, "reports/mutation.json"), "mutation", "", "", true)
	MutationTargets = nil
	if err != nil {
		t.Fatal(err)
	}
	n := node(t, root, "src/login.ts")
	if n.Signal == nil || n.Signal.MutationAtRev != n.Rev || n.Signal.MutantsKilled+n.Signal.MutantsSurvived != 0 {
		t.Errorf("the targeted file is measured at its revision with no mutant: %+v", n.Signal)
	}
}

// A flow's report ingested by hand, with no --layer, is the e2e suite's: the suite that
// declares the report says its layer (reported from a project: Maestro flows read as `unit`).
func TestIngest_layerOfTheDeclaringSuite(t *testing.T) {
	t.Run("NGSTI-B22: With no layer named, a report a suite declares takes the suite's layer", func(t *testing.T) {})
	root := fixtureProjectWith(t, "tests:\n  - layer: e2e\n    run: \"true\"\n    junit: reports/e2e.xml\n", fixtureSpec)
	writeProjectFile(t, root, "reports/e2e.xml", junitReport)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/e2e.xml"))
	sig := node(t, root, "src/login.test.ts").Signal
	if sig == nil || len(sig.ByLayer) != 1 || sig.ByLayer["e2e"].Passed == 0 && sig.ByLayer["e2e"].Failed == 0 {
		t.Errorf("the declared suite's layer, e2e: %+v", sig)
	}
	writeProjectFile(t, root, "reports/other.xml", junitReport)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/other.xml"))
	if sig := node(t, root, "src/login.test.ts").Signal; sig == nil || sig.ByLayer["unit"].Passed == 0 && sig.ByLayer["unit"].Failed == 0 {
		t.Errorf("a report no suite declares is read as unit: %+v", sig)
	}
}

func TestIngest_severalJUnitReports(t *testing.T) {
	t.Run("NGSTI-B23: Each of several JUnit reports is ingested as a suite of its own", func(t *testing.T) {})
	t.Run("NGSTI-E06: One suite name for several reports is refused", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "reports/a.xml", junitReport)
	writeProjectFile(t, root, "reports/b.xml", junitReport)
	out := runCmd(t, newIngestCmd(), "--root", root, "--partial",
		"--junit", filepath.Join(root, "reports/a.xml"), "--junit", filepath.Join(root, "reports/b.xml"))
	if strings.Count(out, "execution: 3 case(s)") != 2 {
		t.Errorf("both reports are ingested:\n%s", out)
	}
	spec := node(t, root, "src/login.spec.md").Signal
	if spec == nil || len(spec.ProvenBySuite) != 2 {
		t.Errorf("each report is its own suite: %+v", spec)
	}
	cmd := newIngestCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--root", root, "--suite", "x", "--junit", filepath.Join(root, "reports/a.xml"), "--junit", filepath.Join(root, "reports/b.xml")})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--suite names one suite") {
		t.Errorf("one --suite for several reports is refused: %v", err)
	}
}

// gitProject is the ingest fixture committed at a past time, its map built: the run of a late
// report measured that commit.
func gitProject(t *testing.T) (root, sha string) {
	t.Helper()
	root = fixtureProject(t)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_DATE=2026-10-01T10:00:00Z", "GIT_COMMITTER_DATE=2026-10-01T10:00:00Z",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "run")
	return root, git("rev-parse", "HEAD")
}

func TestIngest_lateReportStampedAsItsRunFound(t *testing.T) {
	t.Run("NGSTI-B32: A report of an earlier run is stamped as that run found the files", func(t *testing.T) {})
	root, sha := gitProject(t)
	writeProjectFile(t, root, "src/login.spec.md", strings.Replace(fixtureSpec, "the password is checked", "the password and the device are checked", 1))
	runCmd(t, newMapCmd(), "build", "--root", root)
	writeProjectFile(t, root, "reports/old.xml", junitReport)
	ingest := func() {
		t.Helper()
		runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/old.xml"), "--ran-at", sha)
	}
	ingest()
	spec := node(t, root, "src/login.spec.md")
	if spec.Signal == nil || spec.Signal.AtRev == spec.Rev {
		t.Errorf("the rule rewritten after the run stales the spec's proof: %+v", spec.Signal)
	}
	// The test file is newer than the run on disk, and the same as the run's commit has it.
	test := node(t, root, "src/login.test.ts")
	if test.Signal == nil || test.Signal.AtRev != test.Rev || test.Signal.RanAt == "" {
		t.Errorf("the test unchanged since the run keeps its proof: %+v", test.Signal)
	}
	writeProjectFile(t, root, "src/login.test.ts", "test('LOGIN-B01: checks the password twice', () => {})\n")
	runCmd(t, newMapCmd(), "build", "--root", root)
	ingest()
	if test := node(t, root, "src/login.test.ts"); test.Signal.AtRev == test.Rev {
		t.Errorf("the test changed after the run stales its proof: %+v", test.Signal)
	}
}

func TestIngest_mergedReportDatesEachSuite(t *testing.T) {
	t.Run("NGSTI-B27: A report merged from runs of different times dates each suite by its own run", func(t *testing.T) {})
	root, _ := gitProject(t)
	// A test written after the first run, committed, and run on its own later.
	writeProjectFile(t, root, "src/extra.test.ts", "test('extra', () => {})\n")
	cmd := exec.Command("git", "-C", root, "add", "-A")
	cmd.Env = shell.WithoutRepoEnv(os.Environ())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	cmd = exec.Command("git", "-C", root, "commit", "-q", "-m", "extra")
	cmd.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_DATE=2026-10-05T10:00:00Z", "GIT_COMMITTER_DATE=2026-10-05T10:00:00Z",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	runCmd(t, newMapCmd(), "build", "--root", root)
	writeProjectFile(t, root, "reports/merged.xml", `<?xml version="1.0"?>
<testsuites>
  <testsuite name="login" file="src/login.test.ts" timestamp="2026-10-02T10:00:00Z">
    <testcase name="LOGIN-B01: checks the password" file="src/login.test.ts"/>
  </testsuite>
  <testsuite name="extra" file="src/extra.test.ts" timestamp="2026-10-06T10:00:00Z">
    <testcase name="extra" file="src/extra.test.ts"/>
  </testsuite>
</testsuites>
`)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/merged.xml"))
	extra := node(t, root, "src/extra.test.ts")
	if extra.Signal == nil || extra.Signal.AtRev != extra.Rev || !strings.HasPrefix(extra.Signal.RanAt, "2026-10-06") {
		t.Errorf("the later suite's test is placed by its own run, and fresh: %+v", extra.Signal)
	}
	login := node(t, root, "src/login.test.ts")
	if login.Signal == nil || login.Signal.AtRev != login.Rev || !strings.HasPrefix(login.Signal.RanAt, "2026-10-02") {
		t.Errorf("the earlier suite's test keeps its own run: %+v", login.Signal)
	}
}

func TestIngest_lateReportThroughAnAlias(t *testing.T) {
	t.Run("NGSTI-B25: A code renamed since the run is read through an alias", func(t *testing.T) {})
	root, sha := gitProject(t)
	writeProjectFile(t, root, "src/login.spec.md", strings.ReplaceAll(fixtureSpec, "LOGIN", "LOGNA"))
	writeProjectFile(t, root, "src/login.test.ts", "test('LOGNA-B01: checks the password', () => {})\n")
	runCmd(t, newMapCmd(), "build", "--root", root)
	writeProjectFile(t, root, "reports/old.xml", junitReport)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", filepath.Join(root, "reports/old.xml"), "--ran-at", sha, "--alias", "LOGIN=LOGNA")
	spec := node(t, root, "src/login.spec.md")
	if spec.Signal == nil || strings.Join(spec.Signal.ProvenCodes, ",") != "LOGNA-B01" || spec.Signal.AtRev != spec.Rev {
		t.Errorf("proven under the new code, and fresh: %+v", spec.Signal)
	}
	test := node(t, root, "src/login.test.ts")
	if test.Signal == nil || test.Signal.AtRev != test.Rev || strings.Join(test.Signal.Remapped, ",") != "LOGIN=LOGNA" || !strings.HasPrefix(test.Signal.RanAt, "2026-10-01") {
		t.Errorf("the test's proof is fresh, and records the alias and the run: %+v", test.Signal)
	}
}

func TestIngest_lateRefusals(t *testing.T) {
	t.Run("NGSTI-E07: A late run that cannot be placed or read is refused", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "reports/r.xml", junitReport)
	report := filepath.Join(root, "reports/r.xml")
	for want, args := range map[string][]string{
		"is not OLD=NEW":              {"--alias", "LOGIN"},
		"renames LOGIN twice":         {"--alias", "LOGIN=LOGNA", "--alias", "LOGIN=LOGNB"},
		"neither a time nor a commit": {"--ran-at", "not-a-thing"},
	} {
		_, err := runCmdErr(newIngestCmd(), t, append([]string{"--root", root, "--junit", report}, args...)...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: want %q, got %v", args, want, err)
		}
	}
	ViaAnchorsTest = true
	t.Cleanup(func() { ViaAnchorsTest = false })
	if err := IngestArtifactsLate(root, "", report, "", "", "", "", "", false, LateRun{Aliases: []string{"LOGIN=LOGNA"}}); err == nil || !strings.Contains(err.Error(), "anchors test") {
		t.Errorf("an alias on the run just made is refused: %v", err)
	}
}

// A partial run's lcov speaks only for the files it handed its runner (reported from a
// project: jest's --findRelatedTests with --coverage reports every collected file, at 0% those
// the related tests never loaded).
func TestIngest_aPartialRunsCoverageSpeaksForItsTargets(t *testing.T) {
	t.Run("NGSTI-B26: A partial run's coverage is taken for the files of its impact path only, the others left as they were", func(t *testing.T) {
		root := fixtureProject(t)
		writeProjectFile(t, root, "src/other.ts", "export const other = () => 1\n")
		runCmd(t, newMapCmd(), "build", "--root", root)
		lcov := filepath.Join(root, "reports/lcov.info")
		writeProjectFile(t, root, "reports/lcov.info", "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\nSF:src/other.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\n")
		if err := IngestArtifacts(root, "", "", lcov, "", "unit", "", "", false); err != nil {
			t.Fatal(err)
		}
		writeProjectFile(t, root, "reports/lcov.info", "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,0\nLF:2\nLH:1\nend_of_record\nSF:src/other.ts\nDA:1,0\nDA:2,0\nLF:2\nLH:0\nend_of_record\n")
		CoverageTargets = []string{filepath.Join(root, "src/login.ts"), filepath.Join(root, "src/login.test.ts")}
		out := runCmd(t, newIngestCmd(), "--root", root, "--lcov", lcov, "--layer", "unit", "--partial")
		CoverageTargets = nil
		if s := node(t, root, "src/login.ts").Signal; s == nil || s.CoveredLines != 1 || s.TotalLines != 2 {
			t.Errorf("the target takes the partial run's coverage: %+v", s)
		}
		if s := node(t, root, "src/other.ts").Signal; s == nil || s.CoveredLines != 2 {
			t.Errorf("a file outside the impact path keeps its whole measurement: %+v", s)
		}
		if !strings.Contains(out, "1 file(s) outside the run's impact path left as they were") {
			t.Errorf("the run says what it left: %s", out)
		}
	})
}

// By hand, a partial run names no targets: its lcov is taken only for the files the tests it
// ran measured whole (reported from a project: a run of the impact tests reported every file
// of the package, at 0% those no test loaded, and a thousand findings came out of files the
// change never touched).
func TestIngest_aPartialLcovByHandSpeaksForWhatItsTestsMeasured(t *testing.T) {
	t.Run("NGSTI-B35: A partial lcov ingested by hand is taken only for the files its run's tests measured whole", func(t *testing.T) {})
	root := fixtureProject(t)
	writeProjectFile(t, root, "src/other.ts", "export const other = () => 1\n")
	runCmd(t, newMapCmd(), "build", "--root", root)
	// The test imports the code it proves: the edge a dialect's imports would draw.
	mapPath := filepath.Join(root, mapx.DefaultPath)
	g, err := mapx.Load(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	g.Edges = append(g.Edges, mapx.Edge{From: "src/login.test.ts", To: "src/login.ts", Type: mapx.EdgeDependsOn, Origin: mapx.OriginDeclared})
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	lcov := filepath.Join(root, "reports/lcov.info")
	writeProjectFile(t, root, "reports/lcov.info", "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\nSF:src/other.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\n")
	if err := IngestArtifacts(root, "", "", lcov, "", "unit", "", "", false); err != nil {
		t.Fatal(err)
	}
	writeProjectFile(t, root, "reports/lcov.info", "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,0\nLF:2\nLH:1\nend_of_record\nSF:src/other.ts\nDA:1,0\nDA:2,0\nLF:2\nLH:0\nend_of_record\n")
	junit := filepath.Join(root, "reports/junit.xml")
	writeProjectFile(t, root, "reports/junit.xml", `<testsuites><testsuite name="s"><testcase name="LOGIN-B01: checks the password" file="src/login.test.ts"/></testsuite></testsuites>`)
	out := runCmd(t, newIngestCmd(), "--root", root, "--junit", junit, "--lcov", lcov, "--layer", "unit", "--partial")
	if s := node(t, root, "src/login.ts").Signal; s == nil || s.CoveredLines != 1 {
		t.Errorf("a file whose every test ran takes the run's coverage: %+v", s)
	}
	if s := node(t, root, "src/other.ts").Signal; s == nil || s.CoveredLines != 2 {
		t.Errorf("a file no test of the run reaches keeps its measurement: %+v", s)
	}
	if !strings.Contains(out, "1 file(s) left as they were") || !strings.Contains(out, "(1 test file(s) ran)") {
		t.Errorf("the ingestion says what it left: %s", out)
	}
	out = runCmd(t, newIngestCmd(), "--root", root, "--lcov", lcov, "--layer", "unit", "--partial")
	if s := node(t, root, "src/login.ts").Signal; s == nil || s.CoveredLines != 1 {
		t.Errorf("unchanged: %+v", s)
	}
	if !strings.Contains(out, "2 file(s) left as they were") || !strings.Contains(out, "(0 test file(s) ran)") {
		t.Errorf("with no --junit no test is known to have run, and every file is left: %s", out)
	}

	// A visual test of another suite reaches the code too, and writes no lcov: it does not
	// keep the unit suite's run from measuring the code whole.
	writeProjectFile(t, root, "src/login.vr.test.ts", "test('LOGIN-B01: looks right', () => {})\n")
	runCmd(t, newMapCmd(), "build", "--root", root)
	g, err = mapx.Load(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	g.Edges = append(g.Edges,
		mapx.Edge{From: "src/login.test.ts", To: "src/login.ts", Type: mapx.EdgeDependsOn, Origin: mapx.OriginDeclared},
		mapx.Edge{From: "src/login.vr.test.ts", To: "src/login.ts", Type: mapx.EdgeDependsOn, Origin: mapx.OriginDeclared})
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	vr := filepath.Join(root, "reports/vr.xml")
	writeProjectFile(t, root, "reports/vr.xml", `<testsuites><testsuite name="s"><testcase name="LOGIN-B01: looks right" file="src/login.vr.test.ts" time="1"/></testsuite></testsuites>`)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", vr, "--suite", "reports/vr.xml", "--layer", "vr")
	writeProjectFile(t, root, "reports/lcov.info", "TN:\nSF:src/login.ts\nDA:1,0\nDA:2,0\nLF:2\nLH:0\nend_of_record\n")
	writeProjectFile(t, root, "reports/junit.xml", `<testsuites><testsuite name="s"><testcase name="LOGIN-B01: checks the password" file="src/login.test.ts" time="1"/></testsuite></testsuites>`)
	runCmd(t, newIngestCmd(), "--root", root, "--junit", junit, "--suite", "reports/junit.xml", "--lcov", lcov, "--layer", "unit", "--partial")
	if s := node(t, root, "src/login.ts").Signal; s == nil || s.CoverageBySuite["reports/junit.xml"].TotalLines != 2 {
		t.Errorf("a test only another suite runs does not count against the unit run: %+v", s)
	}
}

func TestIngest_aSuiteLcovByHandIsWholeOnlyWithTheWholeSuite(t *testing.T) {
	t.Run("NGSTI-B36: A suite's lcov ingested by hand is whole only when its JUnit ran the whole suite", func(t *testing.T) {})
	suite := "tests:\n  - layer: unit\n    run: \"true\"\n    junit: reports/junit.xml\n    lcov: reports/lcov.info\n    paths: [\"src/**\"]\n"
	root := fixtureProjectWith(t, suite, fixtureSpec)
	writeProjectFile(t, root, "src/other.ts", "export const other = () => 1\n")
	writeProjectFile(t, root, "src/other.test.ts", "test('other works', () => {})\n")
	runCmd(t, newMapCmd(), "build", "--root", root)
	mapPath := filepath.Join(root, mapx.DefaultPath)
	g, err := mapx.Load(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	g.Edges = append(g.Edges,
		mapx.Edge{From: "src/login.test.ts", To: "src/login.ts", Type: mapx.EdgeDependsOn, Origin: mapx.OriginDeclared},
		mapx.Edge{From: "src/other.test.ts", To: "src/other.ts", Type: mapx.EdgeDependsOn, Origin: mapx.OriginDeclared})
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	junit, lcov := filepath.Join(root, "reports/junit.xml"), filepath.Join(root, "reports/lcov.info")
	both := `<testsuites><testsuite name="s"><testcase name="LOGIN-B01: checks the password" file="src/login.test.ts" time="1"/><testcase name="other works" file="src/other.test.ts" time="1"/></testsuite></testsuites>`
	full := "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\nSF:src/other.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\n"
	writeProjectFile(t, root, "reports/junit.xml", both)
	writeProjectFile(t, root, "reports/lcov.info", full)
	if out := runCmd(t, newIngestCmd(), "--root", root, "--junit", junit, "--lcov", lcov); !strings.Contains(out, "ran every test of the suite") {
		t.Errorf("the JUnit of both tests is a whole run:\n%s", out)
	}
	// A jest of one test with --coverage: the file no test loaded at 0%.
	writeProjectFile(t, root, "reports/junit.xml", `<testsuites><testsuite name="s"><testcase name="LOGIN-B01: checks the password" file="src/login.test.ts" time="1"/></testsuite></testsuites>`)
	writeProjectFile(t, root, "reports/lcov.info", "TN:\nSF:src/login.ts\nDA:1,1\nDA:2,1\nLF:2\nLH:2\nend_of_record\nSF:src/other.ts\nDA:1,0\nDA:2,0\nLF:2\nLH:0\nend_of_record\n")
	out := runCmd(t, newIngestCmd(), "--root", root, "--junit", junit, "--lcov", lcov)
	if !strings.Contains(out, "taken as a partial run") {
		t.Errorf("the JUnit of one test is a partial run, and it says so:\n%s", out)
	}
	if s := node(t, root, "src/other.ts").Signal; s == nil || s.CoveredLines != 2 {
		t.Errorf("the file the other test holds keeps its measure: %+v", s)
	}
	if _, err := runCmdErr(newIngestCmd(), t, "--root", root, "--lcov", lcov); err == nil || !strings.Contains(err.Error(), "--junit") || !strings.Contains(err.Error(), "--partial") || !strings.Contains(err.Error(), "--whole") {
		t.Errorf("with no JUnit the suite's lcov is refused, naming the three ways: %v", err)
	}
	if _, err := runCmdErr(newIngestCmd(), t, "--root", root, "--lcov", lcov, "--partial", "--whole"); err == nil {
		t.Error("--partial and --whole together are refused")
	}
	runCmd(t, newIngestCmd(), "--root", root, "--lcov", lcov, "--whole")
	if s := node(t, root, "src/other.ts").Signal; s == nil || s.CoveredLines != 0 {
		t.Errorf("--whole takes it for the whole run: %+v", s)
	}
}

func TestReportTimeWithNoZone(t *testing.T) {
	t.Run("NGSTI-B28: A report timestamp with no zone is read as UTC or local time, whichever the report file's modification time allows, or as --report-zone says", func(t *testing.T) {})
	prev := time.Local
	defer func() { time.Local = prev }()
	z := func(t *testing.T, ts string) time.Time {
		t.Helper()
		v, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct {
		name, offset, ts, written, want string
	}{
		{"jest (UTC) at -03:00", "-03:00", "2026-12-04T15:00:00", "2026-12-04T12:01:00-03:00", "2026-12-04T15:00:00Z"},
		{"jest (UTC) at +01:00", "+01:00", "2026-12-04T10:00:00", "2026-12-04T11:01:00+01:00", "2026-12-04T10:00:00Z"},
		{"local time at -03:00", "-03:00", "2026-12-04T12:00:00", "2026-12-04T12:01:00-03:00", "2026-12-04T15:00:00Z"},
		{"local time at +01:00", "+01:00", "2026-12-04T11:00:00", "2026-12-04T11:01:00+01:00", "2026-12-04T10:00:00Z"},
		{"a zone of its own", "-03:00", "2026-12-04T15:00:00Z", "2026-12-04T23:00:00-03:00", "2026-12-04T15:00:00Z"},
	} {
		off := z(t, "2026-01-01T00:00:00"+c.offset)
		_, secs := off.Zone()
		time.Local = time.FixedZone("x", secs)
		got, ok := LateRun{written: z(t, c.written)}.reportTime(c.ts)
		if !ok || !got.Equal(z(t, c.want)) {
			t.Errorf("%s: %v, want %s", c.name, got.UTC(), c.want)
		}
	}
	time.Local = time.FixedZone("x", -3*3600)
	// A report copied long after its run says nothing by its file's time: --report-zone does.
	l := LateRun{Zone: "utc", written: z(t, "2026-12-05T09:00:00-03:00")}
	if got, _ := l.reportTime("2026-12-04T15:00:00"); !got.Equal(z(t, "2026-12-04T15:00:00Z")) {
		t.Errorf("--report-zone utc: %v", got.UTC())
	}
	l.Zone = "local"
	if got, _ := l.reportTime("2026-12-04T12:00:00"); !got.Equal(z(t, "2026-12-04T15:00:00Z")) {
		t.Errorf("--report-zone local: %v", got.UTC())
	}
	if err := (LateRun{Zone: "brt"}).checkZone(); err == nil {
		t.Error("a zone that is neither utc nor local is refused")
	}
}

func TestSrcFallback(t *testing.T) {
	t.Run("NGSTI-B29: A mutation path is cut at src/ only when it names no node", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "crates/a/src/lib.rs", Kind: mapx.KindCode},
		{ID: "crates/b/src/lib.rs", Kind: mapx.KindCode},
		{ID: "apps/web/src/b.ts", Kind: mapx.KindCode},
	}}
	in := map[string]int{"crates/a/src/lib.rs": 1, "crates/b/src/lib.rs": 2, "/home/ci/app/src/b.ts": 3, "src/b.ts": 4, "/x/src/b.ts": 5}
	out := srcFallback(g, in)
	if out["crates/a/src/lib.rs"] != 1 || out["crates/b/src/lib.rs"] != 2 {
		t.Errorf("each crate keeps its own path: %v", out)
	}
	if out["src/b.ts"] != 4 || out["/home/ci/app/src/b.ts"] != 3 || out["/x/src/b.ts"] != 5 {
		t.Errorf("a cut landing on a path already in the report is not made: %v", out)
	}
	delete(in, "src/b.ts")
	delete(in, "/x/src/b.ts")
	out = srcFallback(g, in)
	if out["src/b.ts"] != 3 || len(out) != 3 {
		t.Errorf("the absolute path naming no node is cut: %v", out)
	}
	if resolved := resolveByFile(g, mapx.KindCode, out, "/r", "/r/reports/mutation.json"); resolved["apps/web/src/b.ts"] != 3 {
		t.Errorf("the cut lands on the web node: %v", resolved)
	}
}

func TestBindCasesByName(t *testing.T) {
	t.Run("NGSTI-B30: A JUnit case is bound to its test by the name the lister gives", func(t *testing.T) {})
	tests := []testlist.Test{
		{File: "crates/a/src/lib.rs", Line: 3, Title: "ABCDX-B01: a envelope", Name: "tests::envelope"},
		{File: "crates/b/src/lib.rs", Line: 3, Title: "ABCDX-B02: b envelope", Name: "tests::envelope"},
		{File: "crates/b/src/lib.rs", Line: 9, Title: "ABCDX-B03: other", Name: "other"},
		{File: "crates/b/src/lib.rs", Line: 12, Title: "no name"},
	}
	rep := &testsig.ExecReport{Cases: []testsig.CaseResult{
		{Name: "tests::envelope", File: "crates/b/src/lib.rs"},
		{Name: "tests::envelope"},
		{Name: "b::tests::other"},
		{Name: "ABCDX-B09: already coded"},
		{Name: "unknown"},
	}}
	if n := bindCasesByName(rep, tests); n != 2 {
		t.Errorf("bound %d, want 2", n)
	}
	c := rep.Cases
	if c[0].Name != "ABCDX-B02: b envelope" {
		t.Errorf("the case naming its file takes that file's title: %+v", c[0])
	}
	if c[1].Name != "tests::envelope" || c[1].File != "" {
		t.Errorf("two tests of the name, no file: left as it came: %+v", c[1])
	}
	if c[2].Name != "ABCDX-B03: other" || c[2].File != "crates/b/src/lib.rs" {
		t.Errorf("a name by its last segment takes the title and the file: %+v", c[2])
	}
	if c[3].Name != "ABCDX-B09: already coded" || c[4].Name != "unknown" {
		t.Errorf("a coded case and an unknown one are left alone: %+v", c[3:])
	}
	if bindCasesByName(rep, []testlist.Test{{File: "x", Title: "t"}}) != 0 {
		t.Error("a lister with no names binds nothing")
	}
	if !sameFile("/ci/crates/a/src/lib.rs", "crates/a/src/lib.rs") || sameFile("crates/a/src/lib.rs", "crates/b/src/lib.rs") {
		t.Error("files are one when equal or one ends with the other")
	}
}

func TestIngest_citedRulesAndFeatureScenarios(t *testing.T) {
	t.Run("NGSTI-B33: A rule cited only in a sentence is not declared, and the features' scenarios reach the map", func(t *testing.T) {})
	root := t.TempDir()
	spec := "| Code | Rule |\n| --- | --- |\n| `RSOFR-B02` | kept |\n| `RSOFR-B03` | built from the offer; the old `RSOFR-B01` left with the banner |\n\nData state `RSOFR-DS-empty` is named in prose.\n"
	_ = os.WriteFile(filepath.Join(root, "r.spec.md"), []byte(spec), 0o644)
	codes := []string{"RSOFR-B01", "RSOFR-B02", "RSOFR-B03", "RSOFR-DS-empty"}
	got := withoutCitedRules(filepath.Join(root, "r.spec.md"), "RSOFR", codes, nil)
	if strings.Join(got, ",") != "RSOFR-B02,RSOFR-B03,RSOFR-DS-empty" {
		t.Errorf("the cited rule leaves, the declared rules and the data state stay: %v", got)
	}
	_ = os.WriteFile(filepath.Join(root, "bare.spec.md"), []byte("Mentions `RSOFR-B01` and nothing else.\n"), 0o644)
	if got := withoutCitedRules(filepath.Join(root, "bare.spec.md"), "RSOFR", []string{"RSOFR-B01"}, nil); len(got) != 1 {
		t.Errorf("a spec with no rule line keeps every code: %v", got)
	}
	_ = os.WriteFile(filepath.Join(root, "r.feature"), []byte("@RSOFR\nFeature: x\n\n  @RSOFR-B02 @unit-level\n  Scenario: a\n\n  @RSOFR-B03#02 @unit-level\n  Scenario: b\n"), 0o644)
	g := &mapx.Graph{Edges: []mapx.Edge{{From: "r.spec.md", To: "r.feature", Type: mapx.EdgeCoveredBy}, {From: "r.spec.md", To: "gone.feature", Type: mapx.EdgeCoveredBy}}}
	if sc := featureScenarios(g, root); strings.Join(sc["r.spec.md"], ",") != "RSOFR-B02,RSOFR-B03#02" {
		t.Errorf("the scenarios the features declare, a missing feature skipped: %v", sc)
	}
}

func TestIngest_aRuleAFeatureTagsIsDeclared(t *testing.T) {
	t.Run("NGSTI-B34: A rule a feature tags is declared whatever the form of its line", func(t *testing.T) {})
	root := t.TempDir()
	spec := "| Code | Rule |\n| --- | --- |\n| `CRETC-B05` | closes |\n\n- `CRETC-B06`: the form is hydrated when the card shown changes.\n- The old `CRETC-B01` left.\n"
	_ = os.WriteFile(filepath.Join(root, "c.spec.md"), []byte(spec), 0o644)
	got := withoutCitedRules(filepath.Join(root, "c.spec.md"), "CRETC", []string{"CRETC-B01", "CRETC-B05", "CRETC-B06"}, []string{"CRETC-B05", "CRETC-B06#02"})
	if strings.Join(got, ",") != "CRETC-B05,CRETC-B06" {
		t.Errorf("the list item a feature tags is declared, the sentence no feature tags is not: %v", got)
	}
}

func TestIngest_provesDoctrineLegs(t *testing.T) {
	t.Run("NGSTI-B37: A report proves a doctrine's flow legs and journey rows", func(t *testing.T) {
		root := fixtureProject(t)
		writeProjectFile(t, root, "product/goals.doctrine.md", "<!-- @anchors\n  code: GOALS\n-->\n# Goals\n\n## Rules\n\n| `GOALS-B01` | a rule |\n\n## Flow: edit\n\nEntry: Home\n\n| `GOALS-L01` | Home | taps | end: done | `GOALS-B01` |\n")
		writeProjectFile(t, root, "e2e/goals.test.ts", "test('GOALS-L01: edit a goal', () => {})\n")
		writeProjectFile(t, root, "anchors.yaml", strings.Replace(fixtureYAML, "layers:\n", "layers:\n  product: {pattern: \"product/*.doctrine.md\", kind: product}\n  e2e: {pattern: \"e2e/*.test.ts\", kind: test}\n", 1))
		runCmd(t, newMapCmd(), "build", "--root", root)
		writeProjectFile(t, root, "reports/e2e.xml", `<?xml version="1.0"?>
<testsuites><testsuite name="e2e" file="e2e/goals.test.ts">
<testcase name="GOALS-L01: edit a goal" file="e2e/goals.test.ts"/>
<testcase name="GOALS-B01: a rule" file="e2e/goals.test.ts"/>
</testsuite></testsuites>`)
		runCmd(t, newIngestCmd(), "--root", root, "--layer", "e2e", "--junit", filepath.Join(root, "reports/e2e.xml"))
		doc := node(t, root, "product/goals.doctrine.md")
		if doc.Kind != mapx.KindProduct {
			t.Fatalf("the doctrine is a product node: %+v", doc)
		}
		if doc.Signal == nil || strings.Join(doc.Signal.ProvenCodes, ",") != "GOALS-L01" {
			t.Errorf("the leg proven, the rule not: %+v", doc.Signal)
		}
	})
}
