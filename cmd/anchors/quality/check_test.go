// @anchors
//   code: CHTSA
//   ref: CGPCH

package quality

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/co2-lab/anchors/internal/journal"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/co2-lab/anchors/internal/progress"

	"github.com/co2-lab/anchors/internal/testkit"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/cistatus"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/disk"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/gitmeta"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/issue"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/queue"
	"github.com/co2-lab/anchors/internal/scan"
	"github.com/co2-lab/anchors/internal/shell"
)

// The check ends a blocking failure (and a queued judgment on `--changed`) with an exit
// code, which the process exits with. TestCheckChildProcess plays the check in a child copy
// of the test binary, exiting as main does; runCheckInChild starts it and reads the exit
// code and everything it printed.
func TestCheckChildProcess(t *testing.T) {
	args := os.Getenv("ANCHORS_CHECK_CHILD")
	if args == "" {
		t.Skip("only runs as the child of runCheckInChild")
	}
	cmd := newCheckCmd()
	cmd.SetArgs(strings.Split(args, "\x1f"))
	cmd.SilenceUsage = true
	if err := cmd.Execute(); err != nil {
		var ec common.ExitCode
		if errors.As(err, &ec) {
			os.Exit(ec.Code)
		}
		os.Stdout.WriteString("child error: " + err.Error() + "\n")
		os.Exit(2)
	}
	os.Exit(0)
}

func runCheckInChild(t *testing.T, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCheckChildProcess$")
	cmd.Env = append(os.Environ(), "ANCHORS_CHECK_CHILD="+strings.Join(args, "\x1f"))
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), string(out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0, string(out)
}

const blockingYAML = `version: 2
layers:
  code:
    kind: code
    pattern: "*.go"
gates:
  - name: must-pass
    on: [code]
    blocking: true
    run: "echo broken; exit 1"
`

func TestCheckBlockingFailureExitsOne(t *testing.T) {
	t.Run("CGPCH-B39: A blocking failure exits 1 with the mirror complete", func(t *testing.T) {})
	dir := qProject(t, blockingYAML, map[string]string{"a.go": "package a\n"},
		&mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}}})
	code, out := runCheckInChild(t, "--root", dir, "--all", "--no-record")
	if code != 1 {
		t.Fatalf("a blocking failure must exit 1, got %d:\n%s", code, out)
	}
	mirror, err := filepath.Glob(filepath.Join(dir, ".anchors", "check*.txt"))
	if err != nil || len(mirror) == 0 {
		t.Fatalf("no output mirror: %v %v", mirror, err)
	}
	if body := readQ(t, mirror[0]); !strings.Contains(body, "✗ blocked — 1 blocking finding(s) in 1 gate(s)") {
		t.Errorf("the mirror must hold the end of the report, the verdict included:\n%s", body)
	}
}

const judgmentYAML = `version: 2
layers:
  code:
    kind: code
    pattern: "*.go"
gates:
  - name: rule-kept
    on: [code]
    blocking: true
    measures: judgment
    guide: SPEC.md
    ask: "Does the code do what the rule says?"
`

func TestCheckQueuedJudgmentBarsOnlyTheChangedCheck(t *testing.T) {
	t.Run("CGPCH-B21: A pending judgment becomes one task in the local queue", func(t *testing.T) {})
	t.Run("CGPCH-B22: A queued judgment bars the incremental check only", func(t *testing.T) {})
	t.Run("CGPCH-B69: A judge task suggests the review stage, a verb the work command composes", func(t *testing.T) {})
	dir := qProject(t, judgmentYAML, map[string]string{"a.go": "package a\n"},
		&mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}}})
	code, out := runCheckInChild(t, "--root", dir, "--all")
	if code != 0 {
		t.Fatalf("a queued judgment must not bar --all, got %d:\n%s", code, out)
	}
	tasks, _ := queue.List(dir)
	if len(tasks) != 1 || tasks[0].ID != "judge-rule-kept-a" || tasks[0].Kind != "judgment" {
		t.Fatalf("one judge task per judged target, got %+v", tasks)
	}
	// whoever claims it with `anchors next` composes the prompt with `anchors work <verb>`:
	// a verb `work` refuses leaves the task with no route.
	if !queue.ValidWorkArtifact(tasks[0].SuggestedNext) || tasks[0].SuggestedNext != "review" {
		t.Fatalf("the judge task must suggest the review stage, a verb `anchors work` accepts; got %q", tasks[0].SuggestedNext)
	}
	if !strings.Contains(tasks[0].Reason, "anchors judge a.go --gate rule-kept") {
		t.Errorf("the reason must name the command that closes the task, with its gate: %q", tasks[0].Reason)
	}
	// the gate declares a guide and a question, and whoever judges needs both
	if !strings.Contains(tasks[0].Reason, "SPEC.md") || !strings.Contains(tasks[0].Reason, "Does the code do what the rule says?") {
		t.Errorf("the reason must carry the gate's guide and question: %q", tasks[0].Reason)
	}
	code, out = runCheckInChild(t, "--root", dir, "--changed", "a.go")
	if code != 1 || !strings.Contains(out, "awaiting judgment") {
		t.Errorf("a queued judgment must bar --changed with exit 1, got %d:\n%s", code, out)
	}
}

func TestCheckJudgmentBriefInGitHubModeEvenWithoutRecording(t *testing.T) {
	t.Run("CGPCH-B25: In github mode the brief is printed without recording and nothing is queued", func(t *testing.T) {})
	englishOutput(t)
	t.Setenv("GITHUB_ACTIONS", "")
	defer issue.UseFiles()
	dir := qProject(t, judgmentYAML+githubWorkflowYAML, map[string]string{"a.go": "package a\n"},
		&mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}}})
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"⚖  1 target(s) awaiting judgment, across 1 gate(s).",
		"   rule-kept — 1 target(s)\n      guide: SPEC.md\n      asks: Does the code do what the rule says?\n      a.go\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	// and it queues nothing in github mode, recording or not: the queue there is the board
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all"); err != nil {
		t.Fatal(err)
	}
	if tasks, _ := queue.List(dir); len(tasks) != 0 {
		t.Errorf("github mode must not queue judgment locally, got %+v", tasks)
	}
}

const githubWorkflowYAML = "workflow:\n  mode: github\n  repo: o/r\n  labels: [anchors]\n"

func TestCheckPrintsTheLocalBacklogOnTheFullLocalSweepOnly(t *testing.T) {
	t.Run("CGPCH-B36: The local backlog is printed on the full local sweep only", func(t *testing.T) {})
	englishOutput(t)
	t.Setenv("GITHUB_ACTIONS", "")
	defer issue.UseFiles()
	withIssue := func(yaml string) string {
		dir := qProject(t, checkYAML+yaml, checkFiles(), checkGraph())
		if _, _, err := issue.Open(dir, issue.Issue{Kind: issue.Violation, Gate: "g", Target: "a.go", Date: "2026-09-25"}); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	local := withIssue("")
	out, err := runQ(t, newCheckCmd(), "--root", local, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "still open locally") {
		t.Errorf("the full local sweep must print the backlog:\n%s", out)
	}
	out, err = runQ(t, newCheckCmd(), "--root", local, "--changed", "a.go", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "still open locally") {
		t.Errorf("an incremental check must not print the backlog:\n%s", out)
	}
	gh := withIssue(githubWorkflowYAML)
	out, err = runQ(t, newCheckCmd(), "--root", gh, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "still open locally") {
		t.Errorf("in github mode the backlog is the board, not printed here:\n%s", out)
	}
}

func TestCheckGovernanceTipsOnTheFullSweepOnly(t *testing.T) {
	t.Run("CGPCH-B37: Governance tips appear on the full sweep only", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "ℹ Governance Tip") || !strings.Contains(out, "anchors doctor") {
		t.Errorf("the full sweep must print the governance tips:\n%s", out)
	}
	out, err = runQ(t, newCheckCmd(), "--root", dir, "--changed", "a.go", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Governance Tip") {
		t.Errorf("an incremental check must not print governance tips:\n%s", out)
	}
}

func TestRecordCheck_passResolvesAndPendingOpensDecisionOrDebt(t *testing.T) {
	t.Run("CGPCH-B19: Passes resolve, decisions and debts open in their folders", func(t *testing.T) {})
	t.Run("CGPCH-B77: The record summary counts what the record did", func(t *testing.T) {})
	englishOutput(t)
	issue.UseFiles()
	root := t.TempDir()
	mapPath := filepath.Join(root, mapx.DefaultPath)
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.ts", Kind: mapx.KindCode, Rev: "r1"}, {ID: "b.spec.md", Kind: mapx.KindSpec, Rev: "s1"}}}
	old := issue.Issue{Kind: issue.Violation, Gate: "header-conforms", Target: "a.ts", Date: "2026-09-11"}
	if _, _, err := issue.Open(root, old); err != nil {
		t.Fatal(err)
	}
	p := gate.Profile{Results: []gate.Result{
		{Gate: "header-conforms", Target: "a.ts", Verdict: gate.Pass},
		{Gate: "open-questions-resolved", Target: "b.spec.md", Verdict: gate.Diverge, Decisão: true, Detail: "who decides?"},
		{Gate: "debt-declared", Target: "a.ts", Verdict: gate.Diverge, Divida: true, Prazo: "next sprint", Detail: "debt"},
		{Gate: "undetermined", Target: "a.ts", Verdict: gate.Pending, Detail: "nothing to say"},
	}}
	out := captureStdout(t, func() {
		if err := recordCheck(root, mapPath, g, p, true, false); err != nil {
			t.Fatal(err)
		}
	})
	if st, _ := issue.Exists(root, old.Key()); st != issue.Done {
		t.Errorf("a pass must resolve the open issue of the same gate and target, it is %s", st)
	}
	dec := issue.Issue{Kind: issue.Decision, Gate: "open-questions-resolved", Target: "b.spec.md"}
	if st, _ := issue.Exists(root, dec.Key()); st != issue.Todo {
		t.Errorf("an open decision must open in todo, it is %q", st)
	}
	if l, _ := issue.ListByOwner(root, issue.Todo, issue.DonoUsuário); len(l) != 1 {
		t.Errorf("the decision is the user's, got %v", l)
	}
	debt := issue.Issue{Kind: issue.Violation, Gate: "debt-declared", Target: "a.ts"}
	if st, _ := issue.Exists(root, debt.Key()); st != issue.Future {
		t.Errorf("an assumed debt must open in future/, it is %q", st)
	}
	undetermined := issue.Issue{Kind: issue.Violation, Gate: "undetermined", Target: "a.ts"}
	if st, _ := issue.Exists(root, undetermined.Key()); st != "" {
		t.Errorf("a plain pending opens no issue, found it in %q", st)
	}
	if !strings.Contains(out, "; 1 new issue(s), 1 resolved") || !strings.Contains(out, "1 assumed debt(s) recorded") {
		t.Errorf("the record summary must count what it did:\n%s", out)
	}

	// the decision closes by its own kind when the gate passes again
	pass := gate.Profile{Results: []gate.Result{{Gate: "open-questions-resolved", Target: "b.spec.md", Verdict: gate.Pass}}}
	out = captureStdout(t, func() {
		if err := recordCheck(root, mapPath, g, pass, true, false); err != nil {
			t.Fatal(err)
		}
	})
	if st, _ := issue.Exists(root, dec.Key()); st != issue.Done {
		t.Errorf("a pass of open-questions-resolved must resolve the decision, it is %q", st)
	}
	// the closed decision is counted as resolved, and no debt line appears without a debt
	if !strings.Contains(out, "; 0 new issue(s), 1 resolved") || strings.Contains(out, "assumed debt") {
		t.Errorf("the summary must count the resolved decision and nothing else:\n%s", out)
	}
}

func TestSelectNodesBatchesAndRefusals(t *testing.T) {
	t.Run("CGPCH-B06: An ungoverned file does not taint a batch", func(t *testing.T) {})
	t.Run("CGPCH-E05: The check with no scope is refused", func(t *testing.T) {})
	dir := t.TempDir()
	for _, f := range []string{"src/hooks/a.ts", "package.json", "yarn.lock"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "src/hooks/a.ts", Kind: mapx.KindCode}}}
	cfg := governanceConfig()

	if _, _, err := selectNodes(g, cfg, false, nil, dir); err == nil || !strings.Contains(err.Error(), "provide --changed") {
		t.Errorf("neither --changed nor --all must be refused, got %v", err)
	}
	nodes, scope, err := selectNodes(g, cfg, false, []string{"src/hooks/a.ts", "package.json"}, dir)
	if err != nil || len(nodes) != 1 || scope != "--changed (2 files)" {
		t.Errorf("an ungoverned file does not taint the batch: nodes=%v scope=%q err=%v", nodes, scope, err)
	}
	_, _, err = selectNodes(g, cfg, false, []string{"package.json", "yarn.lock"}, dir)
	var ng errNotGoverned
	if !errors.As(err, &ng) || !strings.Contains(err.Error(), "package.json (and 1 more)") {
		t.Errorf("an all-ungoverned batch names one file and counts the rest, got %v", err)
	}
	// a lone ungoverned file has no others to count
	_, _, err = selectNodes(g, cfg, false, []string{"package.json"}, dir)
	if !errors.As(err, &ng) || ng.target != "package.json" {
		t.Errorf("a lone ungoverned file is named alone, got %v", err)
	}
}

func TestCheckReadsTheWaiverFromTheEnvironment(t *testing.T) {
	t.Run("CGPCH-B13: A waiver in the environment drops the gate and says why", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	t.Setenv("ANCHORS_SKIP_RULES", "code-flagged=the linter is broken upstream")
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "○ waived: code-flagged — the linter is broken upstream") || !strings.Contains(out, "3 nodes, 3 gates") {
		t.Errorf("the environment waiver must drop the gate and say why:\n%s", out)
	}
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	return testkit.CaptureStderr(t, fn)
}

