// @anchors
//   code: GGTGV
//   ref: GVGDG

package governance_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/testkit"

	"github.com/co2-lab/anchors/cmd/anchors/flow"
	"github.com/co2-lab/anchors/cmd/anchors/governance"
	"github.com/co2-lab/anchors/cmd/anchors/mapcmd"
	"github.com/co2-lab/anchors/cmd/anchors/ops"
	"github.com/co2-lab/anchors/cmd/anchors/panel"
	"github.com/co2-lab/anchors/cmd/anchors/quality"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/initx"
	"github.com/co2-lab/anchors/internal/settings"
	"github.com/spf13/cobra"
)

// These tests live in the external package on purpose: the ops package imports this one,
// so only from outside can the whole command tree be built, and the guides are read the
// way a user reads them — through `anchors guide <name>`, not through the constants.

// guideTitles is the set of guide subcommands and the first line each one prints.
var guideTitles = map[string]string{
	"code":       "# Code guide",
	"feature":    "# Feature guide",
	"flag":       "# Feature flag guide",
	"process":    "# Process guide",
	"guide":      "# Guide guide",
	"header":     "# Header guide",
	"navigation": "# Navigation guide",
	"journey":    "# Journey guide",
	"measure":    "# Measure guide",
	"monitor":    "# Monitor guide",
	"journal":    "# Journal guide",
	"disk":       "# Disk guide",
	"processes":  "# Processes guide",
	"query":      "# Query guide",
	"changelog":  "# Changelog guide",
	"plan":       "# Plan guide",
	"product":    "# Product doctrine guide",
	"guidance":   "# Guidance guide",
	"project":    "# Project guide",
	"setup":      "# Setup guide",
	"review":     "# Review guide",
	"spec":       "# Spec guide",
	"test":       "# Test guide",
	"work":       "# Work guide",
	"workflow":   "# Workflow guide",
	"report-bug": "# Report-bug guide",
	"waivers":    "# Waivers guide",
	"evidence":   "# Evidence guide",
	"codes":      "# Codes guide",
	"merge":      "# Merge guide",
	"units":      "# Units guide",
	"plugin":     "# Plugin guide",
	"gates":      "# Gates guide",
}

// captureOut collects what fn writes to os.Stdout: the guides print with fmt.Print.
func captureOut(t *testing.T, fn func()) string {
	t.Helper()
	return testkit.CaptureStdout(t, fn)
}

// governanceRoot is a root holding only what this package registers.
func governanceRoot() *cobra.Command {
	root := &cobra.Command{Use: "anchors", SilenceUsage: true, SilenceErrors: true}
	governance.Register(root)
	return root
}

// guideOut runs `anchors guide <args>` and returns what it printed.
func guideOut(t *testing.T, args ...string) string {
	t.Helper()
	root := governanceRoot()
	root.SetArgs(append([]string{"guide"}, args...))
	var err error
	out := captureOut(t, func() { err = root.Execute() })
	if err != nil {
		t.Fatalf("anchors guide %v: %v", args, err)
	}
	return out
}

// guideIn prints a guide the way a project with no declaration would see it.
func guideIn(t *testing.T, name string) string {
	t.Helper()
	if name == "review" || name == "work" {
		return guideOut(t, name, "--root", t.TempDir())
	}
	return guideOut(t, name)
}

