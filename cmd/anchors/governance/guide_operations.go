// @anchors
//   code: GOCGD
//   ref: GVGDG

package governance

// The operation guides answer what agents rediscovered on every branch (reported from
// projects): where a waiver counts, the order of the proofs, how a code is chosen, what a
// merge asks more than a commit, and how a file outside the stack's language joins a unit.
// Each is short and points at the command that answers for the project at hand.

// waiversGuide is where a waiver is written, where it is read, and how to check it first.
const waiversGuide = `# Waivers guide (sparing a gate, on the record)

## The form

A waiver goes in the commit message, beside the why of the change:

    [skip-<gate>@<CODE>: reason]

- <gate> is the gate's name or id, in lowercase (` + "`anchors guide gates`" + ` lists them).
- @<CODE> is optional: with it, only the targets carrying that code are spared (a unit's code,
  a file's code, or a rule code such as ABCDX-B01); without it, the gate is spared for the
  whole change.
- The reason is mandatory, after a colon. A waiver without one is read as no waiver.

Check a message before committing, in a second and with no gate run:

    anchors commit-msg -m "fix(x): what changed [skip-unit-complete@ABCDX: new spec, code next]"

It names a marker the check would read as nothing, a gate the project does not declare and a
code no file of the map carries.

## Where it counts

- The commit: the commit-msg hook reads the message being written. The pre-commit hook runs
  before the message exists, so it reports and only the commit-msg hook bars.
- The push and ` + "`check --base`" + `: the messages of every commit the branch made since its base.
- The CI: ` + "`check --branch-waivers`" + ` reads every commit of the branch, not only the top one. Without
  it, a merge commit on top of a pull request hides the waivers below it.
- One run: ` + "`--skip-rule gate=reason`" + ` or ` + "`ANCHORS_SKIP_RULES`" + `. Nothing stays in the history, so
  prefer the message.

A waiver that spared nothing is reported (` + "`spared nothing`" + `, ` + "`names no target`" + `): drop it.

## In the file instead of the message

Some decisions belong to the file, not to one change: ` + "`@no-test: <why>`" + `, ` + "`@no-code: <why>`" + `,
` + "`@no-feature: <why>`" + `, ` + "`@no-uses: <why>`" + `, ` + "`@code-chosen: <why>`" + ` in the header or on the rule's line.
They hold until removed, and each gate that reads one says so.

## Declarations beside the waivers

Two things only the one who works knows, written in the same message and checked the same way:

    [spec-follows-code@<CODE>: why]   a spec rule changed to match the code, on purpose
    [fix-turn: what the check said]   this turn fixes what a check said, it is not new work

` + "`anchors commit-msg`" + ` refuses one it would read as nothing, a spec-follows-code with no why, or a
code no file of the map carries. The journal keeps them by kind and code, and ` + "`anchors position`" + `
says a spec committed after its code was declared when its last commit carries the marker.

## When not to waive

A waiver records a decision someone can defend later. A failing gate that found a real defect is
fixed, not waived. Which gates a project never waives is the project's rule: its CONTRIBUTING or
AGENTS says so.
`

