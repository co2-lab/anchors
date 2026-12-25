// @anchors
//   code: JDTSJ
//   ref: JDGUE

package mapcmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/queue"
)

// The LEGACY value `dispensado` is still accepted, and becomes `waived`.
//
// It already sits in committed maps (`verdict: dispensado`) and in scripts. Refusing it
// would make `check` ask again judgments someone already answered — with the stamp right
// there, visible in the file, and nothing linking the two.
func TestVerdict_legacyDispensadoStillAccepted(t *testing.T) {
	t.Run("JDGUE-B01: The legacy spelling of the waiver is a waiver all the way to the stamp", func(t *testing.T) {})
	if err := ValidateVerdict("dispensado", "the spec declares @TBD"); err != nil {
		t.Errorf("the legacy value was refused: %v", err)
	}
	if err := ValidateVerdict("waived", "the spec declares @TBD"); err != nil {
		t.Errorf("the new value was refused: %v", err)
	}
}

// And the reason is still mandatory for both — compatibility cannot loosen the rule.
func TestVerdict_legacyDispensadoAlsoNeedsAReason(t *testing.T) {
	t.Run("JDGUE-B02: A reason is required for fail and waived, not for pass", func(t *testing.T) {})
	if err := ValidateVerdict("dispensado", ""); err == nil {
		t.Error("the legacy value with no reason was accepted — compatibility loosened the rule")
	}
}

func TestJudge_acceptsWaivedAndRequiresAReason(t *testing.T) {
	t.Run("JDGUE-B02: A reason is required for fail and waived, not for pass", func(t *testing.T) {})
	// The validation is the command's; what is proven here is the CONTRACT of the three verdicts.
	for _, c := range []struct {
		verdict string
		reason  string
		wantErr bool
		why     string
	}{
		{"pass", "", false, "a pass with no reason is accepted (approval needs no report)"},
		{"fail", "", true, "a fail with no reason is not actionable"},
		{"waived", "", true, "a waiver with no named absence is indistinguishable from a switched-off gate"},
		{"waived", "the spec declares @TBD: code and MTHRN does not exist", false, "a waiver with a reason is accepted"},
		{"invented", "x", true, "a verdict outside the three is refused"},
	} {
		err := ValidateVerdict(c.verdict, c.reason)
		if (err != nil) != c.wantErr {
			t.Errorf("verdict=%q reason=%q: err=%v, wanted error=%v (%s)",
				c.verdict, c.reason, err, c.wantErr, c.why)
		}
	}
}

// The GATE NAME is EXACT, and the legacy Portuguese name is no longer accepted.
//
// An alias table used to convert `mock-detect-cobre-o-dialeto` to the canonical name. It
// resolved and never closed — the file never fixed itself, and the map piled up stamps in
// both forms (measured in the reference app: 40 judgments as `regra-cumprida` next to 2 as
// `rule-fulfilled`). The conversion became the `1→2` migration step, which runs once.
func TestFindJudgmentGate_onlyTheCanonicalName(t *testing.T) {
	t.Run("JDGUE-B03: Only the exact name of a declared judgment gate is accepted", func(t *testing.T) {})
	cfg := &config.Config{Gates: []config.Gate{
		{Name: "mock-detect-covers-dialect", Measures: "judgment"},
	}}
	if _, ok := findJudgmentGate(cfg, "mock-detect-covers-dialect"); !ok {
		t.Error("the canonical name must be found")
	}
	// The legacy name does NOT resolve any more: it is converted by the MIGRATION, not on read.
	if _, ok := findJudgmentGate(cfg, "mock-detect-cobre-o-dialeto"); ok {
		t.Error("the legacy name must not resolve")
	}
	if _, ok := findJudgmentGate(cfg, "gate-that-does-not-exist"); ok {
		t.Error("an undeclared gate cannot be found")
	}
}

// judgmentsOn returns the stamps the map carries for gate on the edges that reach target.
func judgmentsOn(t *testing.T, root, target, gate string) []string {
	t.Helper()
	var out []string
	for _, e := range loadMap(t, root).Edges {
		if e.To != target {
			continue
		}
		for _, j := range e.Julgamentos {
			if j.Gate == gate {
				out = append(out, e.From+"→"+j.Verdict)
			}
		}
	}
	return out
}