func flat(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestBareGuidePrintsThePlaybook(t *testing.T) {
	t.Run("GVGDG-B01: Bare guide prints the operating playbook", func(t *testing.T) {})
	out := guideOut(t)
	if !strings.HasPrefix(out, "# Operating Anchors (guide for AI agents)\n") {
		t.Errorf("bare `guide` should print the playbook:\n%.200s", out)
	}
	if !strings.Contains(out, "## The development flow") || !strings.Contains(out, "## Command reference") {
		t.Errorf("the playbook should carry the flow and the command reference:\n%.200s", out)
	}
}

func TestEachGuideSubcommandPrintsItsGuide(t *testing.T) {
	t.Run("GVGDG-B02: Each guide subcommand prints its own guide", func(t *testing.T) {})
	guide, _, err := governanceRoot().Find([]string{"guide"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range guide.Commands() {
		got = append(got, c.Name())
		if c.Short == "" {
			t.Errorf("`guide %s` needs a short description: it is what --help shows", c.Name())
		}
	}
	var want []string
	for name := range guideTitles {
		want = append(want, name)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("guide subcommands = %v, want %v", got, want)
	}
	seen := map[string]string{}
	for name, title := range guideTitles {
		out := guideIn(t, name)
		if !strings.HasPrefix(out, title) {
			t.Errorf("`guide %s` should start with %q, got:\n%.120s", name, title, out)
		}
		if other, dup := seen[out]; dup {
			t.Errorf("`guide %s` prints the same text as `guide %s`", name, other)
		}
		seen[out] = name
	}
}

// The Long help's hand-written list named 8 of the 13 subcommands.
func TestGuideHelpListsEverySubcommand(t *testing.T) {
	t.Run("GVGDG-B14: guide --help lists every subcommand", func(t *testing.T) {})
	guide, _, err := governanceRoot().Find([]string{"guide"})
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]int{}
	for _, l := range strings.Split(guide.Long, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(l), "anchors guide "); ok {
			listed[strings.Fields(rest)[0]]++
		}
	}
	for _, c := range guide.Commands() {
		if listed[c.Name()] != 1 {
			t.Errorf("`anchors guide --help` must list `guide %s` once, listed %d time(s)", c.Name(), listed[c.Name()])
		}
		delete(listed, c.Name())
	}
	for name := range listed {
		t.Errorf("`anchors guide --help` lists `guide %s`, which is not a subcommand", name)
	}
}

func TestReviewAndWorkAppendTheAutonomySection(t *testing.T) {
	t.Run("GVGDG-B03: The review and work guides append the autonomy section of the root they are given", func(t *testing.T) {})
	dev := t.TempDir()
	if err := settings.Save(dev, settings.Settings{Role: "dev", DecidedAt: "2026-09-26"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"review", "work"} {
		out := guideOut(t, name, "--root", dev)
		if !strings.HasPrefix(out, guideTitles[name]) {
			t.Errorf("`guide %s` should print its guide first:\n%.120s", name, out)
		}
		if !strings.Contains(out, "## When you do not know") || !strings.Contains(out, "**Your role (Dev) does NOT decide") {
			t.Errorf("`guide %s --root` should append the section for the role declared there:\n%s", name, out)
		}
		if strings.Index(out, "## When you do not know") < len(guideTitles[name]) {
			t.Errorf("the autonomy section comes after the guide in `guide %s`", name)
		}
		// a root with no project at all is not a failure: the section is read from a
		// directory with no declaration, and says so
		out = guideOut(t, name, "--root", filepath.Join(t.TempDir(), "nowhere"))
		if !strings.Contains(out, "**You did not declare a role**") {
			t.Errorf("`guide %s` outside a project should still print, with no role:\n%s", name, out)
		}
	}
}

func TestOnlyReviewAndWorkDependOnTheProject(t *testing.T) {
	t.Run("GVGDG-X01: Only the review, work and gates guides depend on the project", func(t *testing.T) {})
	guide, _, err := governanceRoot().Find([]string{"guide"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range guide.Commands() {
		hasRoot := c.Flags().Lookup("root") != nil
		wants := c.Name() == "review" || c.Name() == "work" || c.Name() == "gates"
		if hasRoot != wants {
			t.Errorf("`guide %s` takes --root = %v, want %v", c.Name(), hasRoot, wants)
		}
		if wants {
			continue
		}
		if out := guideOut(t, c.Name()); strings.Contains(out, "## When you do not know") {
			t.Errorf("`guide %s` should print its text alone, without the autonomy section", c.Name())
		}
	}
}

func TestRegisterAddsTheGovernanceCommands(t *testing.T) {
	t.Run("GVGDG-B04: Register adds exactly the four governance commands", func(t *testing.T) {})
	var got []string
	for _, c := range governanceRoot().Commands() {
		got = append(got, c.Name())
	}
	slices.Sort(got)
	if want := []string{"audit", "compliance", "governs", "guide"}; !slices.Equal(got, want) {
		t.Errorf("Register added %v, want %v", got, want)
	}
}

// fullTree is every command name the real root registers, at any depth.
func fullTree() map[string]bool {
	root := &cobra.Command{Use: "anchors"}
	governance.Register(root)
	mapcmd.Register(root)
	quality.Register(root)
	flow.Register(root)
	ops.Register(root)
	panel.Register(root, nil)
	names := map[string]bool{}
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		names[c.Name()] = true
		for _, s := range c.Commands() {
			walk(s)
		}
	}
	walk(root)
	return names
}

// A guide that sends the reader to a command that does not exist leaves them with
// `unknown command` and nowhere to go. "the anchors <word>" is prose about the documents,
// not a command.
func TestEveryCommandAGuideCitesExists(t *testing.T) {
	t.Run("GVGDG-I01: Every command a guide cites exists in the command tree", func(t *testing.T) {})
	registered := fullTree()
	re := regexp.MustCompile(`anchors ([a-z][a-z-]*)`)
	texts := map[string]string{"(playbook)": guideOut(t)}
	for name := range guideTitles {
		texts[name] = guideIn(t, name)
	}
	cited := 0
	for name, text := range texts {
		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
			if strings.HasSuffix(text[:m[0]], "the ") {
				continue
			}
			cited++
			if cmd := text[m[2]:m[3]]; !registered[cmd] {
				t.Errorf("guide %s tells the reader to run `anchors %s`, and no such command exists", name, cmd)
			}
		}
	}
	if cited == 0 {
		t.Fatal("no `anchors <command>` found in any guide — the pattern broke and the test would pass empty")
	}
}

// The label name in the guide has to be the REAL one. The guide once said
// `anchors:sob-<n>`, the name before the migration to English, and whoever followed it
// looked on the board for a label that does not exist.
func TestWorkGuideUsesTheRealLabelNames(t *testing.T) {
	t.Run("GVGDG-I02: The work guide uses the real label names", func(t *testing.T) {})
	work := guideIn(t, "work")
	if strings.Contains(work, "anchors:sob-") {
		t.Error("the work guide uses the OLD label name")
	}
	for _, label := range []string{initx.PrefixoLabelSob, initx.LabelNeedsUser} {
		if !strings.Contains(work, label) {
			t.Errorf("the work guide should use the real label %q", label)
		}
	}
}

// THE VERDICT IS A LINE THE PIPELINE READS (reference app). The closed cycle: each
// verdict line the guide shows, with a name in place of <you>, is parsed by the very
// expression `anchors-pr-checks.yml` runs — a guide teaching another spelling would leave
// every reviewed PR pending forever.
func TestReviewVerdictLineIsWhatThePipelineParses(t *testing.T) {
	t.Run("GVGDG-I03: The verdict line the review guide teaches is the one the pipeline parses", func(t *testing.T) {})
	wf, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "initx", "workflows", "anchors-pr-checks.yml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`sed -nE 's/(\^anchors-review: [^/]*)/`).FindSubmatch(wf)
	if m == nil {
		t.Fatal("the pipeline's verdict expression was not found in anchors-pr-checks.yml")
	}
	pipeline := regexp.MustCompile(string(m[1]))
	review := guideIn(t, "review")
	for _, verdict := range []string{"approved", "rejected"} {
		taught := "    anchors-review: " + verdict + " by <you>\n"
		if !strings.Contains(review, taught) {
			t.Errorf("the review guide should show %q as a copyable block", strings.TrimSpace(taught))
			continue
		}
		line := strings.Replace(strings.TrimSpace(taught), "<you>", "agent-b", 1)
		got := pipeline.FindStringSubmatch(line)
		if got == nil || got[1] != verdict || got[2] != "agent-b" {
			t.Errorf("the pipeline does not read the taught line %q as %s by agent-b (got %v)", line, verdict, got)
		}
	}
}

// WHO counts: the assigned reviewer, after the assignment — otherwise the reviewer of an
// earlier round, or any agent, could sign.
func TestReviewGuideTeachesWhoCountsAndWhichVerdictWins(t *testing.T) {
	t.Run("GVGDG-B05: The review guide teaches who counts and which verdict wins", func(t *testing.T) {})
	review := flat(guideIn(t, "review"))
	for _, want := range []string{
		"Only the reviewer the claim assigned counts",
		"only a line posted after the assignment",
		"the last one wins",
		"Inside a code block the line is an example, not a verdict",
	} {
		if !strings.Contains(review, want) {
			t.Errorf("the review guide should say %q", want)
		}
	}
}

// The review guide said how to judge and never said WHO MOVES THE CARD. Measured: two
// independent reviews ran in parallel over the same PR. The first approved and moved the
// card to `ready-to-test` by hand, with the PR open. The second found a real defect and
// did NOT touch the state — the first had created the fact that blocked it.
func TestReviewGuideSaysTheReviewerDoesNotMoveTheCard(t *testing.T) {
	t.Run("GVGDG-B06: The review guide says the reviewer does not move the card", func(t *testing.T) {})
	review := guideIn(t, "review")
	if !strings.Contains(review, "YOU DO NOT MOVE THE CARD") {
		t.Error("the review guide should say explicitly that the reviewer does not move the card")
	}
	// the FACT that moves each state — without it "do not move" is a ban with no reason
	if !strings.Contains(review, "MERGED") || !strings.Contains(flat(review), "when the checks") {
		t.Error("the review guide should say the checks move to `ready-to-review` and the MERGE to `ready-to-test`")
	}
	// the consequence, and which of the two errors is worse
	if !strings.Contains(review, "end of Anchors' jurisdiction") || !strings.Contains(review, "more expensive than the late state") {
		t.Error("the review guide should say why the wrong state costs more than the late one")
	}
}

// The list exists so that nothing is missed by FORGETTING. Each point has a code with no
// gap in the numbering (a gap is a point deleted without anyone noticing), and each one
// distils a ruler the prose above already explains.
func TestReviewGuideCarriesAnchoredConformancePoints(t *testing.T) {
	t.Run("GVGDG-B07: The review guide carries continuous conformance points anchored in its prose", func(t *testing.T) {})
	review := guideIn(t, "review")
	const heading = "## Pontos de conformidade"
	at := strings.Index(review, heading)
	if at < 0 {
		t.Fatal("the review guide has no conformance points section")
	}
	// the heading must be one the `guide-checklist` gate recognises
	if !slices.Contains(i18n.AllTranslations("section.title.compliance_points"), strings.TrimPrefix(heading, "## ")) {
		t.Errorf("%q is not a heading the guide-checklist gate recognises", heading)
	}
	for i := 1; i <= 19; i++ {
		if code := "REV-CK" + itoa(i) + ":"; !strings.Contains(review, code) {
			t.Errorf("point %s is missing — the numbering has a gap", code)
		}
	}
	if strings.Contains(review, "REV-CK20:") {
		t.Error("a 20th point appeared: extend this test and its anchors together")
	}
	body := review[:at]
	anchors := map[string]string{
		"REV-CK1":  "do the checks EXIST?",
		"REV-CK3":  "decide what it needed to decide",
		"REV-CK4":  "realize the rule, or only cite it",
		"REV-CK5":  "AWAITING JUDGMENT?",
		"REV-CK6":  "@TBD",
		"REV-CK7":  "contradict each other",
		"REV-CK10": "Checked:",
		"REV-CK11": "PROVE, or only execute",
		"REV-CK12": "WHICH requirement it proves",
		"REV-CK13": "change without saying",
		"REV-CK14": "DO NOT MOVE THE CARD",
		"REV-CK15": "YOUR VERDICT IS A LINE ON THE PR",
		"REV-CK16": "walk its variations, or stop at the first draft?",
		"REV-CK17": "state the INTENT, or the mechanism?",
		"REV-CK18": "FIX carries its rule",
		"REV-CK19": "name another unit by its code?",
	}
	for ck, anchor := range anchors {
		if !strings.Contains(body, anchor) {
			t.Errorf("%s has no prose above the list (looked for %q)", ck, anchor)
		}
	}
	// the list does NOT replace the checks
	if !strings.Contains(flat(review), "NOT a substitute for the checks") {
		t.Error("the list should say it is not a substitute for the checks")
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

// THE GUIDE HAS TO TEACH THE CLAIM — it is the first command. Measured in the reference
// project: 38 of 44 PRs were opened with the card still in `to-do`, and the review queue
// showed ONE item while 46 pieces of work waited.
func TestWorkGuideTeachesTheClaimFirst(t *testing.T) {
	t.Run("GVGDG-B08: The work guide teaches the claim as the first step", func(t *testing.T) {})
	work := guideIn(t, "work")
	claim := strings.Index(work, "anchors next")
	order := strings.Index(work, "## The order")
	if claim < 0 || order < 0 {
		t.Fatalf("the work guide should teach `anchors next` and the board order (next at %d, order at %d)", claim, order)
	}
	if claim > order {
		t.Error("`anchors next` is taught after the board order — it is the FIRST command")
	}
	if !strings.Contains(work, "ANCHORS_SESSION") {
		t.Error("the work guide should say to declare ANCHORS_SESSION before claiming")
	}
	// and WHY: without the reason the claim becomes ceremony, and ceremony is skipped
	if !strings.Contains(work, "find it empty") {
		t.Error("the work guide should say why the claim matters (the review queue left empty)")
	}
}

// PUSHING IS NOT DELIVERING. An agent diagnosed correctly why the CI failed, rebuilt,
// pushed — and ended the turn with "awaiting the new round". The card stayed
// `in-progress` with its name on it.
func TestWorkGuideMakesTheAgentWaitForTheCI(t *testing.T) {
	t.Run("GVGDG-B09: The work guide makes the agent wait for the CI verdict", func(t *testing.T) {})
	work := guideIn(t, "work")
	for _, want := range []string{
		"--watch",       // the command that waits for the agent
		"work review",   // what is missing in the PR that is yours
		"escalate",      // the only legitimate exit that is not green
		"in-progress",   // the cost of stopping halfway
		"half the work", // the correct diagnosis is half the work
		"is not a stopping point",
		"does not close the card",
	} {
		if !strings.Contains(work, want) {
			t.Errorf("the work guide should cover waiting for the CI (expected %q)", want)
		}
	}
}

// WHO CLOSES THE CARD IS THE MERGE. Measured: a project accumulated 25 green PRs awaiting
// review with ZERO cards in `ready-to-review` — they had been closed by hand a minute
// before the PR was opened.
func TestWorkGuideForbidsClosingTheCardByHand(t *testing.T) {
	t.Run("GVGDG-B10: The work guide forbids closing the card by hand", func(t *testing.T) {})
	work := guideIn(t, "work")
	for _, want := range []string{"YOU DO NOT CLOSE THE CARD", "Who closes it is the MERGE", "review queue empties", "NEW work", "25 green PRs"} {
		if !strings.Contains(work, want) {
			t.Errorf("the work guide should say %q", want)
		}
	}
}

// A finding that is not the card's own is recorded, tied to the card, and — before a new
// decision is opened — checked against the decision queue that already exists (measured:
// 23 open escalations were seven decisions).
func TestWorkGuideRoutesAFindingThroughEscalate(t *testing.T) {
	t.Run("GVGDG-B11: The work guide sends a finding through escalate and reads the decision queue first", func(t *testing.T) {})
	work := guideIn(t, "work")
	for _, want := range []string{"anchors escalate", "--card", "--for-user", "anchors judge --pending", "@TBD", "gh issue list"} {
		if !strings.Contains(work, want) {
			t.Errorf("the work guide should cover %q", want)
		}
	}
	query := strings.Index(work, "gh issue list --label "+initx.LabelNeedsUser)
	escalate := strings.Index(work, "--for-user")
	if query < 0 || escalate < 0 || query > escalate {
		t.Errorf("the decision queue must be read before `--for-user` is taught (query at %d, --for-user at %d)", query, escalate)
	}
}

// The discover phase runs in the conversation, with no gate to confront it later: if the
// guide loses a piece, nobody finds out by a failure. And the phase only serves if the
// playbook sends the agent there BEFORE planning.
func TestProjectGuideCoversTheDiscoverPhase(t *testing.T) {
	t.Run("GVGDG-B12: The project guide covers the discover phase and the playbook points to it before planning", func(t *testing.T) {})
	project := guideIn(t, "project")
	for _, want := range []string{
		"PROJECT.md", "INSIGHTS.md", "Discarded", "inconsistency review", "CONVERSATION",
		"ONE question at a time", "OPINIONATED", "anchors init",
		"Stage 1 — Purpose and form",
		"Stage 2 — Language and runtime",
		"Stage 3 — Architecture and paradigm",
		"Stage 4 — Macro structure and file conventions",
		"Stage 5 — Tooling and formatting",
		"indentation", "extensions", "editors", "paradigm", "co-location",
	} {
		if !strings.Contains(project, want) {
			t.Errorf("the project guide should cover %q", want)
		}
	}
	playbook := guideOut(t)
	for _, want := range []string{"anchors guide project", "PROJECT.md", "INSIGHTS.md"} {
		if !strings.Contains(playbook, want) {
			t.Errorf("the playbook should cite %q", want)
		}
	}
	discover := strings.Index(playbook, "### 0.5. DISCOVER")
	plan := strings.Index(playbook, "### 1. PLAN")
	if discover < 0 || plan < 0 || discover > plan {
		t.Errorf("DISCOVER should come before PLAN in the playbook (discover at %d, plan at %d)", discover, plan)
	}
}

// A boundary rule applies to every input; the guide says which instrument proves it for
// each shape of input space (reference app), and teaches the refresh of the stamp.
func TestTestGuideNamesInstrumentsAndTheStampRefresh(t *testing.T) {
	t.Run("GVGDG-B13: The test guide names the instrument per input shape and teaches the stamp refresh", func(t *testing.T) {})
	test := guideIn(t, "test")
	for _, want := range []string{
		"SMALL AND CLOSED", "EXHAUSTIVE", "LARGE BUT STRUCTURED", "TABLE OF CLASSES", "OPEN", "never a\n  list of the forbidden",
		"anchors stamp --refresh", "mock-stamped", "same commit",
	} {
		if !strings.Contains(test, want) {
			t.Errorf("the test guide should say %q", want)
		}
	}
}

func TestGuidesTellAFixFromABug(t *testing.T) {
	t.Run("GVGDG-B15: The guides tell a fix from a bug and ask for the marker", func(t *testing.T) {})
	work := guideIn(t, "work")
	for _, want := range []string{"## When what you deliver fixes something", "SHIPPED", "fix(<scope>):",
		"Bug: <where it was seen", "Its own commit", "Reproduce first", "GAP IN THE SPEC"} {
		if !strings.Contains(work, want) {
			t.Errorf("the work guide should say %q", want)
		}
	}
	if !strings.Contains(guideIn(t, "code"), "When what you deliver fixes something") {
		t.Error("the code guide should point to the fix section")
	}
	if !strings.Contains(guideIn(t, "review"), "Is each fix its own commit, and is each bug marked?") {
		t.Error("the review guide should ask whether each fix is its own commit and each bug is marked")
	}
}

func TestChangelogGuideTellsTechnicalFromProduct(t *testing.T) {
	t.Run("GVGDG-B16: The changelog guide tells the technical changelog from the product one", func(t *testing.T) {})
	g := guideIn(t, "changelog")
	for _, want := range []string{"TECHNICAL changelog", "## The product changelog (recommended)",
		"Write it with an agent, from the technical changelog", "**Bugs fixed**",
		"**Fixes** without", "**Chores**", "If it matters to\n  the product"} {
		if !strings.Contains(g, want) {
			t.Errorf("the changelog guide should say %q", want)
		}
	}
}

func TestGuides_theSpecIsWrittenInFourPasses(t *testing.T) {
	t.Run("GVGDG-B17: The spec guide asks for four passes and a review", func(t *testing.T) {})
	g := guideIn(t, "spec")
	for _, want := range []string{"## Writing it: every section, every variation, then a review",
		"1. WALK EVERY SECTION", "Every INPUT the unit accepts", "Every EFFECT", "Every FAILURE",
		"Every STATE the unit reads that another unit also reads",
		"2. DERIVE THE VARIATIONS", "3. GENERALIZE", "an invariant", "4. REVIEW WHAT YOU WROTE",
		"the INTENT, or the mechanism", "WHEN A DEFECT REACHES YOU"} {
		if !strings.Contains(g, want) {
			t.Errorf("the spec guide should say %q", want)
		}
	}
	if strings.Index(g, "## Writing it") > strings.Index(g, "## Spec rules") {
		t.Error("the passes come before the spec rules, right after the sections they walk")
	}
}

func TestReportBugGuide_tellsReportsAndGoesOn(t *testing.T) {
	t.Run("GVGDG-B18: The report-bug guide says how to tell, report and go on", func(t *testing.T) {})
	for _, want := range []string{"Is it Anchors, or the project?", "MINIMAL CASE, made up", "PUBLIC",
		"--dry-run", "While the fix does not come", "Do not edit Anchors' installed files", "[skip-<gate>@<CODE>: Anchors issue"} {
		if !strings.Contains(guideOut(t, "report-bug"), want) {
			t.Errorf("the report-bug guide lacks %q", want)
		}
	}
	for _, want := range []string{"anchors report-bug", "anchors guide report-bug"} {
		if !strings.Contains(guideOut(t), want) {
			t.Errorf("the playbook does not point to %q", want)
		}
	}
}

func TestGuides_recommendVisualRegressionPerState(t *testing.T) {
	t.Run("GVGDG-B19: The guides recommend visual regression for every state of a visual unit", func(t *testing.T) {})
	test := guideOut(t, "test")
	for _, want := range []string{"## Visual regression", "EVERY state", "{CODE}-VR-<state>", "VR TEST", "BASELINE IMAGE",
		"vr-states-covered", "vr-scenarios-tested", "vr-scenarios-of-states", "vr-tests-of-scenarios", "@no-vr: <reason>"} {
		if !strings.Contains(test, want) {
			t.Errorf("the test guide lacks %q", want)
		}
	}
	if !strings.Contains(guideOut(t, "spec"), "VISUAL REGRESSION") {
		t.Error("the spec guide does not point a visual unit's states to visual regression")
	}
	if !strings.Contains(guideOut(t, "feature"), "PER STATE") {
		t.Error("the feature guide does not ask for the VR scenario")
	}
}

func TestTestGuide_recommendsContractTests(t *testing.T) {
	t.Run("GVGDG-B20: The test guide recommends a contract test against the compiled OpenAPI for every API unit", func(t *testing.T) {})
	for _, want := range []string{"## Contract tests (APIs)", "{CODE}-CT", "LOADS the OpenAPI", "contract-tested", "Schemathesis"} {
		if !strings.Contains(guideOut(t, "test"), want) {
			t.Errorf("the test guide lacks %q", want)
		}
	}
}

func TestSpecGuide_validationsLeadToStatesAndErrorsShowMessages(t *testing.T) {
	t.Run("GVGDG-B21: The spec guide ties validations to state transitions and errors to messages", func(t *testing.T) {})
	spec := guideOut(t, "spec")
	for _, want := range []string{"TRIGGER of a State Flow row", "@no-state: <reason>", "validation-transitions", "@no-message: <reason>", "error-message-declared"} {
		if !strings.Contains(spec, want) {
			t.Errorf("the spec guide lacks %q", want)
		}
	}
	if !strings.Contains(guideOut(t, "test"), "EVERY message it catalogs") {
		t.Error("the test guide does not ask a capture of every message")
	}
}

func TestSpecGuide_environmentVariables(t *testing.T) {
	t.Run("GVGDG-B22: The spec guide asks every unit that reads environment variables to declare them", func(t *testing.T) {})
	spec := guideOut(t, "spec")
	for _, want := range []string{"ENVIRONMENT VARIABLES", "Environment Variables", "env-declared", "deprecated"} {
		if !strings.Contains(spec, want) {
			t.Errorf("the spec guide lacks %q", want)
		}
	}
}

func TestSpecGuide_loadingUnitsHaveALoadError(t *testing.T) {
	t.Run("GVGDG-B23: The spec guide asks a unit that loads data for its four states and the failure of its load", func(t *testing.T) {})
	spec := guideOut(t, "spec")
	for _, want := range []string{"LOAD ERROR", "not found", "failure-declared", "failure-handled", "screen preset"} {
		if !strings.Contains(spec, want) {
			t.Errorf("the spec guide lacks %q", want)
		}
	}
}

func TestGuides_theFlagsBesideTheCode(t *testing.T) {
	t.Run("GVGDG-B24: The header guide names the flags beside the code, and the navigation guide shows the screen's In and Out and the flag on every call", func(t *testing.T) {})
	if h := guideOut(t, "header"); !strings.Contains(h, "the flags are the FILE's: one per module it uses") || !strings.Contains(h, "(* @dep: EVALC *)") {
		t.Error("the header guide says how a language with no import line is flagged")
	}
	header := guideOut(t, "header")
	for _, want := range []string{"@dep: TOKNS", "@dep[db]: transactions", "dependency_kinds", "@no-dep: <reason>", "@used-by: DRSSD (DeletionStatus)", "@navigates: GLDTG [HOMEH-A01]", "@no-nav: <reason>", "dep-declared", "used-by-declared", "anchors guide navigation"} {
		if !strings.Contains(header, want) {
			t.Errorf("the header guide lacks %q", want)
		}
	}
	nav := guideOut(t, "navigation")
	for _, want := range []string{"### In", "### Out", "| Rule | Destination | Action |", "navigation.goBack()", "@navigates: HOMEH, GOALG", "nav-annotated", "nav-matches-spec", "nav-symmetric", "nav-reachable", "entry: [Home]", "{{ with navigation }}", "anchors map nav", "@dormant: plan mode is off"} {
		if !strings.Contains(nav, want) {
			t.Errorf("the navigation guide lacks %q", want)
		}
	}
}

func TestSpecGuide_declaresNoDependency(t *testing.T) {
	t.Run("GVGDG-B25: The spec guide says a spec declares no dependency", func(t *testing.T) {})
	spec := guideOut(t, "spec")
	for _, want := range []string{"No dependency", "@dep:", "in the code and in the tests", "product doctrine", "@realizes"} {
		if !strings.Contains(spec, want) {
			t.Errorf("the spec guide lacks %q", want)
		}
	}
	if strings.Contains(spec, "`DEPn` rows") {
		t.Error("the rule uses no longer cite DEPn rows")
	}
}

func TestGuides_teachTheFreeze(t *testing.T) {
	t.Run("GVGDG-B26: The guides teach the freeze", func(t *testing.T) {})
	header := guideOut(t, "header")
	for _, want := range []string{"'frozen: <code>'", "'@frozen: <code>'", "anchors freeze --reason", "anchors freeze show", "anchors thaw <code>", "DO NOT CHANGE IT WITHOUT\nAN ORDER FROM A PERSON"} {
		if !strings.Contains(header, want) {
			t.Errorf("the header guide lacks %q", want)
		}
	}
	product := guideOut(t, "product")
	for _, want := range []string{"## Freezes", "- **LIMIT-F01** — the plan mode ships next quarter", "freeze-consistent", "A freeze entry is not a rule to realize."} {
		if !strings.Contains(product, want) {
			t.Errorf("the product guide lacks %q", want)
		}
	}
}

func TestReviewGuide_eachItemIsAFinding(t *testing.T) {
	t.Run("GVGDG-B27: A rejection registers each item as a finding", func(t *testing.T) {})
	review := guideOut(t, "review")
	for _, want := range []string{"EACH item you ask to change is a finding of its own", "anchors escalate \"<the item>\" --about <file> --card <the PR's card>", "The text of a review is not state", "close the\nfindings the PR answered"} {
		if !strings.Contains(review, want) {
			t.Errorf("the review guide lacks %q", want)
		}
	}
}

func TestGuidanceGuide(t *testing.T) {
	t.Run("GVGDG-B28: The guidance guide says what the working agreement must say", func(t *testing.T) {})
	g := guideOut(t, "guidance")
	for _, want := range []string{"CONTRIBUTING.md — the working agreement", "'@AGENTS.md'", "THE ORDER OF THE WORK", "THE LAYERS", "WHERE WORK COMES FROM", "NEVER '--no-verify'", "WATCHING LONG WORK", "'anchors monitor run -- <command>'", "What contradicts the agreement", "'guidance-linked'", "'guidance-honored'"} {
		if !strings.Contains(g, want) {
			t.Errorf("the guidance guide lacks %q", want)
		}
	}
}

func TestPlanGuide_unplannedWork(t *testing.T) {
	t.Run("GVGDG-B29: The plan guide says how to record unplanned work", func(t *testing.T) {})
	g := guideOut(t, "plan")
	for _, want := range []string{"WORK THE PLAN DOES NOT LIST", "--unplanned", "The plan is not\nrewritten for it"} {
		if !strings.Contains(g, want) {
			t.Errorf("the plan guide lacks %q", want)
		}
	}
}

func TestPlanGuide_concerns(t *testing.T) {
	t.Run("GVGDG-B43: The plan guide says how a plan answers the declared concerns", func(t *testing.T) {})
	g := guideOut(t, "plan")
	for _, want := range []string{"Cross-cutting concerns", "`concerns:`", "@concern security:", "does not apply", "`plan-concerns`", "revised by a new plan", "'anchors drift concerns'"} {
		if !strings.Contains(g, want) {
			t.Errorf("the plan guide lacks %q", want)
		}
	}
}

func TestSpecGuide_limitsAndRisk(t *testing.T) {
	t.Run("GVGDG-B44: The spec guide asks budgets in Limits and cites the risk records", func(t *testing.T) {})
	g := guideOut(t, "spec")
	for _, want := range []string{"Any unit with a BUDGET", "what happens past it", "`threat-controlled`", "`data-class-honoured`", "`@concern`"} {
		if !strings.Contains(g, want) {
			t.Errorf("the spec guide lacks %q", want)
		}
	}
}

func TestGuideGuide_rulerAsksAgain(t *testing.T) {
	t.Run("GVGDG-B45: The guide guide says a changed guide asks its targets again", func(t *testing.T) {})
	g := guideOut(t, "guide")
	for _, want := range []string{"Changing a guide asks its targets again", "RULER", "awaits judgment again", "new Anchors version", "'judgment_batch'", "'anchors drift <guide>'"} {
		if !strings.Contains(g, want) {
			t.Errorf("the guide guide lacks %q", want)
		}
	}
}

func TestEmbeddedGuides_byName(t *testing.T) {
	t.Run("GVGDG-B46: The Anchors guides are handed to the gates by name", func(t *testing.T) {})
	m := governance.EmbeddedGuides()
	for _, name := range []string{"plan", "guidance", "process", "product"} {
		if m[name] != guideOut(t, name) {
			t.Errorf("%s is under the name its subcommand prints it", name)
		}
	}
	for name, body := range m {
		if body == "" {
			t.Errorf("%s is empty", name)
		}
	}
}

func TestPlanGuide_dates(t *testing.T) {
	t.Run("GVGDG-B47: The plan guide says how a plan writes its dates", func(t *testing.T) {})
	g := guideOut(t, "plan")
	for _, want := range []string{"@target: 2027-Q1", "@release: v2", "a half (2027-H1)", "baseline", "'anchors roadmap'", "`roadmap:`"} {
		if !strings.Contains(g, want) {
			t.Errorf("the plan guide lacks %q", want)
		}
	}
}

func TestWorkflowGuide(t *testing.T) {
	t.Run("GVGDG-B48: The workflow guide explains the board's flow", func(t *testing.T) {})
	g := guideOut(t, "workflow")
	for _, want := range []string{"`workflow.flows`", "`anchors workflow --yaml`", "`anchors:<id>`", "`initial: true`", "`final: true`", "`claims`", "`review`", "clean: diverge", "branch: \"release/*\"", "`reopen: true`", "applies_to", "matches no\ndeclared gate"} {
		if !strings.Contains(g, want) {
			t.Errorf("the workflow guide lacks %q", want)
		}
	}
}

func TestWorkflowGuide_stateAndEvents(t *testing.T) {
	t.Run("GVGDG-B49: The workflow guide explains the state, the moves and the events", func(t *testing.T) {})
	g := guideOut(t, "workflow")
	for _, want := range []string{"`anchors.board.yaml`", "anchors move <card> <column|transition>", "exiting 5", "`anchors next`", "stays in its column", "`--option`", "anchors answer <card>", "`anchors decided`", "store: [files, hook]", ".anchors/outbox", "## In github mode", "`anchors workflow-guard`"} {
		if !strings.Contains(g, want) {
			t.Errorf("the workflow guide lacks %q", want)
		}
	}
}

func TestGatesGuide_publish(t *testing.T) {
	t.Run("GVGDG-B50: The gates guide says how a CI gate publishes its status", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := guideOut(t, "gates", "--root", root)
	for _, want := range []string{"'when: [ci]'", "'anchors check --publish'", "anchors/<gate>", "'anchors check --last --ci'", "'publish:'"} {
		if !strings.Contains(g, want) {
			t.Errorf("the gates guide lacks %q", want)
		}
	}
}

func TestGatesGuide(t *testing.T) {
	t.Run("GVGDG-B30: The gates guide explains the project's gates", func(t *testing.T) {})
	root := t.TempDir()
	yaml := "version: 8\nlayers: {}\ngates:\n  - name: unit-complete\n    blocking: true\n  - name: progress-intact\n    blocking: false\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	list := guideOut(t, "gates", "--root", root)
	if !strings.HasPrefix(list, "# Gates guide") || !regexp.MustCompile(`unit-complete\s+bars`).MatchString(list) ||
		!regexp.MustCompile(`progress-intact\s+informs`).MatchString(list) || strings.Contains(list, "scenario-coverage") {
		t.Errorf("the project's gates, bars or informs:\n%s", list)
	}
	if all := guideOut(t, "gates", "--root", root, "--all"); !strings.Contains(all, "scenario-coverage") {
		t.Errorf("--all lists the catalog's others:\n%s", all)
	}
	one := guideOut(t, "gates", "unit-complete", "--root", root)
	for _, want := range []string{"# Gate: unit-complete", "it BARS", "[skip-unit-complete@<CODE>: why]", "anchors check --changed", "https://anchors.co2lab.io/docs/gates/unit-complete"} {
		if !strings.Contains(one, want) {
			t.Errorf("the explanation lacks %q:\n%s", want, one)
		}
	}
	if other := guideOut(t, "gates", "scenario-coverage", "--root", root); !strings.Contains(other, "not declared") {
		t.Errorf("a catalog gate the project does not declare says so:\n%s", other)
	}
	if j := guideOut(t, "gates", "rule-fulfilled", "--root", root); !strings.Contains(j, "a judgment") || !strings.Contains(j, "The question:") {
		t.Errorf("a judgment gate says its question:\n%s", j)
	}
	r := governanceRoot()
	r.SetArgs([]string{"guide", "gates", "nowhere-gate", "--root", root})
	var err error
	captureOut(t, func() { err = r.Execute() })
	if err == nil || !strings.Contains(err.Error(), "--all") {
		t.Errorf("an unknown gate is refused, pointing to --all: %v", err)
	}
}

func TestSpecGuide_sectionsALayerCallsFor(t *testing.T) {
	t.Run("GVGDG-B31: The spec guide explains the sections a layer calls for", func(t *testing.T) {})
	spec := guideOut(t, "spec")
	for _, want := range []string{"requires_sections", "section-required", "the section says so and why"} {
		if !strings.Contains(spec, want) {
			t.Errorf("the spec guide lacks %q", want)
		}
	}
}

func TestReviewGuideTeachesThePushReview(t *testing.T) {
	t.Run("GVGDG-B32: The review guide teaches the review the push carries", func(t *testing.T) {})
	review := flat(guideIn(t, "review"))
	for _, want := range []string{"push_review", "anchors judge", "commit the map", "anchors push-review --ok", "--fail", "WHAT you validated and HOW", "A failed review stops the push", "require_gates", "settled before the push"} {
		if !strings.Contains(review, want) {
			t.Errorf("the review guide lacks %q", want)
		}
	}
}

func TestGatesGuide_implicitAndSwitchedOff(t *testing.T) {
	t.Run("GVGDG-B33: The gates guide says a gate runs undeclared, or is switched off", func(t *testing.T) {})
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if one := guideOut(t, "gates", "code-conforms", "--root", root); !strings.Contains(one, "implicit gate") || !strings.Contains(one, "enabled: false") {
		t.Errorf("an implicit gate says it runs undeclared and how to switch it off:\n%s", one)
	}
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\nlayers: {}\ngates:\n  - name: code-conforms\n    enabled: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if off := guideOut(t, "gates", "code-conforms", "--root", root); !strings.Contains(off, "switched off") {
		t.Errorf("a gate switched off says so:\n%s", off)
	}
}

func TestGuides_teachTheCodesAndTheBorder(t *testing.T) {
	t.Run("GVGDG-B34: The spec guide teaches how codes are written and what each side of an interaction says", func(t *testing.T) {
		spec := guideOut(t, "spec")
		for _, want := range []string{"code-conforms", "@code-chosen", "CODE-B999", "CODE-B01#02", "CODE-R0001", "anchors code fix --dry",
			"The rule at the border", "@answers: PROVR-E03, PROVR-E04", "@answers: PROVR-*: <why>", "failure-outcomes-answered", "journey", "@variants: present, gone", "no rule decided"} {
			if !strings.Contains(spec, want) {
				t.Errorf("the spec guide lacks %q", want)
			}
		}
	})
	t.Run("GVGDG-B35: The header guide teaches the generator's code, @code-chosen and code fix", func(t *testing.T) {
		header := guideOut(t, "header")
		for _, want := range []string{"code-conforms", "@code-chosen: <why>", "anchors code fix --dry"} {
			if !strings.Contains(header, want) {
				t.Errorf("the header guide lacks %q", want)
			}
		}
	})
	t.Run("GVGDG-B33: The gates guide says a gate runs undeclared, or is switched off", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if list := guideOut(t, "gates", "--root", root); !strings.Contains(list, "implicit ones") || !strings.Contains(list, "enabled: false") {
			t.Errorf("the gates list teaches implicit gates and how to switch one off:\n%s", list)
		}
	})
}

func TestTestGuide_survivingMutants(t *testing.T) {
	t.Run("GVGDG-B36: The test guide teaches what a surviving mutant takes, and how to audit the past", func(t *testing.T) {
		g := guideOut(t, "test")
		for _, want := range []string{"mutants-concluded", "@equivalent: <why>", "@spec-gap: <issue>", "anchors escalate",
			"git log -p -- anchors.graph.yaml", "rule_revs", "anchors review"} {
			if !strings.Contains(g, want) {
				t.Errorf("the test guide lacks %q", want)
			}
		}
	})
}

func TestJourneyGuide(t *testing.T) {
	t.Run("GVGDG-B37: The journey guide teaches how a journey is written and what its gates ask", func(t *testing.T) {
		g := guideOut(t, "journey")
		for _, want := range []string{"## Journey:", "Entries:", "Dimensions:", "@critical", "-J01", "impossible: <why>",
			"decides only the values it fixes", "journey-decided", "journey-proven", "anchors journey plan"} {
			if !strings.Contains(g, want) {
				t.Errorf("the journey guide lacks %q", want)
			}
		}
		for _, other := range []string{"product", "spec"} {
			if !strings.Contains(guideOut(t, other), "anchors guide journey") {
				t.Errorf("the %s guide does not point at the journey guide", other)
			}
		}
	})
}

func TestGuides_sharedState(t *testing.T) {
	t.Run("GVGDG-B38: The header and product guides teach the copy and the shared data", func(t *testing.T) {
		if h := guideOut(t, "header"); !strings.Contains(h, "caches: Invoice") || !strings.Contains(h, "cache-gone-decided") {
			t.Error("the header guide teaches caches")
		}
		if p := guideOut(t, "product"); !strings.Contains(p, "@data: OrgSeat") || !strings.Contains(p, "shared-write-decided") {
			t.Error("the product guide teaches @data")
		}
	})
}

func TestMeasureGuide(t *testing.T) {
	t.Run("GVGDG-B39: The measure guide teaches targets, a limit's headroom, triggers and values", func(t *testing.T) {
		g := guideOut(t, "measure")
		for _, want := range []string{"@measure:", "report=", "field=", "pattern=", "warn_at=80%", "fail_at=90%", "requirement-evidenced",
			"@trigger:", "trigger-fired", "@param:", "decision-parameter", "the artifact"} {
			if !strings.Contains(g, want) {
				t.Errorf("the measure guide lacks %q", want)
			}
		}
	})
}

func TestSpecGuide_failureConclusions(t *testing.T) {
	t.Run("GVGDG-B40: The spec guide teaches how a failure that happened is concluded", func(t *testing.T) {
		g := guideOut(t, "spec")
		for _, want := range []string{"@cause: <what was found> → <CODE>-B07", "failure-cause-closed", "@resilient: <why>", "@observing: <what was ruled out>", "anchors failures"} {
			if !strings.Contains(g, want) {
				t.Errorf("the spec guide lacks %q", want)
			}
		}
	})
}

func TestWorkGuide_propagation(t *testing.T) {
	t.Run("GVGDG-B41: The work guide teaches what to do when propagation refuses", func(t *testing.T) {
		g := guideOut(t, "work")
		for _, want := range []string{"refused for propagation", "branch_flow.propagate", "--no-verify", "anchors branch propagation"} {
			if !strings.Contains(g, want) {
				t.Errorf("the work guide lacks %q", want)
			}
		}
	})
}

func TestGatesGuide_cost(t *testing.T) {
	t.Run("GVGDG-B42: The gates guide teaches how a costly gate runs only where it is needed", func(t *testing.T) {})
	root := t.TempDir()
	yaml := "version: 8\nlayers: {}\ngates:\n" +
		"  - name: audit\n    on: [code]\n    run: \"true\"\n    scope: project\n    cost: slow\n    when: [ci]\n" +
		"  - name: inventory\n    on: [code]\n    run: \"true\"\n    scope: project\n    cache: {inputs: [go.sum], inputs_only: true}\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	list := guideOut(t, "gates", "--root", root)
	for _, want := range []string{"when: [pre-push, ci]", "--phase ci", "cost: slow", "skip_on", "scope: batch|project", "inputs:", "inputs_only: true", "per_file: true", "failures: true", "ci: true", "declares no cache", "--no-cache", "--timing", "exits 77", "--fail-fast", "verify.fail_fast: true", "measured once"} {
		if !strings.Contains(list, want) {
			t.Errorf("the gates guide lacks %q", want)
		}
	}
	if one := guideOut(t, "gates", "audit", "--root", root); !strings.Contains(one, "Charged in: ci") || !strings.Contains(one, "cache.inputs") {
		t.Errorf("a costly tool with no cache says its phase and points to the cache:\n%s", one)
	}
	if one := guideOut(t, "gates", "inventory", "--root", root); !strings.Contains(one, "inputs' content alone") || !strings.Contains(one, "go.sum") {
		t.Errorf("a gate keeping its verdict says what keeps it:\n%s", one)
	}
}

func TestGuide_operations(t *testing.T) {
	t.Run("GVGDG-B51: The operation guides answer what agents rediscovered on every branch", func(t *testing.T) {})
	for name, wants := range map[string][]string{
		"waivers":  {"[skip-<gate>@<CODE>: reason]", "commit-msg -m", "--branch-waivers", "--skip-rule"},
		"evidence": {"anchors touch", "anchors stamp", "anchors map build", "anchors test", "keep-evidence"},
		"codes":    {"anchors code <Name>", "--check", "anchors recode", "@code-chosen"},
		"merge":    {"anchors ready", "anchors brief", "merge drivers", "anchors.progress.md"},
		"units":    {"derived.files", "kind: code", "@no-code", "anchors map show"},
		"plugin":   {"anchors agent-guard", "install-hooks --plugin", "anchors@anchors", "ANCHORS_SESSION", "anchors mcp", "unit_show"},
	} {
		out := guideOut(t, name)
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("guide %s lacks %q", name, w)
			}
		}
	}
}