func TestCheckWarnsAboutRevStaleMapNodesOnChangedOnly(t *testing.T) {
	t.Run("CGPCH-B32: Nodes edited after the map build are warned about on the incremental check", func(t *testing.T) {})
	t.Run("CGPCH-X01: The stale-map warning does not bar the check", func(t *testing.T) {})
	englishOutput(t)
	g := checkGraph()
	g.Nodes[0].Rev = "a-revision-from-before-the-edit"
	dir := qProject(t, checkYAML, checkFiles(), g)
	var runErr error
	errOut := captureStderr(t, func() {
		_, runErr = runQ(t, newCheckCmd(), "--root", dir, "--changed", "a.go", "--no-record")
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(errOut, "the map is OLDER than") || !strings.Contains(errOut, "a.go") {
		t.Errorf("a node whose content moved since the map build must be warned about:\n%s", errOut)
	}
	errOut = captureStderr(t, func() {
		_, runErr = runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	if strings.Contains(errOut, "the map is OLDER than") {
		t.Errorf("the full sweep does not warn about rev-stale nodes:\n%s", errOut)
	}

	// a map built after the last edit has nothing to warn about, even on --changed
	fresh := qProject(t, checkYAML, checkFiles(), nil)
	cfg, err := config.Load(filepath.Join(fresh, config.DefaultFile))
	if err != nil {
		t.Fatal(err)
	}
	files, err := scan.Walk(fresh, cfg)
	if err != nil {
		t.Fatal(err)
	}
	rev := map[string]string{}
	for _, f := range files {
		rev[f.Path] = f.Rev
	}
	built := checkGraph()
	for i := range built.Nodes {
		built.Nodes[i].Rev = rev[built.Nodes[i].ID]
	}
	if err := mapx.Save(built, filepath.Join(fresh, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	errOut = captureStderr(t, func() {
		_, runErr = runQ(t, newCheckCmd(), "--root", fresh, "--changed", "a.go", "--no-record")
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	if strings.Contains(errOut, "the map is OLDER than") {
		t.Errorf("a map built after the last edit must not be warned about:\n%s", errOut)
	}
}

func TestPrintProfileFooterSaysWhatIsStillOpen(t *testing.T) {
	t.Run("CGPCH-B58: The verdict line says what is still open", func(t *testing.T) {})
	englishOutput(t)
	footer := func(p gate.Profile) string {
		return captureStdout(t, func() { printProfile(p, false, false, false, false) })
	}
	info := gate.Result{Gate: "g", Target: "a", Verdict: gate.Fail}
	cases := []struct {
		name string
		p    gate.Profile
		want string
	}{
		{"informative failure", gate.Profile{Passed: true, Results: []gate.Result{info}, Failures: []gate.Result{info}}, "INFORMATIVE finding(s) open"},
		{"divergence", gate.Profile{Passed: true, Results: []gate.Result{{Gate: "g", Target: "a", Verdict: gate.Diverge, Detail: "x"}}}, "1 DIVERGENCE(S) open"},
		{"not confronted", gate.Profile{Passed: true, Results: []gate.Result{{Gate: "g", Target: "a", Verdict: gate.Skip}}}, "1 confrontation(s) DID NOT HAPPEN"},
		{"clean", gate.Profile{Passed: true, Results: []gate.Result{{Gate: "g", Target: "a", Verdict: gate.Pass}}}, "all gates passed, no open findings"},
		{"blocked", gate.Profile{Blocked: []gate.Result{{Gate: "g"}}, Results: []gate.Result{info}, Failures: []gate.Result{info}}, "✗ blocked — 1 blocking finding(s) in 1 gate(s): g 1 (+1 informative finding(s))"},
	}
	for _, c := range cases {
		if out := footer(c.p); !strings.Contains(out, c.want) {
			t.Errorf("%s: the footer must say %q:\n%s", c.name, c.want, out)
		}
	}

	// the pending items ride along with the informative findings only when there are any
	drift := gate.Result{Gate: "g", Target: "b", Verdict: gate.Diverge, Detail: "x"}
	withDrift := footer(gate.Profile{Passed: true, Results: []gate.Result{info, drift}, Failures: []gate.Result{info}})
	if !strings.Contains(withDrift, "(+1 divergence(s)") {
		t.Errorf("informative findings with a pending item must count it:\n%s", withDrift)
	}
	if out := footer(gate.Profile{Passed: true, Results: []gate.Result{info}, Failures: []gate.Result{info}}); strings.Contains(out, "divergence(s) —") {
		t.Errorf("informative findings with no pending item must not mention pending items:\n%s", out)
	}
	// a failed check with no informative finding says only the blocking count
	block := gate.Result{Gate: "g", Target: "a", Verdict: gate.Fail, Blocking: true}
	if out := footer(gate.Profile{Blocked: []gate.Result{block}, Results: []gate.Result{block}, Failures: []gate.Result{block}}); !strings.Contains(out, "✗ blocked — 1 blocking finding(s) in 1 gate(s): g 1\n") {
		t.Errorf("a failed check with no informative finding must not add a count of them:\n%s", out)
	}
}

func TestSkipReasonsShownOnASmallScan(t *testing.T) {
	t.Run("CGPCH-B51: A small scan lists the reason of each skip", func(t *testing.T) {})
	englishOutput(t)
	p := profileOf(gate.GateSummary{Gate: "g", Pass: 1, Skip: 1})
	p.Results = []gate.Result{{Gate: "g", Verdict: gate.Skip, Detail: "not a screen", Target: "n.ts"}}
	out := captureStdout(t, func() { printProfile(p, false, false, false, false) })
	if !strings.Contains(out, "~ 1 indeterminate — not a failure") || !strings.Contains(out, "  ~ g @ n.ts\n      not a screen\n") {
		t.Errorf("a small scan lists the reason of each ~:\n%s", out)
	}

	// forty results is still "at most forty"
	for len(p.Results) < maxResultsForSkipDetail {
		p.Results = append(p.Results, gate.Result{Gate: "g", Verdict: gate.Pass, Target: "p.ts"})
	}
	out = captureStdout(t, func() { printProfile(p, false, false, false, false) })
	if !strings.Contains(out, "  ~ g @ n.ts\n      not a screen\n") {
		t.Errorf("a scan of exactly forty results lists the reasons:\n%s", out)
	}

	// no skip with a reason, nothing to list
	clean := profileOf(gate.GateSummary{Gate: "g", Pass: 1})
	clean.Results = []gate.Result{{Gate: "g", Verdict: gate.Pass, Target: "n.ts"}}
	if out := captureStdout(t, func() { printProfile(clean, false, false, false, false) }); strings.Contains(out, "indeterminate — not a failure") {
		t.Errorf("with no reason to list, no indeterminate block:\n%s", out)
	}
}

// ── the command end to end ──────────────────────────────────────────────────────────

// Gates are informative on purpose: a blocking fail ends `check` in os.Exit(1), which an
// in-process test cannot survive. The verdicts are still reported and recorded.
const checkYAML = `version: 2
layers:
  code:
    kind: code
    pattern: "*.go"
  spec:
    kind: spec
    pattern: "*.spec.md"
gates:
  - name: code-ok
    on: [code]
    run: "true"
  - name: code-flagged
    on: [code]
    run: "echo flagged by the tool; exit 1"
  - name: spec-only
    on: [spec]
    when: [pre-push]
    run: "true"
  - name: never-applies
    on: [feature]
    run: "true"
`

func checkGraph() *mapx.Graph {
	return &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "a.go", Kind: mapx.KindCode, Rev: "r1"},
			{ID: "b.go", Kind: mapx.KindCode, Rev: "r2"},
			{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "s1"},
		},
		Edges: []mapx.Edge{{From: "a.spec.md", To: "a.go", Type: mapx.EdgeSpecifies}},
	}
}

func checkFiles() map[string]string {
	return map[string]string{"a.go": "package a\n", "b.go": "package a\n", "a.spec.md": "# A\n"}
}

func TestCheckAllReportsWithoutRecording(t *testing.T) {
	t.Run("CGPCH-B01: The full sweep confronts every node of the map", func(t *testing.T) {})
	t.Run("CGPCH-B17: The no-record mode leaves the map untouched", func(t *testing.T) {})
	t.Run("CGPCH-B35: A declared gate with nothing to measure is named", func(t *testing.T) {})
	t.Run("CGPCH-B38: The report is mirrored to a file", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	before := readQ(t, filepath.Join(dir, mapx.DefaultPath))

	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--full")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"check --all — 3 nodes, 4 gates",
		"code-ok",
		"code-flagged",
		// a declared gate that no node reached is named, not silently dropped
		"    never-applies  on: [feature]\n",
		"output mirrored to .anchors/",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if after := readQ(t, filepath.Join(dir, mapx.DefaultPath)); after != before {
		t.Errorf("--no-record must not stamp the map")
	}
}

// The incremental check confronts the impact path of the change and stamps the edges it
// confronted.
func TestCheckChangedStampsTheImpactPath(t *testing.T) {
	t.Run("CGPCH-B02: The incremental check confronts only the impact path of the change", func(t *testing.T) {})
	t.Run("CGPCH-B16: The confronted edges are stamped at the current revisions", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())

	out, err := runQ(t, newCheckCmd(), "--root", dir, "--changed", filepath.Join(dir, "a.spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "2 nodes, 4 gates") {
		t.Errorf("the impact path of the spec is the spec and its code:\n%s", out)
	}
	if strings.Contains(out, "b.go") {
		t.Errorf("a node off the impact path is not confronted:\n%s", out)
	}
	g, err := mapx.Load(filepath.Join(dir, mapx.DefaultPath))
	if err != nil {
		t.Fatal(err)
	}
	if st := g.Edges[0].Stamp; st == nil || st.ValidatedFromRev != "s1" || st.ValidatedToRev != "r1" {
		t.Errorf("the confronted edge must be stamped at the current revs, got %+v", st)
	}
}

func TestCheckFiltersAndRefusals(t *testing.T) {
	t.Run("CGPCH-B07: Phase and category select the gates charged", func(t *testing.T) {})
	t.Run("CGPCH-B14: The deterministic mode drops the judgment gates", func(t *testing.T) {})
	t.Run("CGPCH-E01: The check without configuration fails", func(t *testing.T) {})
	t.Run("CGPCH-E02: A project with no gate has no pipeline", func(t *testing.T) {})
	t.Run("CGPCH-E03: The check without a map points at the map build", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())

	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--category", "nothing-declares-this")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `no gate to run for this slice (phase="" category="nothing-declares-this")`) {
		t.Errorf("an empty slice says so and runs nothing:\n%s", out)
	}

	// a gate declared for pre-push is not charged at pre-commit
	out, err = runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--phase", "pre-commit")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "spec-only") || !strings.Contains(out, "3 gates") {
		t.Errorf("the pre-push gate must be out of a pre-commit run:\n%s", out)
	}

	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--skip-rule", "code-ok"); err == nil || !strings.Contains(err.Error(), "invalid --skip-rule") {
		t.Errorf("a waiver without a reason must be refused; got %v", err)
	}

	judgeOnly := qProject(t, "version: 2\nlayers: {}\ngates:\n  - name: j\n    on: [code]\n    measures: judgment\n", checkFiles(), checkGraph())
	out, err = runQ(t, newCheckCmd(), "--root", judgeOnly, "--all", "--deterministic")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "no deterministic gate to run") {
		t.Errorf("--deterministic with only judgment gates runs nothing:\n%s", out)
	}

	noGates := qProject(t, "version: 2\nlayers: {}\n", checkFiles(), checkGraph())
	if _, err := runQ(t, newCheckCmd(), "--root", noGates, "--all"); err == nil || !strings.Contains(err.Error(), "no gate declared") {
		t.Errorf("a project without gates has no pipeline; got %v", err)
	}
	noMap := qProject(t, checkYAML, checkFiles(), nil)
	if _, err := runQ(t, newCheckCmd(), "--root", noMap, "--all"); err == nil || !strings.Contains(err.Error(), "anchors map build") {
		t.Errorf("no map; got %v", err)
	}
	if _, err := runQ(t, newCheckCmd(), "--root", t.TempDir(), "--all"); err == nil || !strings.Contains(err.Error(), "load config") {
		t.Errorf("no config; got %v", err)
	}
}

// The commit message waives a rule when it carries the reason, and is refused without it.
func TestCheckReadsTheWaiverFromTheCommitMessage(t *testing.T) {
	t.Run("CGPCH-B12: A commit message marker with a reason waives a gate", func(t *testing.T) {})
	t.Run("CGPCH-E04: A waiver without a reason is refused", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	msg := filepath.Join(dir, "MSG")
	write := func(body string) {
		if err := os.WriteFile(msg, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("feat: x\n\n[skip-code-flagged: the linter is broken upstream]\n")
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--commit-msg", msg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "flagged by the tool") || !strings.Contains(out, "3 nodes, 3 gates") {
		t.Errorf("the waived gate must not run:\n%s", out)
	}

	write("feat: x\n\n[skip-code-flagged: ]\n")
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--commit-msg", msg); err == nil || !strings.Contains(err.Error(), "invalid --skip-rule") {
		t.Errorf("a marker without a reason must be refused; got %v", err)
	}
}

func TestNormalizeChanged(t *testing.T) {
	t.Run("CGPCH-B04: Changed paths are normalised to the map's form", func(t *testing.T) {})
	root := t.TempDir() // a real absolute path on every system (`/repo` has no drive on Windows)
	got := normalizeChanged([]string{filepath.Join(root, "src", "a.go"), "./b.go", "c/../d.go"}, root)
	if strings.Join(got, ",") != "src/a.go,b.go,d.go" {
		t.Errorf("normalizeChanged = %v", got)
	}
}

// ── scope: which nodes the check confronts ─────────────────────────────────────────

func governanceConfig() *config.Config {
	return &config.Config{Layers: map[string]config.Layer{
		"hook":    {Pattern: "src/hooks/**/*.ts", Kind: "code"},
		"spec":    {Pattern: "**/*.spec.md", Kind: "spec"},
		"feature": {Pattern: "**/*.feature", Kind: "feature"},
		"test":    {Pattern: "**/*.test.ts", Kind: "test"},
		"doc":     {Pattern: "**/*.md", Kind: "doc"},
	}}
}

// The HOLE this test locks: `selectNodes` answered the SAME thing for two opposite
// situations — "a new governed file, still outside the map" and "a file Anchors does not
// govern at all" — and the pre-commit, unable to tell them apart, treated both as benign.
// The result was the worst case: a NEW hook/screen/service committed clean with no spec,
// no feature and no test, because outside the map no gate confronts it.
func TestSelectNodesTellsGovernedFromUngoverned(t *testing.T) {
	t.Run("CGPCH-B05: Files the project does not govern are recognised as not governed", func(t *testing.T) {})
	t.Run("CGPCH-E06: A governed file outside the map bars the check", func(t *testing.T) {})
	t.Run("CGPCH-E07: A path on neither disk nor map is an error", func(t *testing.T) {})
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "hooks"), 0o755)

	governed := "src/hooks/useNew.ts"
	ungoverned := "package.json"
	os.WriteFile(filepath.Join(dir, governed), []byte("export const x = 1\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ungoverned), []byte("{}\n"), 0o644)

	// An EMPTY map: the real condition right after creating a file, before `map build`.
	g := &mapx.Graph{}
	cfg := governanceConfig()

	t.Run("a governed file outside the map is an OFFENCE (it bars)", func(t *testing.T) {
		_, _, err := selectNodes(g, cfg, false, []string{governed}, dir)
		if err == nil {
			t.Fatal("passed with no error — a governed file outside the map must bar the commit")
		}
		var nr errNotGoverned
		if errors.As(err, &nr) {
			t.Fatalf("classified as UNGOVERNED (it would exit %d and the hook would continue): %v", common.ExitNotGoverned, err)
		}
		if !strings.Contains(err.Error(), "GOVERNED") {
			t.Fatalf("the message does not say the file is governed: %v", err)
		}
	})

	t.Run("an ungoverned file exits with its own code (benign)", func(t *testing.T) {
		_, _, err := selectNodes(g, cfg, false, []string{ungoverned}, dir)
		if err == nil {
			t.Fatal("expected the ungoverned signal, got nil")
		}
		var nr errNotGoverned
		if !errors.As(err, &nr) {
			t.Fatalf("it did not signal ungoverned — the hook would bar package.json: %v", err)
		}
	})

	t.Run("a missing path is not ungoverned", func(t *testing.T) {
		// A typo in the path cannot become "benign" and vanish: it would exit 3 and the
		// pre-commit would continue, silencing the mistake.
		_, _, err := selectNodes(g, cfg, false, []string{"src/hooks/doesNotExist.ts"}, dir)
		if err == nil {
			t.Fatal("expected an error for a missing path")
		}
		var nr errNotGoverned
		if errors.As(err, &nr) {
			t.Fatalf("a missing path was classified as ungoverned: %v", err)
		}
	})

	t.Run("the Anchors record (issues/) is not governed", func(t *testing.T) {
		// `issues/` matches the `doc` layer (`**/*.md`) but the scanner NEVER indexes it:
		// it is Anchors' own OUTPUT. Without consulting the ignore, the path became
		// "governed outside the map" — and `map build` never added it, so the commit was
		// barred forever. Measured when committing the issues `check` had resolved.
		os.MkdirAll(filepath.Join(dir, "issues", "done"), 0o755)
		iss := "issues/done/2026-08-15--violation--x.md"
		os.WriteFile(filepath.Join(dir, iss), []byte("# issue\n"), 0o644)
		_, _, err := selectNodes(g, cfg, false, []string{iss}, dir)
		var nr errNotGoverned
		if !errors.As(err, &nr) {
			t.Fatalf("issues/ should be ungoverned (exit %d), got: %v", common.ExitNotGoverned, err)
		}
	})
}

// The `-progress.md` is the same deadlock `issues/`/`changes/` already solved, through
// another door: it matches the `plan` layer (`plans/*.md`) and the scanner NEVER indexes
// it — on purpose, because a file that exists to CHANGE cannot be confronted by gates that
// charge a justification for change.
//
// Without the exclusion the result was the worst case: the file said "governed", absent
// from the map, and `map build` never adding it — the commit barred forever by the very
// mechanism that separated decision from state.
//
// Measured in the reference app when committing the 17 progress files `anchors new progress` had
// just created.
func TestSelectNodes_progressIsNotGoverned(t *testing.T) {
	t.Run("CGPCH-B67: A plan's progress companion is not governed", func(t *testing.T) {})
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "plans"), 0o755)

	plan := "plans/0002-platform.md"
	progress := "plans/0002-platform-progress.md"
	os.WriteFile(filepath.Join(dir, plan), []byte("# Plan\n"), 0o644)
	os.WriteFile(filepath.Join(dir, progress), []byte("# Progress\n\n- [x] done\n"), 0o644)

	cfg := governanceConfig()
	cfg.Layers["plan"] = config.Layer{Pattern: "plans/*.md", Kind: "plan"}
	g := &mapx.Graph{} // an empty map: the real condition right after creating the file

	_, _, err := selectNodes(g, cfg, false, []string{progress}, dir)
	if err == nil {
		t.Fatal("passed with no error — errNotGoverned was expected, not silence")
	}
	var nr errNotGoverned
	if !errors.As(err, &nr) {
		t.Fatalf("the progress file was treated as GOVERNED and the commit would be barred "+
			"forever (`map build` never adds it): %v", err)
	}

	// and the PLAN stays governed: the exclusion is the companion's, not the layer's.
	_, _, err = selectNodes(g, cfg, false, []string{plan}, dir)
	if err == nil {
		t.Fatal("the plan outside the map should bar")
	}
	if errors.As(err, &nr) {
		t.Fatal("the plan was classified as ungoverned — the exclusion leaked into the layer")
	}
}

// `check --changed <module>` brings in the tests whose `@contract` stamps point at the
// module: the pre-commit of whoever changes a function then runs `mock-stamped` on the
// doubles of that function, and a stale double blocks the change that made it stale.
func TestImpactOfBringsTheTestsThatStampTheChangedFile(t *testing.T) {
	t.Run("CGPCH-B03: The tests that stamp a changed module enter its impact path", func(t *testing.T) {})
	root := t.TempDir()
	files := map[string]string{
		"src/hooks/balance.ts":       "export function useBalance(id) {\n  return id\n}\n",
		"src/screens/Home.test.tsx":  "// @contract: src/hooks/balance.ts | export function useBalance(id) { | 3 | deadbeef\njest.mock('@/src/hooks/balance')\n",
		"src/screens/Other.test.tsx": "it('x', () => {})\n",
	}
	g := &mapx.Graph{}
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		kind := mapx.KindCode
		if filepath.Ext(filepath.Base(name)) == ".tsx" {
			kind = mapx.KindTest
		}
		g.Nodes = append(g.Nodes, mapx.Node{ID: name, Kind: kind})
	}

	ids, err := impactOf(g, &config.Config{}, filepath.Join(root, "src/hooks/balance.ts"), root, newSelection(g, root))
	if err != nil {
		t.Fatal(err)
	}
	has := map[string]bool{}
	for _, id := range ids {
		has[id] = true
	}
	if !has["src/screens/Home.test.tsx"] {
		t.Errorf("the test stamping the changed module is not in its impact: %v", ids)
	}
	if has["src/screens/Other.test.tsx"] {
		t.Errorf("a test with no stamp on the module entered its impact: %v", ids)
	}

	t.Run("CGPCH-B116: The scope of many changed files shares one selection", func(t *testing.T) {
		changed := []string{filepath.Join(root, "src/hooks/balance.ts"), filepath.Join(root, "src/screens/Other.test.tsx")}
		nodes, scope, err := selectNodes(g, &config.Config{}, false, changed, root)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, n := range nodes {
			got[n.ID] = true
		}
		alone := map[string]bool{}
		for _, c := range changed {
			ids, err := impactOf(g, &config.Config{}, c, root, newSelection(g, root))
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range ids {
				alone[id] = true
			}
		}
		if !got["src/screens/Home.test.tsx"] || len(got) != len(alone) {
			t.Errorf("the shared selection picked %v; each file alone %v", got, alone)
		}
		if scope != "--changed (2 files)" {
			t.Errorf("scope %q", scope)
		}
	})
}

// ── gate selection ──────────────────────────────────────────────────────────────────

func names(gs []config.Gate) []string {
	out := make([]string, 0, len(gs))
	for _, g := range gs {
		out = append(out, g.Name)
	}
	return out
}

// `skip_on` is an EXCLUSION list: a gate that declares nothing runs in both perspectives.
// Were it an inclusion list, every gate written before this field existed would stop
// running — silence can never switch verification off.
func TestFilterGatesSkipOnIsPermissiveByDefault(t *testing.T) {
	t.Run("CGPCH-B08: A gate without skip_on runs in both perspectives", func(t *testing.T) {})
	gates := []config.Gate{{Name: "undeclared"}}

	for _, p := range []string{config.PerspectiveChange, config.PerspectiveAll} {
		got := filterGates(gates, "", "", false, p, gate.Waiver{})
		if len(got) != 1 {
			t.Errorf("perspective %q: a gate without `skip_on` must run, got %v", p, names(got))
		}
	}
}

// The use case that motivated the field: a gate that only answers well over the whole
// picture (an orphan detector asked about a slice would accuse everything the slice does
// not reach) declares itself out of `--changed`.
func TestFilterGatesSkipOnChange(t *testing.T) {
	t.Run("CGPCH-B09: A gate that skips the change perspective runs only on the full sweep", func(t *testing.T) {})
	gates := []config.Gate{
		{Name: "all-only", SkipOn: []string{config.PerspectiveChange}},
		{Name: "always"},
	}

	onChange := filterGates(gates, "", "", false, config.PerspectiveChange, gate.Waiver{})
	if len(onChange) != 1 || onChange[0].Name != "always" {
		t.Errorf("`skip_on: [change]` must leave --changed, got %v", names(onChange))
	}

	onAll := filterGates(gates, "", "", false, config.PerspectiveAll, gate.Waiver{})
	if len(onAll) != 2 {
		t.Errorf("`skip_on: [change]` must stay in --all, got %v", names(onAll))
	}
}

// The reverse: a gate too expensive for the full sweep leaves `--all` without leaving the
// commit. That is what separates this axis from `cost: slow`, which removes the gate from
// both.
func TestFilterGatesSkipOnAll(t *testing.T) {
	t.Run("CGPCH-B10: A gate that skips the full sweep runs only on changed files", func(t *testing.T) {})
	gates := []config.Gate{{Name: "slice-only", SkipOn: []string{config.PerspectiveAll}}}

	if got := filterGates(gates, "", "", false, config.PerspectiveAll, gate.Waiver{}); len(got) != 0 {
		t.Errorf("`skip_on: [all]` must leave --all, got %v", names(got))
	}
	if got := filterGates(gates, "", "", false, config.PerspectiveChange, gate.Waiver{}); len(got) != 1 {
		t.Errorf("`skip_on: [all]` must stay in --changed, got %v", names(got))
	}
}

// Both together switch the gate off — an explicit declaration, not an accident, so the
// filter honours it instead of treating it as a contradiction.
func TestFilterGatesSkipOnBothSwitchesOff(t *testing.T) {
	t.Run("CGPCH-B11: A gate that skips both perspectives is switched off", func(t *testing.T) {})
	gates := []config.Gate{{
		Name:   "off",
		SkipOn: []string{config.PerspectiveChange, config.PerspectiveAll},
	}}

	for _, p := range []string{config.PerspectiveChange, config.PerspectiveAll} {
		if got := filterGates(gates, "", "", false, p, gate.Waiver{}); len(got) != 0 {
			t.Errorf("perspective %q: it should be off, got %v", p, names(got))
		}
	}
}

// The axes are INDEPENDENT: declaring a perspective cannot change the effect of
// phase/category/cost, or the categorisation would stop being adoptable bit by bit.
func TestFilterGatesAxesAreIndependent(t *testing.T) {
	t.Run("CGPCH-I01: Declaring a perspective does not change the cost axis", func(t *testing.T) {})
	gates := []config.Gate{
		{Name: "slow", Cost: "slow", SkipOn: []string{config.PerspectiveChange}},
		{Name: "fast"},
	}

	// on --all the slow one runs; with --skip-slow it leaves by COST, not by perspective.
	if got := filterGates(gates, "", "", false, config.PerspectiveAll, gate.Waiver{}); len(got) != 2 {
		t.Errorf("without skip-slow both run on --all, got %v", names(got))
	}
	if got := filterGates(gates, "", "", true, config.PerspectiveAll, gate.Waiver{}); len(got) != 1 {
		t.Errorf("skip-slow must remove the slow one, got %v", names(got))
	}
}

// ── recording: stamps and issues ────────────────────────────────────────────────────

// Which check writes issues, per mode: local always; github only in CI or when asked;
// manual only when asked.
func TestIssuesOnFor(t *testing.T) {
	t.Run("CGPCH-B15: The issue policy follows the workflow mode", func(t *testing.T) {})
	manual := &config.Config{Workflow: &config.Workflow{Mode: config.ModeManual}}
	gh := &config.Config{Workflow: &config.Workflow{Mode: config.ModeGitHub, Repo: "o/r", Labels: []string{"anchors"}}}
	for _, c := range []struct {
		name         string
		cfg          *config.Config
		record, inCI bool
		want         bool
	}{
		{"local", &config.Config{}, false, false, true},
		{"manual", manual, false, false, false},
		{"manual in CI", manual, false, true, false},
		{"manual --record-issues", manual, true, false, true},
		{"github local run", gh, false, false, false},
		{"github in CI", gh, false, true, true},
		{"github --record-issues", gh, true, false, true},
	} {
		if got := issuesOnFor(c.cfg, c.record, c.inCI); got != c.want {
			t.Errorf("%s: issuesOnFor = %v, want %v", c.name, got, c.want)
		}
	}
}

// A LOCAL check stamps the map but opens no issue: it runs on work in progress, and in
// the reference app an agent's local check filed two `[docs-fresh]` cards for a state that existed
// only on its machine. With issues on (CI, or --record-issues) the failure is filed.
func TestRecordCheck_issuesOnlyWhenOn(t *testing.T) {
	t.Run("CGPCH-B18: A blocking failure is filed only when issues are on", func(t *testing.T) {})
	t.Run("CGPCH-B77: The record summary counts what the record did", func(t *testing.T) {})
	issue.UseFiles()
	fail := gate.Profile{Results: []gate.Result{{
		Gate: "docs-fresh", Target: "a.spec.md", Verdict: gate.Fail, Blocking: true, Detail: "stale",
	}}}
	englishOutput(t)
	var out string
	run := func(on bool) (string, int) {
		root := t.TempDir()
		mapPath := filepath.Join(root, mapx.DefaultPath)
		g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "r1"}}}
		out = captureStdout(t, func() {
			if err := recordCheck(root, mapPath, g, fail, on, false); err != nil {
				t.Fatal(err)
			}
		})
		if _, err := os.Stat(mapPath); err != nil {
			t.Fatalf("the map was not saved (on=%v): %v", on, err)
		}
		n := 0
		_ = filepath.Walk(filepath.Join(root, issue.Dir), func(p string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				n++
			}
			return nil
		})
		return root, n
	}
	if _, n := run(false); n != 0 {
		t.Errorf("a local check (issues off) opened %d issue(s)", n)
	}
	if _, n := run(true); n == 0 {
		t.Error("with issues on, the blocking failure opened no issue")
	}
	// the opened issue is counted, and a record with no debt says nothing about debts
	if !strings.Contains(out, "; 1 new issue(s), 0 resolved") || strings.Contains(out, "assumed debt") {
		t.Errorf("the summary must count the opened issue and no debt:\n%s", out)
	}
}

// The FULL check closes the open violations it did not reproduce; a partial check does not
// (it did not confront everything, so it cannot say a violation is gone).
func TestRecordCheck_fullCheckClosesWhatItDidNotReproduce(t *testing.T) {
	t.Run("CGPCH-B20: The full check closes the violations it did not reproduce", func(t *testing.T) {})
	t.Run("CGPCH-B77: The record summary counts what the record did", func(t *testing.T) {})
	issue.UseFiles()
	englishOutput(t)
	pass := gate.Profile{Results: []gate.Result{{Gate: "header-conforms", Target: "a.ts", Verdict: gate.Pass}}}
	var out string
	run := func(full bool) issue.State {
		root := t.TempDir()
		mapPath := filepath.Join(root, mapx.DefaultPath)
		g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.ts", Kind: mapx.KindCode, Rev: "r1"}}}
		old := issue.Issue{Kind: issue.Violation, Gate: "header-conforme", Target: "a.ts", Date: "2026-09-11"}
		if _, _, err := issue.Open(root, old); err != nil {
			t.Fatal(err)
		}
		out = captureStdout(t, func() {
			if err := recordCheck(root, mapPath, g, pass, true, full); err != nil {
				t.Fatal(err)
			}
		})
		st, _ := issue.Exists(root, old.Key())
		return st
	}
	if st := run(true); st != issue.Done {
		t.Errorf("a full check must close the violation it did not reproduce, it is %s", st)
	}
	// the closed violation is announced and counted among the resolved
	if !strings.Contains(out, "1 open violation issue(s) in issues/ not reproduced") || !strings.Contains(out, "; 0 new issue(s), 1 resolved") {
		t.Errorf("the full check must announce and count what it closed:\n%s", out)
	}
	if st := run(false); st != issue.Todo {
		t.Errorf("a partial check must leave it alone, it is %s", st)
	}

	// a full check with nothing left to close does not announce a closing
	root := t.TempDir()
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.ts", Kind: mapx.KindCode, Rev: "r1"}}}
	out = captureStdout(t, func() {
		if err := recordCheck(root, filepath.Join(root, mapx.DefaultPath), g, pass, true, true); err != nil {
			t.Fatal(err)
		}
	})
	if strings.Contains(out, "not reproduced by this full check") {
		t.Errorf("nothing was closed, and the closing line appeared:\n%s", out)
	}
}

// ── the judgment queue ──────────────────────────────────────────────────────────────