// edgeStamp returns the verdict of the stamp on the edge from→to, or "" when unstamped.
func edgeStamp(t *testing.T, root, from, to string) string {
	t.Helper()
	for _, e := range loadMap(t, root).Edges {
		if e.From == from && e.To == to && e.Stamp != nil {
			return e.Stamp.Verdict
		}
	}
	return ""
}

func issueFiles(t *testing.T, root, state string) []string {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Join(root, "issues", state))
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// The whole cycle on a gate that declares its guide: FAIL stamps the guide→target edge
// and opens the issue with the report; the same finding again changes nothing; a NEW
// finding reopens it; PASS resolves it and stamps `ok`.
func TestJudge_failThenPassOnTheGuideEdge(t *testing.T) {
	t.Run("JDGUE-B04: A fail and then a pass stamp the guide edge issue and then ok", func(t *testing.T) {})
	t.Run("JDGUE-B07: A fail opens an issue, a repeated report changes nothing, a new report reopens it", func(t *testing.T) {})
	t.Run("JDGUE-B08: A pass resolves the open issue and a waiver resolves it as a waiver", func(t *testing.T) {})
	root := fixtureProject(t)
	report := "## Report\n- the login assembles its block inline (l.3)"

	out := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "FAIL", "--reason", report)
	if !strings.Contains(out, "issue opened at issues/todo/") || !strings.Contains(out, "stamped: 1 edge(s)") {
		t.Errorf("unexpected output of the fail:\n%s", out)
	}
	if got := edgeStamp(t, root, "guides/CODE.md", "src/login.ts"); got != "issue" {
		t.Errorf("the guide→target edge was not stamped `issue`: %q", got)
	}
	todo := issueFiles(t, root, "todo")
	if len(todo) != 1 {
		t.Fatalf("expected one issue in todo, got %v", todo)
	}
	body, _ := os.ReadFile(filepath.Join(root, "issues", "todo", todo[0]))
	if !strings.Contains(string(body), "assembles its block inline") {
		t.Errorf("the issue body is not the report:\n%s", body)
	}

	same := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", report)
	if !strings.Contains(same, "same finding already recorded") {
		t.Errorf("the same finding twice must change nothing:\n%s", same)
	}
	again := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "a second, different defect")
	if !strings.Contains(again, "NEW finding added") {
		t.Errorf("a new finding must reopen and append:\n%s", again)
	}

	pass := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "pass")
	if !strings.Contains(pass, "previous issue resolved") {
		t.Errorf("a pass must resolve the open issue:\n%s", pass)
	}
	if len(issueFiles(t, root, "todo")) != 0 || len(issueFiles(t, root, "done")) != 1 {
		t.Errorf("the issue did not move to done: todo=%v done=%v", issueFiles(t, root, "todo"), issueFiles(t, root, "done"))
	}
	if got := edgeStamp(t, root, "guides/CODE.md", "src/login.ts"); got != "ok" {
		t.Errorf("the pass did not restamp the edge `ok`: %q", got)
	}
	// A second pass has nothing to resolve.
	if again := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "pass"); !strings.Contains(again, "✓ judged PASS\n") {
		t.Errorf("a pass with no issue open is a plain PASS:\n%s", again)
	}
}

// WAIVED is its own stamp and its own word — never announced as PASS.
func TestJudge_waivedIsNotAPass(t *testing.T) {
	t.Run("JDGUE-I01: A waiver is never stamped ok", func(t *testing.T) {})
	t.Run("JDGUE-X01: A waiver is never announced as a pass", func(t *testing.T) {})
	root := fixtureProject(t)
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "x")
	out := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "waived",
		"--reason", "the spec declares @TBD: code")
	if !strings.Contains(out, "judged WAIVED") || !strings.Contains(out, "previous issue resolved") || strings.Contains(out, "PASS") {
		t.Errorf("unexpected output of the waiver:\n%s", out)
	}
	if got := edgeStamp(t, root, "guides/CODE.md", "src/login.ts"); got != "waived" {
		t.Errorf("the stamp must be `waived`, not `ok`: %q", got)
	}
	plain := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "waived", "--reason", "still @TBD")
	if !strings.Contains(plain, "○ judged WAIVED — there was nothing to confront\n") {
		t.Errorf("a waiver with nothing to resolve:\n%s", plain)
	}
}