// evidenceGuide is the order of the proofs and what makes one stale.
const evidenceGuide = `# Evidence guide (the order of the proofs)

A proof is a test result the map keeps for the content of the files it stands on. A change to
one of those files after the run stales the proof. Hence the order:

1. Edit the spec, the feature, the test and the code.
2. ` + "`anchors touch <files>`" + ` refreshes the headers. A header changed after the run would stale it.
3. ` + "`anchors stamp`" + ` writes the missing ` + "`@contract`" + ` stamps of the doubles, and
   ` + "`anchors stamp --refresh <file>`" + ` the ones of a module you changed.
4. ` + "`anchors map build`" + `: a new file becomes a node. A result for a file the map does not hold
   attaches to nothing.
5. Run the tests and ingest what they left. ` + "`anchors test`" + ` does both for what the project
   declares in ` + "`tests:`" + `, and ` + "`anchors test --changed`" + ` only for the impact path — with no file, of what the worktree
   changed: impact, run and ingest in ONE command, never chained by hand. By hand:
   ` + "`anchors ingest --junit <report>`" + ` (and ` + "`--lcov`" + `, ` + "`--mutation`" + `) right after the run that wrote the report.
6. Commit the map and the signals with the change.

A report from an earlier run is read as of its time (` + "`--ran-at`" + `, or its timestamp). The files
changed since then stale what it proves, so run again rather than ingest an old report.

A test's results are kept per layer (` + "`--layer`" + `), and its count is the sum of its layers. An
ingestion replaces only its own layer: a failure ingested with ` + "`--layer backend`" + ` stays until a
green run is ingested with ` + "`--layer backend`" + ` again, whatever ` + "`--layer unit`" + ` says. ` + "`tests-pass`" + `
names the failing layer.

A partial run (` + "`--partial`" + `) measures a file whole only when every test of its suite that
reaches it ran — a test only another suite runs (a visual one, a flow) adds no line to it. Its
lcov is taken for those files, and the others in the report keep their measurement: a runner
lists every file it collects, at 0% the ones no test loaded. Ingest the lcov in the same call as
the run's ` + "`--junit`" + `, so the tests it ran are known; ` + "`anchors test --changed`" + ` does this for you.

A suite's lcov ingested by hand with neither flag is whole only when its ` + "`--junit`" + ` ran every
test the suite measured, and partial otherwise; with no ` + "`--junit`" + ` it is refused. Say
` + "`--whole`" + ` for a run of the whole suite that brings no JUnit, ` + "`--partial`" + ` for a run of some tests.

A spec's scenarios are proven by suite. Once a suite ran on the spec's current version, a
scenario only an older suite proves — a visual suite another machine runs, say — reads stale on
its own, named with that suite, and the other proofs stand: run that suite again where it runs.
While no suite ran on the current version, the whole spec reads stale.

When an edit does not touch what was proven — a comment, a trace marker, a swap of codes —,
` + "`anchors keep-evidence <file> --reason \"…\"`" + ` carries the evidence across with the reason recorded.

` + "`anchors check --gate evidence-fresh`" + ` (or ` + "`scenario-coverage`" + `) shows what is still stale, and why.
`

// codesGuide is how a code is chosen and changed without colliding.
const codesGuide = `# Codes guide (identity without collision)

Every governed file carries its own code in its header (` + "`code:`" + `), and the files of a unit cite
the unit's code (` + "`ref:`" + `). The unit's code is its spec's. The rule codes (` + "`ABCDX-B01`" + `) are the
unit's code with a letter and a number.

- A new unit: ` + "`anchors code <Name>`" + ` gives a free code, checked against the map, and reserves it
  for 7 days in every worktree. To look at candidates first, add ` + "`--dry-run`" + `: nothing is
  reserved. A reserved code you will not use: ` + "`anchors code release <CODE>...`" + `.
- A code you thought of: ` + "`anchors code --check <CODE>`" + ` says whether it is free.
- Every code in use: ` + "`anchors code list`" + ` (` + "`--in <folder>`" + ` for one part).
- A code to change everywhere (headers, rule codes, citations, file names, testIDs):
  ` + "`anchors recode <OLD> <NEW>`" + ` shows the plan, and ` + "`--apply`" + ` writes it. It refuses a code another
  file already carries.
- Codes the generator would not give: ` + "`code-conforms`" + ` names the ones it would. Each file of a unit
  takes its own, and only the spec takes the unit's. ` + "`anchors code fix --dry`" + ` lists every fix.
  A code chosen by hand stays with ` + "`@code-chosen: <why>`" + ` in its header.

Run ` + "`anchors map build`" + ` after creating or recoding files: the map is what says a code is taken.
`