// The queue is persistent and the set of applicable targets is not. A gate that starts
// declaring `requires`, or a target that loses the mark that made it applicable, leaves the
// old task orphaned — and the queue starts lying about the size of the work.
func TestDropStaleJudgments(t *testing.T) {
	t.Run("CGPCH-B23: Stale judge tasks leave the queue", func(t *testing.T) {})
	root := t.TempDir()
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "no-test-proof-real", Measures: config.MeasuresJudgment},
	}}
	// the targets must exist: `queue.List` already drops a task whose target is gone, and
	// what is tested here is the other case — a target that exists and a gate that no
	// longer applies.
	for _, f := range []string{"a.spec.md", "b.spec.md", "c.spec.md", "d.spec.md"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("# spec\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	live := queue.Task{
		ID: judgeTaskID("no-test-proof-real", "a.spec.md"), Changed: "a.spec.md",
		Kind: "judgment", Origin: "check",
	}
	stale := queue.Task{
		ID: judgeTaskID("no-test-proof-real", "b.spec.md"), Changed: "b.spec.md",
		Kind: "judgment", Origin: "check",
	}
	// work from another origin must NOT be dropped by this path
	foreign := queue.Task{
		ID: judgeTaskID("no-test-proof-real", "c.spec.md"), Changed: "c.spec.md",
		Kind: "judgment", Origin: "human",
	}
	// a task of a gate the configuration no longer declares: no run of it will drop it
	retired := queue.Task{
		ID: judgeTaskID("retired-gate", "d.spec.md"), Changed: "d.spec.md",
		Kind: "judgment", Origin: "check",
	}
	for _, tk := range []queue.Task{live, stale, foreign, retired} {
		if _, err := queue.Enqueue(root, tk); err != nil {
			t.Fatal(err)
		}
	}

	// this round's check enqueued only `a`
	p := gate.Profile{Judged: []gate.Result{
		{Gate: "no-test-proof-real", Target: "a.spec.md"},
	}}
	knownJudgmentGates = []string{"no-test-proof-real"}
	declaredJudgmentGates = []string{"no-test-proof-real"}
	t.Cleanup(func() { declaredJudgmentGates = nil })
	dropStaleJudgments(root, cfg, p)

	left := map[string]bool{}
	tasks, err := queue.List(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range tasks {
		left[tk.ID] = true
	}
	if !left[live.ID] {
		t.Error("the task of a target still applicable must NOT be dropped")
	}
	if left[stale.ID] {
		t.Error("the task of a target the gate no longer enqueues should have left the queue")
	}
	if !left[foreign.ID] {
		t.Error("a task of another origin is not this path's — it should stay")
	}
	if left[retired.ID] {
		t.Error("the task of a gate no longer declared should have left the queue")
	}
}

// The ID is `judge-<gate>-<slug>`, and the gate name contains `-`: it is read by
// rebuilding the ID from each known gate and the task's target, not by splitting on the
// separator.
func TestGateOfJudgeTask(t *testing.T) {
	knownJudgmentGates = []string{"no-test-proof-real", "atomic-design", "review", "review-deep"}
	cases := []struct{ id, changed, want string }{
		{"judge-no-test-proof-real-apps-x-y.spec", "apps/x/y.spec.md", "no-test-proof-real"},
		{"judge-atomic-design-apps-x", "apps/x.tsx", "atomic-design"},
		{"judge-review-deep-src-x", "src/x.go", "review-deep"},
		{"judge-review-deep-src-x", "deep/src/x.go", "review"},
		{"judge-gate-that-does-not-exist-x", "x.go", ""},
		{"something-else", "x.go", ""},
	}
	for _, c := range cases {
		if got := gateDaTaskJudge(c.id, c.changed); got != c.want {
			t.Errorf("%s (%s) → %q, want %q", c.id, c.changed, got, c.want)
		}
	}
}

// On `--changed` the cleanup does NOT run — which is why it needs the mode.
//
// `dropStaleJudgments` concludes "not enqueued now, so it is obsolete". The inference holds
// when the check looked at EVERY node; on `--changed` it looked at one file, and the other
// targets of the same gate look obsolete only because they were not looked at.
//
// Measured in the reference app: two `check --changed` on different tests left ONE task in the
// queue, and `judge --pending` answered "no target awaiting" with five pending on
// `check --all`.
//
// The neighbouring test calls `dropStaleJudgments` directly and so never exercised WHEN to
// call it — this one covers that decision.
func TestEnqueueJudgments_incrementalKeepsTheOtherTargets(t *testing.T) {
	t.Run("CGPCH-B24: An incremental check keeps the judgments it did not look at", func(t *testing.T) {})
	root := t.TempDir()
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "no-test-proof-real", Measures: config.MeasuresJudgment},
	}}
	for _, f := range []string{"a.spec.md", "b.spec.md"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("# spec\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// already queued: the judgment of `b`, from an earlier round
	if _, err := queue.Enqueue(root, queue.Task{
		ID: judgeTaskID("no-test-proof-real", "b.spec.md"), Changed: "b.spec.md",
		Kind: "judgment", Origin: "check",
	}); err != nil {
		t.Fatal(err)
	}
	knownJudgmentGates = []string{"no-test-proof-real"}
	// this round is incremental and saw only `a`
	p := gate.Profile{Judged: []gate.Result{
		{Gate: "no-test-proof-real", Target: "a.spec.md"},
	}}

	enqueueJudgments(root, cfg, p, false /* full sweep */)

	tasks, err := queue.List(root)
	if err != nil {
		t.Fatal(err)
	}
	left := map[string]bool{}
	for _, tk := range tasks {
		left[tk.ID] = true
	}
	if !left[judgeTaskID("no-test-proof-real", "b.spec.md")] {
		t.Error("`--changed` erased the judgment of a target it did not even look at")
	}

	// and on the FULL sweep the cleanup holds again: there "not enqueued" really means
	// obsolete, the case `dropStaleJudgments` exists for.
	enqueueJudgments(root, cfg, p, true /* full sweep */)
	tasks, err = queue.List(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range tasks {
		if tk.ID == judgeTaskID("no-test-proof-real", "b.spec.md") {
			t.Error("`--all` should have dropped the target the gate no longer enqueues")
		}
	}
}

// ── the judgment brief ─────────────────────────────────────────────────────────────

// A COUNT IS NOT AN ADDRESS.
//
// The earlier version printed only "%d targets awaiting judgment", and the reviewer knew
// there was work without knowing which, where, or what to ask. Measured in the reference
// app: 59 of 85 specs never received a verdict, with CI running on every PR.
func judgedFixture() []gate.Result {
	return []gate.Result{
		{Gate: "rule-fulfilled", Target: "a/One.spec.md", Verdict: gate.Judge},
		{Gate: "rule-fulfilled", Target: "b/Two.spec.md", Verdict: gate.Judge},
		{Gate: "test-proves", Target: "c/Three.test.ts", Verdict: gate.Judge},
	}
}

func brief(t *testing.T) string {
	t.Helper()
	englishOutput(t)
	return captureStdout(t, func() {
		printJudgmentBrief(judgedFixture(),
			map[string]string{"rule-fulfilled": "SPEC.md"},
			map[string]string{"rule-fulfilled": "Does the excerpt DO what the rule describes?"})
	})
}

// The TARGET: without it the reviewer does not know where to look.
func TestJudgmentBrief_namesEveryTarget(t *testing.T) {
	t.Run("CGPCH-B26: The judgment brief names every target", func(t *testing.T) {})
	out := brief(t)
	for _, target := range []string{"a/One.spec.md", "b/Two.spec.md", "c/Three.test.ts"} {
		if !strings.Contains(out, target) {
			t.Errorf("the brief does not name the target %q:\n%s", target, out)
		}
	}
}

// The QUESTION: it is the `ask` the gate declares, and without it the reviewer invents
// the criterion.
func TestJudgmentBrief_carriesTheQuestionAndTheGuide(t *testing.T) {
	t.Run("CGPCH-B27: The judgment brief carries the question and the guide", func(t *testing.T) {})
	out := brief(t)
	if !strings.Contains(out, "DO what the rule describes") {
		t.Errorf("the brief does not carry the gate's question:\n%s", out)
	}
	if !strings.Contains(out, "SPEC.md") {
		t.Errorf("the brief does not say where the ruler is:\n%s", out)
	}
}

// GROUPED BY GATE: a gate asks the same thing of several targets, and repeating the
// question per target would make the reviewer read it three times to answer once.
func TestJudgmentBrief_groupsByGate(t *testing.T) {
	t.Run("CGPCH-B28: The judgment brief groups the targets by gate", func(t *testing.T) {})
	out := brief(t)
	if n := strings.Count(out, "DO what the rule describes"); n != 1 {
		t.Errorf("the question appears %d times, want 1 (grouped by gate):\n%s", n, out)
	}
	if !strings.Contains(out, "rule-fulfilled") || !strings.Contains(out, "test-proves") {
		t.Errorf("the brief does not name both gates:\n%s", out)
	}
}

// WHO JUDGES: the pipeline hands over the list, the reviewer decides. Without saying so,
// the list reads as the machine's backlog — and nobody works through it.
func TestJudgmentBrief_saysThePipelineDoesNotJudge(t *testing.T) {
	t.Run("CGPCH-B29: The judgment brief says who judges", func(t *testing.T) {})
	out := brief(t)
	flat := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(flat, "NOT judge") {
		t.Errorf("the brief does not say the pipeline does not judge:\n%s", out)
	}
	if !strings.Contains(out, "REV-CK5") {
		t.Errorf("the brief does not point at the review checklist item:\n%s", out)
	}
}

// UP TO TEN, and the rest counted: sixty paths drown the question that comes before them.
func TestJudgmentBrief_truncatesALongList(t *testing.T) {
	t.Run("CGPCH-B30: The judgment brief lists ten targets per gate and counts the rest", func(t *testing.T) {})
	englishOutput(t)
	var many []gate.Result
	for i := 0; i < 25; i++ {
		many = append(many, gate.Result{Gate: "rule-fulfilled",
			Target: "u/" + string(rune('a'+i)) + ".spec.md", Verdict: gate.Judge})
	}
	out := captureStdout(t, func() {
		printJudgmentBrief(many, map[string]string{}, map[string]string{})
	})
	if !strings.Contains(out, "… and 15 more") {
		t.Errorf("the brief does not count the ones left out:\n%s", out)
	}
	if strings.Count(out, ".spec.md") > 11 {
		t.Errorf("the brief listed more than ten targets:\n%s", out)
	}
}

// ── warnings that do not bar ────────────────────────────────────────────────────────

// THE WARNING IS ABOUT CONTENT, NOT ABOUT THE CLOCK.
//
// The first version compared the map's mtime with the source files'. Cheap and wrong in
// CI: `checkout` writes the WHOLE repository at clone time, and every file ends up
// microseconds newer than the map. Measured on the first run of the gates pipeline — 26
// files "changed" in a repository where nothing had changed, and the same job's log said,
// two lines above, that the map matched the repository.
//
// Noise like that costs more than it seems: a warning on every green PR teaches people to
// ignore it, and then it is useless when it is true.
func TestMapStaleDoesNotDependOnMtime(t *testing.T) {
	t.Run("CGPCH-B31: Governed files missing from the map make a stale-map warning", func(t *testing.T) {})
	dir := t.TempDir()
	spec := filepath.Join(dir, "a.spec.md")
	if err := os.WriteFile(spec, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mapPath := filepath.Join(dir, "anchors.graph.yaml")
	if err := os.WriteFile(mapPath, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The map OLDER than the file — the situation the old heuristic accused.
	old := mustTime(t, "2020-01-01T00:00:00Z")
	if err := os.Chtimes(mapPath, old, old); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{Layers: map[string]config.Layer{
		"spec": {Kind: "spec", Pattern: "*.spec.md"},
	}}
	// The file IS in the map: even with an "older" map there is nothing to warn about.
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md"}}}

	out := capturaSaida(t, func() { warnIfMapStale(dir, mapPath, cfg, g) })
	if strings.Contains(out, "STALE") {
		t.Errorf("the map knows the file — the mtime cannot raise a warning.\ngot: %s", out)
	}

	// Now the REAL case: a governed file the map does not know.
	if err := os.WriteFile(filepath.Join(dir, "b.spec.md"), []byte("# B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out = capturaSaida(t, func() { warnIfMapStale(dir, mapPath, cfg, g) })
	if !strings.Contains(out, "STALE") {
		t.Error("a governed file outside the map is INVISIBLE to the check — it must warn")
	}
	// The message says what was measured: saying "changed" would send the reader looking
	// for an edit that does not exist — the common case is a NEW file, never in the map.
	if strings.Contains(out, "changed") {
		t.Errorf("the message must say 'not in the map', not 'changed'.\ngot: %s", out)
	}
	// It counts the files and names one: alone, with nothing else to count.
	if !strings.HasPrefix(out, "⚠ STALE map: 1 governed file(s) are not in the map — e.g.: b.spec.md\n") {
		t.Errorf("one missing file must be counted and named alone.\ngot: %s", out)
	}
	if err := os.WriteFile(filepath.Join(dir, "c.spec.md"), []byte("# C\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out = capturaSaida(t, func() { warnIfMapStale(dir, mapPath, cfg, g) })
	if !strings.HasPrefix(out, "⚠ STALE map: 2 governed file(s) are not in the map — e.g.: b.spec.md (and 1 more)\n") {
		t.Errorf("two missing files: one named, the other counted.\ngot: %s", out)
	}
}

// With no graph the warning keeps quiet: there is nothing to compare, and guessing would
// be worse.
func TestMapStaleWithoutGraphIsQuiet(t *testing.T) {
	if s := capturaSaida(t, func() {
		warnIfMapStale(t.TempDir(), "missing.yaml", &config.Config{}, nil)
	}); s != "" {
		t.Errorf("with no graph there is nothing to check; got: %s", s)
	}
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// capturaSaida collects what the function writes to stdout. (The timing tests of the
// `timing-metrics` flag use it too.)
func capturaSaida(t *testing.T, fn func()) string {
	t.Helper()
	return testkit.CaptureStdout(t, fn)
}

// THE DEFECT THIS CATCHES: an older binary does not fail — it writes the format it knows
// and UNDOES what the newer version wrote. Measured after renaming a stamp field: the
// earlier local build reverted 26 lines on every `check`, and the map swung between two
// formats with a conflict on every PR.
func TestWarnsWhenAnotherVersionWroteTheMap(t *testing.T) {
	t.Run("CGPCH-B33: A map written by another version is warned about", func(t *testing.T) {})
	w := staleBinaryWarning("0.1.9", "0.1.8")
	if w == "" {
		t.Fatal("different versions must warn")
	}
	// The warning must NAME both, or the reader does not know which one to update.
	if !strings.Contains(w, "0.1.9") || !strings.Contains(w, "0.1.8") {
		t.Errorf("the warning must name both versions; got: %s", w)
	}
	// And say what to do: a warning that only states the problem is noise.
	if !strings.Contains(w, "map build") {
		t.Errorf("the warning must say how to fix it; got: %s", w)
	}
}

// COMPARED BY EQUALITY, not by order — which is what makes the warning work in the real
// case. The two builds that produced the defect both called themselves "dev": ordering
// versions would have caught neither, because "dev" cannot be ordered against "0.1.9".
func TestTwoDevBuildsAreIndistinguishable(t *testing.T) {
	t.Run("CGPCH-I02: The version warning compares names by equality", func(t *testing.T) {})
	// The same name, even for distinct builds: nothing can be done here, and it is the
	// known limit. What must NOT happen is the reverse — keeping quiet when the names differ.
	if staleBinaryWarning("dev", "dev") != "" {
		t.Error("equal names cannot be told apart — warning here would be noise on every local build")
	}
	if staleBinaryWarning("dev", "0.1.9") == "" {
		t.Error("a map written by a local build and a published binary is exactly the case to warn about")
	}
	if staleBinaryWarning("0.1.9", "dev") == "" {
		t.Error("the reverse too: whoever runs a local build over a published map must know")
	}
}

// A MAP WITHOUT THE FIELD must not warn: every map generated before this version lacks
// `gerado_por`, and accusing them would make the first `check` of every existing project
// shout about something nobody can fix.
func TestOldMapDoesNotWarn(t *testing.T) {
	t.Run("CGPCH-B34: A map with no writer version raises no warning", func(t *testing.T) {})
	if staleBinaryWarning("", "0.1.9") != "" {
		t.Error("a map without `gerado_por` is every earlier version's — warning would accuse whoever did nothing wrong")
	}
}

// ── the profile table ───────────────────────────────────────────────────────────────

// The header counts everything the check found, by kind: failures (blocking and
// informative) and divergences. It said "N issue(s) — divergences recorded:" over the
// failures alone, which read as N issues plus the divergences, with the divergences
// counted nowhere.
func TestFindingsSummaryCountsEveryKind(t *testing.T) {
	t.Run("CGPCH-B57: The findings heading counts every kind", func(t *testing.T) {})
	englishOutput(t)
	block := gate.Result{Gate: "g1", Target: "a", Verdict: gate.Fail, Blocking: true}
	info := gate.Result{Gate: "g2", Target: "b", Verdict: gate.Fail}
	drift := gate.Result{Gate: "g3", Target: "c", Verdict: gate.Diverge, Detail: "diverged"}
	p := gate.Profile{Results: []gate.Result{block, info, info, drift}, Failures: []gate.Result{block, info, info}}

	out := captureStdout(t, func() { printProfile(p, false, false, false, false) })
	for _, want := range []string{"3 finding(s) listed — 3 failure(s) and 0 divergence(s)/pending item(s) that block; 1 block, 2 inform — in all, 1 divergence(s)", "--show-drift"} {
		if !strings.Contains(out, want) {
			t.Errorf("the summary should say %q:\n%s", want, out)
		}
	}

	// Only failures: the heading is printed all the same.
	out = captureStdout(t, func() {
		printProfile(gate.Profile{Results: []gate.Result{info}, Failures: []gate.Result{info}}, false, false, false, false)
	})
	if !strings.Contains(out, "1 finding(s) listed — 1 failure(s) and 0 divergence(s)/pending item(s) that block; 0 block, 1 inform — in all, 0 divergence(s)") {
		t.Errorf("failures alone must still be counted:\n%s", out)
	}
	if strings.Contains(out, "issue(s) — divergences recorded") {
		t.Errorf("the old ambiguous header is back:\n%s", out)
	}

	// Pending items that bar are listed, so the listed count and both splits take them in: it
	// said "333 failure(s) — 303 blocking, 332 informative" over 333 failures and 302 pending
	// items that bar, and the verdict "303 blocking gate(s)" over two gates.
	pend := gate.Result{Gate: "cov", Target: "c", Verdict: gate.Pending, Blocking: true, Impede: true, Detail: "no coverage"}
	pend2 := pend
	pend2.Target = "d"
	mixed := gate.Aggregate([]gate.Result{block, info, pend, pend2})
	out = captureStdout(t, func() { printProfile(mixed, false, false, false, false) })
	for _, want := range []string{"4 finding(s) listed — 2 failure(s) and 2 divergence(s)/pending item(s) that block; 3 block, 1 inform", "✗ blocked — 3 blocking finding(s) in 2 gate(s): cov 2, g1 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("the report should say %q:\n%s", want, out)
		}
	}

	// Only divergences: still counted, with no failure list.
	out = captureStdout(t, func() { printProfile(gate.Profile{Results: []gate.Result{drift}}, false, false, false, false) })
	if !strings.Contains(out, "0 failure(s)") || !strings.Contains(out, "1 divergence(s)") {
		t.Errorf("pending items alone must still be counted:\n%s", out)
	}
}

// profileOf builds a Profile with the counters the format cares about.
func profileOf(gates ...gate.GateSummary) gate.Profile {
	p := gate.Profile{ByGate: map[string]gate.GateSummary{}, Passed: true}
	for _, g := range gates {
		p.ByGate[g.Gate] = g
	}
	return p
}

// captureProfile collects what `fn` prints, in the English catalog. `printProfile` writes
// straight to stdout (it is a terminal command, not a library), so testing the FORMAT
// means intercepting it.
func captureProfile(t *testing.T, fn func()) string {
	t.Helper()
	englishOutput(t)
	return captureStdout(t, fn)
}

// The table aligns to be COMPARED by eye: in a list of 49 gates, a crooked column is what
// makes the reader lose the number that matters.
func TestColumnsAlignWithALongName(t *testing.T) {
	t.Run("CGPCH-B40: The name column fits the longest name", func(t *testing.T) {})
	names := []string{"eslint", "handler-ddb-inline-passivo", "circular"}
	w := nameWidth(names)
	if w < len("handler-ddb-inline-passivo") {
		t.Fatalf("width %d cuts the longest name (%d)", w, len("handler-ddb-inline-passivo"))
	}
	// A floor: with short names the column does not shrink until it touches the verdict.
	if got := nameWidth([]string{"a", "bb"}); got < 18 {
		t.Errorf("nameWidth with no floor: %d", got)
	}
}

// ONE width for every column wastes space: if `~` reaches 582 and `✗` never passes 1, the
// fail column would reserve three places for nothing.
func TestWidthIsPerColumn(t *testing.T) {
	t.Run("CGPCH-B41: Each counter column has its own width", func(t *testing.T) {})
	p := profileOf(
		gate.GateSummary{Gate: "a", Pass: 1116, Fail: 0, Skip: 0},
		gate.GateSummary{Gate: "b", Pass: 1, Fail: 1, Skip: 582},
	)
	w := computeWidths(p)

	if w.pass != 4 {
		t.Errorf("pass: %d, want 4 (because of 1116)", w.pass)
	}
	if w.fail != 1 {
		t.Errorf("fail: %d, want 1 — a column must not inherit another's width", w.fail)
	}
	if w.skip != 3 {
		t.Errorf("skip: %d, want 3 (because of 582)", w.skip)
	}

	// The skip column's number is the skipped plus the pending, less the drift: a hundred
	// pending items need three places, and twelve pending that are all drift need one.
	if w := computeWidths(profileOf(gate.GateSummary{Gate: "a", Pending: 100})); w.skip != 3 {
		t.Errorf("skip: %d, want 3 (because of 100 pending)", w.skip)
	}
	allDrift := profileOf(gate.GateSummary{Gate: "a", Diverge: 12})
	for i := 0; i < 12; i++ {
		allDrift.Results = append(allDrift.Results, gate.Result{Gate: "a", Verdict: gate.Diverge, Detail: "diverged", Target: fmt.Sprint(i)})
	}
	if w := computeWidths(allDrift); w.skip != 1 || w.drift != 2 {
		t.Errorf("skip %d / drift %d, want 1 / 2 (the twelve are divergences)", w.skip, w.drift)
	}
}

// The ALWAYS-present columns have a floor of 1: `%*d` with width 0 would print glued to
// the symbol. The drift column is the exception — it is born 0 and only opens on real drift.
func TestMinimumWidthIsOne(t *testing.T) {
	t.Run("CGPCH-B42: The always-present columns are at least one wide", func(t *testing.T) {})
	w := computeWidths(profileOf(gate.GateSummary{Gate: "a"}))
	for name, got := range map[string]int{
		"pass": w.pass, "fail": w.fail, "skip": w.skip, "judge": w.judge,
	} {
		if got != 1 {
			t.Errorf("%s: %d, want 1", name, got)
		}
	}
	// With no drift the column does not exist: reserving it would leave a hole in the
	// middle of every line with nothing to justify it — and a table without drift is the
	// common case, not the exception.
	if w.drift != 0 {
		t.Errorf("drift: %d, want 0 — the column must not exist without drift", w.drift)
	}
}

// The ⚠ column leaves the whole table when no gate has drift, and the separator leaves with
// it: otherwise two spaces would be left between `✗` and `~`.
func TestWithNoDriftTheColumnDoesNotExist(t *testing.T) {
	t.Run("CGPCH-B43: Without drift the drift column does not exist", func(t *testing.T) {})
	p := profileOf(
		gate.GateSummary{Gate: "one", Pass: 1},
		gate.GateSummary{Gate: "two", Pass: 583, Skip: 12},
	)
	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })

	for _, line := range gateLines(out) {
		// Between the `✗` counter and the `~` there can only be the 2-space separator.
		i := runeIndex([]rune(line), '✗')
		j := runeIndex([]rune(line), '~')
		if i < 0 || j < 0 {
			continue
		}
		middle := string([]rune(line)[i:j])
		if strings.Count(middle, " ") > 2+len("0") {
			t.Errorf("a hole between ✗ and ~ in a table with no drift: %q", line)
		}
	}
}

// `--only-issues` omits whoever passed everything AND left nothing pending. A gate with
// `~` is not clean: it confronted nothing, and that is information.
func TestCleanGateRequiresNothingPending(t *testing.T) {
	t.Run("CGPCH-B45: A clean gate has nothing pending of any kind", func(t *testing.T) {})
	cases := []struct {
		name  string
		s     gate.GateSummary
		drift int
		clean bool
	}{
		{"all zero with passes", gate.GateSummary{Pass: 10}, 0, true},
		{"with a fail", gate.GateSummary{Pass: 10, Fail: 1}, 0, false},
		{"with drift", gate.GateSummary{Pass: 10}, 3, false},
		{"with skip", gate.GateSummary{Pass: 10, Skip: 2}, 0, false},
		{"with pending", gate.GateSummary{Pass: 10, Pending: 2}, 0, false},
		{"with as many skips as pending", gate.GateSummary{Pass: 10, Skip: 2, Pending: 2}, 0, false},
		{"awaiting AI", gate.GateSummary{Pass: 10, Judge: 1}, 0, false},
	}
	for _, c := range cases {
		if got := cleanGate(c.s, c.drift); got != c.clean {
			t.Errorf("%s: cleanGate = %v, want %v", c.name, got, c.clean)
		}
	}
}

// The default hides NOTHING: the full table is the proof that the 49 gates ran. Hiding by
// default would trade that proof for brevity.
func TestDefaultShowsACleanGate(t *testing.T) {
	t.Run("CGPCH-B46: The default table shows the clean gates", func(t *testing.T) {})
	p := profileOf(
		gate.GateSummary{Gate: "clean", Pass: 5},
		gate.GateSummary{Gate: "dirty", Pass: 1, Fail: 1},
	)
	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })

	if !strings.Contains(out, "clean") {
		t.Errorf("the clean gate vanished from the default:\n%s", out)
	}
	if strings.Contains(out, "omitted by --only-issues") {
		t.Errorf("the omission footer appeared without the flag:\n%s", out)
	}
}

func TestOnlyIssuesOmitsCleanButCountsInTheFooter(t *testing.T) {
	t.Run("CGPCH-B47: Only-issues omits the clean gates and counts them", func(t *testing.T) {})
	p := profileOf(
		gate.GateSummary{Gate: "clean-one", Pass: 5},
		gate.GateSummary{Gate: "clean-two", Pass: 7},
		gate.GateSummary{Gate: "dirty", Pass: 1, Fail: 1},
	)
	out := captureProfile(t, func() { printProfile(p, true, false, false, false) })

	if strings.Contains(out, "clean-one") || strings.Contains(out, "clean-two") {
		t.Errorf("--only-issues did not omit the clean gate:\n%s", out)
	}
	if !strings.Contains(out, "dirty") {
		t.Errorf("--only-issues omitted a gate with a finding:\n%s", out)
	}
	// The omitted gate RAN. Without the number, the output would look like a smaller scan.
	if !strings.Contains(out, "2 gate(s) with nothing to report") {
		t.Errorf("the footer did not count the omitted ones:\n%s", out)
	}
}

// The `~` column has to fall in the SAME position with and without `⚠`. Before, a line
// without drift omitted the whole column and the `~` moved left on that line only — the
// same column existing in two places in the same table.
func TestSkipColumnDoesNotMoveWithOrWithoutDrift(t *testing.T) {
	t.Run("CGPCH-I03: The skip column does not move with or without drift", func(t *testing.T) {})
	p := profileOf(
		gate.GateSummary{Gate: "with-drift", Pass: 110, Pending: 423},
		gate.GateSummary{Gate: "without-drift", Pass: 2537, Skip: 103},
	)
	// `driftCount` reads Results: without them the ⚠ column would not even exist, and the
	// test would measure the wrong table.
	p.Results = []gate.Result{
		{Gate: "with-drift", Verdict: gate.Diverge, Detail: "diverged", Target: "x"},
	}
	if without, with := driftColumn(0, 3), driftColumn(407, 3); len([]rune(without)) != len([]rune(with)) {
		t.Errorf("⚠ cell with different widths: without=%d runes, with=%d runes (%q vs %q)",
			len([]rune(without)), len([]rune(with)), without, with)
	}

	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })
	var positions []int
	// `TrimSpace` over the whole block would eat the indentation of the FIRST line only —
	// exactly the column being measured. The cut is per line.
	for _, line := range gateLines(out) {
		// The position is the terminal COLUMN, counted in runes. `strings.Index` returns an
		// offset in BYTES, and `✓`/`✗`/`~` are multi-byte.
		if i := runeIndex([]rune(line), '~'); i >= 0 {
			positions = append(positions, i)
		}
	}
	if len(positions) < 2 {
		t.Fatalf("expected 2 lines with ~:\n%s", out)
	}
	for _, pos := range positions[1:] {
		if pos != positions[0] {
			t.Errorf("the ~ changed column between lines (%v):\n%s", positions, out)
		}
	}
}

// `⚠` takes 1 terminal column and 3 bytes in Go. Reserving the blank with `len()`
// misaligns exactly what it exists to align.
func TestDriftCellIsMeasuredInColumnsNotBytes(t *testing.T) {
	t.Run("CGPCH-B44: An empty drift cell is measured in terminal columns", func(t *testing.T) {})
	if got := len([]rune(driftColumn(0, 3))); got != 4 {
		t.Errorf("empty cell with %d columns, want 4 (symbol + 3 digits)", got)
	}
}

// runeIndex returns the position of `target` counted in runes (columns), not bytes.
func runeIndex(runes []rune, target rune) int {
	for i, r := range runes {
		if r == target {
			return i
		}
	}
	return -1
}

// gateLines keeps the lines of the TABLE. The legend and the detail blocks also contain
// `✓`/`✗`/`~`, and measuring them as columns would accuse misalignment where there is no
// table at all.
func gateLines(out string) []string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "blocking") || strings.Contains(l, "informative") || strings.Contains(l, "judgment") {
			lines = append(lines, l)
		}
	}
	return lines
}

