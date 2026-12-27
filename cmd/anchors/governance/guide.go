// @anchors
//   code: GDCMG
//   ref: GVGDG

package governance

import (
	"fmt"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/spf13/cobra"
)

// agentGuide é o playbook que ensina uma IA a OPERAR o Anchors. A inversão: o
// Anchors não invoca IA; a IA (no CLI dela) invoca o Anchors como ferramenta. Ela
// roda `anchors guide`, aprende o fluxo, e opera com os comandos existentes.
const agentGuide = `# Operating Anchors (guide for AI agents)

You are an AI agent and Anchors is a command-line TOOL you use to develop with
rigor. You read and write the files (specs, code, features, tests) — Anchors does
NOT generate content; it says what to do, keeps the dependency map, queues the
work, and verifies what you did.

## The model

- An ANCHOR is a document that guides development and confronts what was done
  (spec, feature, guide, doc). They live in the repository.
- The MAP (anchors.graph.yaml) links the anchors to the files: who depends on whom.
- A GUIDE is the ruler for producing each artifact (spec, code, feature, test,
  plan). ALWAYS read the relevant guide before writing.
- The QUEUE (.anchors/tasks/) is the pending work. The WATCHER feeds it: every time
  a file changes, it queues a task with the suggested next step. Whoever works
  PULLS the task — the watcher never calls you.

## Two roles (read carefully — this is what keeps you free)

There are TWO modes in which you act, and do not mix them:

- CONVERSATION: the session in which you talk to the user. It must NEVER get stuck
  running a work queue. Here you plan, dispatch, and report.
- WORKER: whoever actually executes a task from the queue (writes the spec,
  implements, tests). A worker takes ONE task, does ONE step, closes it, and ends.

### How to run a worker WITHOUT holding the conversation hostage

When there is work in the queue and it is time to execute it:

  • IF you can delegate to a subagent/process in the BACKGROUND (e.g. a subagent
    tool): delegate the worker and GO BACK to talking to the user. They stay free.
  • IF you do NOT have background (many AI clients do not): do NOT hijack the
    conversation silently. Tell the user, for example:
      "There are N tasks in the queue (anchors queue). I can process them now, but
       that will occupy me for a while — do you want me to go ahead, or would you
       rather open another session/terminal to run 'anchors next' in parallel?"
    The decision is the user's. The queue is a file on disk and the claim is
    atomic, so several sessions can run 'anchors next' at once without collision.

Golden rule: queue work runs in background if it can; otherwise, only with the
user's explicit approval. The conversation is theirs, not yours to monopolize.

## Prefer the MCP tools over grep, Read and chains of commands

Anchors serves its map as MCP tools (` + "`anchors mcp`" + `). Each tool answers in one call, in JSON,
what would otherwise take a grep, several reads, or a chain of commands:
  • where, refs, unit_show   where a code, a name or a unit lives, and who cites it
  • query                    SQL over the map, the rules, the last check, the progress, grep()
  • test_changed             the tests a change can break, run and recorded in the map
  • check, close             the gates over a change; what is staged, committed in one call
  • rule_add, unit_move, unit_rename, progress, ready, judge_pending, judge   (other groups)
When your host lists them (` + "`mcp__plugin_anchors_anchors__*`" + ` in Claude Code), call them FIRST.
They spend fewer tokens than the files they replace, and they answer from the same map the
gates read. The CLI stays the fallback.
  • Not listed in Claude Code: install the plugin (` + "`claude plugin marketplace add co2-lab/anchors`" + `,
    then ` + "`claude plugin install anchors@anchors`" + `), or offer it to the whole project with
    ` + "`anchors install-hooks --plugin`" + ` and commit .claude/settings.json.
  • Installed but missing from your tools: your session started before the plugin had the
    server. Reconnect it with ` + "`/mcp`" + `, or open a new session. Nothing needs configuring.
  • Another MCP host: register ` + "`anchors mcp`" + ` as a stdio server.
` + "`mcp.toolsets`" + ` in anchors.yaml chooses the groups offered (find and work by default), and
` + "`anchors mcp --list`" + ` names them. The guides are resources too, at anchors://guide/<topic>.
` + "`anchors guide plugin`" + ` gives the details.

Do NOT read with your file tool what Anchors writes while you work: anchors.progress.md,
anchors.board.yaml, anchors.graph.yaml, its signals, anchors.renames.yaml, .anchors/. They
change under you, and each change to a file you read comes back as a notice that it changed
on disk. Ask instead: ` + "`anchors progress`" + `, ` + "`anchors position`" + `, ` + "`anchors board`" + `,
` + "`anchors queue list`" + `, and the MCP tools — their answer is output, and nothing you read moves.

When the project offers the files group (read, write, edit), read and edit through it: read
gives a hash, and an edit names it. Read a range (offset/limit) of what you will change: the
edit then passes changes others made elsewhere in the file, and is refused only when they
changed the lines you read — answered with what is there now, to read again. Chain edits with
the hash each one returns. On the shell, ` + "`anchors read|write|edit`" + ` do the same; put texts
in single quotes or in a file. A project can deny the native Edit and Write, and Read too, so
only these tools write: ` + "`anchors install-hooks --plugin --deny-native edit|read`" + ` (off takes it back).

## The development flow

### 0. PREPARE THE MAP AND START THE WATCHER (first thing)
Run:  anchors map build     (the watcher and impact/check need the map to exist)
Run:  anchors watch start
From here on, every file change becomes a task in the queue, whatever its origin: you, the
user in the editor, a 'git pull'. What Anchors writes on its own (the map, the progress, the
board) never does. Do NOT drop the triage tasks of your own edits: when the file goes into a
commit whose hooks pass, its triage closes by itself. Triage that is left over came from
outside, and is work. Trust the queue, not your memory.
With the plugin, a command that discards uncommitted work (a checkout or restore of a path, a
reset --hard, a stash, a clean, a cp or rm over a changed file) runs only after Anchors keeps
a copy of what it discards; the answer names the snapshot. Another session's work may be in
those files: when you discarded what was not yours, bring it back with
'anchors snapshot restore <id>' ('anchors snapshot list' shows them).

### 0.5. DISCOVER — ONLY if the project does NOT YET EXIST (in the CONVERSATION)
If the directory is empty (or nearly — no code, no anchors.yaml), there is a pass
BEFORE the plan: discover what the project is technically. Run 'anchors guide project'
and follow the ruler. In short: YOU interview the user in 5 stages (purpose and form →
language → architecture and paradigm → macro structure and conventions → tooling and
formatting), ONE question at a time, waiting for each answer. At the end, and only at
the end, write two files at the root:
  • PROJECT.md   the TECHNICAL summary decided (stack, paradigm, structure, indentation,
                 extensions, editors) — this is what you read before writing each file
  • INSIGHTS.md  the transcript: each question, each answer, and what was DISCARDED
                 and why — this is what answers "why this choice?" later
Skip this stage in a project that already has code: there 'anchors init' infers from disk.
(Even so it is worth writing the PROJECT.md of what you OBSERVED — see the guide.)

### 0.75. SET UP HOW ANCHORS RUNS — before the first plan (in the CONVERSATION)
Run 'anchors guide setup' and decide WITH THE USER, one decision at a time, what init would
otherwise default: the work mode (local, manual or github), which gates run (as many as the
project allows), how much they bar (block, the recommendation) and up to which level
(severity), then the rest that is costly to change later (layers, code vocabulary, tests,
who judges, branches and pipeline, board, concerns). 'anchors init --non-interactive'
refuses to default the first three. No plan before this is decided: the plan's work is born
in the queue the mode chose, under the gates that will bar it.
In a project that already runs Anchors: 'anchors doctor' names what was left undecided.

### 1. PLAN (in the CONVERSATION)
Read the plan guide:  anchors guide plan
With the user, draft IN TEXT in the conversation a PLAN that decides WHICH specs need
to be born or change (it seeds specs, never code directly). Iterate until they APPROVE
the scope. ONLY THEN write the plan file — saving it already makes the watcher queue
the "specify" task (the belt starts). Writing the file before the "yes" starts the
machine without approval. → approved? write the plan.

### 2+. WORK BY PULLING FROM THE QUEUE
From the plan on, the work flows through the queue. A WORKER's cycle is always the same:

  a) anchors next               pulls and claims the next task (atomic)
  b) anchors map build          incorporate into the map the file the task cites (if it
                                is NEW, it is not in the map yet — without this step,
                                'impact' sets it aside as "not in the map" and
                                'check' answers "is not in the map")
  c) anchors impact <file>      now yes: the fine detail of what to propagate/validate
  d) execute the step, reading the right GUIDE before writing:
       • task "specify"   → write the .spec.md (spec guide). Give each requirement
                            its scenario code (identity) and its regime.
       • task "implement" → write code + feature (code/feature guides).
       • task "test"      → write the tests (test guide).
       • task "verify"    → only confront (there is no new artifact to write).
       • task "verify-tests" → RUN the test suite producing the coverage
                            artifacts (see your stack's CoverageHint: jest
                            --coverage + jest-junit, go test -coverprofile + go-junit-
                            report, pytest --cov --junitxml…), then:
                              anchors ingest --junit <r.xml> --lcov <cov.info>
                            so Anchors knows which tests passed and which spec
                            requirements got proven. Then ask the two things that
                            catch NEW bugs:
                              anchors coverage --diff <base> --lcov <cov>  (is what you
                                changed covered? — catches the new line with no test)
                              anchors coverage --delta                     (did coverage
                                drop vs. before? — catches coverage regression)
                            ONLY THEN confront.
  e) anchors map build          incorporate the files YOU just wrote
  f) anchors check --changed <file>   confront (see CONFRONT below)
  g) anchors done <id>          close the task (it goes to .anchors/done/) — not a judgment
                                task: its 'anchors judge' already closed it
  h) go back to (a) until 'anchors next' says "queue empty"

RULE: 'impact' and 'check' read the MAP, not the disk. Every new or moved file only
exists for them after an 'anchors map build'. When in doubt, run 'map build' first.

Each file you save in (d)/(e) makes the watcher queue the NEXT task
(spec→implement, feature→test, ...). That is why the cycle sustains itself: you do not
need to remember what comes next; the queue tells you.

### CONFRONT (step (f), in detail)
  anchors check --changed <file>      incremental, what the change touched
  anchors check --all                 the whole project
  • A BLOCKING gate that failed prevents promotion (exit 1); an informative one only records.
  • What a gate measures, whether it bars here, and the ways out of its failure:
      anchors guide gates <gate>      (with no gate: the gates this project declares)
  • REPORT to the user the gates that failed and why. Fix them and run again.
  • NEVER close the task (done) with a blocking gate still red.

### JUDGE (the gate a script does not compute — YOU are the meter)
Some gates measure what no script knows: "does this screen break down in atomic design?",
"does the spec describe behaviour and not implementation?", "does every public export of
this unit trace to a spec rule — or is it dead code/scope-creep?" (the inverse of
feature-test-match: here a greppable SYMBOL is not enough, because the spec describes
behaviour and does not cite impl names — judging requires understanding that rule X
justifies export Y). These are 'measures: judgment' gates.
'anchors check' does not compute them — it marks the targets as ⏳ and queues them. You:
  a) anchors judge --pending            see the targets and, in each task, the guide + the question
  b) READ the indicated guide. Go straight to the "## Pontos de conformidade" section — the list of
     CK items is what you must verify. Do NOT judge by the whole prose "by eye";
     judge the target against EACH point. If the checklist is GROUPED BY TARGET (subsections
     "### Para <camada>"), apply only the points of THIS target's layer group + those of the
     "Para todos" group — a screen point does not apply to a model. That makes the
     verdict focused, objective and reproducible. (If the guide lacks the section, it is debt —
     the deterministic gate 'guide-has-checklist' already warns; judge by what is there.)
  c) anchors judge <target> --gate <g> --verdict pass|fail --reason "<REPORT>"
     (this closes the judgment task too — no 'anchors done' after it)
You evaluated the target against each CK; do NOT return one sentence — return the REPORT per item.
For each CK: compliant, or the non-compliance with what, WHERE (file:line), which CK
it violated, and HOW to fix it. That text becomes the issue body — so nobody reprocesses the
target later just to find out what to fix.
'fail' opens the issue with the report; 'pass' resolves the previous issue (if any). The
verdict is stamped with the target's rev, so it AGES (stale) if the target changes.

### HEALTH (when you want the panorama)
  anchors doctor    SYSTEMIC loose ends that check does not see: orphans, coverage
                    holes, loose layers, dead edges. Does not block.

## ADOPTION — bringing Anchors into a project that ALREADY EXISTS

A project BORN with Anchors does not have this problem: each file is confronted
and stamped when it is created, so it never accumulates debt. The heavy cold start
belongs only to WHOEVER ADOPTS — a large, old project whose map is born with thousands
of (guide, file) pairs, all without a stamp. If that is your case, do NOT try to audit
everything at once (it can cost millions of tokens). Do it in BATCHES, in this order:

1. STRUCTURAL CUT first (free, no AI). Run 'anchors governs' and 'anchors
   doctor'. If several guides govern the SAME set (redundancy), narrow the tags in
   anchors.yaml so each guide governs only its own scope. That cuts the work at the root
   before spending a token. Also complete the missing 'governs' rules (a guide
   without governance is not a guide — the doctor warns).

2. BATCH BY GUIDE, not by target. The guide is expensive to read (hundreds of lines) and
   the target is cheap. So do NOT reread the guide for each file: read the guide ONCE and
   judge many targets of that guide in sequence. Use 'anchors governs <guide>' to
   get the list of targets, read the guide, and judge the batch. That amortizes the guide's
   fixed cost across the targets (a ~4× cut). If you delegate to subagents to
   parallelize, give ONE WHOLE GUIDE to each subagent (never one target per subagent —
   that makes each one reread the guide, the opposite of the saving). Judging is reading: it
   does not need an isolated worktree/workspace.

3. THE STAMP IS THE CURSOR. The first pass does NOT have to finish in one go. Each
   'anchors judge' stamps the target; re-confronting skips what already has a valid stamp at
   the current rev. So do one batch today, another tomorrow — Anchors only re-queues what
   has not been judged yet (or what changed since). Report to the user what you covered
   and what is left; never fake total coverage that did not happen.

## BATCH FIXING — sweeping the project file by file (parallel, without rework)

When there are MANY pending items spread around (e.g. applying the @anchors header to the
whole project, completing specs), the efficient way is to sweep by FILE, with several
workers in parallel — but there are two rules that avoid waste:

1. ONE FILE AT A TIME, ALL ITS PENDING ITEMS. If you are going to open a file, fix
   EVERYTHING pending in it at once — not just the header. Use:
     anchors audit <file>            ITS pending items (gates + doctor)
     anchors audit <file> --impact   the whole UNIT (the unit spec↔code↔feature↔
                                     test) — fixes the unit in a single worker.
   It is a waste for one worker to touch the .spec header and another the sibling .tsx;
   take the unit (--impact) and resolve the whole unit at once.

2. TOP DOWN THE TREE. Fixing a CHILD and then the PARENT (which governs it)
   forces redoing the child. Process in topological order — rulers/specs (parents)
   BEFORE code/tests (governed). Anchors gives you the order ready-made:
     anchors map show --worklist --pending   the files with pending items, ALREADY ordered
                                             top down. Process in that order.
   When parallelizing: distribute SLICES of the worklist keeping the order (one worker per
   feature/subtree), never a parent and its child in concurrent workers.

## What to report to the user

- When starting the flow: "watcher on; I will plan with you and then process the queue
  in background / or ask your approval to run, depending on my capability."
- After 'check': which gates failed, which block, the debt left behind.
- After 'doctor': systemic loose ends.
- Divergences you do NOT resolve on your own → present the options: fix the target,
  update the anchor (spec/guide), or turn it into a new plan.
- NEVER "fix" by making the anchor lie about the code. If the code diverges from the
  spec, either the code is wrong (fix it) or the spec aged (update the spec, which
  may generate new work — report that).

## When Anchors itself is wrong

A command that crashes, a gate that contradicts its own documentation, a seeded file that
is wrong: that is a bug in ANCHORS, not in the project. Report it where it is fixed for
every project — ` + "`anchors report-bug \"<what happened>\" --expected \"<what should happen>\"`" + ` —,
in Anchors' terms and with a made-up minimal case: the repository is public. Read
` + "`anchors guide report-bug`" + ` for how to tell it from a problem of the project, and what to do
while the fix does not come.

## Command reference

  anchors init                      configures the project (anchors.yaml) — once
  anchors install-hooks             installs the git pre-commit that runs the gates on staged files
  anchors new <kind> <name>         emits the skeleton of an artifact (spec|feature|test)
  anchors new <kind> --list-sections  the sections (default/optional) of the kind
  anchors recode <old> <new>        renames a code and propagates (dry-run; --apply writes)
  anchors watch start               starts the watcher (queues tasks in background)
  anchors watch status|stop|pause|resume|logs   controls the watcher
  anchors queue                     lists the live tasks (read-only)
  anchors next                      pulls+claims the next task (the worker)
  anchors done <id>                 closes a finished task
  anchors map build                 (re)builds the dependency map
  anchors map show <file>           a node's neighbourhood (↑governed / ↓propagates)
  anchors impact <file>             who depends on it, the tests to run again, what it validates against
                                    (a long list: --from-file <list>, - for stdin; files outside the map are set aside)
  anchors dependencies <file>       what it depends on (impact the other way)
  anchors check --changed <file>    runs the gates over the impact path
  anchors check --all               runs the gates over everything
  anchors check --summary ...       counts the findings by gate and file (--gate <name>: one in full)
  anchors ready [target]            would the branch pass its merge? its changes, the target's gates
  anchors brief                     the branch's gates, where it merges, the versions (runs nothing)
  anchors commit-msg -m "<msg>"     the subject and the [skip-<gate>@<CODE>: why] waivers, pre-commit
  anchors guide gates [<gate>]      the gates: what each measures, whether it bars, the ways out
  anchors ingest --junit/--lcov     ingests test signals from the runner (execution/coverage)
  anchors history [--gate <g>]      the CI's results commit by commit (the notes in the ledger/origin)
  anchors map compact-signals       folds the signal deltas (anchors.signals.d/, one per commit
                                    that measured) into anchors.signals.jsonl — default branch only
  anchors coverage [<spec>]         coverage by scenario (requirement proven?) and by line
  anchors coverage --diff <base> --lcov <c>   is what I CHANGED covered? (patch coverage)
  anchors coverage --delta          did coverage DROP since the last ingestion?
  anchors ingest --junit r --layer <unit|integration|e2e>   ingests by LAYER (merges)
  anchors report tests|quality|structure|config|issues|inconsistencies   reports in docs/
  anchors report all                generates every perspective + index in docs/anchors/
  anchors doctor                    ecosystem health (systemic loose ends)
  anchors guide                     this guide
  anchors report-bug "<what>" --expected "<should>"   reports a bug in Anchors itself (public repository)
  anchors guide project             the ruler of the DISCOVER phase (new project → PROJECT.md)
  anchors guide setup               how Anchors runs: work mode, gates, how much they bar (before the plan)
  anchors guide plan                the ruler of the PLAN phase

## Where the project's guides are

The guides (the rulers of each artifact) live in the repository — see the anchors.yaml
section for the 'guide' layer (typically in guides/). Read the right guide
BEFORE writing each type of artifact. If the project has no guide for something
you are going to produce, warn the user — it is a loose end.
`