// mergeGuide is what a merge asks more than a commit, and the files that conflict.
const mergeGuide = `# Merge guide (from a branch to where it lands)

## Check as the merge will

A branch can run fewer gates than the branch it merges into (` + "`branch_overrides`" + `): a commit green
there says nothing of the merge. Before merging:

    anchors brief          the gates this branch runs, where it merges, the versions
    anchors ready          what the branch changed, with the target's gates, counted by gate and file
    anchors ready develop  a target named

` + "`anchors check --base <target> --as base --gate <name>`" + ` lists one gate's findings in full.
` + "`ANCHORS_BRANCH=<branch>`" + ` or ` + "`--as <branch>`" + ` makes any check judge as that branch. With ` + "`--as`" + ` another
branch than the one checked out, the check only reports: the map keeps the stamps of this
branch's own gates, and no issue or judgment task is written.

## The files that conflict

` + "`anchors install-hooks`" + ` registers merge drivers for the map, the signals, the progress and the
board state: a local ` + "`git merge`" + ` joins both sides by itself. A forge that merges on its own
servers (GitHub's merge button) does not run them, and the conflict comes back:

- ` + "`anchors.graph.yaml`" + ` and the signals are written by Anchors: never edit them by hand. Take
  either side, run ` + "`anchors map build`" + `, and commit the result.
- ` + "`anchors.progress.md`" + `: take the target's file, keeping its numbering, and add your branch's items
  again with ` + "`anchors progress add`" + ` and ` + "`anchors progress done`" + `. Two branches never number by hand.
  A tally a merge left twice, or that took a task's weight, is counted again — the duplicate
  dropped — by the next ` + "`anchors check`" + ` that records.

## After a merge or a pull

Run ` + "`anchors map build`" + ` and commit the map if it changed: the other branch brought files the map
does not hold yet. The versions must match (` + "`anchors brief`" + ` says them), or the map oscillates.
`

// unitsGuide is how a file outside the stack's language joins a unit.
const unitsGuide = `# Units guide (what makes a unit whole)

A unit is a spec, its feature, its test and the code the spec describes, tied in the map by
convention. The ties come from ` + "`derived.files`" + ` in anchors.yaml: from the spec's path, the paths
its code, feature and test must have.

    derived:
      files:
        code:    ['{{dir}}/{{name}}.ts', '{{dir}}/{{name}}.js']
        feature: '{{dir}}/{{name}}.feature'
        test:    ['{{dir}}/{{name}}.test.ts']

A file in another language — a script, a worker, infrastructure — joins its unit when:

1. a layer declares its files (` + "`layers:`" + ` with ` + "`kind: code`" + ` and the pattern), with a dialect whose
   comments and strings describe the language;
2. ` + "`derived.files`" + ` lists the extension, so the spec reaches it. A header ` + "`ref:`" + ` gives the file
   the unit's code but no tie: ` + "`unit-complete`" + ` asks for the tie.

` + "`anchors map show <spec>`" + ` lists the ties: the code must appear as ` + "`specifies`" + `.

## When there is no code to write

` + "`@no-code: <why>`" + ` in the spec's header says the unit has no module: it waives the code, the feature
and the test together. It contradicts a feature with scenarios and a module tied to the spec as
its code, and ` + "`unit-complete`" + ` says so, naming the line: keep one or the other. To waive one
piece only, declare that one alone. ` + "`@no-test: <where it is proven>`" + ` names the scenario that proves the unit
elsewhere.

## The order

Spec, then feature, then test, then code: the spec is the source the others are confronted with.
Codes come from ` + "`anchors code`" + ` (` + "`anchors guide codes`" + `); proofs follow ` + "`anchors guide evidence`" + `.
`