// With the flag, drift does NOT inherit the `~` noise cut: the `~` is suppressed on a
// large scan because thousands of "does not apply" are noise, but whoever asked for the
// addresses of the pending items wants them all, and the size of the scan does not change
// that.
func TestShowDriftDoesNotInheritTheSkipCut(t *testing.T) {
	t.Run("CGPCH-B49: Show-drift is not cut by the size of the scan", func(t *testing.T) {})
	p := profileOf(gate.GateSummary{Gate: "layer-boundary", Pass: 1, Pending: 1})
	// A volume above the cut that suppresses the `~` detail.
	for i := 0; i < maxResultsForSkipDetail*3; i++ {
		p.Results = append(p.Results, gate.Result{
			Gate: "other", Verdict: gate.Skip, Detail: "does not apply", Target: "n",
		})
	}
	p.Results = append(p.Results, gate.Result{
		Gate: "layer-boundary", Verdict: gate.Diverge,
		Detail: "boundary being migrated", Target: "AlertSheet.tsx",
	})

	out := captureProfile(t, func() { printProfile(p, false, true, false, false) })

	if !strings.Contains(out, "pending item(s)") {
		t.Errorf("the drift block is missing on a large scan:\n%s", out)
	}
	if !strings.Contains(out, "AlertSheet.tsx") {
		t.Errorf("drift with no address — it is the only actionable part:\n%s", out)
	}
}

// The `~` stays cut on a large scan: 2,430 lines of "does not apply" are noise, and the
// counter is enough.
func TestSkipStaysSuppressedOnALargeScan(t *testing.T) {
	t.Run("CGPCH-B52: A large scan does not list the skip reasons", func(t *testing.T) {})
	p := profileOf(gate.GateSummary{Gate: "g", Pass: 1, Skip: 1})
	for i := 0; i < maxResultsForSkipDetail*3; i++ {
		p.Results = append(p.Results, gate.Result{
			Gate: "g", Verdict: gate.Skip, Detail: "not a screen", Target: "n",
		})
	}
	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })

	if strings.Contains(out, "indeterminate — not a failure") {
		t.Errorf("the ~ detail should be suppressed on a large volume:\n%s", out)
	}
}

// Whoever asks for the addresses wants to act on them: truncating the list would bring
// back the problem it exists to solve. Either it is complete, or the table's counter was
// enough.
func TestShowDriftListsAllWithNoCap(t *testing.T) {
	t.Run("CGPCH-B48: Show-drift lists every drift item", func(t *testing.T) {})
	const n = 120
	p := profileOf(gate.GateSummary{Gate: "g", Pass: 1, Pending: n})
	for i := 0; i < n; i++ {
		p.Results = append(p.Results, gate.Result{
			Gate: "g", Verdict: gate.Diverge, Detail: "diverged",
			Target: fmt.Sprintf("target-%03d", i),
		})
	}
	out := captureProfile(t, func() { printProfile(p, false, true, false, false) })

	for _, i := range []int{0, n / 2, n - 1} {
		target := fmt.Sprintf("target-%03d", i)
		if !strings.Contains(out, target) {
			t.Errorf("%s was not listed — the list is truncated", target)
		}
	}
	if strings.Contains(out, "… and") {
		t.Errorf("list truncated under --show-drift:\n%s", out)
	}
}

// Without the flag, the table's counter is all: on a large scan there are thousands of
// lines, and dumping them unasked would bury the issues just below.
func TestWithoutShowDriftNoDetailIsListed(t *testing.T) {
	t.Run("CGPCH-B50: Without show-drift only the counter appears", func(t *testing.T) {})
	p := profileOf(gate.GateSummary{Gate: "g", Pass: 1, Pending: 1})
	p.Results = append(p.Results, gate.Result{
		Gate: "g", Verdict: gate.Diverge, Detail: "diverged", Target: "single-target",
	})
	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })

	if strings.Contains(out, "single-target") {
		t.Errorf("detail listed without the flag:\n%s", out)
	}
	// The signal does not vanish: the table keeps counting.
	if !strings.Contains(out, "⚠1") {
		t.Errorf("the ⚠ counter vanished from the table:\n%s", out)
	}
}

// The legend explains only what the table used: listing `⚠` on a scan with no drift
// teaches people to skip the whole legend.
func TestLegendShowsOnlyTheSymbolsUsed(t *testing.T) {
	t.Run("CGPCH-B53: The legend explains only the symbols used", func(t *testing.T) {})
	noDrift := captureProfile(t, func() {
		printProfile(profileOf(gate.GateSummary{Gate: "g", Pass: 1}), false, false, false, false)
	})
	if strings.Contains(noDrift, "⚠  diverged") {
		t.Errorf("the legend explained ⚠ on a table with no drift:\n%s", noDrift)
	}
	if !strings.Contains(noDrift, "✓  passed") || !strings.Contains(noDrift, "~  indeterminate") {
		t.Errorf("incomplete legend:\n%s", noDrift)
	}
	if strings.Contains(noDrift, "⏳") {
		t.Errorf("the legend explained ⏳ on a table with no judgment pending:\n%s", noDrift)
	}

	withJudge := captureProfile(t, func() {
		printProfile(profileOf(gate.GateSummary{Gate: "g", Judge: 2}), false, false, false, false)
	})
	if !strings.Contains(withJudge, "⏳ awaiting AI judgment") {
		t.Errorf("a legend without ⏳ on a table that uses it:\n%s", withJudge)
	}
}

// 832 pending items with the IDENTICAL reason are not 832 problems — they are one (the
// ingestion nobody ran). Repeating the same paragraph 832 times hides that reading instead
// of revealing it.
func TestDriftGroupsARepeatedReason(t *testing.T) {
	t.Run("CGPCH-B54: A repeated drift reason is written once with its targets", func(t *testing.T) {})
	p := gate.Profile{ByGate: map[string]gate.GateSummary{}}
	for i := 0; i < 50; i++ {
		p.Results = append(p.Results, gate.Result{
			Gate: "mutation-score", Verdict: gate.Diverge,
			Detail: "no mutation signal ingested", Target: fmt.Sprintf("target-%02d", i),
		})
	}
	out := captureProfile(t, func() { printDrift(driftResults(p)) })

	if n := strings.Count(out, "no mutation signal ingested"); n != 1 {
		t.Errorf("the reason repeated %d times, want 1:\n%s", n, out)
	}
	if !strings.Contains(out, "50 target(s):") {
		t.Errorf("the group heading is missing:\n%s", out)
	}
	// One target per LINE: joining them with commas produced a 36-thousand-character line
	// in the real project — the address was there and nobody could read it.
	for _, l := range strings.Split(out, "\n") {
		if len(l) > 200 {
			t.Errorf("a %d-character line — the targets were concatenated again", len(l))
			break
		}
	}
	// Grouping cannot cost the ADDRESS — it is the actionable part.
	for _, target := range []string{"target-00", "target-25", "target-49"} {
		if !strings.Contains(out, target) {
			t.Errorf("%s vanished in the grouping", target)
		}
	}
	if !strings.Contains(out, "mutation-score — 50") {
		t.Errorf("the gate heading has no total:\n%s", out)
	}
}

// Where each reason is UNIQUE (the divergence is specific to the unit), the list stays
// target by target: compacting there would lose exactly what tells one finding from another.
func TestDriftDoesNotGroupUniqueReasons(t *testing.T) {
	t.Run("CGPCH-B55: Distinct drift reasons stay target by target", func(t *testing.T) {})
	p := gate.Profile{ByGate: map[string]gate.GateSummary{}}
	for i := 0; i < 3; i++ {
		p.Results = append(p.Results, gate.Result{
			Gate: "feature-test-match", Verdict: gate.Diverge,
			Detail: fmt.Sprintf("scenario %d diverges", i), Target: fmt.Sprintf("f%d.feature", i),
		})
	}
	out := captureProfile(t, func() { printDrift(driftResults(p)) })

	for i := 0; i < 3; i++ {
		if !strings.Contains(out, fmt.Sprintf("scenario %d diverges", i)) {
			t.Errorf("reason %d vanished:\n%s", i, out)
		}
	}
	if strings.Contains(out, "target(s):") {
		t.Errorf("it compacted reasons that differ from each other:\n%s", out)
	}
}

// The heading says in how many GATES the pending items are: it is the first useful reading
// — 2,430 spread over 5 gates is a different picture from 2,430 in one.
func TestDriftHeadingCountsGates(t *testing.T) {
	t.Run("CGPCH-B56: The drift heading counts items and gates", func(t *testing.T) {})
	p := gate.Profile{ByGate: map[string]gate.GateSummary{}}
	for _, g := range []string{"a", "b", "a", "c"} {
		p.Results = append(p.Results, gate.Result{
			Gate: g, Verdict: gate.Diverge, Detail: "x", Target: "t",
		})
	}
	out := captureProfile(t, func() { printDrift(driftResults(p)) })
	if !strings.Contains(out, "4 divergence(s) in 3 gate(s)") {
		t.Errorf("wrong heading:\n%s", out)
	}
}

// Ten gates build the message with `strings.Join(findings, "; ")`. Five violations in the
// same file came out on an 800-character line: the reader cannot tell where one ends and
// the next begins, and the rule's text — identical in all five — drowns the only datum
// that varies, the line number.
func TestOccurrencesOfTheSameFileBreakIntoLines(t *testing.T) {
	t.Run("CGPCH-B59: Occurrences of a detail are printed one per line", func(t *testing.T) {})
	detail := "line 8: hex colour; line 10: hex colour; line 12: hex colour"
	got := indent(detail, "    ")

	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d:\n%s", len(lines), got)
	}
	// The indentation holds for ALL of them: otherwise the second occurrence onwards would
	// touch the margin and leave the block it belongs to.
	for _, l := range lines {
		if !strings.HasPrefix(l, "    ") {
			t.Errorf("a line with no indentation: %q", l)
		}
	}
}

// ONE separator is enough: two occurrences already blur on one line, and it is the most
// common case. (With the cut at >= 2 separators, the pair did not break.)
func TestTwoOccurrencesAlreadyBreak(t *testing.T) {
	t.Run("CGPCH-B60: Two occurrences already break", func(t *testing.T) {})
	got := breakOccurrences("line 8: error; line 10: error")
	if !strings.Contains(got, "\n") {
		t.Errorf("the pair did not break: %q", got)
	}
}

// A one-sentence detail stays whole — there is nothing to separate.
func TestASingleOccurrenceDoesNotBreak(t *testing.T) {
	t.Run("CGPCH-B61: A single occurrence stays whole", func(t *testing.T) {})
	got := breakOccurrences("the spec does not declare `## Open Decisions`")
	if strings.Contains(got, "\n") {
		t.Errorf("it broke where there was no separator: %q", got)
	}
}

// The break is at the `"; "` separator (with a space), not at any `;`. Messages carry regex
// and code excerpts — the `;` of a `#[0-9A-Fa-f]{3};` separates no occurrence, and breaking
// there would cut the message in half.
func TestAGluedSemicolonDoesNotBreak(t *testing.T) {
	t.Run("CGPCH-B62: A glued semicolon does not break", func(t *testing.T) {})
	got := breakOccurrences("the layer cannot contain `a;b;c` — use a token")
	if strings.Contains(got, "\n") {
		t.Errorf("it broke at a glued `;`, which does not separate occurrences: %q", got)
	}
}

// 17 gates build the message with `strings.Join(list, ", ")` without cutting. A large list
// becomes a line nobody reads or greps.
func TestALongCommaListBreaks(t *testing.T) {
	t.Run("CGPCH-B63: A long list of items breaks one per line", func(t *testing.T) {})
	items := make([]string, 30)
	for i := range items {
		items[i] = fmt.Sprintf("src/features/some/path/File%02d.tsx", i)
	}
	got := indent("symbols with no catalogue: "+strings.Join(items, ", "), "    ")

	for _, l := range strings.Split(strings.TrimRight(got, "\n"), "\n") {
		if len([]rune(l)) > listBreakThreshold+20 {
			t.Errorf("a %d-rune line — the list did not break:\n%s", len([]rune(l)), l)
		}
	}
	if !strings.Contains(got, "File29.tsx") {
		t.Errorf("the break lost items:\n%s", got)
	}
}

// In ordinary text the comma separates clauses: cutting it would destroy the sentence.
func TestAShortSentenceWithCommasDoesNotBreak(t *testing.T) {
	t.Run("CGPCH-B64: A short sentence with commas stays whole", func(t *testing.T) {})
	sentence := "the spec exists, the code exists, and the two reference each other"
	if got := breakOccurrences(sentence); strings.Contains(got, "\n") {
		t.Errorf("it broke an ordinary sentence: %q", got)
	}
}

// The list break cannot cut PROSE. The first version used "a long line with 3+ commas" and
// broke the `rule-implemented` message itself into
// "the spec exists,\n the code exists,\n the two reference each other".
func TestLongProseWithCommasDoesNotBreak(t *testing.T) {
	t.Run("CGPCH-B65: Long prose with commas stays whole", func(t *testing.T) {})
	prose := "A catalogued rule with no implementer crosses the whole pipeline — the spec exists, " +
		"the code exists, the two reference each other through the header, and every gate turns green " +
		"over work that was never done."
	if got := breakOccurrences(prose); strings.Contains(got, "\n") {
		t.Errorf("it cut a sentence into clauses:\n%s", got)
	}
}

// And it still breaks a real list — items with no inner space.
func TestAListOfPathsStillBreaks(t *testing.T) {
	t.Run("CGPCH-B66: A list of paths still breaks", func(t *testing.T) {})
	items := make([]string, 20)
	for i := range items {
		items[i] = fmt.Sprintf("apps/mobile/src/features/Module%02d.spec.md", i)
	}
	if got := breakOccurrences(strings.Join(items, ", ")); !strings.Contains(got, "\n") {
		t.Errorf("a list of paths did not break:\n%s", got)
	}
}

// A gate whose name is a prefix of another's (`review`, `review-deep`) must not steal the
// other's tasks: the gate is read from the ID and the task's target together, never by the
// first known name that prefixes the ID.
func TestDropStaleJudgments_prefixGateNameDoesNotStealTheTask(t *testing.T) {
	t.Run("CGPCH-B68: A judge task is read back as the gate that queued it even when another gate's name prefixes it", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "x.go"), []byte("package src\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "review", Measures: config.MeasuresJudgment},
		{Name: "review-deep", Measures: config.MeasuresJudgment},
	}}
	deep := queue.Task{ID: "judge-review-deep-src-x", Changed: "src/x.go", Kind: "judgment", Origin: "check"}
	if _, err := queue.Enqueue(root, deep); err != nil {
		t.Fatal(err)
	}
	// this round, review-deep judged src/x.go again: its task is live
	p := gate.Profile{Judged: []gate.Result{{Gate: "review-deep", Target: "src/x.go"}}}
	knownJudgmentGates = []string{"review", "review-deep"}
	dropStaleJudgments(root, cfg, p)
	tasks, err := queue.List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != deep.ID {
		t.Fatalf("the live review-deep task was dropped as a stale `review` task: %+v", tasks)
	}
}

// A queue written before the judge task suggested `review` still holds `suggested_next:
// judge`: those tasks are judgments too, and still bar the incremental check.
func TestQueuedJudgmentsCountsTheLegacyVerb(t *testing.T) {
	t.Run("CGPCH-B69: A judge task suggests the review stage, a verb the work command composes", func(t *testing.T) {})
	root := t.TempDir()
	for _, f := range []string{"a.go", "b.go", "c.go"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tk := range []queue.Task{
		{ID: "judge-g-a", Changed: "a.go", Kind: "judgment", Origin: "check", SuggestedNext: "review"},
		{ID: "judge-g-b", Changed: "b.go", Kind: "judgment", Origin: "check", SuggestedNext: "judge"},
		{ID: "001-change-c", Changed: "c.go", Kind: "change", Origin: "watch", SuggestedNext: "review"},
	} {
		if _, err := queue.Enqueue(root, tk); err != nil {
			t.Fatal(err)
		}
	}
	if n := queuedJudgments(root); n != 2 {
		t.Errorf("the two judge tasks (one with the legacy verb) are judgments, the watch review is not; got %d", n)
	}
}

// The unit's pieces enter the impact by identity, whatever the language: a Go test is
// `<stem>_test.go`, and the check of it must reach its spec, feature and code even when
// the map holds no edge between them.
// goTSPy is a project of Go, TypeScript and Python code, each naming its tests its own way.
var goTSPy = &config.Config{
	Layers: map[string]config.Layer{
		"go": {Pattern: "pkg/*.go", Kind: "code"}, "web": {Pattern: "web/*.ts", Kind: "code"}, "py": {Pattern: "py/*.py", Kind: "code"},
	},
	Derived: &config.Derived{Files: map[string]config.Padroes{
		"test": {"{{dir}}/{{name}}_test.go", "{{dir}}/{{name}}.test.{{ext}}", "{{dir}}/{{name}}_test.py"},
	}},
}

func TestImpactOfBringsTheUnitsPiecesOfAGoUnit(t *testing.T) {
	t.Run("CGPCH-B70: The pieces of the changed file's unit enter its impact path, for a Go unit as for a TypeScript one", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "pkg/foo.go", Kind: mapx.KindCode},
		{ID: "pkg/foo_test.go", Kind: mapx.KindTest},
		{ID: "pkg/foo.spec.md", Kind: mapx.KindSpec},
		{ID: "pkg/foo.feature", Kind: mapx.KindFeature},
		{ID: "pkg/bar.go", Kind: mapx.KindCode},
		{ID: "web/x.ts", Kind: mapx.KindCode},
		{ID: "web/x.test.ts", Kind: mapx.KindTest},
		{ID: "web/x.spec.md", Kind: mapx.KindSpec},
		{ID: "py/baz.py", Kind: mapx.KindCode},
		{ID: "py/baz_test.py", Kind: mapx.KindTest},
	}}
	root := t.TempDir()
	cases := map[string][]string{
		"pkg/foo_test.go": {"pkg/foo.go", "pkg/foo.spec.md", "pkg/foo.feature"},
		"pkg/foo.go":      {"pkg/foo_test.go", "pkg/foo.spec.md", "pkg/foo.feature"},
		"pkg/foo.spec.md": {"pkg/foo.go", "pkg/foo_test.go", "pkg/foo.feature"},
		"web/x.test.ts":   {"web/x.ts", "web/x.spec.md"},
		// a language with no fixed name: the code and the test carry the file's own extension
		"py/baz_test.py": {"py/baz.py"},
		"py/baz.py":      {"py/baz_test.py"},
	}
	for changed, want := range cases {
		ids, err := impactOf(g, goTSPy, filepath.Join(root, changed), root, newSelection(g, root))
		if err != nil {
			t.Fatal(err)
		}
		has := map[string]bool{}
		for _, id := range ids {
			has[id] = true
		}
		for _, w := range want {
			if !has[w] {
				t.Errorf("--changed %s: the unit's piece %s is not in the impact: %v", changed, w, ids)
			}
		}
		if has["pkg/bar.go"] {
			t.Errorf("--changed %s: another unit entered the impact: %v", changed, ids)
		}
	}
}