// The Long help lists the subcommands by hand, and it had fallen behind: 8 of the 13 were
// listed, and `anchors guide --help` never mentioned review, work, product, flag nor flow.
// TestGuideHelpListsEverySubcommand confronts the list with the registered commands.
func newGuideCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "guide",
		Short: "Print the Anchors guides for AI agents",
		Long: `With no arguments, prints the operating playbook: the development flow
(plan → specify → map → implement → test → confront), the commands,
and what to report to the user. The AI runs this first and operates Anchors as a tool.

Subcommands print the guides for the specific rulers:
  anchors guide project  how to discover a project that does not yet exist (PROJECT.md)
  anchors guide setup    how Anchors runs, decided before the first plan (mode, gates, severity)
  anchors guide plan     how to structure a plan (the origin of the movement)
  anchors guide product  the product doctrine (the rule that cuts across targets)
  anchors guide guidance what README, CONTRIBUTING, AGENTS and CLAUDE must say (the working agreement)
  anchors guide flag     the feature flag (the scenarios a flag's value opens)
  anchors guide process     actions and flows (work driven by shape, not by memory)
  anchors guide spec     how to write a spec (the source of truth)
  anchors guide code     how to implement the code guided by the spec
  anchors guide feature  how to write the feature (the behaviour scenarios)
  anchors guide test     how to write the tests (the executable ruler)
  anchors guide guide    how to write a guide (the ruler of a ruler)
  anchors guide header   the header block of every file (cross-cutting, mandatory)
  anchors guide navigation  an app's navigation (the screen's In and Out, the flag on each call)
  anchors guide journey  the combinations no single unit decides (dimensions, each decided by a rule)
  anchors guide measure  targets, limits and their headroom, triggers and values a record measures
  anchors guide monitor     waiting on a long process: watch 'anchors monitor' and react to each line
  anchors guide journal     the journal of command runs: what each event holds, reading it with a cursor
  anchors guide query       asking the project in SQL: the tables, grep(), named queries and parameters
  anchors guide disk        what the project writes on disk: the outputs to watch, their importance, the worktrees
  anchors guide workflow    the board's flow: the columns, their roles, the moves and what each requires
  anchors guide processes   the processes the project starts and may forget: patterns, limits by machine, closing
  anchors guide gates [gate]  the gates: what each one measures, whether it bars here, the ways out
  anchors guide work     how to work a card (the order, and a finding that is not its own)
  anchors guide review   how to review a PR (what is yours and what check already measured)
  anchors guide waivers  sparing a gate on the record: the form, where it counts, checking it first
  anchors guide evidence the order of the proofs, and what stales one
  anchors guide codes    identity without collision: code, recode, code-conforms
  anchors guide merge    from a branch to where it lands: ready, brief, the files that conflict
  anchors guide plugin   the Anchors plugin for Claude Code, and how a project adopts it
  anchors guide units    what makes a unit whole: derived.files, another language, @no-code
  anchors guide changelog  the technical changelog, and the product one an agent makes from it
  anchors guide report-bug  when Anchors itself is wrong: how to tell, report it, and go on`,
		// sem subcomando → o playbook de operação
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(agentGuide)
			return nil
		},
	}
	cmd.AddCommand(
		// Os DOIS guias que dizem o que fazer diante do que não se sabe ganham a seção de
		// AUTONOMIA, que muda conforme a declaração local (`.anchors/settings.yaml`).
		//
		// Ela não é um aviso no fim do texto: quem não decide o produto lê uma instrução
		// diferente, no lugar onde ela importa. O `settings user-issues` fecha a porta do
		// claim; esta seção fecha a que mais se usa — perguntar a quem está rodando o
		// agente, e receber uma resposta razoável de quem não tinha autoridade para dá-la.
		newGuideComAutonomia("review", "how to review a PR: what is yours and what check already measured", reviewGuide),
		newGuideComAutonomia("work", "how to work a card: the order, what to do with a finding that is not its own", WorkGuide),
		newGuideSubCmd("project", "how to discover a project that does not yet exist (PROJECT.md + INSIGHTS.md)", projectGuide),
		newGuideSubCmd("setup", "how Anchors runs, decided with the user before the first plan: work mode, gates, how much they bar", setupGuide),
		newGuidePlanCmd(),
		newGuideProductCmd(),
		newGuideGuidanceCmd(),
		newGuideFlagCmd(),
		newGuideFlowCmd(),
		newGuideSubCmd("spec", "how to write a spec (the source of truth)", specGuide),
		newGuideSubCmd("code", "how to implement the code guided by the spec", codeGuide),
		newGuideSubCmd("feature", "how to write the feature (behaviour scenarios)", featureGuide),
		newGuideSubCmd("test", "how to write the tests (the executable ruler)", testGuide),
		newGuideSubCmd("guide", "how to write a guide (the ruler of a ruler)", guideGuide),
		newGuideSubCmd("header", "the header block of every file (cross-cutting, mandatory)", headerGuide),
		newGuideSubCmd("navigation", "an app's navigation: the screen's In and Out, the flag on each call", navigationGuide),
		newGuideSubCmd("journey", "the combinations no single unit decides: dimensions, each combination decided by a rule", journeyGuide),
		newGuideSubCmd("measure", "targets, limits and their headroom, triggers and values a record measures", measureGuide),
		newGuideSubCmd("processes", "the processes the project starts and may forget: patterns, limits by machine, closing", processesGuide),
		newGuideSubCmd("disk", "what the project writes on disk: the outputs to watch, their importance, the worktrees", diskGuide),
		newGuideSubCmd("workflow", "the board's flow: the columns by id and name, their roles, the moves and what each requires", workflowGuide),
		newGuideSubCmd("monitor", "waiting on a long process: watch `anchors monitor` and react to each line", monitorGuide),
		newGuideSubCmd("query", "asking the project in SQL: the tables, grep(), named queries and parameters", queryGuide),
		newGuideSubCmd("journal", "the journal of command runs: what each event holds, where it lives, reading it with a cursor", journalGuide),
		newGuideGatesCmd(),
		newGuideSubCmd("waivers", "sparing a gate on the record: the form, where it counts, checking it before the commit", waiversGuide),
		newGuideSubCmd("evidence", "the order of the proofs: touch, stamp, map build, tests and ingest, and what stales one", evidenceGuide),
		newGuideSubCmd("codes", "identity without collision: code, code --check, recode, code-conforms, @code-chosen", codesGuide),
		newGuideSubCmd("merge", "from a branch to where it lands: ready, brief, the files that conflict and why", mergeGuide),
		newGuideSubCmd("plugin", "the Anchors plugin for Claude Code: what its hooks and skills do, and how a project adopts it", pluginGuide),
		newGuideSubCmd("units", "what makes a unit whole: derived.files, a file in another language, @no-code", unitsGuide),
		newGuideSubCmd("changelog", "the technical changelog, and the product one an agent makes from it", changelogGuide),
		newGuideSubCmd("report-bug", "when Anchors itself is wrong: how to tell, report it, and go on", reportBugGuide),
	)
	return cmd
}

