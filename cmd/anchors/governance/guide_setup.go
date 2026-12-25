// @anchors
//   code: GDSTG
//   ref: GVGDG

package governance

// setupGuide says what to decide with the user before the first plan: how Anchors runs in the
// project. A new project went from the interview straight to its plans, and the work mode, the
// gates and how much they bar were left as whatever init defaulted to (reported by the user).
const setupGuide = `# Setup guide (how Anchors runs, decided before the first plan)

## The problem

` + "`anchors init`" + ` writes anchors.yaml, but some of what it writes is not a reading of
the disk. It is a decision: where the work lives, which gates run, and how much they bar.
Left to defaults, these decisions are taken by omission. A project born that way plans,
specifies and codes for weeks before anyone notices that nothing barred, that the queue was
local when the team works in GitHub, or that the rule codes use a vocabulary nobody chose.
Each of them costs more to change the later it changes.

So between DISCOVER (` + "`anchors guide project`" + `) and PLAN (` + "`anchors guide plan`" + `) there is
a step: decide, with the user, how Anchors runs. Write no plan before it.

## Who conducts it: YOU, in the conversation

The same rules as the discovery interview apply. Ask ONE decision at a time and wait for the
answer. Each question has three parts: what is at stake, the question, and concrete examples.
Lead with your recommendation and its reason. Record each decision, with what was discarded
and why, in INSIGHTS.md, under a "Setup" section. The decision itself goes in anchors.yaml,
and anchors.yaml is the only place it goes.

` + "`anchors init --non-interactive`" + ` returns the questions as JSON, and the ones marked
` + "`obrigatoria`" + ` have no default. ` + "`--defaults`" + ` does not answer them: init refuses and
writes nothing until you pass the user's answers. Do not pick them yourself.

## The decisions, in this order

### 1. The work mode — where the work lives (` + "`workflow.mode`" + `, ` + "`--workflow`" + `)
- ` + "`local`" + ` — the queue is in ` + "`.anchors/tasks/`" + `, and each blocking finding becomes a
  file in ` + "`issues/`" + `. Use it for one person, or for agents working on one machine.
- ` + "`manual`" + ` — local, but the check only reports. Nothing lands in ` + "`issues/`" + ` unless a
  command runs with ` + "`--record-issues`" + `. A judgment's reason stays in the map instead, the last
  per gate on its target, and ` + "`anchors unit show`" + ` reads it; a pass drops it. Use it for a team
  that works from the check's output.
- ` + "`github`" + ` — the work is in the repository's issues, each piece's state is a Project
  column, and the pipeline runs the gates. It requires ` + "`repo`" + ` (owner/name, never inferred
  from the remote) and ` + "`labels`" + `. Use it for a team, pull requests and review.

The modes exclude each other; one is never a fallback for another. The mode is written even
when it is ` + "`local`" + `: an absent mode reads the same whether it was chosen or defaulted.

### 2. The gates — which run (` + "`gates:`" + `)
Recommend AS MANY AS THE PROJECT ALLOWS. ` + "`init`" + ` seeds the gates of the chosen artifacts.
Keep each one whose premise the project meets, and turn one off (` + "`enabled: false`" + `) only
with its reason beside it. ` + "`anchors guide gates`" + ` lists the declared ones and whether
each bars, ` + "`--all`" + ` the whole catalog, and ` + "`anchors guide gates <gate>`" + ` explains one.

### 3. How much they bar (` + "`blocking`" + `, ` + "`--gate-blocking`" + `)
Recommend ` + "`block`" + `: every gate blocks. A new project has no debt to accommodate, and the
first deviation is the cheapest one to stop. The exception is the gates that measure an
ingested report (tests, coverage, mutation). With no report yet, they would bar for a missing
datum, so they stay informative until the suite reports in CI, and then you promote them.
` + "`inform`" + ` fits an existing project with debt, which promotes its gates one by one.
Leave a gate informative only with its reason in anchors.yaml.

### 4. Up to which level a blocking gate bars (` + "`severity:`" + `, ` + "`--severity`" + `)
- ` + "`fail`" + ` bars failures only.
- ` + "`divergence`" + ` (recommended) also bars divergences: a test that asserts something
  else, a proof gone stale.
- ` + "`pending`" + ` also bars what is still to be done: an unanswered judgment, a test not yet
  written. It is the strictest level. It fits when agents answer the judgments
  (` + "`enable_auto_judgment`" + `); when only a person can answer them, it stalls the work.

Each level bars the levels above it. A choice that waits for a person's decision always
informs. A single gate can declare its own ` + "`severity`" + `.

### 5. The rest that is costly to change later
Ask only about what applies to the project:
- **Layers and their separation** (` + "`layers`" + `, ` + "`derived`" + `, ` + "`boundaries`" + `): the globs
  decide what each gate sees. Take them from the discovery's stages 3 and 4.
- **The rule-code vocabulary** (` + "`rule_types`" + `, ` + "`code_lengths`" + `): codes are written into
  specs, features and tests, and changing the vocabulary later is a ` + "`recode`" + ` of all of them.
- **Tests and evidence** (` + "`tests`" + `, ` + "`coverage_directives`" + `, ` + "`mutation`" + `): the command
  that produces the signal. Without it, the evidence gates never have anything to measure.
- **Who judges** (` + "`enable_auto_judgment`" + `, ` + "`judgment_batch`" + `): whether the judgment gates
  wait for a person or an agent answers them.
- **Branches, pipeline, versioning** (` + "`branch_flow`" + `, ` + "`pipeline`" + `, ` + "`versioning`" + `):
  the hooks and the CI are built from these.
- **The board** (` + "`workflow.flows`" + `): the columns, roles and moves. ` + "`anchors guide workflow`" + `
  explains them.
- **Cross-cutting criteria** (` + "`concerns`" + `): what every plan must answer (security,
  performance, privacy…). Decide them now, because the first plan answers them.
- **The binary floor** (` + "`min_version`" + `): init writes the release that ran it, so everyone
  and the CI run the same ruler. Raise it when the project starts using a newer key.

### 6. The agents' tools — the plugin and its MCP
Recommend the plugin. Its MCP tools answer from the map in one call (` + "`anchors guide plugin`" + `),
and its hooks refuse a bad commit message or push before the gates run.
- For the whole project: ` + "`anchors install-hooks --plugin`" + ` writes the marketplace and
  ` + "`enabledPlugins`" + ` into .claude/settings.json. Commit that file, and each collaborator is
  offered the plugin. For another MCP host, register ` + "`anchors mcp`" + `.
- ` + "`mcp.toolsets`" + `: the tool groups the agents get. find and work are the default; add units,
  progress or review as the agents' roles need (` + "`anchors mcp --list`" + `).
- The files Anchors writes are its own: no formatter or linter that rewrites files may cover
  them. Exclude anchors.progress.md, anchors.board.yaml, anchors.renames.yaml,
  anchors.graph.yaml, the signals and .anchors/ from biome, prettier, markdownlint or dprint
  — when one covers them, doctor warns formatter-over-anchors. The agents ask the commands and
  the MCP tools about them, not their file tool: a file read and changed comes back as a notice.

- **The project's language** (` + "`lang`" + `, ` + "`--lang`" + `): the Gherkin keywords, Anchors'
  messages, and the spellcheck. typos knows English alone; pt-BR or es seed cspell with that
  language's dictionary.

These can wait until later without cost: ` + "`disk`" + `, ` + "`processes`" + `, ` + "`notify`" + `,
` + "`journal`" + `.

## After deciding

1. ` + "`anchors init`" + ` with the answers. Non-interactive:
   ` + "`anchors init --non-interactive --workflow <mode> --gate-blocking block --severity divergence …`" + `
2. Write into anchors.yaml whatever init does not ask: the keys of decision 5.
3. ` + "`anchors doctor`" + `: ` + "`workflow-mode-undeclared`" + ` and ` + "`gates-mostly-informing`" + ` say
   what was left undecided.
4. ` + "`anchors map build`" + `, then PLAN (` + "`anchors guide plan`" + `).

## In a project that already runs Anchors

Do not interview from the beginning. Read anchors.yaml, run ` + "`anchors doctor`" + `, and ask the
user only about what is missing: a mode that is not declared, gates that mostly inform, a
severity that was never written. Promote gates one at a time, each with its debt in view.
`