// ── the command's announcements ─────────────────────────────────────────────────────

// The version warning reaches the command's error output: the pure function above says
// what the warning is, this proves the check prints it.
func TestCheckPrintsTheVersionWarning(t *testing.T) {
	t.Run("CGPCH-B33: A map written by another version is warned about", func(t *testing.T) {})
	englishOutput(t)
	prev := mapx.GeneratedBy
	mapx.GeneratedBy = "0.0.1-elsewhere"
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	mapx.GeneratedBy = prev
	var runErr error
	errOut := captureStderr(t, func() {
		_, runErr = runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(errOut, "0.0.1-elsewhere") {
		t.Errorf("a map written by another version must be warned about on the error output:\n%s", errOut)
	}
}

func TestCheckPrintsNoJudgmentBriefWithNothingToJudge(t *testing.T) {
	t.Run("CGPCH-B71: With nothing awaiting judgment there is no judgment brief", func(t *testing.T) {})
	englishOutput(t)
	t.Setenv("GITHUB_ACTIONS", "")
	defer issue.UseFiles()
	dir := qProject(t, checkYAML+githubWorkflowYAML, checkFiles(), checkGraph())
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "awaiting judgment") {
		t.Errorf("no gate judges here, and a judgment brief was printed:\n%s", out)
	}
}

func TestCheckWarnsOnlyWhenTheRecordFails(t *testing.T) {
	t.Run("CGPCH-B72: A record that fails is warned about and the check still reports", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	var runErr error
	var out string
	errOut := captureStderr(t, func() {
		out, runErr = runQ(t, newCheckCmd(), "--root", dir, "--changed", "a.spec.md")
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	if strings.Contains(errOut, "failed to record") || !strings.Contains(out, "recorded: 1 edge(s) stamped") {
		t.Errorf("a record that succeeded must raise no warning:\nstdout:\n%s\nstderr:\n%s", out, errOut)
	}

	// the map lives in a folder the check cannot write
	locked := t.TempDir()
	mapPath := filepath.Join(locked, "graph.yaml")
	if err := mapx.Save(checkGraph(), mapPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(mapPath, 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755); _ = os.Chmod(mapPath, 0o644) })
	errOut = captureStderr(t, func() {
		out, runErr = runQ(t, newCheckCmd(), "--root", dir, "--map", mapPath, "--changed", "a.spec.md")
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(errOut, "warning: failed to record") || !strings.Contains(out, "can promote") {
		t.Errorf("a record that failed must be warned about, and the verdict still printed:\nstdout:\n%s\nstderr:\n%s", out, errOut)
	}
}

func TestCheckSaysHowManyJudgmentsItQueued(t *testing.T) {
	t.Run("CGPCH-B73: The check says how many judgments it queued, and nothing when it queued none", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, judgmentYAML, map[string]string{"a.go": "package a\n"},
		&mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}}})
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "1 target(s) awaiting AI judgment") {
		t.Errorf("the first run queues one judgment and must say so:\n%s", out)
	}
	// the task already waits in the queue: this run queues nothing new
	out, err = runQ(t, newCheckCmd(), "--root", dir, "--all")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "target(s) awaiting AI judgment") {
		t.Errorf("a run that queued nothing must not announce a queued judgment:\n%s", out)
	}
}

func TestCheckWithoutGovernanceTipsPrintsNoPointer(t *testing.T) {
	t.Run("CGPCH-B74: With no governance tip the full sweep prints neither a tip nor the pointer to the doctor", func(t *testing.T) {})
	englishOutput(t)
	// a project of a kind no catalog gate covers: no code, no test, nothing the tips ask about —
	// and the canonical guidance layer turned off, whose gates would be offered
	yaml := "version: 2\nguidance: false\nlayers:\n  notes:\n    kind: note\n    pattern: \"*.spec.md\"\ngates:\n  - name: spec-ok\n    on: [note]\n    run: \"true\"\n"
	dir := qProject(t, yaml, map[string]string{"a.spec.md": "# A\n"},
		&mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: "note"}}})
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Governance Tip") || strings.Contains(out, "anchors doctor") {
		t.Errorf("with no tip to give, the full sweep must print neither a tip nor the pointer:\n%s", out)
	}
}

func TestRecordSaysWhyNoIssueWasWritten(t *testing.T) {
	t.Run("CGPCH-B75: When the check writes no issue it says why", func(t *testing.T) {})
	englishOutput(t)
	issue.UseFiles()
	root := qProject(t, "version: 2\nworkflow:\n  mode: manual\n", nil, nil)
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode, Rev: "r1"}}}
	out := captureStdout(t, func() {
		if err := recordCheck(root, filepath.Join(root, mapx.DefaultPath), g, gate.Profile{}, false, false); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, "no issue written (mode: manual") {
		t.Errorf("in manual mode the record must say the mode is why no issue was written:\n%s", out)
	}
}

// fakeBoard puts on the PATH a `gh` that answers nothing and logs every call, so a test
// can tell whether the check talked to the board without ever reaching GitHub.
func fakeBoard(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	script := "#!/bin/sh\necho \"gh $*\" >> \"" + log + "\"\nexit 1\n"
	testkit.FakeBin(t, bin, "gh", script)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func TestCheckRecordsOnTheBoardInGitHubMode(t *testing.T) {
	t.Run("CGPCH-B75: When the check writes no issue it says why", func(t *testing.T) {})
	t.Run("CGPCH-B76: In github mode the issues go to the board, never to the local folders", func(t *testing.T) {})
	englishOutput(t)
	t.Setenv("GITHUB_ACTIONS", "")
	defer issue.UseFiles()
	log := fakeBoard(t)
	calls := func() string { b, _ := os.ReadFile(log); return string(b) }

	dir := qProject(t, checkYAML+githubWorkflowYAML, checkFiles(), checkGraph())
	// a local run leaves the board to CI, and says so
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "board issues are left to CI") || calls() != "" {
		t.Errorf("a local run in github mode must leave the board to CI:\n%s\ngh calls:\n%s", out, calls())
	}
	// asked to record, it records on the board, never in the local folders
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--record-issues"); err != nil {
		t.Fatal(err)
	}
	if calls() == "" {
		t.Error("with --record-issues in github mode the check must record on the board")
	}
	if _, err := os.Stat(filepath.Join(dir, issue.Dir)); err == nil {
		t.Errorf("in github mode no issue folder may be written")
	}

}

func TestTableIndeterminateCounterLeavesTheDriftOut(t *testing.T) {
	t.Run("CGPCH-B78: The indeterminate counter is the skipped and pending less the drift", func(t *testing.T) {})
	p := profileOf(gate.GateSummary{Gate: "g", Pass: 1, Skip: 1, Pending: 1, Diverge: 1})
	p.Results = []gate.Result{{Gate: "g", Verdict: gate.Diverge, Detail: "diverged", Target: "x"}}
	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })
	if !strings.Contains(out, "⚠1  ~2\n") {
		t.Errorf("one skip, one pending with no reason and one divergence: ⚠1 and ~2:\n%s", out)
	}
}

func TestFindingsListEachFailureWithItsDetail(t *testing.T) {
	t.Run("CGPCH-B82: Each failure is listed with its detail, and no finding means no findings heading", func(t *testing.T) {})
	block := gate.Result{Gate: "g1", Target: "a.go", Verdict: gate.Fail, Blocking: true, Detail: "broken on line 3"}
	info := gate.Result{Gate: "g2", Target: "b.go", Verdict: gate.Fail}
	p := gate.Profile{Results: []gate.Result{block, info}, Failures: []gate.Result{block, info}}
	out := captureProfile(t, func() { printProfile(p, false, false, false, false) })
	if !strings.Contains(out, "  ✗ [BLOCKS] g1 @ a.go\n      broken on line 3\n  ✗ [informative] g2 @ b.go\n") {
		t.Errorf("each failure with its mark, and the detail under the one that has it:\n%s", out)
	}

	pass := gate.Result{Gate: "g", Target: "a.go", Verdict: gate.Pass}
	out = captureProfile(t, func() {
		printProfile(gate.Profile{Passed: true, Results: []gate.Result{pass}}, false, false, false, false)
	})
	if strings.Contains(out, "failure(s)") {
		t.Errorf("with no failure and no divergence there is no findings heading:\n%s", out)
	}
}

func TestMaturationNamesTheCleanInformativeGates(t *testing.T) {
	t.Run("CGPCH-B83: A clean informative gate is named as ready to become blocking", func(t *testing.T) {})
	englishOutput(t)
	clean := profileOf(gate.GateSummary{Gate: "lint", Pass: 3})
	out := captureStdout(t, func() { rememberMaturation(clean, false) })
	if !strings.Contains(out, "1 informative gate(s) CLEAN") || !strings.Contains(out, "lint") {
		t.Errorf("a clean informative gate must be named as ready to become blocking:\n%s", out)
	}
	blocking := profileOf(gate.GateSummary{Gate: "lint", Pass: 3, Blocking: true})
	if out := captureStdout(t, func() { rememberMaturation(blocking, false) }); out != "" {
		t.Errorf("with no gate to promote nothing is said:\n%s", out)
	}
}

// The limits of the list break, each at its boundary.
func TestListBreakBoundaries(t *testing.T) {
	t.Run("CGPCH-B63: A long list of items breaks one per line", func(t *testing.T) {})
	item := func(n int, c string) string { return strings.Repeat(c, n) }
	// four tokens of 26 make exactly 110 characters: not longer than the threshold
	at := strings.Join([]string{item(26, "a"), item(26, "b"), item(26, "c"), item(26, "d")}, ", ")
	if len([]rune(at)) != listBreakThreshold {
		t.Fatalf("fixture is %d runes", len([]rune(at)))
	}
	if strings.Contains(breakOccurrences(at), "\n") {
		t.Errorf("a line of exactly %d characters must not break", listBreakThreshold)
	}
	// four tokens of 27: longer, and four items is enough
	four := strings.Join([]string{item(27, "a"), item(27, "b"), item(27, "c"), item(27, "d")}, ", ")
	if strings.Count(breakOccurrences(four), "\n") != 3 {
		t.Errorf("four items over the threshold must break one per line:\n%s", breakOccurrences(four))
	}
	// half of the items with an inner space is not "most of them without"
	half := strings.Join([]string{item(27, "a"), item(27, "b"), "some words " + item(20, "c"), "more words " + item(20, "d")}, ", ")
	if strings.Contains(breakOccurrences(half), "\n") {
		t.Errorf("a line whose items are only half tokens must not break:\n%s", breakOccurrences(half))
	}
}

// The SCENARIOS of the `timing-metrics` flag (`flags/timing-metrics.flag.md`).
//
// The flag governs whether `check` measures and prints the time per gate. The three
// scenarios are here, each with its code in a subtest NAME: that is how `flag-covered`
// recognises them as proven once the execution is ingested.
//
// `--timing` was born to find what makes a scan expensive, and it found it: `docs-fresh`
// was 97% of a 6m49s run. But it was born with no test at all, and it was `flag-covered`
// itself that charged it — the first work the flag axis found.

// profileWithTime builds a Profile with measured time, which is what `printTiming` reads.
func profileWithTime() gate.Profile {
	return gate.Profile{
		ByGate: map[string]gate.GateSummary{
			"docs-fresh": {Gate: "docs-fresh", Pass: 3, Duracao: 900 * time.Millisecond, Pior: 800 * time.Millisecond},
			"build":      {Gate: "build", Pass: 1, Duracao: 50 * time.Millisecond, Pior: 50 * time.Millisecond},
		},
		Results: []gate.Result{
			{Gate: "docs-fresh", Target: "a.spec.md", Duracao: 800 * time.Millisecond},
			{Gate: "build", Target: "b.go", Duracao: 50 * time.Millisecond},
		},
	}
}

// TMMTT-G01 — the value is `off`: check prints only the verdicts, and measures NO time.
//
// The proof is the absence: with the flag off neither the timing header nor the target
// list may print. A test that only checked "nothing broke" would pass with the whole
// table on screen.
func TestTimingG01_offPrintsNoTiming(t *testing.T) {
	t.Run("TMMTT-G01: with the flag off, check prints no timing at all", func(t *testing.T) {})
	// It confronts the VARIABLE the command reads, not a literal: `if off := false` would
	// be a tautology — it would pass with `printTiming` called unconditionally in
	// production, which is exactly the regression this scenario exists to catch.
	cmd := newCheckCmd()
	if err := cmd.Flags().Parse([]string{"--timing=false"}); err != nil {
		t.Fatal(err)
	}

	on, err := cmd.Flags().GetBool("timing")
	if err != nil {
		t.Fatal(err)
	}
	// The PRODUCTION function, not a copy of the condition: `RunE` calls exactly this.
	out := capturaSaida(t, func() { reportTiming(on, profileWithTime()) })
	if out != "" {
		t.Errorf("with the flag `off` check printed timing:\n%s", out)
	}
}

// TMMTT-G02 — the value is `on`: check also prints time per gate, and the slowest
// targets.
//
// Both blocks are charged, not just one: the per-gate header and the target list answer
// different questions ("which gate costs" and "which file costs"), and it was the second
// that pointed at `fnSize` reading ~43,000 files.
func TestTimingG02_onPrintsTimePerGateAndTargets(t *testing.T) {
	t.Run("TMMTT-G02: with the flag on, check prints time per gate and the slowest targets", func(t *testing.T) {})
	cmd := newCheckCmd()
	if err := cmd.Flags().Parse([]string{"--timing"}); err != nil {
		t.Fatal(err)
	}

	on, err := cmd.Flags().GetBool("timing")
	if err != nil {
		t.Fatal(err)
	}
	out := capturaSaida(t, func() { reportTiming(on, profileWithTime()) })
	if out == "" {
		t.Fatal("with the flag `on` check printed nothing")
	}
	for _, want := range []string{"docs-fresh", "build"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output does not name the gate %q:\n%s", want, out)
		}
	}
	// The most expensive individual TARGET — the block the per-gate average does not show.
	if !strings.Contains(out, "a.spec.md") {
		t.Errorf("the output does not list the slowest target:\n%s", out)
	}
	// And the most expensive comes first: the order is what makes the table actionable.
	if strings.Index(out, "docs-fresh") > strings.Index(out, "build") {
		t.Errorf("the most expensive gate did not come first:\n%s", out)
	}
}

// TMMTT-G03 — the value is ABSENT: the same as `off`. Measuring is opt-in, never a
// default cost.
//
// It is the scenario `flag-scenarios-complete` charges and the one nobody writes. It
// matters here for a concrete reason: an inverted default would raise no error at all — it
// would just spend everyone's time, forever, in silence.
func TestTimingG03_absentMeansTheDefaultWhichIsOff(t *testing.T) {
	t.Run("TMMTT-G03: with the flag absent, the declared default holds — measuring is opt-in", func(t *testing.T) {})
	// The absence of the VALUE is the absence of the flag on the command line. Parsing an
	// argv without `--timing` leaves the flag in the state the scenario describes — and it
	// is that state, not a literal, that the call site reads.
	cmd := newCheckCmd()
	if err := cmd.Flags().Parse([]string{}); err != nil {
		t.Fatal(err)
	}

	on, err := cmd.Flags().GetBool("timing")
	if err != nil {
		t.Fatal(err)
	}
	out := capturaSaida(t, func() { reportTiming(on, profileWithTime()) })
	if out != "" {
		t.Errorf("without `--timing` check measured and printed — measuring must be opt-in:\n%s", out)
	}
	// And the DEFAULT declared in cobra must be the same. It is the other half of the
	// scenario: the block above proves the behaviour with the value absent, and this one
	// proves that absent is really what the command delivers when nobody passes `--timing`.
	f := newCheckCmd().Flags().Lookup("timing")
	if f == nil {
		t.Fatal("the `--timing` flag disappeared from the command")
	}
	if f.DefValue != "false" {
		t.Errorf("the default of `--timing` is %q — measuring stopped being opt-in", f.DefValue)
	}
}

// timingTable prints the time table of three gates: one with a target of every verdict,
// one with five targets and one with a single target.
func timingTable(t *testing.T) string {
	t.Helper()
	englishOutput(t)
	p := gate.Profile{
		ByGate: map[string]gate.GateSummary{
			"alpha-long-name": {Gate: "alpha-long-name", Pass: 1, Fail: 2, Skip: 3, Pending: 4, Judge: 5, Duracao: 900 * time.Millisecond, Pior: 300 * time.Millisecond},
			"b":               {Gate: "b", Pass: 5, Duracao: 100 * time.Millisecond, Pior: 50 * time.Millisecond},
			"one":             {Gate: "one", Pass: 1, Duracao: 500 * time.Millisecond, Pior: 500 * time.Millisecond},
		},
		// the slowest target belongs to the gate whose name sorts last
		Results: []gate.Result{
			{Gate: "b", Target: "x.go", Duracao: 50 * time.Millisecond},
			{Gate: "alpha-long-name", Target: "y.go", Duracao: 300 * time.Millisecond},
			{Gate: "one", Target: "z.go", Duracao: 500 * time.Millisecond},
		},
	}
	return capturaSaida(t, func() { printTiming(p) })
}