// The legacy `--verdict dispensado` is a waiver too, from ValidateVerdict to the stamp.
func TestJudge_legacyDispensadoIsAWaiver(t *testing.T) {
	t.Run("JDGUE-B01: The legacy spelling of the waiver is a waiver all the way to the stamp", func(t *testing.T) {})
	root := fixtureProject(t)
	out := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "dispensado",
		"--reason", "the spec declares @TBD: code")
	if strings.Contains(out, "PASS") || !strings.Contains(out, "WAIVED") {
		t.Errorf("the legacy value must judge WAIVED, never PASS:\n%s", out)
	}
	if got := edgeStamp(t, root, "guides/CODE.md", "src/login.ts"); got != "waived" {
		t.Errorf("the legacy value must stamp `waived`, not `ok`: %q", got)
	}
}

// `review` is accepted without being declared, and stamps per NODE (no guide edge); the
// judge task in the queue is closed.
func TestJudge_reviewStampsTheNodeAndClosesTheTask(t *testing.T) {
	t.Run("JDGUE-B05: The review verdict stamps every edge of the target", func(t *testing.T) {})
	t.Run("JDGUE-B11: The verdict closes its judge task and the pending list shrinks", func(t *testing.T) {})
	// the first task is as the check queues it now (kind judgment, the review stage as the
	// verb); the second as a queue written before (the legacy `judge` verb).
	root := fixtureProject(t)
	if _, err := queue.Enqueue(root, queue.Task{ID: "judge-review-src-login", Changed: "src/login.ts", Kind: "judgment", SuggestedNext: "review", Reason: "delivered"}); err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Enqueue(root, queue.Task{ID: "judge-atomic-src-login", Changed: "src/login.test.ts", SuggestedNext: "judge", Reason: "changed"}); err != nil {
		t.Fatal(err)
	}
	pending := runCmd(t, newJudgeCmd(), "--pending", "--root", root)
	if !strings.Contains(pending, "○ src/login.ts\n    delivered") || !strings.Contains(pending, "2 target(s)") {
		t.Errorf("--pending does not list the queued judgments:\n%s", pending)
	}

	out := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "review", "--verdict", "pass")
	if !strings.Contains(out, "stamped: 2 edge(s)") {
		t.Errorf("review stamps every edge of the node:\n%s", out)
	}
	if got := judgmentsOn(t, root, "src/login.ts", "review"); len(got) != 2 {
		t.Errorf("expected the two edges into the code stamped by review: %v", got)
	}
	if _, err := os.Stat(filepath.Join(root, queue.DoneDir, "done__judge-review-src-login.yaml")); err != nil {
		t.Errorf("the judge task was not closed: %v", err)
	}
	left := runCmd(t, newJudgeCmd(), "--pending", "--root", root)
	if strings.Contains(left, "○ src/login.ts\n") || !strings.Contains(left, "1 target(s)") {
		t.Errorf("the closed task is still pending:\n%s", left)
	}
}