// newGuideSubCmd fabrica um subcomando de guia que só imprime um texto embutido.
// Every guide that only prints its text (project, spec, code, feature, test, guide,
// header) shares this thin shell; plan, product, flag and flow carry their own Long, and
// review and work append the autonomy section (newGuideComAutonomia).
func newGuideSubCmd(use, short, body string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(body)
			return nil
		},
	}
}

func newGuideFlowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "process",
		Short: "Print the process guide (work driven by shape, not by memory)",
		Long: `The process guide is the ruler for ACTIONS (the puzzle pieces, each declaring
its results) and PROCESS FLOWS (the assembly that says where each result goes).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(flowGuide)
			return nil
		},
	}
}

func newGuideProductCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "product",
		Short: "Print the product doctrine guide (the rule that cuts across targets)",
		Long: `The product doctrine guide is the ruler for the rule that belongs to no
single unit: it lives in product/, and the specs point at it with ` + "`@realizes`" + `.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(productGuide)
			return nil
		},
	}
}

func newGuideGuidanceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "guidance",
		Short: "Print the guidance guide (what README, CONTRIBUTING, AGENTS and CLAUDE must say)",
		Long: `The guidance guide is the ruler of the guidance layer: the files at the project's root
that tell whoever arrives how the project is worked on. The gate guidance-honored reads each
of them against it.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(guidanceGuide)
			return nil
		},
	}
}

func newGuideFlagCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "flag",
		Short: "Print the feature flag guide (the scenarios a flag's value opens)",
		Long: `The feature flag guide is the ruler for the condition under which a rule
holds: it lives in flags/, and the specs point at it with ` + "`@gated-by`" + `.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(flagGuide)
			return nil
		},
	}
}

func newGuidePlanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "plan",
		Short: "Print the plan guide (how a plan is structured and seeds specs)",
		Long: `The plan guide is the ruler of the PLAN phase: how the AI and the user
write a plan that decides WHICH specs are born or change — never code directly.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Print(planGuide)
			return nil
		},
	}
}

// newGuideComAutonomia fabrica um guia que anexa a seção de autonomia.
//
// A seção depende do `.anchors/settings.yaml`, e por isso este subcomando aceita `--root`:
// sem ele, um agente que rodasse o guia de outro diretório leria a régua errada — e a
// régua errada aqui é a que autoriza perguntar.
func newGuideComAutonomia(use, short, body string) *cobra.Command {
	var root string
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, args []string) error {
			absRoot, err := config.AbsRoot(root)
			if err != nil {
				// Fora de um projeto, o guia ainda serve — só não tem a declaração local
				// para consultar. Melhor imprimir a régua geral que recusar a ajuda.
				fmt.Print(body)
				return nil
			}
			fmt.Print(body)
			printAutonomy(absRoot)
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "root", ".", "project root")
	return cmd
}