func TestTimingTableCountsAndAlignsTheTargets(t *testing.T) {
	t.Run("CGPCH-B79: The time table counts each gate's targets and aligns its columns", func(t *testing.T) {})
	out := timingTable(t)
	for _, want := range []string{
		// every verdict counts: 1+2+3+4+5
		"    alpha-long-name     900ms  15 targets  worst    300ms\n",
		// the name padded to the longest, the number to the widest
		"    b                   100ms   5 targets  worst     50ms\n",
		// one target: singular, and no worst time to compare
		"    one                 500ms   1 target\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestTimingListsTheSlowestTargetsFirst(t *testing.T) {
	t.Run("CGPCH-B80: The slowest targets are listed slowest first, and only when a time was recorded", func(t *testing.T) {})
	out := timingTable(t)
	z, y, x := strings.Index(out, "one @ z.go"), strings.Index(out, "alpha-long-name @ y.go"), strings.Index(out, "b @ x.go")
	if z < 0 || y < 0 || x < 0 || !(z < y && y < x) {
		t.Errorf("the targets must come slowest first (z.go, y.go, x.go):\n%s", out)
	}

	englishOutput(t)
	byGate := map[string]gate.GateSummary{"g": {Gate: "g", Pass: 1}}
	for name, results := range map[string][]gate.Result{
		"no result":        nil,
		"no time recorded": {{Gate: "g", Target: "a.go"}},
	} {
		out := capturaSaida(t, func() { printTiming(gate.Profile{ByGate: byGate, Results: results}) })
		if strings.Contains(out, "slowest targets") {
			t.Errorf("%s: the list of slowest targets must be left out:\n%s", name, out)
		}
	}
}

func TestTimingRoundsToWhatADecisionNeeds(t *testing.T) {
	t.Run("CGPCH-B81: Times are rounded to what a decision needs", func(t *testing.T) {})
	for d, want := range map[time.Duration]string{
		1234567890 * time.Nanosecond: "1.23s",
		1234567 * time.Nanosecond:    "1.2ms",
		1234 * time.Nanosecond:       "1µs",
	} {
		if got := arredonda(d); got != want {
			t.Errorf("%v rounds to %q, want %q", d, got, want)
		}
	}
}

// The race reported from a project running ingests in parallel with the check: the check
// read the map, an ingest wrote its signals, and the check wrote its whole copy back —
// the ingestion disappeared.
func TestRecordCheckKeepsWhatAnotherProcessWrote(t *testing.T) {
	t.Run("CGPCH-B84: The check's stamps do not erase what another process wrote meanwhile", func(t *testing.T) {})
	englishOutput(t)
	issue.UseFiles()
	root := qProject(t, "version: 2\nworkflow:\n  mode: manual\n", nil, nil)
	mapPath := filepath.Join(root, mapx.DefaultPath)
	base := &mapx.Graph{
		Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "s1"}, {ID: "a.go", Kind: mapx.KindCode, Rev: "c1"}},
		Edges: []mapx.Edge{{From: "a.spec.md", To: "a.go", Type: mapx.EdgeSpecifies}},
	}
	if err := mapx.Save(base, mapPath); err != nil {
		t.Fatal(err)
	}
	g, err := mapx.Load(mapPath) // what the check confronts
	if err != nil {
		t.Fatal(err)
	}
	if err := mapx.Update(mapPath, func(d *mapx.Graph) error { // an ingest, meanwhile
		d.RecordRunSeconds("a.go", "out/mutation.json", 3)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	p := gate.Profile{Results: []gate.Result{
		{Gate: "g", Target: "a.spec.md", Verdict: gate.Pass, Blocking: true},
		{Gate: "g", Target: "a.go", Verdict: gate.Pass, Blocking: true},
	}}
	captureStdout(t, func() {
		if err := recordCheck(root, mapPath, g, p, false, false); err != nil {
			t.Fatal(err)
		}
	})
	disk, err := mapx.Load(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	if disk.Edges[0].Stamp == nil || disk.Edges[0].Stamp.Verdict != "ok" {
		t.Errorf("the check's stamp reaches the map, got %+v", disk.Edges[0].Stamp)
	}
	for _, n := range disk.Nodes {
		if n.ID == "a.go" && (n.Signal == nil || n.Signal.SecondsBySuite["out/mutation.json"] != 3) {
			t.Errorf("the ingestion written meanwhile is kept, got %+v", n.Signal)
		}
	}
}

func TestCheck_indexOutsideARepository(t *testing.T) {
	t.Run("CGPCH-B85: The index flag reads what the commit records", func(t *testing.T) {})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "anchors.yaml"), []byte("version: 6\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--index"); err == nil || !strings.Contains(err.Error(), "read the git index") {
		t.Errorf("outside a repository --index fails saying so, got %v", err)
	}
}

const indexYAML = "version: 6\nlayers:\n  code:\n    pattern: \"src/*.ts\"\n    kind: code\ngates:\n  - name: updated-at-atual\n    check: updated-at-atual\n    on: [code]\n    blocking: true\n"

// indexRepo is a project (at `sub` below the repository's top when `below`) with two files
// committed in the past, dated as committed, and a map built from them.
func indexRepo(t *testing.T, below bool) (top, root string, git func(args ...string)) {
	t.Helper()
	top = t.TempDir()
	root = top
	if below {
		root = filepath.Join(top, "sub")
	}
	git = func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_DATE=2026-09-01T12:00:00", "GIT_COMMITTER_DATE=2026-09-01T12:00:00")
		if out, err := c.CombinedOutput(); err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
	}
	touchWrite(t, root, "anchors.yaml", indexYAML)
	for _, f := range []string{"src/screen.ts", "src/other.ts"} {
		touchWrite(t, root, f, "// @anchors\n//   updated_at: 2026-09-01\nexport const x = 1\n")
	}
	if err := exec.Command("git", "-C", top, "init", "-q").Run(); err != nil {
		t.Skip("no git")
	}
	git("add", ".")
	git("commit", "-qm", "base")
	cfg, err := config.Load(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	files, _ := scan.Walk(root, cfg)
	if err := mapx.Save(mapx.Build(files, cfg, gitmeta.AllCommitDates(root)), filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	return top, root, git
}

func updatedAtFails(out string) bool {
	return strings.Contains(out, "✗ [BLOCKS] updated-at-atual")
}

// The case reported from the reference app, simulated in each state a file can be in: the
// commit is judged by what it records, whatever the tree holds.
func TestCheckIndex_updatedAtJudgesTheCommit(t *testing.T) {
	t.Run("CGPCH-B87: Under --index the date is judged by what the commit records, in every staging state", func(t *testing.T) {})
	for _, below := range []bool{false, true} {
		_, root, git := indexRepo(t, below)
		// another session's edit, not staged
		touchWrite(t, root, "src/screen.ts", "// @anchors\n//   updated_at: 2026-09-01\nexport const x = 2 // elsewhere\n")
		touchWrite(t, root, "src/other.ts", "// @anchors\n//   updated_at: "+gitmeta.Today()+"\nexport const x = 3\n")
		git("add", "src/other.ts")

		_, out := runCheckInChild(t, "--root", root, "--changed", "src/screen.ts", "--no-record")
		if !updatedAtFails(out) {
			t.Errorf("below=%v: over the tree, the unstaged edit with an old date fails:\n%s", below, out)
		}
		for _, args := range [][]string{
			{"--changed", "src/screen.ts"},
			{"--all"},
		} {
			_, out := runCheckInChild(t, append([]string{"--root", root, "--index", "--no-record"}, args...)...)
			if updatedAtFails(out) {
				t.Errorf("below=%v %v: under --index the unstaged edit is not the commit's:\n%s", below, args, out)
			}
		}

		// partly staged: the commit itself changes the file, with the old date
		touchWrite(t, root, "src/screen.ts", "// @anchors\n//   updated_at: 2026-09-01\nexport const x = 4 // staged\n")
		git("add", "src/screen.ts")
		touchWrite(t, root, "src/screen.ts", "// @anchors\n//   updated_at: "+gitmeta.Today()+"\nexport const x = 5 // and more, not staged\n")
		_, out = runCheckInChild(t, "--root", root, "--index", "--changed", "src/screen.ts", "--no-record")
		if !updatedAtFails(out) {
			t.Errorf("below=%v: a staged change with the old date fails, whatever the tree says:\n%s", below, out)
		}
	}
}

func TestCheckIndex_noScopeJudgesTheStaged(t *testing.T) {
	t.Run("CGPCH-B86: --index with no scope judges the staged files", func(t *testing.T) {})
	_, root, git := indexRepo(t, false)
	code, out := runCheckInChild(t, "--root", root, "--index", "--no-record")
	if code != 0 || !strings.Contains(out, i18n.T("verify.nothing_staged")) {
		t.Errorf("nothing staged says so, got %d:\n%s", code, out)
	}
	touchWrite(t, root, "src/other.ts", "// @anchors\n//   updated_at: 2026-09-01\nexport const x = 9\n")
	git("add", "src/other.ts")
	_, out = runCheckInChild(t, "--root", root, "--index", "--no-record")
	if !updatedAtFails(out) || !strings.Contains(out, "src/other.ts") {
		t.Errorf("with no scope the staged file is judged:\n%s", out)
	}
}

// Another session's untracked file in the map on disk — here gone from the tree too — is
// not the commit's: under --index no gate reads it.
func TestCheckIndex_absentFilesAreNotJudged(t *testing.T) {
	t.Run("CGPCH-B88: Under --index a file the index does not have is not judged", func(t *testing.T) {})
	_, root, _ := indexRepo(t, false)
	cfg, err := config.Load(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	touchWrite(t, root, "src/ghost.ts", "// @anchors\n//   updated_at: 2026-09-01\nexport const g = 1\n")
	files, _ := scan.Walk(root, cfg)
	if err := mapx.Save(mapx.Build(files, cfg, gitmeta.AllCommitDates(root)), filepath.Join(root, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "src/ghost.ts")); err != nil {
		t.Fatal(err)
	}
	_, out := runCheckInChild(t, "--root", root, "--all", "--no-record")
	if !strings.Contains(out, "src/ghost.ts") {
		t.Fatalf("over the tree the map's ghost is judged:\n%s", out)
	}
	_, out = runCheckInChild(t, "--root", root, "--all", "--no-record", "--index")
	if strings.Contains(out, "src/ghost.ts") {
		t.Errorf("under --index a file the index does not have is not judged:\n%s", out)
	}
}

func TestStagedMap_readsTheIndex(t *testing.T) {
	t.Run("CGPCH-B88: Under --index a file the index does not have is not judged", func(t *testing.T) {})
	_, root, git := indexRepo(t, false)
	mapPath := filepath.Join(root, mapx.DefaultPath)
	if stagedMap(root, mapPath) != nil {
		t.Fatal("a map the index does not hold is not the commit's")
	}
	git("add", mapx.DefaultPath)
	g, _ := mapx.Load(mapPath)
	g.Nodes = append(g.Nodes, mapx.Node{ID: "src/tree-only.ts", Kind: mapx.KindCode})
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	staged := stagedMap(root, mapPath)
	if staged == nil || staged.Node("src/tree-only.ts") != nil || staged.Node("src/screen.ts") == nil {
		t.Errorf("the staged map is the index's, not the tree's, got %+v", staged)
	}
	if stagedMap(root, filepath.Join(t.TempDir(), "elsewhere.yaml")) != nil {
		t.Error("a map outside the project is not the commit's")
	}
}

// A judgment gate kept for an independent reviewer is declared `when: [manual]`; a local
// `check --all` queued its questions anyway (reported from a project).
func TestFilterGatesLeavesManualOnlyGatesToTheManualPhase(t *testing.T) {
	t.Run("CGPCH-B89: A check with no phase leaves out a gate declared for manual alone", func(t *testing.T) {})
	gates := []config.Gate{{Name: "rule-fulfilled", When: []string{config.PhaseManual}}, {Name: "always"}}
	names := func(gs []config.Gate) []string {
		var out []string
		for _, g := range gs {
			out = append(out, g.Name)
		}
		return out
	}
	if got := names(filterGates(gates, "", "", false, "", gate.Waiver{})); strings.Join(got, ",") != "always" {
		t.Errorf("no phase: %v, want [always]", got)
	}
	if got := names(filterGates(gates, config.PhaseManual, "", false, "", gate.Waiver{})); strings.Join(got, ",") != "rule-fulfilled,always" {
		t.Errorf("--phase manual: %v, want both", got)
	}
}

func TestPrintReviewsDue_countsTheScope(t *testing.T) {
	t.Run("CGPCH-B90: The check says how many targets of its scope are to review", func(t *testing.T) {})
	cfg := &config.Config{Gates: []config.Gate{{Name: "rule-fulfilled", On: []string{"spec"}, Review: &config.Review{Ask: "look"}}}}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "r"}, {ID: "b.spec.md", Kind: mapx.KindSpec, Rev: "r"}}}
	out := captureStdout(t, func() { printReviewsDue(cfg, g, t.TempDir(), g.Nodes[:1]) })
	if !strings.Contains(out, "1 target(s) to review") || !strings.Contains(out, "anchors review --pending") {
		t.Errorf("one in scope is to review:\n%s", out)
	}
	if out := captureStdout(t, func() { printReviewsDue(&config.Config{}, g, t.TempDir(), g.Nodes) }); strings.TrimSpace(out) != "" {
		t.Errorf("nothing due prints nothing:\n%s", out)
	}
}

func TestPrintCatalogUndeclared(t *testing.T) {
	t.Run("CGPCH-B91: A full sweep names the catalog gates missing over the declared layers", func(t *testing.T) {})
	englishOutput(t)
	prev := config.SetGateCatalog(func() []config.Gate {
		return []config.Gate{{Name: "feature-test-match", On: []string{"feature"}}, {Name: "scenario-identity", On: []string{"feature"}}}
	})
	t.Cleanup(func() { config.SetGateCatalog(prev) })
	cfg := &config.Config{Layers: map[string]config.Layer{"feature": {Kind: "feature"}}}
	out := captureStdout(t, func() { printCatalogUndeclared(cfg) })
	if !strings.Contains(out, "feature-test-match") || !strings.Contains(out, "anchors doctor") {
		t.Errorf("the line names the missing gates and points to the doctor:\n%s", out)
	}
	none := &config.Config{Layers: map[string]config.Layer{"notes": {Kind: "note"}}}
	if out := captureStdout(t, func() { printCatalogUndeclared(none) }); strings.TrimSpace(out) != "" {
		t.Errorf("nothing missing prints nothing:\n%s", out)
	}
}

func TestCatalogLine_aGateLeftOutOfTheRunIsStillDeclared(t *testing.T) {
	t.Run("CGPCH-B92: A gate this run leaves out is still declared", func(t *testing.T) {})
	const base = "version: 2\nlayers:\n  features:\n    kind: feature\n    pattern: \"*.feature\"\n"
	files := map[string]string{"a.feature": "Feature: a\n"}
	graph := func() *mapx.Graph { return &mapx.Graph{Nodes: []mapx.Node{{ID: "a.feature", Kind: mapx.KindFeature}}} }
	count := func(yaml string) string {
		dir := qProject(t, yaml, files, graph())
		_, out := runCheckInChild(t, "--root", dir, "--all", "--no-record")
		m := regexp.MustCompile(`(\d+) catalog gate\(s\) cover`).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no catalog line:\n%s", out)
		}
		return m[1]
	}
	undeclared := count(base + "gates:\n  - name: non-empty\n    on: [feature]\n    check: non-empty\n")
	manual := count(base + "gates:\n  - name: non-empty\n    on: [feature]\n    check: non-empty\n" +
		"  - name: feature-test-match\n    on: [feature]\n    check: feature-test-match\n    when: [manual]\n")
	u, _ := strconv.Atoi(undeclared)
	m, _ := strconv.Atoi(manual)
	if m != u-1 {
		t.Errorf("declaring feature-test-match as manual-only must take it off the line: %d undeclared, %d with it declared", u, m)
	}
}

func TestPrintCatalogUndeclared_leavesAGateThatWouldOnlyWait(t *testing.T) {
	t.Run("CGPCH-B93: The catalog line leaves out a gate that would only wait for its premise", func(t *testing.T) {})
	englishOutput(t)
	prev := config.SetGateCatalog(func() []config.Gate {
		return []config.Gate{{Name: "feature-test-match", On: []string{"feature"}},
			{Name: "testid-gate", On: []string{"feature"}, Presupposes: []string{"derived.test_handle"}}}
	})
	t.Cleanup(func() { config.SetGateCatalog(prev) })
	cfg := &config.Config{Layers: map[string]config.Layer{"feature": {Kind: "feature"}}}
	out := captureStdout(t, func() { printCatalogUndeclared(cfg) })
	if !strings.Contains(out, "1 catalog gate(s)") || strings.Contains(out, "testid-gate") {
		t.Errorf("only the gate that would measure is named:\n%s", out)
	}
}

func TestKeepFixedEvidence(t *testing.T) {
	t.Run("CGPCH-B94: The files check --fix repaired keep their evidence, the line-level signals only when no line moved", func(t *testing.T) {})
	dir := t.TempDir()
	write := func(rel, body string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.ts", "import x from './b' // @dep: BBBBB\n")
	write("b.ts", "// @used-by: AAAAA\nexport default 1\n")
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "a.ts", Kind: mapx.KindCode, Rev: "olda", EvidenceRev: "oldea", Signal: &mapx.TestSignal{ProvenCodes: []string{"X-B01"}, AtRev: "olda"}},
		{ID: "b.ts", Kind: mapx.KindCode, Rev: "oldb", Signal: &mapx.TestSignal{ProvenCodes: []string{"X-B02"}, AtRev: "oldb"}},
	}}
	mapPath := filepath.Join(dir, mapx.DefaultPath)
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	fixes := []gate.FixResult{{Gate: "dep-declared", Target: "a.ts", Fixed: true}, {Gate: "used-by-declared", Target: "b.ts", Fixed: true, LinesMoved: true}, {Gate: "x", Target: "c.ts"}}
	if n := keepFixedEvidence(dir, mapPath, fixes, &config.Config{}); n != 2 {
		t.Fatalf("both repaired files keep their evidence, got %d", n)
	}
	got, err := mapx.Load(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a.ts", "b.ts"} {
		n := got.Node(id)
		if n.SignalStale() || len(n.EvidenceKept) != 1 {
			t.Errorf("%s: the proof is at the repaired content, with the declaration: %+v", id, n)
		}
	}
	// The evidence revisions follow the repaired content, or the next rebuild drops what was kept.
	if e := scan.EvidenceOf("code", "a.ts", []byte("import x from './b' // @dep: BBBBB\n"), &config.Config{}); evidenceOf(got.Node("a.ts")) != e.Rev {
		t.Errorf("the evidence revision is the repaired content's: got %+v, want %q", got.Node("a.ts"), e.Rev)
	}
	if !got.Node("b.ts").EvidenceKept[0].Lines == false || got.Node("a.ts").EvidenceKept[0].Lines != true {
		t.Errorf("line-level signals go only where no line moved: a=%v b=%v", got.Node("a.ts").EvidenceKept[0].Lines, got.Node("b.ts").EvidenceKept[0].Lines)
	}
}

// evidenceOf is the node's evidence revision: its own, or its revision when it has nothing to
// leave out.
func evidenceOf(n *mapx.Node) string {
	if n.EvidenceRev != "" {
		return n.EvidenceRev
	}
	return n.Rev
}

// Committing the progress file answered "not governed by the Structure" (reported from a project) —
// and, in a project whose doc layer takes every .md, "governed but not in the map", which bars
// the commit for good: `map build` never adds it.
func TestSelectNodes_ownFiles(t *testing.T) {
	t.Run("CGPCH-B95: Anchors' own files in a change have nothing to confront", func(t *testing.T) {})
	dir := t.TempDir()
	if err := progress.Update(dir, "", func(f *progress.File) error { _, err := f.AddDemand("A", ""); return err }); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, mapx.DefaultPath), []byte("version: 9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, mapx.SignalsFile), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := governanceConfig() // its doc layer takes every .md, the progress file's name included
	g := &mapx.Graph{}
	for _, changed := range [][]string{{progress.FileName}, {progress.FileName, mapx.DefaultPath, mapx.SignalsFile}} {
		_, _, err := selectNodes(g, cfg, false, changed, dir)
		var nr errNotGoverned
		if !errors.As(err, &nr) || !nr.own || !strings.Contains(err.Error(), "Anchors' own file") {
			t.Errorf("%v: Anchors' own files, nothing to confront — got %v", changed, err)
		}
	}
	os.MkdirAll(filepath.Join(dir, "src", "hooks"), 0o755)
	os.WriteFile(filepath.Join(dir, "src", "hooks", "a.ts"), []byte("x"), 0o644)
	if _, _, err := selectNodes(g, cfg, false, []string{progress.FileName, "src/hooks/a.ts"}, dir); err == nil || strings.Contains(err.Error(), "own file") {
		t.Errorf("a governed file outside the map still fails beside them: %v", err)
	}
	b, _ := os.ReadFile(progress.Path(dir))
	os.WriteFile(progress.Path(dir), []byte(strings.Replace(string(b), "— A", "— B", 1)), 0o644)
	var err error
	out := capturaSaida(t, func() { _, _, err = selectNodes(g, cfg, false, []string{progress.FileName}, dir) })
	var nr errNotGoverned
	if !strings.Contains(out, "⚠ anchors.progress.md:") || !errors.As(err, &nr) || !nr.own {
		t.Errorf("a hand edit is a warning, not a failure: %v\n%s", err, out)
	}
	os.Remove(progress.Path(dir))
	if err := progress.Update(dir, "", func(f *progress.File) error { _, err := f.AddDemand("Gone", "plans/gone.md"); return err }); err != nil {
		t.Fatal(err)
	}
	out = capturaSaida(t, func() { _, _, err = selectNodes(g, cfg, false, []string{progress.FileName}, dir) })
	if !strings.Contains(out, "GNOEX develops plans/gone.md, which does not exist") || !errors.As(err, &nr) || !nr.own {
		t.Errorf("a demand whose plan is gone is a warning, not a failure: %v\n%s", err, out)
	}
}

func TestFindingsPointToTheGateGuide(t *testing.T) {
	t.Run("CGPCH-B96: The findings point to the gate's guide", func(t *testing.T) {})
	block := gate.Result{Gate: "g1", Target: "a.go", Verdict: gate.Fail, Blocking: true, Detail: "broken"}
	out := captureProfile(t, func() {
		printProfile(gate.Profile{Results: []gate.Result{block}, Failures: []gate.Result{block}}, false, false, false, false)
	})
	if !strings.Contains(out, "→ `anchors guide gates g1` explains a gate") {
		t.Errorf("the findings point to the gate's guide:\n%s", out)
	}
	pass := gate.Result{Gate: "g", Target: "a.go", Verdict: gate.Pass}
	out = captureProfile(t, func() {
		printProfile(gate.Profile{Passed: true, Results: []gate.Result{pass}}, false, false, false, false)
	})
	if strings.Contains(out, "anchors guide gates") {
		t.Errorf("no finding, no line:\n%s", out)
	}
}

func TestPrintSkips_byGateAndReason(t *testing.T) {
	t.Run("CGPCH-B97: --show-skips lists every indeterminate by gate and reason", func(t *testing.T) {})
	var results []gate.Result
	for i := 0; i < 50; i++ {
		results = append(results, gate.Result{Gate: "g", Target: fmt.Sprintf("ok%02d.spec.md", i), Verdict: gate.Pass})
	}
	results = append(results,
		gate.Result{Gate: "testid-consistent", Target: "b.spec.md", Verdict: gate.Skip, Detail: "the unit exposes no handle\nmore"},
		gate.Result{Gate: "testid-consistent", Target: "a.spec.md", Verdict: gate.Skip, Detail: "the unit exposes no handle"},
		gate.Result{Gate: "testid-consistent", Target: "c.spec.md", Verdict: gate.Skip},
	)
	p := gate.Profile{Results: results, ByGate: map[string]gate.GateSummary{"testid-consistent": {Gate: "testid-consistent", Skip: 3}}, Passed: true}
	out := captureProfile(t, func() { printProfile(p, false, false, true, false) })
	want := "  ~ testid-consistent\n      2 × the unit exposes no handle\n          a.spec.md\n          b.spec.md\n      1 × (no reason given by the gate)\n          c.spec.md\n"
	if !strings.Contains(out, want) || !strings.Contains(out, "3 indeterminate (~), by gate and reason") {
		t.Errorf("by gate, by reason, commonest first, every address:\n%s", out)
	}
	if out := captureProfile(t, func() { printProfile(p, false, false, false, false) }); strings.Contains(out, "a.spec.md") {
		t.Errorf("without the flag a large scan lists no indeterminate:\n%s", out)
	}
}

func TestWarnGatesWithoutTarget_partialScan(t *testing.T) {
	t.Run("CGPCH-B98: A partial scan does not say a gate with targets in the map has nothing to measure", func(t *testing.T) {})
	englishOutput(t)
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec}}}
	gates := []config.Gate{
		{Name: "needs-mark", On: []string{"spec"}, Requires: "@no-test"},
		{Name: "on-features", On: []string{"feature"}},
	}
	partial := captureStdout(t, func() { warnGatesWithoutTarget(gates, gate.Profile{}, g, false) })
	if strings.Contains(partial, "needs-mark") || !strings.Contains(partial, "on-features") {
		t.Errorf("a partial scan names only the gate no node of the map reaches:\n%s", partial)
	}
	full := captureStdout(t, func() { warnGatesWithoutTarget(gates, gate.Profile{}, g, true) })
	if !strings.Contains(full, "needs-mark") || !strings.Contains(full, "on-features") {
		t.Errorf("the full scan names both:\n%s", full)
	}
}

// A spec names its unit's layer in the header; the pieces that layer's override puts
// elsewhere enter by that layer, as the map derives them — not by the spec's own layer.
func TestImpactOfAHeaderLayerSpecBringsItsOverriddenPieces(t *testing.T) {
	t.Run("CGPCH-B99: A spec whose header names its unit's layer brings the pieces that layer's override names", func(t *testing.T) {})
	cfg := &config.Config{
		Layers: map[string]config.Layer{
			"handler": {Pattern: "svc/*/*.go", Kind: "code"},
			"spec":    {Pattern: "**/*.spec.md", Kind: "spec"},
		},
		Derived: &config.Derived{
			Files: map[string]config.Padroes{"test": {"{{dir}}/{{name}}.test.{{ext}}"}},
			Overrides: []config.DerivedOverride{
				{When: "handler", Files: map[string]config.Padroes{"test": {"{{dir}}/tests/{{name}}_test.go"}}},
			},
		},
	}
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "svc/id/get.spec.md", Kind: mapx.KindSpec},
		{ID: "svc/id/tests/get_test.go", Kind: mapx.KindTest},
	}}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "svc", "id"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "svc", "id", "get.spec.md"), []byte("<!-- @anchors\n  code: GTPRF\n  layer: handler\n-->\n# Get\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ids, err := impactOf(g, cfg, filepath.Join(root, "svc", "id", "get.spec.md"), root, newSelection(g, root))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(ids, " "), "svc/id/tests/get_test.go") {
		t.Errorf("the test the handler's override names is in the spec's impact: %v", ids)
	}
}

func TestJudgmentGuides_aGuideReadFromAURL(t *testing.T) {
	t.Run("CGPCH-B27: The judgment brief carries the question and the guide", func(t *testing.T) {})
	t.Run("CGPCH-E08: A judgment gate's guide URL that answers nothing fails the check", func(t *testing.T) {})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/develop/SPEC.md" {
			_, _ = w.Write([]byte("# spec ruler"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	cfg := &config.Config{Gates: []config.Gate{{Name: "spec-review", Measures: "judgment", Guide: srv.URL + "/{{branch|develop}}/SPEC.md", Ask: "?"}}}
	guides, _, err := judgmentGuides(t.TempDir(), cfg)
	if err != nil || guides["spec-review"] != srv.URL+"/develop/SPEC.md" {
		t.Fatalf("the guide is named by the URL that answered: %v %v", guides, err)
	}
	cfg.Gates[0].Guide = srv.URL + "/{{branch|develop}}/NOPE.md"
	if _, _, err := judgmentGuides(t.TempDir(), cfg); err == nil || !strings.Contains(err.Error(), "gate spec-review, guide") {
		t.Errorf("a guide URL that answers nothing: %v", err)
	}
}

func TestCheckTakesTheFilesAfterItsFlags(t *testing.T) {
	t.Run("CGPCH-B101: The files after the flags join --changed", func(t *testing.T) {})
	t.Run("CGPCH-E09: An argument that names no file is refused, naming it", func(t *testing.T) {})
	englishOutput(t)
	dir := qProject(t, judgmentYAML, map[string]string{"a.go": "package a\n", "b.go": "package a\n"},
		&mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}, {ID: "b.go", Kind: mapx.KindCode}}})
	// Measured on a project: `--changed a b c` judged a alone and read green.
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--no-record", "--changed", "a.go", "b.go")
	if err != nil && strings.Contains(err.Error(), "name no file") {
		t.Fatalf("a file after --changed's value joins the list, got %v", err)
	}
	if !strings.Contains(out, "check --changed (2 files) — 2 nodes") {
		t.Errorf("both files are judged:\n%s", out)
	}
	out, err = runQ(t, newCheckCmd(), "--root", dir, "--no-record", "--changed", "a.go", "b.go", "ghost.go")
	if err == nil || !strings.Contains(err.Error(), "1 argument(s) name no file: ghost.go") {
		t.Errorf("an argument that names no file is refused, naming it; got %v", err)
	}
	if strings.Contains(out, "nodes,") {
		t.Errorf("nothing is judged when an argument would be dropped:\n%s", out)
	}
	t.Run("CGPCH-B131: The map and its signals among the files are skipped, even when only the index holds them", func(t *testing.T) {})
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--no-record", "--changed", "a.go", "anchors.graph.yaml", "anchors.signals.d/20261223T202451Z-a96f54cf.jsonl"); err != nil && strings.Contains(err.Error(), "name no file") {
		t.Errorf("the map's own files are skipped, not refused: %v", err)
	}
}