// A judge task the check queued is no longer pending once its gate stops confronting the
// target: the list counts it apart with the full check that drops it.
func TestJudge_pendingSetsApartWhatTheGateNoLongerConfronts(t *testing.T) {
	t.Run("JDGUE-B14: A queued judgment its gate no longer confronts is counted apart", func(t *testing.T) {})
	root := fixtureProject(t)
	for _, id := range []string{"judge-atomic-src-login", "judge-vanished-src-login"} {
		if _, err := queue.Enqueue(root, queue.Task{ID: id, Changed: "src/login.ts", Kind: "judgment", Origin: "check", SuggestedNext: "review", Reason: "queued by the check"}); err != nil {
			t.Fatal(err)
		}
	}
	before := runCmd(t, newJudgeCmd(), "--pending", "--root", root)
	if !strings.Contains(before, "1 target(s)") || !strings.Contains(before, "1 task(s) in the queue are no longer") {
		t.Errorf("the declared gate's task is pending and the vanished gate's is set apart:\n%s", before)
	}
	b, err := os.ReadFile(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := strings.Replace(string(b), "    on: [code]\n    guide: guides/CODE.md", "    on: [code]\n    exclude_tags: [code]\n    guide: guides/CODE.md", 1)
	writeProjectFile(t, root, "anchors.yaml", cfg)
	out := runCmd(t, newJudgeCmd(), "--pending", "--root", root)
	if strings.Contains(out, "○ src/login.ts") || !strings.Contains(out, "no target awaiting judgment") {
		t.Errorf("a task the gate no longer confronts is not pending:\n%s", out)
	}
	if !strings.Contains(out, "2 task(s) in the queue are no longer their gate's target") || !strings.Contains(out, "`anchors check --all --gate atomic`") {
		t.Errorf("the tasks set apart are counted with the check that drops them:\n%s", out)
	}
}

// Many verdicts in one file are recorded at once: stamped in one write of the map, the queue
// tasks closed, the counts answered.
func TestJudge_fromFileRecordsEveryVerdict(t *testing.T) {
	t.Run("JDGUE-B15: A file of verdicts is recorded at once", func(t *testing.T) {})
	root := fixtureProject(t)
	if _, err := queue.Enqueue(root, queue.Task{ID: "judge-atomic-src-login", Changed: "src/login.ts", Kind: "judgment", Origin: "check", SuggestedNext: "review", Reason: "queued"}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "verdicts.jsonl")
	writeProjectFile(t, root, "verdicts.jsonl", `{"target": "src/login.ts", "gate": "atomic", "verdict": "pass", "reason": "## Report\nnothing off"}

{"target": "src/login.test.ts", "gate": "review", "verdict": "waived", "reason": "the spec declares @TBD: test"}
`)
	out := runCmd(t, newJudgeCmd(), "--from-file", file, "--root", root)
	if !strings.Contains(out, "recorded 2 verdict(s): 1 pass, 0 fail, 1 waived") {
		t.Errorf("the counts are answered:\n%s", out)
	}
	if got := edgeStamp(t, root, "guides/CODE.md", "src/login.ts"); got != "ok" {
		t.Errorf("the atomic verdict is stamped on its guide's edge: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, queue.DoneDir, "done__judge-atomic-src-login.yaml")); err != nil {
		t.Errorf("the judge task was not closed: %v", err)
	}
	if out := runCmd(t, newJudgeCmd(), "--pending", "--root", root); !strings.Contains(out, "no target awaiting judgment") {
		t.Errorf("nothing is left pending:\n%s", out)
	}
}

// One invalid line writes nothing: every line is validated before the map is touched.
func TestJudge_fromFileWithAnInvalidLineWritesNothing(t *testing.T) {
	t.Run("JDGUE-E10: A file with an invalid verdict records none", func(t *testing.T) {})
	root := fixtureProject(t)
	before, err := os.ReadFile(filepath.Join(root, "anchors.graph.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "verdicts.jsonl")
	writeProjectFile(t, root, "verdicts.jsonl", `{"target": "src/login.ts", "gate": "atomic", "verdict": "pass"}
{"target": "src/login.ts", "gate": "atomic", "verdict": "fail", "reason": "twice"}
{"target": "src/nowhere.ts", "gate": "atomic", "verdict": "pass"}
{"target": "src/login.ts", "gate": "always-red", "verdict": "pass"}
{"target": "src/login.ts", "gate": "review", "verdict": "fail"}
{"target": "src/login.ts", "gate": "atomic", "verdict": "pass", "why": "x"}
`)
	out, err := runCmdErr(newJudgeCmd(), t, "--from-file", file, "--root", root)
	if err == nil || !strings.Contains(err.Error(), "5 of 6 verdict(s) invalid — nothing recorded") {
		t.Fatalf("an invalid file is refused with the count: %v\n%s", err, out)
	}
	for _, want := range []string{"line 2:", "again (line 1)", "line 3:", "not in the map", "line 4:", "not a judgment gate", "line 5:", "line 6:", "not a verdict object"} {
		if !strings.Contains(out, want) {
			t.Errorf("the refusal names %q:\n%s", want, out)
		}
	}
	after, err := os.ReadFile(filepath.Join(root, "anchors.graph.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("the map was written though a line was invalid")
	}
	if _, err := runCmdErr(newJudgeCmd(), t, "--from-file", file, "src/login.ts", "--root", root); err == nil {
		t.Error("--from-file with a target on the command line is refused")
	}
}

func TestJudge_nothingPending(t *testing.T) {
	root := fixtureProject(t)
	if out := runCmd(t, newJudgeCmd(), "--pending", "--root", root); !strings.Contains(out, "no target awaiting judgment") {
		t.Errorf("an empty queue must say so:\n%s", out)
	}
}

// The code of a new unit is not written yet: the judgment lands on the piece that exists.
func TestJudge_fallsBackToTheUnitsExistingPiece(t *testing.T) {
	t.Run("JDGUE-B06: A target not in the map is recorded on its unit's spec", func(t *testing.T) {})
	t.Run("JDGUE-E07: A target whose unit has no piece in the map is refused", func(t *testing.T) {})
	root := fixtureProject(t)
	t.Chdir(root)
	out := runCmd(t, newJudgeCmd(), "src/login.tsx", "--gate", "review", "--verdict", "pass")
	if !strings.Contains(out, "recording on `src/login.spec.md`") {
		t.Errorf("the judgment did not fall back to the spec:\n%s", out)
	}
	if _, err := runCmdErr(newJudgeCmd(), t, "src/signup.tsx", "--gate", "review", "--verdict", "pass"); err == nil ||
		!strings.Contains(err.Error(), `"src/signup.tsx" is not in the map`) {
		t.Errorf("a unit with no piece in the map: got %v", err)
	}
}

// Manual mode stamps the map and prints the report, and writes no issue unless asked.
func TestJudge_manualModeWritesNoIssue(t *testing.T) {
	t.Run("JDGUE-B09: Manual mode stamps the map and prints the report without writing an issue", func(t *testing.T) {})
	root := fixtureProjectWith(t, "workflow:\n  mode: manual\n", fixtureSpec)
	out := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail",
		"--reason", "  the report itself  ")
	if !strings.Contains(out, "no issue written (mode: manual") || !strings.Contains(out, "\nthe report itself\n") {
		t.Errorf("manual mode must print the report instead of writing it:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "issues")); err == nil {
		t.Error("manual mode wrote an issue without --record-issues")
	}
	if got := edgeStamp(t, root, "guides/CODE.md", "src/login.ts"); got != "issue" {
		t.Errorf("manual mode must still stamp the map: %q", got)
	}
	for verdict, want := range map[string]string{"pass": "✓ judged PASS", "waived": "judged WAIVED"} {
		o := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", verdict, "--reason", "r")
		if !strings.Contains(o, want) {
			t.Errorf("%s in manual mode:\n%s", verdict, o)
		}
	}
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "r", "--record-issues")
	if len(issueFiles(t, root, "todo")) != 1 {
		t.Error("--record-issues must write the issue in manual mode")
	}
}

// --patch turns the fix into an applicable suggestion.
func TestJudge_patchOpensASuggestion(t *testing.T) {
	t.Run("JDGUE-B10: A fail with a patch opens an applicable fix suggestion", func(t *testing.T) {})
	t.Run("JDGUE-E09: An unreadable patch file is refused", func(t *testing.T) {})
	root := fixtureProject(t)
	patch := filepath.Join(t.TempDir(), "fix.diff")
	if err := os.WriteFile(patch, []byte("--- a/src/login.ts\n+++ b/src/login.ts\n@@ -1 +1 @@\n-x\n+y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "inline block", "--patch", patch)
	if !strings.Contains(out, "anchors suggest show judge-atomic-src-login") {
		t.Errorf("the suggestion was not announced:\n%s", out)
	}
	b, err := os.ReadFile(filepath.Join(root, "suggestions", "pending", "judge-atomic-src-login.md"))
	if err != nil || !strings.Contains(string(b), "+y") {
		t.Errorf("the suggestion does not carry the patch: %v\n%s", err, b)
	}
	if _, err := runCmdErr(newJudgeCmd(), t, "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "r", "--patch", patch+".missing"); err == nil ||
		!strings.Contains(err.Error(), "read the patch") {
		t.Errorf("a missing patch file: got %v", err)
	}
	// The verdict was stamped before the patch was read.
	fresh := fixtureProject(t)
	if _, err := runCmdErr(newJudgeCmd(), t, "src/login.ts", "--root", fresh, "--gate", "atomic", "--verdict", "fail", "--reason", "r", "--patch", patch+".missing"); err == nil {
		t.Fatal("a missing patch file must fail")
	}
	if got := edgeStamp(t, fresh, "guides/CODE.md", "src/login.ts"); got != "issue" {
		t.Errorf("the verdict must already be stamped when the patch is refused: %q", got)
	}
	if _, err := os.Stat(filepath.Join(fresh, "issues")); err == nil {
		t.Error("no issue may be written when the patch is refused")
	}
}

func TestJudge_refusals(t *testing.T) {
	t.Run("JDGUE-E01: A judge with no target is refused", func(t *testing.T) {})
	t.Run("JDGUE-E02: A judge with no gate is refused", func(t *testing.T) {})
	t.Run("JDGUE-E03: A verdict outside the three is refused", func(t *testing.T) {})
	t.Run("JDGUE-E05: A gate that is not a judgment gate is refused", func(t *testing.T) {})
	t.Run("JDGUE-E06: A project with no map is refused pointing at the build", func(t *testing.T) {})
	t.Run("JDGUE-E08: A map with no configuration beside it is refused", func(t *testing.T) {})
	root := fixtureProject(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--root", root}, "provide the target"},
		{[]string{"src/login.ts", "--root", root}, "--gate is mandatory"},
		{[]string{"src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "maybe"}, "--verdict must be"},
		{[]string{"src/login.ts", "--root", root, "--gate", "always-red", "--verdict", "pass"}, "not a judgment gate"},
		{[]string{"src/login.ts", "--root", t.TempDir(), "--gate", "atomic", "--verdict", "pass"}, "anchors map build"},
	} {
		_, err := runCmdErr(newJudgeCmd(), t, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: expected %q, got %v", c.args, c.want, err)
		}
	}
	// A map with no config beside it: the gate cannot be validated.
	noCfg := t.TempDir()
	writeProjectFile(t, noCfg, "src/login.ts", "export const login = () => true\n")
	if err := mapx.Save(loadMap(t, root), filepath.Join(noCfg, mapx.DefaultPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := runCmdErr(newJudgeCmd(), t, "src/login.ts", "--root", noCfg, "--gate", "atomic", "--verdict", "pass"); err == nil ||
		!strings.Contains(err.Error(), "load config") {
		t.Errorf("no config: got %v", err)
	}
}

// A judgment gate that declares `guide:` is answered once judged: the guide→target edge
// records the gate, and the next check does not ask again.
func TestJudge_guideGateCountsAsAnswered(t *testing.T) {
	t.Run("JDGUE-B04: A fail and then a pass stamp the guide edge issue and then ok", func(t *testing.T) {})
	root := fixtureProject(t)
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "too big")
	if v, ok := loadMap(t, root).JudgedBy("src/login.ts", "atomic"); !ok || v != "issue" {
		t.Fatalf("the judged gate must be answered on the guide edge: verdict %q, answered %v", v, ok)
	}
}

// In manual mode the judge writes no issue unless asked; every other mode keeps writing it.
func TestJudgeWritesIssue(t *testing.T) {
	t.Run("JDGUE-B09: Manual mode stamps the map and prints the report without writing an issue", func(t *testing.T) {})
	manual := &config.Config{Workflow: &config.Workflow{Mode: config.ModeManual}}
	local := &config.Config{Workflow: &config.Workflow{Mode: config.ModeLocal}}
	for _, c := range []struct {
		name   string
		cfg    *config.Config
		record bool
		want   bool
	}{
		{"manual, no flag", manual, false, false},
		{"manual, --record-issues", manual, true, true},
		{"local", local, false, true},
		{"no workflow block (local)", &config.Config{}, false, true},
	} {
		if got := judgeWritesIssue(c.cfg, c.record); got != c.want {
			t.Errorf("%s: judgeWritesIssue = %v, want %v", c.name, got, c.want)
		}
	}
}

// The fallback knows the unit by identity in any language: a Go test not yet in the map
// lands on its unit's spec, as a TypeScript one does.
func TestUnitExistingPiece_goAndTestTargets(t *testing.T) {
	t.Run("JDGUE-B12: A test target not in the map is recorded on its unit's spec, for a Go unit as for a TypeScript one", func(t *testing.T) {})
	g := &mapx.Graph{Nodes: []mapx.Node{
		{ID: "pkg/foo.spec.md", Kind: mapx.KindSpec},
		{ID: "web/x.spec.md", Kind: mapx.KindSpec},
		{ID: "lib/only_code.go", Kind: mapx.KindCode},
	}}
	cases := map[string]string{
		"pkg/foo_test.go":       "pkg/foo.spec.md",
		"pkg/foo.go":            "pkg/foo.spec.md",
		"web/x.test.ts":         "web/x.spec.md",
		"lib/only_code_test.go": "lib/only_code.go",
		"pkg/other_test.go":     "",
	}
	for target, want := range cases {
		if got := unitExistingPiece(g, target); got != want {
			t.Errorf("%s → %q, want %q", target, got, want)
		}
	}
}

func TestJudge_recordsTheRuler(t *testing.T) {
	t.Run("JDGUE-B13: A judgment is recorded with its ruler, and a changed guide asks again", func(t *testing.T) {})
	extra := "  - name: lonely\n    measures: judgment\n    on: [code]\n    guide: guides/LONELY.md\n"
	root := fixtureProjectWith(t, extra, fixtureSpec)
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "lonely", "--verdict", "pass")
	cfg, err := config.Load(filepath.Join(root, "anchors.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var gc config.Gate
	for _, g := range cfg.Gates {
		if g.Name == "lonely" {
			gc = g
		}
	}
	before := gate.RulerRev(gc, root)
	g := loadMap(t, root)
	if _, ok := g.JudgedAgainst("src/login.ts", "lonely", false, before); !ok || before == "" {
		t.Fatalf("the judgment holds against the ruler it was given (%q)", before)
	}
	writeProjectFile(t, root, "guides/LONELY.md", "# Nobody points here\n\nA new rule.\n")
	gc.Ask = gc.Ask + " " // a fresh key: the ruler is read once per process
	after := gate.RulerRev(gc, root)
	if after == before {
		t.Fatal("the changed guide moves the ruler")
	}
	if _, ok := g.JudgedAgainst("src/login.ts", "lonely", false, after); ok {
		t.Error("a changed guide asks the target again, with no governs edge between them")
	}
}

func TestJudge_manualModeKeepsTheReason(t *testing.T) {
	t.Run("JDGUE-B16: With no issue written, the reason stays in the map until a pass", func(t *testing.T) {})
	root := fixtureProjectWith(t, "workflow:\n  mode: manual\n", fixtureSpec)
	reasons := func() []mapx.JudgmentReason {
		if n := loadMap(t, root).Node("src/login.ts"); n != nil {
			return n.Reasons
		}
		return nil
	}
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "first")
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "  the better one\nline two ")
	if r := reasons(); len(r) != 1 || r[0].Gate != "atomic" || r[0].Verdict != "fail" || r[0].Reason != "the better one\nline two" || r[0].Rev == "" {
		t.Fatalf("the last reason of the gate, kept: %+v", r)
	}
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "fail", "--reason", "in the issue", "--record-issues")
	if r := reasons(); len(r) != 0 {
		t.Errorf("an issue keeps the reason, the map does not: %+v", r)
	}
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "waived", "--reason", "no such target")
	if r := reasons(); len(r) != 1 || r[0].Verdict != "waived" {
		t.Errorf("a waiver's reason is kept: %+v", r)
	}
	runCmd(t, newJudgeCmd(), "src/login.ts", "--root", root, "--gate", "atomic", "--verdict", "pass")
	if r := reasons(); len(r) != 0 {
		t.Errorf("a pass drops it: %+v", r)
	}
}