// pluginGuide is the Anchors plugin for Claude Code: what it does and how a project adopts it.
const pluginGuide = `# Plugin guide (Anchors in Claude Code)

The Anchors plugin brings to a Claude Code session what an agent otherwise learns after paying
for it. It needs the anchors CLI on PATH; without it, the plugin does nothing.

## What it does

- At a session's start: the branch's brief (` + "`anchors brief`" + `): how many gates run here, where the
  branch merges, the versions; the MCP tools by name; and the commands that answer the usual questions. A session with
  no ` + "`ANCHORS_SESSION`" + ` gets one of its own (claude-<id>), which its subagents share.
- Before ` + "`git commit`" + `: a message the commit-msg hook would refuse — its subject, its waivers — is
  refused at once, naming what to fix, instead of after the gates ran.
- Before ` + "`git push`" + `: a push with a short timeout is refused, asking for timeout 600000 or the
  background: the pre-push runs the gates, and the call would end before the push.
- After ` + "`git merge`" + ` or ` + "`git pull`" + `: a reminder to run ` + "`anchors map build`" + ` and commit the map.
- After an edit (Edit, Write, MultiEdit): a file with an Anchors header gets today's ` + "`updated_at`" + `, as
  ` + "`anchors touch`" + ` decides — once a day per file —, and the agent is told the file changed on disk.
  No edit is spent on the date.
- MCP tools, from ` + "`anchors mcp`" + `, each answering JSON from the project's map — call them instead of
  grep and Read:
  - ` + "`where`" + `: where a unit or rule code lives — pieces, spec line, scenarios, tests, last proof, citers;
  - ` + "`query`" + `: SQL over the map, the rules and their proof, the last check, the issues, the
    progress and grep() of the files — a named query and its params, or a SELECT
    (` + "`anchors guide query`" + `);
  - ` + "`refs`" + `: where a name the code defines is defined and used, with the lines around and the tests to run;
  - ` + "`unit_show`" + `: a unit's pieces, rules and proofs, citers, open findings and the reasons judges
    left; ` + "`view: rules`" + ` gives each rule alone, its proof and its test lines cut short — a large
    unit that fits inline —, and ` + "`view: judge`" + ` each rule's spec line and its tests' lines whole,
    each with the test's body: what a judgment of rule-test-coherent confronts;
  - ` + "`test_changed`" + `: the tests a change can break, run and ingested in one call, answering each
    suite's result and the failing tests with their message;
  - ` + "`check`" + `: the gates over a change, answering what bars with its way out and a count of the rest;
  - ` + "`rule_add`" + `: a rule added to a unit, with its code, spec row, scenario and test case;
  - ` + "`unit_move`" + `, ` + "`unit_rename`" + `: a unit's pieces moved or renamed together;
  - ` + "`progress`" + `: the progress file read (summary, groups, show) and a task marked (start, done);
  - ` + "`close`" + `: what is staged closed in one call — the message, the tests, the gates, the commit.
  - ` + "`ready`" + `, ` + "`judge_pending`" + `, ` + "`judge`" + `: whether the branch passes its merge; the judgments awaited, and a verdict.
  The project offers the groups its agents use — ` + "`mcp.toolsets`" + ` in anchors.yaml: find (where, query,
  refs, unit_show), work (test_changed, check, close), units, progress, review, files; find and work by default.
  - ` + "`read`" + `, ` + "`write`" + `, ` + "`edit`" + ` (files, opt-in): a file read with its hash, and written or edited against it
    — an edit over another session's change since the read is rebased or refused, never laid over it.
  The long tools report progress and stop when cancelled; the guides are resources,
  ` + "`anchors://guide/<topic>`" + `. Each tool is one permission rule for the host, with no command line to allow.
- Skills: ` + "`/anchors:tools`" + ` (which tool instead of grep, Read or a chain of commands), ` + "`/anchors:find`" + `, ` + "`/anchors:ready`" + `, ` + "`/anchors:why`" + `, ` + "`/anchors:msg`" + `, ` + "`/anchors:retest`" + `,
  ` + "`/anchors:evidence`" + `, ` + "`/anchors:next`" + `, ` + "`/anchors:unit`" + `.

The hooks call ` + "`anchors agent-guard`" + ` and the tools ` + "`anchors mcp`" + `; nothing of the project's is in
the plugin. Another MCP host starts the same server with ` + "`anchors mcp`" + ` (` + "`anchors mcp --list`" + ` names
the tools).

## Adopting it

For one person:

    claude plugin marketplace add co2-lab/anchors
    claude plugin install anchors@anchors

For the whole project, recommended to everyone who opens it:

    anchors install-hooks --plugin

writes the marketplace and ` + "`enabledPlugins`" + ` into .claude/settings.json: commit it. Each collaborator
is offered the plugin when trusting the folder.

When sessions share a tree, only the MCP read, write and edit tools can be left to write a
file — their hash refuses or rebases a change made over someone else's. With the ` + "`files`" + ` group
in mcp.toolsets of anchors.yaml:

    anchors install-hooks --plugin --deny-native edit   (Edit, Write, MultiEdit, NotebookEdit)
    anchors install-hooks --plugin --deny-native read   (and Read: every read carries its hash)
    anchors install-hooks --plugin --deny-native off    (takes the entries back)

The denies go into permissions.deny of .claude/settings.json: commit it. The shell is not
covered. ` + "`anchors doctor`" + ` warns when the native tools are denied and ` + "`files`" + ` is not offered.
`