func TestCheckShowsAwaitedDecisionsApart(t *testing.T) {
	t.Run("CGPCH-B100: Awaited decisions show in their own column and list, with who decides, apart from the divergences", func(t *testing.T) {})
	englishOutput(t)
	yaml := func(extra string) string {
		return "version: 2\nlayers:\n  spec:\n    kind: spec\n    pattern: \"*.spec.md\"\ngates:\n" +
			"  - name: open-questions-resolved\n    check: open-questions-resolved\n    on: [spec]\n    blocking: true\n" + extra
	}
	spec := "# A\n\n## Open Decisions\n\n| Code | Question | Who decides | Becomes |\n| --- | --- | --- | --- |\n" +
		"| `ABCDE-Q01` | Which time zone does the due date use? | Product | |\n"
	files := map[string]string{"a.spec.md": spec}
	graph := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.spec.md", Kind: mapx.KindSpec}}}

	dir := qProject(t, yaml(""), files, graph)
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--full")
	if err == nil {
		t.Errorf("on a blocking gate the awaited decision bars:\n%s", out)
	}
	for _, want := range []string{"⏸1", "⏸  awaiting a decision", "⏸ 1 awaiting a person's decision", "⏸ [BLOCKS] open-questions-resolved @ a.spec.md", "decides: Product"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "⚠1") {
		t.Errorf("an awaited decision is no divergence:\n%s", out)
	}

	dir = qProject(t, yaml("    severity:\n      awaiting: inform\n"), files, graph)
	out, err = runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--full")
	if err != nil {
		t.Errorf("lowered to inform, the check passes: %v\n%s", err, out)
	}
	if !strings.Contains(out, "⏸ [informative] open-questions-resolved @ a.spec.md") || !strings.Contains(out, "not counted as divergences") {
		t.Errorf("and still lists it, and says so under the verdict:\n%s", out)
	}
}

func TestCheckSaysTheWaiversThatSparedNothing(t *testing.T) {
	t.Run("CGPCH-B102: The check says each waiver restricted to a target that spared nothing, naming what passed without it, or that it names no target confronted", func(t *testing.T) {})
	disp, _ := gate.ParseWaiver("evidence-fresh@AAAAA=heavy suite later,evidence-fresh@BBBBB=heavy suite later,evidence-fresh@CCCCC=heavy suite later")
	results := []gate.Result{
		{Gate: "evidence-fresh", Target: "a.test.ts", Verdict: gate.Skip, WaivedBy: "evidence-fresh@AAAAA", Spared: true},
		{Gate: "evidence-fresh", Target: "b.test.ts", Verdict: gate.Pass, WaivedBy: "evidence-fresh@BBBBB"},
	}
	out := captureStdout(t, func() {
		printIdleWaivers(disp, results, []config.Gate{{Name: "evidence-fresh"}})
	})
	if strings.Contains(out, "@AAAAA") || !strings.Contains(out, "[skip-evidence-fresh@BBBBB]") || !strings.Contains(out, "b.test.ts") || !strings.Contains(out, "[skip-evidence-fresh@CCCCC]") {
		t.Errorf("the waiver that spared is not said; the other two are:\n%s", out)
	}
}

func TestCheckTakesTheBranchOverride(t *testing.T) {
	t.Run("CGPCH-B103: The check takes the override of the branch it confronts — $ANCHORS_BRANCH, a pull request's base, the branch pushed or checked out — and says it", func(t *testing.T) {})
	englishOutput(t)
	yaml := "version: 2\nlayers:\n  code:\n    kind: code\n    pattern: \"*.go\"\ngates:\n" +
		"  - name: cheap\n    on: [code]\n    blocking: true\n    run: \"true\"\n" +
		"  - name: costly\n    on: [code]\n    blocking: true\n    run: \"false\"\n" +
		"branch_overrides:\n  \"feat/*\":\n    only_gates: [cheap]\n"
	dir := qProject(t, yaml, checkFiles(), checkGraph())
	for _, v := range []string{"GITHUB_BASE_REF", "GITHUB_REF_NAME"} {
		t.Setenv(v, "")
	}
	t.Setenv("ANCHORS_BRANCH", "feat/agent-1")
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record")
	if err != nil || !strings.Contains(out, `branch feat/agent-1 takes branch_overrides "feat/*": 1 of 2 gates run`) || strings.Contains(out, "costly") {
		t.Errorf("a feature branch runs the cheap gate alone: %v\n%s", err, out)
	}
	t.Setenv("ANCHORS_BRANCH", "")
	t.Setenv("GITHUB_BASE_REF", "develop")
	t.Setenv("GITHUB_REF_NAME", "feat/agent-1")
	if out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record"); err == nil || strings.Contains(out, "branch_overrides") {
		t.Errorf("a pull request into develop is confronted by develop's gates, whole: %v\n%s", err, out)
	}
}

func TestCheckChangedClimbsNoFurtherWhenTheEvidenceHeld(t *testing.T) {
	t.Run("CGPCH-B104: A changed file whose evidence is the one it had at HEAD — a header's date, a comment — brings its dependents into the scope and climbs no further", func(t *testing.T) {})
	englishOutput(t)
	yaml := "version: 2\ndialects:\n  go:\n    family: go\n    loop: '\\bfor\\b'\n    comments:\n      - files: \"**/*.go\"\n        line: [\"//\"]\n" +
		"layers:\n  code:\n    kind: code\n    pattern: \"*.go\"\n    dialect: go\ngates:\n  - name: present\n    on: [code]\n    run: \"true\"\n"
	g := &mapx.Graph{
		Nodes: []mapx.Node{{ID: "fmt.go", Kind: mapx.KindCode}, {ID: "screen.go", Kind: mapx.KindCode}, {ID: "top.go", Kind: mapx.KindCode}},
		Edges: []mapx.Edge{
			{From: "screen.go", To: "fmt.go", Type: mapx.EdgeDependsOn},
			{From: "top.go", To: "screen.go", Type: mapx.EdgeDependsOn},
		},
	}
	files := map[string]string{"fmt.go": "package a\n\n// formats\nconst x = 1\n", "screen.go": "package a\n", "top.go": "package a\n"}
	dir := qProject(t, yaml, files, g)
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "t")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@t")
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	writeQ(t, dir, "fmt.go", "package a\n\n// formats money, used by the screen\nconst x = 1\n")
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--changed", "fmt.go", "--no-record")
	if err != nil || !strings.Contains(out, "— 2 nodes") {
		t.Errorf("a comment changed: the file and the dependent one step up, not the one above:\n%s", out)
	}
	writeQ(t, dir, "fmt.go", "package a\n\nconst x = 2\n")
	out, err = runQ(t, newCheckCmd(), "--root", dir, "--changed", "fmt.go", "--no-record")
	if err != nil || !strings.Contains(out, "— 3 nodes") {
		t.Errorf("the code changed: every dependent:\n%s", out)
	}
}

func TestCheckTakesAFolder(t *testing.T) {
	t.Run("CGPCH-B105: A folder after the flags names the governed files it holds — the map's files inside it", func(t *testing.T) {})
	englishOutput(t)
	files := map[string]string{"src/a.go": "package a\n", "src/b.go": "package a\n", "other/c.go": "package a\n"}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "src/a.go", Kind: mapx.KindCode}, {ID: "src/b.go", Kind: mapx.KindCode}, {ID: "other/c.go", Kind: mapx.KindCode}}}
	yaml := "version: 2\nlayers:\n  code:\n    kind: code\n    pattern: \"**/*.go\"\ngates:\n  - name: present\n    on: [code]\n    run: \"true\"\n"
	dir := qProject(t, yaml, files, g)
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--no-record", "src")
	if err != nil || !strings.Contains(out, "--changed (2 files)") {
		t.Errorf("%v\n%s", err, out)
	}
}

// baseRepo is a repository where develop stayed at the first commit, production took a.go, and
// hotfix/x left production and changed b.go and c.go in two commits.
func baseRepo(t *testing.T) string {
	t.Helper()
	englishOutput(t)
	for _, k := range []string{"GITHUB_BASE_REF", "GITHUB_HEAD_REF", "GITHUB_REF_NAME"} {
		t.Setenv(k, "")
	}
	yaml := "version: 2\nlayers:\n  code:\n    kind: code\n    pattern: \"*.go\"\ngates:\n  - name: present\n    on: [code]\n    run: \"true\"\n" +
		"branch_flow:\n  merges:\n    review: [develop, \"hotfix/*\"]\n    production: [review, \"hotfix/*\"]\n    develop: [review, production, \"hotfix/*\", \"feat/*\"]\n"
	files := map[string]string{"a.go": "package a\n", "b.go": "package a\n", "c.go": "package a\n", "d.go": "package a\n"}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}, {ID: "b.go", Kind: mapx.KindCode}, {ID: "c.go", Kind: mapx.KindCode}, {ID: "d.go", Kind: mapx.KindCode}}}
	dir := qProject(t, yaml, files, g)
	gitIn(t, dir, "init", "-q", "-b", "develop")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "first")
	gitIn(t, dir, "checkout", "-q", "-b", "production")
	writeQ(t, dir, "a.go", "package a\n\nconst A = 1\n")
	gitIn(t, dir, "commit", "-qam", "production")
	gitIn(t, dir, "checkout", "-q", "-b", "hotfix/x")
	writeQ(t, dir, "b.go", "package a\n\nconst B = 1\n")
	gitIn(t, dir, "commit", "-qam", "fix b")
	writeQ(t, dir, "c.go", "package a\n\nconst C = 1\n")
	gitIn(t, dir, "commit", "-qam", "fix c")
	return dir
}

func TestCheckBaseAutoTakesTheBaseTheBranchLeft(t *testing.T) {
	t.Run("CGPCH-B106: --base auto takes the bases the branch_flow sends the branch to, and of several the one it left", func(t *testing.T) {})
	dir := baseRepo(t)
	cfg, err := config.Load(filepath.Join(dir, config.DefaultFile))
	if err != nil {
		t.Fatal(err)
	}
	bs, err := scopeFromBase(dir, cfg.BranchFlow, "auto", "")
	if err != nil {
		t.Fatal(err)
	}
	if bs.ref != "production" || strings.Join(bs.files, ",") != "b.go,c.go" || !strings.Contains(bs.said, "production is the one it left") {
		t.Errorf("hotfix/x left production, not develop (review does not exist): %+v", bs)
	}
	if !strings.Contains(bs.messages, "fix b") || strings.Contains(bs.messages, "first") {
		t.Errorf("the messages are the branch's commits: %q", bs.messages)
	}
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--base", "auto", "--no-record")
	if err != nil || !strings.Contains(out, "--changed (2 files)") {
		t.Errorf("the check judges the two files the hotfix changed: %v\n%s", err, out)
	}
}

func TestCheckBaseNamedByThePullRequestOrGiven(t *testing.T) {
	t.Run("CGPCH-B107: --base auto takes the base a pull request names, and a ref given is taken as is", func(t *testing.T) {})
	dir := baseRepo(t)
	t.Setenv("GITHUB_BASE_REF", "develop")
	bs, err := scopeFromBase(dir, nil, "auto", "")
	if err != nil || bs.ref != "develop" || strings.Join(bs.files, ",") != "a.go,b.go,c.go" {
		t.Errorf("the pull request into develop brings production's commit too: %+v %v", bs, err)
	}
	t.Setenv("GITHUB_BASE_REF", "")
	bs, err = scopeFromBase(dir, nil, "HEAD~1", "")
	if err != nil || strings.Join(bs.files, ",") != "c.go" {
		t.Errorf("a ref given: %+v %v", bs, err)
	}
}

func TestCheckBaseOffTheFlowJudgesTheLastCommit(t *testing.T) {
	t.Run("CGPCH-B108: A branch the flow sends nowhere is judged by its last commit, and said", func(t *testing.T) {})
	dir := baseRepo(t)
	cfg, _ := config.Load(filepath.Join(dir, config.DefaultFile))
	bs, err := scopeFromBase(dir, cfg.BranchFlow, "auto", "chore/y")
	if err != nil || strings.Join(bs.files, ",") != "c.go" || !strings.Contains(bs.said, `"chore/y" merges into no base`) {
		t.Errorf("%+v %v", bs, err)
	}
}

func TestCheckBaseRefusals(t *testing.T) {
	t.Run("CGPCH-E10: --base with another scope, or a base this clone does not have", func(t *testing.T) {})
	dir := baseRepo(t)
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--base", "auto", "--changed", "a.go", "--no-record"); err == nil || !strings.Contains(err.Error(), "does not go with --changed") {
		t.Errorf("--base with --changed: %v", err)
	}
	if _, err := scopeFromBase(dir, nil, "nowhere", ""); err == nil || !strings.Contains(err.Error(), "fetch-depth: 0") {
		t.Errorf("a base the clone does not have: %v", err)
	}
}

func TestCheckRunsTheImplicitGateUndeclared(t *testing.T) {
	t.Run("CNFGO-B93: An implicit gate runs undeclared, and a declaration of it rules", func(t *testing.T) {})
	englishOutput(t)
	prev := config.ImplicitGates
	config.ImplicitGates = []string{"code-conforms"}
	t.Cleanup(func() { config.ImplicitGates = prev })
	dir := qProject(t, checkYAML, checkFiles(), checkGraph())
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--full")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "code-conforms") || !strings.Contains(out, "3 nodes, 5 gates") {
		t.Errorf("check runs the implicit gate beside the declared ones:\n%s", out)
	}
}

// Reported from a project: a commit barred by a header waited forty minutes for the typecheck.
func TestFailFast(t *testing.T) {
	t.Run("CGPCH-B109: With fail-fast, the gates run cheapest group first and stop at the first group that blocks", func(t *testing.T) {})
	gates := []config.Gate{
		{Name: "sbom", Run: "syft", Cost: config.CostSlow},
		{Name: "header", Check: "header-valid"},
		{Name: "lint", Run: "eslint"},
		{Name: "slow-own", Check: "x", Cost: config.CostSlow},
	}
	var names []string
	for _, grp := range gateGroups(gates) {
		var n []string
		for _, g := range grp {
			n = append(n, g.Name)
		}
		names = append(names, strings.Join(n, "+"))
	}
	if got := strings.Join(names, " | "); got != "header | lint | sbom+slow-own" {
		t.Errorf("own checks, then fast tools, then the slow: %s", got)
	}
	var ran []string
	run := func(verdict map[string]gate.Result) func([]config.Gate) []gate.Result {
		return func(gs []config.Gate) []gate.Result {
			var out []gate.Result
			for _, g := range gs {
				ran = append(ran, g.Name)
				r, ok := verdict[g.Name]
				if !ok {
					r = gate.Result{Gate: g.Name, Verdict: gate.Pass}
				}
				out = append(out, r)
			}
			return out
		}
	}
	barred := map[string]gate.Result{"header": {Gate: "header", Verdict: gate.Fail, Action: config.ActionBlock}}
	out := capturaSaida(t, func() { runGates(gates, true, run(barred)) })
	if !slices.Equal(ran, []string{"header"}) || !strings.Contains(out, "3 costlier gate(s)") {
		t.Errorf("a blocking own check stops the run, saying how many were left: %v\n%s", ran, out)
	}
	ran = nil
	informs := map[string]gate.Result{"header": {Gate: "header", Verdict: gate.Fail, Action: config.ActionInform}}
	runGates(gates, true, run(informs))
	if len(ran) != 4 {
		t.Errorf("a failure that informs does not stop it: %v", ran)
	}
	ran = nil
	runGates(gates, false, run(barred))
	if len(ran) != 4 {
		t.Errorf("without fail-fast every gate runs: %v", ran)
	}
}

func TestResourceLines(t *testing.T) {
	t.Run("CGPCH-B110: The check says the resources past a declared limit", func(t *testing.T) {})
	root := t.TempDir()
	if err := disk.Save(root, disk.Snapshot{MeasuredAt: time.Now(), Root: root,
		Items: []disk.Item{{Name: "deps", Level: "build", Max: 10, Bytes: 100, Places: []disk.Place{{Path: "node_modules", Bytes: 100}}}}}); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Disk: &config.DiskWatch{WarnFree: config.Single("1KB"), Watch: []config.DiskItem{{Name: "deps"}}}}
	if l := resourceLines(root, cfg); len(l) != 1 || !strings.Contains(l[0], "deps") || !strings.Contains(l[0], "anchors load --disk") {
		t.Errorf("the output with where to look: %v", l)
	}
	if l := resourceLines(t.TempDir(), &config.Config{Disk: &config.DiskWatch{WarnFree: config.Single("1KB")}}); len(l) != 0 {
		t.Errorf("nothing past, nothing said: %v", l)
	}
}

func TestResourceLines_processPastAge(t *testing.T) {
	t.Run("CGPCH-B110: The check says the resources past a declared limit", func(t *testing.T) {})
	if runtime.GOOS == "windows" {
		t.Skip("the processes' folders are not read on Windows")
	}
	root := t.TempDir()
	c := exec.Command("sleep", "61")
	c.Dir = root
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	time.Sleep(1200 * time.Millisecond)
	cfg := &config.Config{Processes: &config.Processes{Watch: []config.ProcessWatch{{Name: "sleeper", Pattern: "sleep 61", MaxAge: "1s"}}}}
	found := false
	for _, l := range resourceLines(root, cfg) {
		found = found || strings.Contains(l, "sleeper pid")
	}
	if !found {
		t.Errorf("the process past its age is said: %v", resourceLines(root, cfg))
	}
}

func TestQueuedJudgmentsOf_onlyTheConfronted(t *testing.T) {
	t.Run("CGPCH-B111: An incremental check is barred only by its own targets' judgments", func(t *testing.T) {})
	root := t.TempDir()
	for _, f := range []string{"a.spec.md", "AGENTS.md"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tk := range []queue.Task{
		{ID: judgeTaskID("rule-fulfilled", "a.spec.md"), Changed: "a.spec.md", Kind: "judgment", Origin: "check", SuggestedNext: "review"},
		{ID: judgeTaskID("guidance-honored", "AGENTS.md"), Changed: "AGENTS.md", Kind: "judgment", Origin: "check", SuggestedNext: "review"},
	} {
		if _, err := queue.Enqueue(root, tk); err != nil {
			t.Fatal(err)
		}
	}
	judged := []gate.Result{{Gate: "rule-fulfilled", Target: "a.spec.md"}}
	if n := queuedJudgmentsOf(root, judged); n != 1 {
		t.Errorf("only the confronted target's judgment: %d", n)
	}
	if n := queuedJudgments(root); n != 2 {
		t.Errorf("the queue keeps both: %d", n)
	}
}

func TestLastCheck_keptAndRead(t *testing.T) {
	t.Run("CGPCH-B112: The last check is kept and read without running the gates", func(t *testing.T) {})
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	r := CheckReport{Protocol: CheckProtocol, Scope: "--all", Passed: false, Gates: []GateCounts{{Name: "g", Fail: 1}},
		Findings: []CheckFinding{{Gate: "g", Target: "a", Verdict: "fail", Blocks: true}}}
	keepLastCheck(root, true, r, time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC))

	js := captureStdout(t, func() {
		if err := printLastCheck(root, "all", true); err != nil {
			t.Errorf("read the kept check: %v", err)
		}
	})
	var lc LastCheck
	if err := json.Unmarshal([]byte(js), &lc); err != nil {
		t.Fatalf("the kept JSON parses: %v\n%s", err, js)
	}
	if lc.Protocol != CheckProtocol || lc.CheckedAt != "2026-12-12T10:00:00Z" || len(lc.Commit) != 40 || lc.Branch != "main" || lc.Scope != "--all" {
		t.Errorf("report with when, commit and branch: %+v", lc)
	}
	sum := captureStdout(t, func() { _ = printLastCheck(root, "", false) })
	if !strings.Contains(sum, lc.Commit[:9]) || !strings.Contains(sum, "main") || !strings.Contains(sum, "1 blocking") {
		t.Errorf("the summary names the commit, branch and blocking count: %s", sum)
	}
	var err error
	msg := captureStderr(t, func() { err = printLastCheck(root, "changed", true) })
	var ec common.ExitCode
	if !errors.As(err, &ec) || ec.Code != 4 || !strings.Contains(msg, "check-last-changed.json") || !strings.Contains(msg, "--changed") {
		t.Errorf("no kept check exits 4 saying how to make one: %v %s", err, msg)
	}
	if err := printLastCheck(root, "weekly", true); err == nil {
		t.Error("an unknown scope is refused")
	}
}

func TestEnqueueJudgments_rejudgmentsInBatches(t *testing.T) {
	t.Run("CGPCH-B113: A changed guide's judgments are queued a batch at a time", func(t *testing.T) {})
	root := t.TempDir()
	for _, f := range []string{"a.ts", "b.ts", "c.ts", "d.ts", "z.ts"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	two := 2
	cfg := &config.Config{JudgmentBatch: &two, Gates: []config.Gate{{Name: "atomic", Measures: "judgment"}}}
	var judged []gate.Result
	for _, tgt := range []string{"d.ts", "b.ts", "a.ts", "c.ts"} {
		judged = append(judged, gate.Result{Gate: "atomic", Target: tgt, Verdict: gate.Judge, RulerMoved: true})
	}
	judged = append(judged, gate.Result{Gate: "atomic", Target: "z.ts", Verdict: gate.Judge})
	n, held := enqueueJudgmentsBatched(root, cfg, gate.Profile{Judged: judged}, false)
	if n != 3 || held != 2 {
		t.Fatalf("queued %d, held %d; want 3 and 2", n, held)
	}
	for _, tgt := range []string{"a.ts", "b.ts", "z.ts"} {
		if !queuedTask(root, judgeTaskID("atomic", tgt)) {
			t.Errorf("%s is queued", tgt)
		}
	}
	for _, tgt := range []string{"c.ts", "d.ts"} {
		if queuedTask(root, judgeTaskID("atomic", tgt)) {
			t.Errorf("%s waits for a later check", tgt)
		}
	}
}

func queuedTask(root, id string) bool {
	tasks, _ := queue.List(root)
	for _, tk := range tasks {
		if tk.ID == id {
			return true
		}
	}
	return false
}

func TestPublishStatuses(t *testing.T) {
	t.Run("CGPCH-B114: Each gate's outcome is published as a commit status", func(t *testing.T) {})
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(b)
		got = append(got, string(b))
	}))
	defer srv.Close()
	old := cistatus.Env
	cistatus.Env = func(k string) string {
		return map[string]string{"GITHUB_API_URL": srv.URL, "GITHUB_REPOSITORY": "o/r", "GITHUB_TOKEN": "t"}[k]
	}
	t.Cleanup(func() { cistatus.Env = old })
	r := CheckReport{Passed: false, Gates: []GateCounts{{Name: "ok-gate", Pass: 3}, {Name: "bad-gate", Blocking: true, Fail: 1}}}
	out := captureStdout(t, func() {
		if err := publishStatuses(t.TempDir(), &config.Config{}, r, "abc"); err != nil {
			t.Error(err)
		}
	})
	all := strings.Join(got, "\n")
	if len(got) != 3 || !strings.Contains(all, `"context":"anchors/bad-gate"`) || !strings.Contains(all, `"state":"failure"`) || !strings.Contains(out, "3 commit status") {
		t.Errorf("each gate and the check posted:\n%s\n%s", all, out)
	}
}

func TestPrintCICheck(t *testing.T) {
	t.Run("CGPCH-B115: The CI's result read back as the last check", func(t *testing.T) {})
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	_ = os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 6\npublish:\n  repo: o/r\n"), 0o644)
	oldEnv, oldGH := cistatus.Env, cistatus.GH
	cistatus.Env = func(string) string { return "" }
	t.Cleanup(func() { cistatus.Env, cistatus.GH = oldEnv, oldGH })
	cistatus.GH = func(string) ([]byte, error) {
		return []byte(`[{"context":"anchors/unit","state":"failure","description":"blocks · pass 2 · fail 1 · diverge 0 · pending 0 · judge 0","updated_at":"2026-12-14T10:00:00Z"},{"context":"anchors/check","state":"failure","updated_at":"2026-12-14T10:00:01Z"},{"context":"lint","state":"success"}]`), nil
	}
	js := captureStdout(t, func() {
		if err := printCICheck(root, true, false); err != nil {
			t.Error(err)
		}
	})
	var lc LastCheck
	if err := json.Unmarshal([]byte(js), &lc); err != nil || lc.Source != "ci" || lc.Passed || len(lc.Gates) != 1 || lc.Gates[0].Fail != 1 || !lc.Gates[0].Blocking {
		t.Errorf("the gates with their counts, not passed: %v %+v", err, lc)
	}
	// The result read is kept: a forge that does not answer, or --offline, gives it, with when.
	cistatus.GH = func(string) ([]byte, error) { return nil, errors.New("no answer in 20s") }
	for _, offline := range []bool{false, true} {
		var kept LastCheck
		js := captureStdout(t, func() {
			_ = captureStderr(t, func() {
				if err := printCICheck(root, true, offline); err != nil {
					t.Error(err)
				}
			})
		})
		if err := json.Unmarshal([]byte(js), &kept); err != nil || kept.ReadAt == "" || len(kept.Gates) != 1 {
			t.Errorf("offline=%v: the kept result, with readAt: %v %+v", offline, err, kept)
		}
	}
	cistatus.GH = func(string) ([]byte, error) { return []byte(`[]`), nil }
	var err error
	_ = captureStderr(t, func() { err = printCICheck(root, true, false) })
	var ec common.ExitCode
	if !errors.As(err, &ec) || ec.Code != 4 {
		t.Errorf("none published exits 4: %v", err)
	}
}

func TestCINote(t *testing.T) {
	t.Run("CGPCH-B117: A CI note keeps the check's whole result, its findings capped per gate and the rest counted", func(t *testing.T) {
		r := CheckReport{Protocol: CheckProtocol, Scope: "all", Gates: []GateCounts{{Name: "a"}, {Name: "b"}}}
		for i := 0; i < 3; i++ {
			r.Findings = append(r.Findings, CheckFinding{Gate: "a", Target: fmt.Sprint(i), Verdict: "diverge"})
		}
		r.Findings = append(r.Findings, CheckFinding{Gate: "b", Target: "x", Verdict: "pending"})
		lc := noteOf(r, "abc", 2, time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))
		if len(lc.Findings) != 3 || lc.FindingsOmitted["a"] != 1 || lc.FindingsOmitted["b"] != 0 || lc.Source != "ci" || lc.Commit != "abc" || lc.CheckedAt != "2026-12-17T10:00:00Z" {
			t.Errorf("two of a, one of b, one of a counted: %+v", lc)
		}
	})

	t.Run("CGPCH-B118: --last --ci reads the CI's note of the commit first, findings included", func(t *testing.T) {
		dir := t.TempDir()
		run := func(root string, args ...string) string {
			t.Helper()
			out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput()
			if err != nil {
				t.Skipf("git %v: %v %s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		remote := filepath.Join(dir, "remote.git")
		run(dir, "init", "-q", "--bare", remote)
		ci, dev := filepath.Join(dir, "ci"), filepath.Join(dir, "dev")
		run(dir, "clone", "-q", remote, ci)
		run(ci, "commit", "-q", "--allow-empty", "-m", "x")
		sha := run(ci, "rev-parse", "HEAD")
		run(ci, "push", "-q", "origin", "HEAD:main")
		_ = os.WriteFile(filepath.Join(ci, "anchors.yaml"), []byte("version: 6\n"), 0o644)
		r := CheckReport{Protocol: CheckProtocol, Scope: "all", Passed: true, Gates: []GateCounts{{Name: "heavy", Diverge: 1}},
			Findings: []CheckFinding{{Gate: "heavy", Target: "src/a.ts", Verdict: "diverge", Detail: "drift"}}}
		cfg := &config.Config{}
		out := captureStdout(t, func() {
			if err := publishNote(ci, cfg, r, sha); err != nil {
				t.Error(err)
			}
		})
		if !strings.Contains(out, "1 finding(s)") {
			t.Errorf("the note is said: %s", out)
		}
		run(dir, "clone", "-q", "-b", "main", remote, dev)
		_ = os.WriteFile(filepath.Join(dev, "anchors.yaml"), []byte("version: 6\n"), 0o644)
		js := captureStdout(t, func() {
			if err := printCICheck(dev, true, false); err != nil {
				t.Error(err)
			}
		})
		var lc LastCheck
		if err := json.Unmarshal([]byte(js), &lc); err != nil || lc.Source != "ci" || len(lc.Findings) != 1 || lc.Findings[0].Verdict != "diverge" || lc.Commit != sha {
			t.Errorf("the note, with its finding, from another clone: %v %s", err, js)
		}
	})
}

func TestCINote_goesToTheLedger(t *testing.T) {
	t.Run("CGPCH-B119: With a ledger, the note goes to it and is read from it, and origin holds none", func(t *testing.T) {})
	dir := t.TempDir()
	run := func(root string, args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Skipf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	origin, ledger := filepath.Join(dir, "origin.git"), filepath.Join(dir, "ledger.git")
	run(dir, "init", "-q", "--bare", origin)
	run(dir, "init", "-q", "--bare", ledger)
	ci := filepath.Join(dir, "ci")
	run(dir, "clone", "-q", origin, ci)
	run(ci, "commit", "-q", "--allow-empty", "-m", "x")
	sha := run(ci, "rev-parse", "HEAD")
	run(ci, "push", "-q", "origin", "HEAD:main")
	cfg := &config.Config{Ledger: &config.Ledger{Remote: ledger}}
	r := CheckReport{Protocol: CheckProtocol, Scope: "all", Passed: true, Gates: []GateCounts{{Name: "heavy", Pending: 1}},
		Findings: []CheckFinding{{Gate: "heavy", Target: "a.ts", Verdict: "pending"}}}
	_ = captureStdout(t, func() {
		if err := publishNote(ci, cfg, r, sha); err != nil {
			t.Error(err)
		}
	})
	if out, _ := exec.Command("git", "-C", origin, "show-ref", cistatus.NotesRef).Output(); len(out) != 0 {
		t.Errorf("origin holds no note: %s", out)
	}
	dev := filepath.Join(dir, "dev")
	run(dir, "clone", "-q", "-b", "main", origin, dev)
	_ = os.WriteFile(filepath.Join(dev, "anchors.yaml"), []byte("version: 6\nledger:\n  remote: "+ledger+"\n"), 0o644)
	js := captureStdout(t, func() {
		if err := printCICheck(dev, true, false); err != nil {
			t.Error(err)
		}
	})
	var lc LastCheck
	if err := json.Unmarshal([]byte(js), &lc); err != nil || len(lc.Findings) != 1 || lc.Commit != sha {
		t.Errorf("the ledger's note, read from another clone: %v %s", err, js)
	}
}

// asRepo is a branch hotfix/x off production, whose override runs only `present`, and a
// blocking gate `flagged` that fails everywhere; the branch's first commit waives it, and its
// top commit does not.
func asRepo(t *testing.T) string {
	t.Helper()
	englishOutput(t)
	for _, k := range []string{"GITHUB_BASE_REF", "GITHUB_HEAD_REF", "GITHUB_REF_NAME", "ANCHORS_BRANCH", "ANCHORS_SKIP_RULES"} {
		t.Setenv(k, "")
	}
	yaml := "version: 2\nlayers:\n  code:\n    kind: code\n    pattern: \"*.go\"\ngates:\n  - name: present\n    on: [code]\n    run: \"true\"\n" +
		"  - name: flagged\n    on: [code]\n    run: \"exit 1\"\n    blocking: true\n" +
		"branch_overrides:\n  \"hotfix/*\":\n    only_gates: [present]\n" +
		"branch_flow:\n  merges:\n    production: [\"hotfix/*\"]\n    develop: [production, \"hotfix/*\"]\n"
	files := map[string]string{"a.go": "package a\n", "b.go": "package a\n"}
	g := &mapx.Graph{Nodes: []mapx.Node{{ID: "a.go", Kind: mapx.KindCode}, {ID: "b.go", Kind: mapx.KindCode}}}
	dir := qProject(t, yaml, files, g)
	gitIn(t, dir, "init", "-q", "-b", "production")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "first")
	gitIn(t, dir, "checkout", "-q", "-b", "hotfix/x")
	writeQ(t, dir, "a.go", "package a\n\nconst A = 1\n")
	gitIn(t, dir, "commit", "-qam", "fix a [skip-flagged: the tool is being replaced]")
	writeQ(t, dir, "b.go", "package a\n\nconst B = 1\n")
	gitIn(t, dir, "commit", "-qam", "fix b")
	return dir
}

func TestCheckAs(t *testing.T) {
	t.Run("CGPCH-B120: --as judges with another branch's gates, and --as base with the base's", func(t *testing.T) {})
	t.Run("CGPCH-E12: --as base without --base is refused", func(t *testing.T) {})
	dir := asRepo(t)
	if out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record"); err != nil || !strings.Contains(out, "1 gates") {
		t.Errorf("the branch's own override runs one gate: %v\n%s", err, out)
	}
	if out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--as", "production"); err == nil || !strings.Contains(out, "flagged") {
		t.Errorf("as production, the failing gate runs and bars: %v\n%s", err, out)
	}
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--as", "base"); err == nil || !strings.Contains(err.Error(), "--as base") {
		t.Errorf("--as base needs --base: %v", err)
	}
}

func TestCheckGateFilter(t *testing.T) {
	t.Run("CGPCH-B121: --gate runs only the gates named, and lists their findings", func(t *testing.T) {})
	t.Run("CGPCH-E11: --gate naming no gate of the run is refused", func(t *testing.T) {})
	dir := asRepo(t)
	out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--as", "production", "--gate", "flagged")
	if err == nil || !strings.Contains(out, "1 gates") || !strings.Contains(out, "✗ [BLOCKS] flagged @") {
		t.Errorf("only flagged runs, its findings listed: %v\n%s", err, out)
	}
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--gate", "nope"); err == nil || !strings.Contains(err.Error(), "nope is no gate of this run") {
		t.Errorf("an unknown gate: %v", err)
	}
}

func TestCheckBranchWaivers(t *testing.T) {
	t.Run("CGPCH-B124: --branch-waivers reads the waivers of every commit of the branch, not only the top one's", func(t *testing.T) {})
	dir := asRepo(t)
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--as", "production"); err == nil {
		t.Error("without it, a waiver below the top does not count")
	}
	if out, err := runQ(t, newCheckCmd(), "--root", dir, "--all", "--no-record", "--as", "production", "--branch-waivers"); err != nil {
		t.Errorf("with it, the first commit's waiver spares the gate: %v\n%s", err, out)
	}
}

func TestReady(t *testing.T) {
	t.Run("CGPCH-B125: ready judges what the branch changed with its target's gates, counted", func(t *testing.T) {})
	dir := asRepo(t)
	out, err := runQ(t, newReadyCmd(), "--root", dir)
	if err != nil || !strings.Contains(out, "waived: flagged") || !strings.Contains(out, "2 files") {
		t.Errorf("ready runs production's gates over the branch, waived by its commits: %v\n%s", err, out)
	}
	gitIn(t, dir, "rebase", "-q", "--exec", "git commit -q --amend -m plain", "production")
	out, err = runQ(t, newReadyCmd(), "--root", dir, "production")
	if err == nil || !strings.Contains(out, "✗ [BLOCKS] flagged — ") || strings.Contains(out, "@ a.go") {
		t.Errorf("unwaived, the target's gate bars and the findings are counted, not listed: %v\n%s", err, out)
	}
}

func TestCheckSummaryAndOnlyBlocking(t *testing.T) {
	t.Run("CGPCH-B122: --summary counts the findings by gate and by file instead of listing each", func(t *testing.T) {})
	t.Run("CGPCH-B123: --only-blocking lists only what bars", func(t *testing.T) {})
	var results, failures []gate.Result
	block := gate.Result{Gate: "header", Target: "a.go", Verdict: gate.Fail, Blocking: true, Detail: "no header"}
	results, failures = append(results, block, block), append(failures, block, block)
	for i := 0; i < 7; i++ {
		r := gate.Result{Gate: "tokens", Target: fmt.Sprintf("f%d.go", i), Verdict: gate.Fail, Detail: "raw color"}
		results, failures = append(results, r), append(failures, r)
	}
	p := gate.Profile{Results: results, Failures: failures, ByGate: map[string]gate.GateSummary{
		"header": {Gate: "header", Fail: 2, Blocking: true}, "tokens": {Gate: "tokens", Fail: 7}}}
	out := captureProfile(t, func() { printSummary(p, false) })
	for _, want := range []string{"✗ [BLOCKS] header — 2", "a.go (2)", "✗ [informative] tokens — 7", "… and 2 more file(s)", "anchors check --gate header"} {
		if !strings.Contains(out, want) {
			t.Errorf("the summary lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "no header") || strings.Index(out, "header") > strings.Index(out, "tokens") {
		t.Errorf("counted, not detailed, what bars first:\n%s", out)
	}
	if out := captureProfile(t, func() { printSummary(p, true) }); strings.Contains(out, "tokens") {
		t.Errorf("only what bars:\n%s", out)
	}
	full := captureProfile(t, func() { printProfile(p, false, false, false, true) })
	if strings.Contains(full, "raw color") || !strings.Contains(full, "no header") {
		t.Errorf("--only-blocking lists only what bars:\n%s", full)
	}
}

func TestPrintProcessAdvance(t *testing.T) {
	t.Run("CGPCH-B126: A check names where its result takes the work", func(t *testing.T) {})
	root := t.TempDir()
	dir := t.TempDir()
	t.Setenv(journal.DirEnv, dir)
	if err := journal.Write(dir, &journal.Run{Protocol: journal.Protocol, ID: "20261222T100000.000000000Z-00000001", Worktree: root,
		Command: "anchors test", Steps: []string{"WORKR-T05"}, Result: "ok"}); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() { printProcessAdvance(root, &config.Config{}, gate.Profile{Passed: false}) })
	if !strings.Contains(out, "BARRED") || !strings.Contains(out, "WORKR-T07") || !strings.Contains(out, "WORKR-T08") || strings.Contains(out, "ENTRG-") {
		t.Errorf("barred at WORKR-T07 → WORKR-T08, in the worker flow only:\n%s", out)
	}
}

func TestBlockingJudged(t *testing.T) {
	t.Run("CGPCH-B127: Only a blocking gate's pending judgment bars the commit", func(t *testing.T) {})
	got := blockingJudged([]gate.Result{{Gate: "a", Target: "x", Blocking: true}, {Gate: "b", Target: "y.png"}})
	if len(got) != 1 || got[0].Gate != "a" {
		t.Errorf("only the blocking gate's: %+v", got)
	}
}

func TestCheckAsDoesNotRecord(t *testing.T) {
	t.Run("CGPCH-B128: A check with another branch's gates reports and stamps nothing", func(t *testing.T) {})
	dir := asRepo(t)
	mapPath := filepath.Join(dir, "anchors.graph.yaml")
	g, err := mapx.Load(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	g.Edges = append(g.Edges, mapx.Edge{From: "a.go", To: "b.go", Type: mapx.EdgeDependsOn, Origin: mapx.OriginDeclared})
	if err := mapx.Save(g, mapPath); err != nil {
		t.Fatal(err)
	}
	before := readQ(t, mapPath)
	errOut := captureStderr(t, func() { _, err = runQ(t, newCheckCmd(), "--root", dir, "--all", "--as", "production") })
	if err == nil {
		t.Fatalf("as production, the failing gate bars")
	}
	if !strings.Contains(errOut, "--as production: report only") {
		t.Errorf("the check must say it records nothing:\n%s", errOut)
	}
	if after := readQ(t, mapPath); after != before {
		t.Errorf("another branch's verdict must not stamp the map")
	}
	errOut = captureStderr(t, func() { _, err = runQ(t, newCheckCmd(), "--root", dir, "--all", "--as", "hotfix/x") })
	if err != nil || strings.Contains(errOut, "report only") {
		t.Errorf("--as the branch itself records as a plain check: %v\n%s", err, errOut)
	}
	if after := readQ(t, mapPath); after == before {
		t.Errorf("the branch's own check stamps the map")
	}
}

func TestCheckChangedAloneTakesTheDiff(t *testing.T) {
	t.Run("CGPCH-B129: check --changed alone checks what the worktree changed", func(t *testing.T) {})
	dir := qProject(t, suiteLayers, suiteFiles(), suiteGraph())
	gitCommitAll(t, dir)
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--changed", "--no-record"); err == nil || !strings.Contains(err.Error(), "nothing changed against HEAD") {
		t.Errorf("clean, refused naming the way out: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n// changed\n"), 0o644)
	if _, err := runQ(t, newCheckCmd(), "--root", dir, "--changed", "--no-record"); err != nil && strings.Contains(err.Error(), "nothing changed") {
		t.Errorf("the change is taken: %v", err)
	}
}

func TestCheckShortListsWhatBars(t *testing.T) {
	t.Run("CGPCH-B130: The check shows what bars and counts the rest", func(t *testing.T) {})
	block := gate.Result{Gate: "g1", Target: "a.go", Verdict: gate.Fail, Blocking: true, Detail: "broken on line 3"}
	info := gate.Result{Gate: "g2", Target: "b.go", Verdict: gate.Fail, Detail: "only informs"}
	info2 := gate.Result{Gate: "g2", Target: "c.go", Verdict: gate.Fail}
	info3 := gate.Result{Gate: "g3", Target: "c.go", Verdict: gate.Fail}
	p := gate.Profile{Results: []gate.Result{block, info, info2, info3}, Failures: []gate.Result{block, info, info2, info3}}
	out := captureProfile(t, func() { printShort(p) })
	if !strings.Contains(out, "  ✗ [BLOCKS] g1 @ a.go\n      broken on line 3\n") || strings.Contains(out, "only informs") || strings.Contains(out, "b.go") {
		t.Errorf("what bars, nothing of what informs:\n%s", out)
	}
	if !strings.Contains(out, "· 3 informative finding(s) not listed — g2 2, g3 1: `anchors check --full`") {
		t.Errorf("the count by gate, most first:\n%s", out)
	}
	full := captureProfile(t, func() { printProfile(p, false, false, false, false) })
	if !strings.Contains(full, "only informs") {
		t.Errorf("the full listing lists them:\n%s", full)
	}
	if got := printed(func() { fmt.Println("kept") }); got != "kept\n" {
		t.Errorf("printed keeps what fn printed: %q", got)
	}
}

func TestMadePending(t *testing.T) {
	t.Run("CGPCH-B132: Only the judgments the change made pending bar it", func(t *testing.T) {})
	root := t.TempDir()
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		c.Env = shell.WithoutRepoEnv(os.Environ())
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	// at the base, a.spec.md holds its judgment; b.spec.md was never judged
	g0 := &mapx.Graph{
		Nodes: []mapx.Node{
			{ID: "a.spec.md", Kind: mapx.KindSpec, Rev: "a1"}, {ID: "a.go", Kind: mapx.KindCode, Rev: "c1"},
			{ID: "b.spec.md", Kind: mapx.KindSpec, Rev: "b1"}, {ID: "b.go", Kind: mapx.KindCode, Rev: "d1"},
			{ID: "c.spec.md", Kind: mapx.KindSpec, Rev: "e1"},
		},
		Edges: []mapx.Edge{
			{From: "a.spec.md", To: "a.go", Type: mapx.EdgeSpecifies, Julgamentos: []mapx.Judgment{{Gate: "rule-fulfilled", Verdict: "ok", ValidatedFromRev: "a1", ValidatedToRev: "c1"}}},
			{From: "b.spec.md", To: "b.go", Type: mapx.EdgeSpecifies},
		},
	}
	mapPath := filepath.Join(root, mapx.DefaultPath)
	if err := mapx.SaveGraphOnly(g0, mapPath); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	judged := []gate.Result{
		{Gate: "rule-fulfilled", Target: "a.spec.md", Blocking: true}, // held at the base: the change staled it
		{Gate: "rule-fulfilled", Target: "b.spec.md", Blocking: true}, // pending before: backlog
		{Gate: "rule-fulfilled", Target: "c.spec.md", Blocking: true}, // a file the change touched
	}
	barring, before := madePending(root, mapPath, "HEAD", []string{"c.spec.md"}, judged)
	targets := func(rs []gate.Result) string {
		var out []string
		for _, r := range rs {
			out = append(out, r.Target)
		}
		return strings.Join(out, ",")
	}
	if targets(barring) != "a.spec.md,c.spec.md" || targets(before) != "b.spec.md" {
		t.Errorf("the change bars what it made pending: barring %s, before %s", targets(barring), targets(before))
	}
	if b, p := madePending(root, mapPath, "no-such-ref", nil, judged); len(b) != 3 || len(p) != 0 {
		t.Errorf("a base whose map cannot be read leaves every judgment barring: %d %d", len(b), len(p))
	}
}

func TestTheCIResultReadIsKept(t *testing.T) {
	t.Run("CGPCH-B133: The CI's result read is kept by commit, and given offline or when the forge does not answer, with when it was read", func(t *testing.T) {})
	root := t.TempDir()
	at := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 25; i++ {
		keepCIResult(root, fmt.Sprintf("sha%02d", i), LastCheck{Commit: fmt.Sprintf("sha%02d", i), Source: "ci"}, at.Add(time.Duration(i)*time.Minute))
	}
	if _, ok := keptCIResult(root, "sha04"); ok {
		t.Error("the oldest go past 20")
	}
	lc, ok := keptCIResult(root, "sha24")
	if !ok || lc.Source != "ci" || lc.ReadAt != at.Add(24*time.Minute).Format(time.RFC3339) {
		t.Errorf("the latest is kept with when it was read: %v %+v", ok, lc)
	}
	if _, ok := keptCIResult(root, "sha05"); !ok {
		t.Error("the 20 latest stay")
	}
}

func TestJudgmentTaskCarriesPlaces(t *testing.T) {
	t.Run("CGPCH-B134: A judgment per edge queues the places to read", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Gates: []config.Gate{{Name: "mentions-current", Measures: "judgment", Judges: "mentions"}}}
	judged := []gate.Result{{Gate: "mentions-current", Target: "a.md", Verdict: gate.Judge, Places: "HELPX-B02 in help.spec.md (line 3)"}}
	if n, _ := enqueueJudgmentsBatched(root, cfg, gate.Profile{Judged: judged}, false); n != 1 {
		t.Fatalf("queued %d", n)
	}
	tasks, _ := queue.List(root)
	if len(tasks) != 1 || !strings.Contains(tasks[0].Reason, "HELPX-B02 in help.spec.md (line 3)") {
		t.Errorf("the task names the places: %+v", tasks)
	}
}
