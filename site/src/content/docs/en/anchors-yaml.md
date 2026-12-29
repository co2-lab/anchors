---
title: The anchors.yaml
description: "The complete configuration reference — what each block decides, and why."
---

`anchors.yaml` is where a project declares **its own rules**. Anchors ships no
built-in standard for how your code should be organized — it ships the
mechanism, and this file says how to apply it here.

You don't write this file from scratch: `anchors init` generates it through
questions and answers, reading the project's own folders as layers and its language as dialect — it proposes no structure.

> **An unknown key is an ERROR, not silence.** Anchors refuses to load an
> `anchors.yaml` with a key it doesn't know, naming the key and the line.
>
> The reason came from a measurement: a block written with `guide:`/`tags:`
> instead of `from:`/`governs:` was silently discarded, `map build` answered
> "222 nodes, 0 edges", and work went on for a day believing the project had no
> relations. An error with a line number costs a minute; an empty map with no
> explanation costs a session.

## The skeleton

```yaml
version: 9

layers:      # WHICH files Anchors governs, and what each one is
derived:     # how to find a spec's code/feature/test
governs:     # which guides govern which files
boundaries:  # who may import whom
gates:       # what gets confronted, and what blocks
workflow:    # where the work lives (local or GitHub)
```

Only `version` and `layers` are required. The rest comes in as the project needs
it.

`min_version: 0.2.71` — the oldest Anchors that reads this file. Each release can add a
key, and an older binary refuses a file that uses one ("field … not found"). With the
floor declared, an older binary asks to be updated instead. Raise it when you start
using a key the release notes introduce.

---

## `layers` — what Anchors governs

The most important block, and the only one without which nothing works. It
answers: **which files in this repository are governed, and what is each one.**

```yaml
layers:
    spec:
        pattern: '**/*.spec.md'
        kind: spec
        tags: [spec]
    shared:
        pattern: 'packages/shared/**/*.ts'
        kind: code
        tags: [shared, contract]
    test:
        pattern: '**/*.test.*'
        kind: test
```

| field | decides |
| --- | --- |
| `pattern` | the glob that recognizes the layer's files |
| `kind` | `spec` · `feature` · `test` · `code` · `doc` · `guide` · `plan` |
| `tags` | free labels, used by `governs` to target groups |
| `exclude` | globs to exclude (derived files matching a broad glob) |
| `regime` | `comportamental` · `declarativo` · `misto` — what that layer is expected to be |
| `priority` | declared tie-break when two patterns match the same file |
| `code_prefix` | module prefix in the identity code |

**A file outside every layer is invisible to Anchors.** No gate confronts it, it
doesn't enter the map, and the pipeline certifies work nobody verified. If you
create a new config file (a `stryker.config.js`, say) and `check` complains it
"isn't governed", this is the block that needs to learn about it.

### `priority`, and when you'll need it

When two patterns match the same file, Anchors breaks the tie by pattern length —
a heuristic that measures verbosity, not precision. It has already classified
wrongly: a pattern with many alternatives beat one pointing at a subset of it.

Declare `priority` when it gets it wrong. `check` tells you where it decided on
its own.


### `support` — files of a test layer that are not tests

A test layer's pattern often catches files that serve the tests without being tests:
sub-flows other flows call (`runFlow`), suite aggregators, helper files. List them:

```yaml
layers:
  e2e-flow:
    pattern: "apps/mobile/.maestro/**/*.yaml"
    kind: test
    support: ["apps/mobile/.maestro/utils/**", "apps/mobile/.maestro/suites/**"]
```

They stay in the map, so a change to a helper still reaches every test that uses it. The
gates that judge a test as a test (`tests-pass`, `test-feature-match`, `test-traceable`)
skip them, and they don't count as tests that name a scenario.

---

## `derived` — how to find a unit's pieces

The doctrine says code, feature and test are born from the spec. This block says
**where to look for them**.

```yaml
derived:
    anchor: spec
    files:
        code: '{{dir}}/{{name}}.ts'
        feature: '{{dir}}/{{name}}.feature'
        test: '{{dir}}/{{name}}.test.ts'
```

It's by naming convention: the spec `AreaStatus.spec.md` looks for an
`AreaStatus.ts` beside it. That's what lets the unit be checked without anyone
declaring edges by hand.

Each piece may name several patterns, and every file they find is linked. A unit proven by a
unit test and by a test in the browser declares both, and its feature is tested by each — a
scenario proven in the browser is looked for in the browser test too:

```yaml
derived:
    files:
        test: ['{{dir}}/{{name}}.test.{{ext}}', '{{dir}}/{{name}}.vr.test.{{ext}}']
```

### `overrides` — when the convention doesn't fit

Config files break the convention: a spec named `TypeScriptConfig.spec.md`
governs `tsconfig.json`, `tsconfig.base.json` and each package's
`tsconfig.json` — none of which is named `TypeScriptConfig`.

```yaml
derived:
    overrides:
        - code: TSCTY
          files:
              patterns:
                  - 'tsconfig.base.json'
                  - 'tsconfig.json'
                  - 'packages/*/tsconfig.json'
```

Without this, the spec stays forever "with no code linked" and the
`unit-complete` gate rightly fails — the file exists, but nothing connects
them.

### `vr_baseline` — the name of a visual baseline

A visual unit's baseline images live beside it, named `<Unit>.<CODE>-VR-<state>` by default
(`Button.BUTTN-VR-S01.png`, an optional variant after the state). The test runner decides the
name it writes: one turns the dot into a hyphen unless the name is handed as an array. Declare
the form your runner writes:

```yaml
derived:
    vr_baseline: '{unit}-{code}-VR-{state}'
```

`{unit}`, `{code}` and `{state}` each appear once, and `{state}` comes last; no folder and no glob
character. The visual gates and the map's capture edges find baselines by this name, and a
missing one is named in this form. A name that breaks these rules does not load.


### `mock_member_detect` — doubles over a member of an import

`mock_detect` finds a double written over a module path (`jest.mock('x')`). A test also doubles a
member of something it imported, such as a spy or a replaced property. That is a double of the
module the name came from:

```yaml
derived:
    mock_member_detect: "(?:jest|vi)\\.(?:spyOn|replaceProperty)\\(\\s*(?P<binding>[\\p{L}_$][\\p{L}\\p{N}_$]*)\\s*,\\s*['\"](?P<member>[^'\"]+)"
```

`binding` is the name the test doubles, and `member`, optional, is the member it replaces. The
binding is resolved through the file's own imports, as the dialect declares them: `imports` for
the path, `import_names` for the names each brings. A name no import of the file brings (a
global such as `console` or `Date`, or a local) is no module's double and drops out. The map's
doubles, `mock-stamped` and `anchors stamp` read it beside `mock_detect`. The stamp of a member
double covers the member it names.

---

## `aliases` — short names for long paths

A path written in `anchors.yaml` can be long, and the same prefix repeats in
layers, guides, derived templates and gate exceptions. `aliases` names it once,
as a tsconfig's `paths` or Jest's `moduleNameMapper` do:

```yaml
aliases:
    "@app": apps/mobile/src
    "@guides": docs/engineering/guides
layers:
    ui:
        pattern: "@app/screens/**/*.tsx"
        kind: code
governs:
    - from: "@guides/SCREEN_GUIDE.md"
      governs: [ui]
```

An alias is named `@` and a word, and stands for a path relative to the root.
It is translated only as the **first segment** of a path, in every field that
holds one — layers, guides, `derived`, `frozen_paths`, suites, gate exceptions.
A path citing an alias nobody declared refuses the configuration, naming the
field; a real folder named with `@` (`@scope/pkg`) is kept as written.

### External files

A field that **reads** a file — `governs[].from`, a judgment gate's `guide`,
`changelog.template`, `packs` — may name a URL, directly or through an alias.
A guide shared by several repositories lives in one place:

```yaml
aliases:
    "@std": https://raw.githubusercontent.com/acme/standards/{{branch|develop}}
governs:
    - from: "@std/SCREEN_GUIDE.md"
      governs: [ui]
```

`{{branch}}` is the project's current branch (a pull request's head in CI), so
a project on `develop` reads the `develop` of the standards repository;
`{{branch|develop}}` reads `develop` when the mirror does not exist. A URL that
answers nothing — neither the branch nor the default — fails every command
that reads it. Each URL is kept in `.anchors/cache/`, and offline the last copy
answers. A private GitHub repository is read with `GH_TOKEN` or `GITHUB_TOKEN`.

A glob (`layers`, `frozen_paths`, …) or a file written (`derived`,
`changelog.path`, the suites' reports) cannot be a URL: the configuration
refuses it.

---

## `governs` — which guides govern which files

A **guide** is a cross-cutting rule document: the accessibility standard, the
secrets policy, the naming convention. It doesn't describe a unit — it cuts
across many.

```yaml
governs:
    - from: guides/security.md
      governs: [lambdas, infra]
```

`governs` points at layer **tags**, not paths. That's what lets you say "the
security rule applies to every lambda" without listing files one by one.

---

## `boundaries` — who may import whom

```yaml
boundaries:
    - layer: shared
      forbid: "from ['\"](\\.\\./)*(lambdas|infra)/"
      because: 'the contract does not know its consumers'
    - layer: screen
      forbid: "<Text[^>]*>\\{[^}]*\\.(kind|category|action|status)\\}"
      because: 'a value the backend writes is a key, not a label: map it to its text'
```

Each boundary names a layer (empty: all code), a pattern its files may not contain — an
import, or any other construct, such as a backend's enum shown raw on a screen —, and why.
`because` isn't decoration: it's the text shown when the `layer-boundary` gate
fails. A boundary with no written reason becomes "a rule someone added", and the
first reaction of whoever hits it is to remove it.

The pattern is matched against the code, with the comments of the file's language
blanked: a color in a JSDoc is no color in the code. A boundary whose target is a
comment — `@ts-ignore`, `eslint-disable` — declares `in_comments: true`.

---

## `coverage_directives` — the comments that steer the coverage tool

```yaml
coverage_directives: ["istanbul\\s+ignore", "c8\\s+ignore"]
```

An edit that only touches comments keeps the code, and its lines move: the coverage
measured before is moved to the new line numbers and stays fresh, so a comment does not
cost a whole run with coverage. A comment that steers the coverage tool changes what it
counts, and then nothing is moved. Unset, the directives of the common tools apply —
istanbul, c8, v8, coverage.py (`pragma: no cover`), gcov/lcov (`LCOV_EXCL`), tarpaulin —;
set, the list replaces them. The mutation score is never moved: it is measured again.

---

## `external_systems` — the real systems your code talks to

```yaml
external_systems:
  - name: appsync
    calls: "\\bclient\\.graphql\\("        # how a call to it is recognised in the code
    proven_by: [integration, live]           # the suite layers that reach the real system
  - name: stripe
    calls: "\\bstripe\\.[a-z]+\\.(create|update)\\("
    proven_by: [live]
    version: 2025-09-30.dahlia               # the API version the project speaks
    max_age: 90d                             # how long a recorded response lives
  - name: cognito
    calls: "\\b(PreSignUp|PostConfirmation)TriggerHandler\\b"   # over the file's whole text
    proven_by: [integration]
    blocking: false                          # a missing proof only informs, for now
```

A unit test proves a file against doubles, and a double accepts whatever shape it is given.
[`external-proven`](/docs/gates/external-proven/) asks each file that calls a declared system for
a test of its own that passed in one of its `proven_by` layers (`tests[].layer`); a file waives it
with `@no-external-proof: <reason>`. A system declared `blocking: false` only informs — the gate
diverges when it is the only one unproven — so a new system's proof comes in as a warning first. [`recording-current`](/docs/gates/recording-current/) reads
each recorded response's mark, `@recorded: stripe 2025-09-30.dahlia 2026-10-02`, and fails one of
another version, diverging on one older than `max_age`.

---

## `required_states` — the states every spec of a layer registers

```yaml
required_states:
  screen: [loading, error, empty, offline]
```

A spec registers the states its author thought of.
[`states-required`](/docs/gates/states-required/) asks each spec of the layer (its header's
`layer:`) for a state by each name — a line with the state's code and the name — or
`@no-state: <name> — <reason>`. The names are yours.

A layer tagged `screen` (`mobile-screen: {tags: [code, screen]}`) is a screen layer: with no
states of its own here it takes those of `screen`, and every screen gate — route,
navigation — reads its specs as screens.

---

## `navigation` — where each app is entered

```yaml
navigation:
  entry: [Splash, Home]          # the routes the app opens on
  entry_layers: [site-page]      # the layers whose pages open by their address
```

[`nav-reachable`](/docs/gates/nav-reachable/) asks every screen for a path from a root, along
the Out tables and the code's navigation. An app's roots are the routes it opens on. A site's
page has no navigation leading to it: it opens by its URL, so name its layer in
`entry_layers`. Each of its screens is then a root, and the screens it leads to are reached
from it. A name there that is no layer of `layers:` stops the configuration from loading.

---

## `concerns` — the subjects every plan answers

```yaml
concerns:
  - name: security
    ask: who may do what, which data is exposed, and which threats apply
  - name: performance
    ask: the time, memory and volume budget, and what happens past it
```

A plan that never weighed security or performance closes as well as one that did.
[`plan-concerns`](/docs/gates/plan-concerns/) asks every open plan to answer each concern on
its own line — where it is carried, or why it does not apply:

```markdown
@concern security: features/auth/Login.spec.md — AUTH-B03 decides who may sign in
@concern performance: does not apply — a batch run once a day
```

The list is yours: `anchors init` offers security, performance, privacy, observability and
accessibility, and `anchors new plan` writes one TODO line per concern with its question. A
closed plan (its work done, or frozen) is not charged. `anchors doctor` tells a project that
writes plans and declares none.

---

## `judgment_batch` — how many re-asked judgments a check queues

```yaml
judgment_batch: 20   # per gate, per check; 0 for no limit
```

Every judgment records the revision of what the judge read: the gate's guide, its question
and the Anchors guides the question names. Change the guide and every target it judged awaits
judgment again. A check queues those re-asked judgments `judgment_batch` per gate (20 by
default) and says how many wait; each later check takes the next batch.

---

## `progress` — the unit of the weights, and what each change must carry

```yaml
progress:
  unit: hours                     # what a task's weight measures; default points
  require:                        # optional: what each `anchors progress` change must carry
    add_task: [weight, group]     # a real --weight (not --estimate); --group <G-nn>
    done: [spent]                 # --spent <n>, the effort it took, in the unit
    add_demand: [plan_dates]      # a --plan whose header declares @start: and @target:
  weights:                        # optional: the weight of one item the progress counts unlisted
    judgment: 0.5                 # each judgment a gate asks; undeclared, 0: counted, not weighed
    finding: 1                    # each finding in issues/; undeclared, 0
```

`unit` names what the weights measure: estimate (`--weight`) and effort spent (`done --spent`)
are in it, one scale. `require` is for a project whose progress feeds the roadmap and the
board: a change missing what it lists is refused, saying what to add. Items older than the
requirement are not refused: `anchors doctor` warns of them (`progress-required-missing`) and
`anchors progress missing` lists each with the command that fills it; `anchors progress weigh
--from-file <csv>` (`task,weight[,spent]`) fills many at once. A group ships in a release of
`roadmap.releases` with `anchors progress add group <title> --release <name>` or `anchors
progress release <group> <name>`.

`weights` weighs what the progress counts without a line for each: `judgment`, each judgment
a gate asks. The file counts them in one line per demand — `judgments · 0.5 each · 3 open · 12
answered` —, kept by `anchors check` and `anchors judge`: a judgment counts in the demand of the
task in progress when it was first asked, else in the demand whose plan seeds its unit, else in
the `Unplanned work` demand (a file of v0.2.151 keeps it as `Unplanned judgments`). The
answered ones are done. `finding` weighs each finding recorded in `issues/`, counted the same
way by its target in a line of findings (`findings · 1 each · 2 open · 5 answered`): to do and
doing are open, done are answered, and `future/` waits until it falls due; undeclared, a
finding weighs 0 and `anchors doctor` says so once (`findings-unweighed`). Undeclared, a judgment weighs 0:
the line is shown and moves no percentage, and `anchors doctor` says so once
(`judgments-unweighed`). The board and the roadmap carry the same line, its counts in the
task's `tally`.

---

## `query` — the folder of the named queries

```yaml
query:
  dir: queries          # one <name>.sql per query; default queries
```

`anchors query <name>` runs `<dir>/<name>.sql`, before a recipe Anchors ships under the same
name; `anchors query --list` names them all. A query is SQL in SQLite's dialect over the map,
the rules, the last check, the issues, the progress and `grep()` of the files — see
[Asking the project in SQL](/docs/queries/). A `query.dir` that is not a folder of the project is
warned by `anchors doctor` (`query-dir-missing`).

---

## `roadmap` — releases, milestones and the working calendar

```yaml
roadmap:
  releases:
    - name: v2
      target: 2027-Q1
      shipped: 2027-03-20     # once it went out
  milestones:
    - name: beta
      date: 2027-02-01
      release: v2
  calendar:
    workdays: [mon, tue, wed, thu, fri]
    blocked:
      - { from: 2026-12-24, to: 2027-01-02, label: holidays }
  forecast_weeks: 6
```

`anchors roadmap` (and `--json`, the `anchors.roadmap/v1` document) draws the plans with
their planned dates (`@start:`, `@target:`, `@release:` in the plan), the baseline read from
git and the slip in days, the actual dates from the progress, the releases and milestones,
and a linear forecast on the velocity of the last `forecast_weeks` weeks, walked over the
working days and around the blocked windows. A date is a day, a month (2027-03), a quarter
(2027-Q1), a half (2027-H1) or a year. Every field is optional. A release a progress group
ships (`progress.require`, above) reads its work through the group: the weight done, the
effort spent against the estimate, and the real start and end.

---

## `publish` — each gate's outcome as a commit status

```yaml
publish:                          # every field optional: a CI run gives them
  forge: gitea                    # github | gitea (Forgejo speaks gitea's API)
  api: https://forge.example/api/v1
  repo: acme/app
  token_env: FORGE_TOKEN          # default GITHUB_TOKEN, else GITEA_TOKEN on gitea
  context: "anchors/{gate}"
  notes: true                     # the whole result as a git note too (default true)
  note_findings: 200              # findings kept per gate in the note (default 200)
```

`anchors check --publish [--sha <commit>]` posts each gate's outcome, and the check's as a whole
(`anchors/check`), as a commit status of its own: failure when a blocking gate failed, pending
while a target awaits judgment, success otherwise — warning on Gitea for what only informs. A
branch protection or a required check then points at a gate by name, and the heavy gates leave
developers' machines: declare them `when: [ci]`, and the seeded gates pipeline publishes them.
`anchors check --last --ci` reads the CI's result of the current commit back as the last check.

The statuses carry counts alone. With `notes` on, the check also keeps its whole result as a git
note of the commit, under `refs/notes/anchors`: every gate's counts and its findings — failures,
divergences, pendings — with at most `note_findings` per gate, and the rest counted in
`findingsOmitted`. It pushes the note to origin. `--last --ci` fetches the notes and reads the
commit's note first, in the same JSON as a local `--last`, then falls back to the statuses. The
job needs `permissions: contents: write` to push the note; the seeded gates pipeline has it. A
fork's pull request gets a read-only token: the note is not pushed, the check says so, and the
statuses still go.

---

## `ledger` — a repository apart for the CI's results

```yaml
ledger:
  remote: https://github.com/acme/app-ledger.git   # a git URL or a path
  token_env: ANCHORS_LEDGER_TOKEN                  # a token that can push there, over https
  keep: 90d                                        # days a note is kept; absent, forever
```

The CI's notes — the whole result of each commit — go to this repository instead of the
project's origin, and `anchors check --last --ci` and `anchors history` read them from there.
The notes name commits by hash, so the ledger holds no code, and the project's repository does
not grow with them. Create an empty repository for it. The CI's own token reaches only the
project's repository, so give the job a token that can push to the ledger — a GitHub App's or a
personal one — in the variable `token_env` names: the workflow `anchors init` writes passes the secret `ANCHORS_LEDGER_TOKEN` as that variable. Every reader needs read access to it.

With `keep`, once the notes' history holds 50 writes, the CI drops the notes of commits older
than the keep, or that the repository no longer has, and rewrites the notes' history so they
are gone for good. Git keeps a removed note in that history otherwise. The rewrite is pushed
with a lease, so a note another job pushed meanwhile is never lost.

`anchors history` reads the notes along a branch: every commit's result, or one gate's counts
commit by commit (`--gate`), with its findings (`--findings`), or as JSON (`anchors.history/v1`).
The history needs no merge: a merge brings the other branch's commits, and their notes with
them.

---

## `test_bypass` — what the code skips while a test runs

```yaml
test_bypass:
  patterns:
    - "process\\.env\\.EXPO_PUBLIC_E2E === 'true'\\)\\s*return"
  proven_by: [integration]              # the suite layers that run the skipped path
```

An effect skipped while a test runs is proven by no test that skips it.
[`bypass-proven`](/docs/gates/bypass-proven/) asks each code file with a bypass for a test of its
own that passed in a `proven_by` layer; `@no-bypass-proof: <reason>` on the bypass's line, or the
line above, waives it.

---

## `gates` — what gets confronted

This block has [its own page](/docs/gates/), being the longest. The minimal
form:

```yaml
gates:
    - name: unit-complete
      on: [spec]
      check: unit-complete
      blocking: true
      measures: 'the spec has the pieces of its unit: code, feature and test'
```

A canonical gate needs only its name — `- name: unit-complete` — and inherits the rest. Fields a gate entry can also declare:

| Field | What it does |
| --- | --- |
| `when: [pre-push, ci]` | the phases that charge the gate (`pre-commit`, `pre-push`, `ci`, `manual`); each hook asks for its phase, and a check with no `--phase` runs every gate but the manual-only ones — the CI asks for its own with `--phase ci` |
| `verify: {fail_fast: true}` (top level) | the hooks' phases run Anchors' own checks, then the fast tools, then the slow ones, and stop at the first group that blocks (`check --fail-fast`); the commit-msg replays the pre-commit's verdict while the index is the same and the message waives nothing |
| `cost: slow` | `--skip-slow` leaves the gate out of a quick loop |
| `judges: mentions` | (a `measures: judgment` gate) the judgment answers for each edge of that type going out of the target, measured at the edge's own revisions — for `mentions`, the citing paragraphs and the cited rules — instead of the whole file: the gate applies only to the files with such an edge, and asks again only what moved. On another gate it stops the configuration from loading |
| `skip_on: [change]` | the gate abstains from an incremental check (`change`) or from `--all` (`all`) |
| `cache:` | a `run:` gate's tool is not run again over the same inputs. `inputs:` the files it reads besides its targets (globs); the verdict is kept in `.anchors/cache/tools` under a key of the gate, the targets' content and the inputs' content. `inputs_only: true` (scope `project` only) leaves the targets out of the key, for a tool that reads the inputs alone — an inventory or a license list from the lockfiles. `per_file: true` (scope `batch` only) keeps each file the tool passed on its own and hands the tool only the files with no kept pass — for a tool that judges each file alone (a formatter, a linter), never one that reads the files together (a typecheck); a failure keeps no file. `failures: true` replays a failure too, `ci: true` uses it in a CI. A tool that depends on something outside the project (a vulnerability database) declares no cache. `check --no-cache` runs every tool. A project-scope tool is keyed on every file the gate applies to. A tool that measured nothing exits 77: a skip, never a pass |
| `when: [manual]` | the gate runs only under `anchors check --phase manual`; a check with no phase leaves it out |
| `severity:` | what each verdict level does (`fail`, `divergence`, `pending`, `awaiting` → `block`, `inform`, `ignore`); with none, a blocking gate blocks its failures and its awaited decisions (`awaiting`, ⏸: a choice registered on purpose that a person decides — an open decision of a spec) and informs the rest. A top-level `severity:` is the project's default |
| `legacy:` | the severity of the targets last changed before a date: `before:` the date, `severity:` what their verdicts do (never stronger than the gate's), `until:` the deadline from which the legacy ends and every target answers with the gate's own — a new gate can bar the new code at once and the old code from a date on |
| `presupposes:` | the configuration fields the gate takes as declared (`derived.mock_detect`); with one missing the gate is pending and asks nothing, and with it in `dialect.opt_out` it skips |
| `review:` | the gate's targets are also marked to review, apart from its verdict (`review: {ask: "..."}`) — see [judgment and review](/docs/concepts/ai-judgment/) |
| `min_coverage:` | for `line-coverage`: the floor, 70 when undeclared |
| `coverage_floors:` | for `line-coverage`: a floor per glob, each with its `why` — `{"cmd/**": {min: 40, why: "..."}}` |
| `no_signal:` | targets with nothing to measure, each with its reason |
| `enabled: false` | switches the gate off: it does not run, and no suggestion names it again |

`anchors doctor` names every catalog gate that covers your layers and is not declared, and `anchors check --all` says how many in one line.

**Implicit gates.** Two gates run in every project without being declared. The first is `code-conforms`, which confronts every code with Anchors' own rules — a file's own code is the one the generator gives for its name, and a rule's or a scenario's code follows the grammar (`CODE-B01` up to `CODE-B999`, `CODE-B01#02`, `CODE-R0001`). It bars: a failure stops the commit. Declare it to make it inform (`- name: code-conforms` with `blocking: false`), or switch it off with `enabled: false`. A code chosen by hand says why in its header, `@code-chosen: <why>`; `anchors code fix` rewrites the others (`--dry` lists them).

The second is [`mentions-current`](/docs/gates/mentions-current/), informative: a judgment of each place a file marks `@mentions: <CODE>` (a paragraph) or `mentions:` in its header (the whole file), asked again when the cited rule changes in its spec — or the cited unit's file, or the place itself — and only then. It applies only to the files that mention something; `anchors judge --pending` names the places to read. `anchors guide header` tells how to write a mention.

---

## `workflow` — where the work lives

```yaml
workflow:
    mode: github
    repo: 'org/project'
    labels: [anchors]
    integration_branch: develop
    required_approvals: 1
```

| field | decides |
| --- | --- |
| `mode` | `local` (tasks in `.anchors/`) or `github` (cards as issues) |
| `repo` | `owner/name` — **required** in github mode |
| `labels` | what marks an issue as Anchors work |
| `integration_branch` | the branch work goes to |
| `stale_pipeline_blocks` | an outdated pipeline BLOCKS CI instead of merely warning |
| `manual_ingest_blocks` | `anchors ingest` called by hand is REFUSED instead of merely warning |

`repo` is required and deliberately not inferred from the git remote: inferring
would make Anchors write to another repository when someone works on a fork, and
writing to the wrong place is the mistake a revert doesn't undo.


### `flows` — the board's columns and the moves between them

```yaml
workflow:
  flows:
    - id: feature
      name: Feature
      default: true
      branches: { only: ["feat/*", "fix/*"], never: [main] }
      columns:
        - { id: to-do, name: To do, category: todo, initial: true }
        - { id: doing, name: Doing, category: doing, active: true, claims: true, wip: 3, branch: "feat/{card}-*" }
        - { id: review, name: Review, category: doing, active: true, claims: true, review: true }
        - { id: done, name: Done, category: done, final: true, resolution: done }
      transitions:
        - { id: start, name: Start, from: to-do, to: doing, who: [agent, human] }
        - { id: submit, name: Submit, from: doing, to: review, requires: [pr-open] }
        - id: ship
          name: Ship
          from: review
          to: done
          requires: [pr-approved, { gate: "vr-*", clean: diverge, scope: card }]
```

Each column and move has an `id` — the `anchors:<id>` label, the protocol, the commands — and a
`name`, what a person reads. A column's roles (`initial`, `final` with its `resolution`, `active`,
`claims`, `needs_person`, `review`, `backlog`, `wip`, `branch`) are what Anchors acts on; a
move's `requires` is a check (`pr-open`, `pr-approved`, `pr-merged`, `ci-green`,
`blocking-gates-pass`, `comment`, `judged`), a gate clean up to a level on a scope, or the branch
it is made from. With none declared, Anchors' own flow applies: `anchors workflow --yaml` writes
it as the block to paste. [`anchors guide workflow`](/docs/cli/commands/guide/) explains it all.


### `events` — where the cards' events go

```yaml
workflow:
  events:
    store: [files, hook]          # files: anchors.events.jsonl, versioned; hook: handed over
    hook: { url: https://… }      # or { command: "…" }, the event as JSON on its standard input
    trail: 20                     # the stays in columns the state keeps per card
```

Outside github mode the board's current state is `anchors.board.yaml`, kept by Anchors and read
before moving a card. Each change to a card is an event (`anchors.event/v1`): appended to
`anchors.events.jsonl`, handed to the hook, or both. A hook that does not answer loses nothing —
the event waits in `.anchors/outbox` and `anchors doctor` says how many wait.

---

## `process` — your own steps before the plan

Anchors carries the process every project follows as flows in the binary: adoption, the plan,
the worker cycle, review, delivery and the pipeline (`anchors guide process`, `anchors process show
process`). Between adoption and the plan each project has steps Anchors does not know — a
prototype, a validation with the people who will use it. Write each as a flow of yours under
`process/`, and say where they go:

```yaml
process:
  before_plan: [PROTO, VALID]   # the codes in your flows' headers, in order
```

The process leads from adoption to the first one, from each one's end steps to the next, and
from the last one's to the plan. Without this block it goes straight from adoption to the plan.
A code no flow declares is skipped, and `anchors doctor` warns of it.

To change one of Anchors' own flows, write a file with the same code in its header under
`process/`: yours replaces it.

## `journal` — one event for each command run

Each Anchors command run here leaves one event in the project's journal: the command, the process
steps it is the work of, the files it was given, the flags by name, the branch and commit, the
result, what each gate found, the waivers, the duration and the session. Summaries only — no file
content, no message, no flag value. The journal lives in git's common folder, outside the tree, and
whoever shows the work reads it with `anchors journal --json --since <cursor>` (`anchors guide
journal`). It is kept with no configuration; the block only tunes it:

```yaml
journal:
  session_env: HOST_SESSION_ID   # the variable holding the id of the session that hosts the agent
  keep: 2000                     # the newest runs kept
  max_age: 720h                  # a run older than this goes
  # enabled: false               # keeps no journal
```

`anchors doctor` says when `session_env` names a variable the environment does not have. Without `session_env`, or when its variable is empty, the id comes from `ANCHORS_EXTERNAL_SESSION`: a host that opens the agent's session sets it, and the repository needs no change.

## `mcp` — the tools your agents get

`anchors mcp` is the MCP server the Claude Code plugin starts, and any MCP host can start it.
Its tools come in groups. A host that lists the tools up front loads each description into
every session, so the project offers the groups its agents use:

```yaml
mcp:
  toolsets: [find, work, units, progress, review, files]   # default: find, work
```

| Group | Tools | For |
| --- | --- | --- |
| `find` | `where`, `refs`, `unit_show` | where a code lives, who uses a name, what a unit holds |
| `work` | `test_changed`, `check`, `close` | the tests a change can break, the gates, the commit |
| `units` | `rule_add`, `unit_move`, `unit_rename` | a rule added; a unit moved or renamed |
| `progress` | `progress` | the progress file read, a task marked |
| `review` | `ready`, `judge_pending`, `judge` | whether the branch passes its merge; the judgments awaited |
| `files` | `read`, `write`, `edit` | a file read with its hash, and written or edited against it: refused or rebased when someone changed it since (opt-in, see below) |

An unknown group refuses the file. The guides take no tool: they are the server's resources
(`anchors://guide/<topic>`), read when wanted. `anchors mcp --list` marks the tools offered
here, and `anchors mcp --toolsets a,b` overrides the groups for a single host.

The `files` group is for projects where several sessions share a tree. `read` gives a hash: the whole file's, or with `offset`/`limit` the lines read. `edit` and `write` name it:
- With the whole file's hash, the file must be as read.
- With a range's, only the lines read must be: changes elsewhere pass, lines added above move them (`rebased`), and the edit changes only text inside them.
- Anything else is a `conflict`, answered with what the file holds there now. Nothing is laid over another session's change.

Several files in one `edit` are written all or none. Anchors' own files and the `managed:` ones are refused, and the header's `updated_at` is set in the same write. Each call leaves a JSON line per file in `.anchors/edits.jsonl` (`session` from `ANCHORS_SESSION`). The CLI is the same: `anchors read | write | edit`, with texts in single quotes or in a file.

---

## `branch_flow` — which branch merges into which

```yaml
branch_flow:
  merges:                      # base: the heads a pull request may merge into it
    review:     [develop, "hotfix/*"]
    production: [review, "hotfix/*"]
    develop:    [review, production, "hotfix/*"]
  protected: [review, production]   # take no commit of their own, only merges
  transitions:                 # optional: the project's label for a merge
    - {from: develop, to: review, label: promotion}
    - {from: production, to: develop, label: back-merge}
    - {from: "hotfix/*", to: production, label: hotfix}
  propagate:                   # optional: every commit of a branch reaches these
    production: [review, develop]                 # required: refused past the window
    review: {to: [develop], mode: warn}           # said until it comes back, never refused
    "hotfix/*": {to: [develop], mode: required, within: 3d}
  propagate_within: 1d         # optional: how long a commit may wait before work is refused
```

A branch is a glob whose `*` does not cross `/` (`hotfix/*`), or a regular expression after
`re:`. A base no entry names takes a merge from anywhere, unless it is protected.

`transitions` label a merge from one branch into another in the project's own words — a
promotion, a back-merge, a hotfix, work. Anchors gives a label no meaning: the first transition
whose `from` matches the head and whose `to` matches the base names the merge, and the label
comes out in `anchors branch flow --json` and `anchors branch check --json`, for whoever turns
it into a pull request's label.

`propagate` says what must come back: every commit of `production` — a hotfix — reaches
`review` and `develop`. An entry is the list of destinations, or `{to, mode, within}`:

| Key | Meaning |
| --- | --- |
| `to` | the branches the source reaches — each a branch's own name |
| `mode` | `required` (the list form's meaning): refused past the window. `warn`: never refused, said until it comes back — on a push, on a pull request, in every `anchors check` outside the commit hook and in `anchors doctor` (`propagation-pending`) |
| `within` | this entry's own window, instead of `propagate_within` |

A source may be a pattern (`hotfix/*`, `re:…`), which must say its `mode`. It names each of the
remote's branches it matches, leaving out the branches an entry names. A matched branch comes
back by its commits, or by its content when it was merged by squash or cherry-pick: the merge
of it into the destination, in memory, changes nothing (git 2.38 or newer). A branch the
destination rewrote since conflicts in that merge and is told not come back — prefer `warn` for
patterns, and delete a branch once merged: before a push is confronted, the pattern's branches
are fetched with the deleted ones pruned. Within `propagate_within`
(`2d`, `12h`) a missing commit only informs; past it — or at once, with no window — work that
goes up without the overdue commits is refused: the pre-push hook refuses the push, and
`anchors branch check` refuses the pull request or the push in the CI, each saying what to bring
into which branch, how many commits and which pull requests (`bring origin/production into
review: 12 commit(s), #64–#76`). The merge that carries a source over passes, and so does work
built on a branch that already received it. `anchors branch propagation [--json]` lists what
each pair still lacks (`anchors.propagation/v1`), and with `--conflicts` the files each merge
would leave in conflict; a branch the copy does not have leaves its pair unconfronted, saying so.
Every stage of the pipeline reports the distance from its branch to the branches the
propagation ties it to — the commits each lacks and the predicted conflicts, from git's merge in
memory (git 2.38 or newer) — in its log and in the CI's step summary, so the release knows the
distance before the merge is due.

`anchors branch flow` shows the flow and where each branch the copy knows sits in it; with
`--json` it writes `anchors.branchflow/v1`. `anchors branch check --head X --base Y --json`
writes the flow's verdict on the pair (`anchors.branchcheck/v1`) and exits 0 either way. The
meaning of a pattern is part of both contracts.

- **On the remote**, `anchors branch check` in a job on the pull request event refuses a pair the
  flow does not allow. On the push event it refuses a push to a guarded branch that is not the
  merge of an allowed pull request: a repository with no server-side protection still takes a
  direct push. It asks GitHub through the `gh` CLI (`GH_TOKEN`).
- **On the machine**, the pre-commit and pre-merge-commit hooks refuse a commit on a protected
  branch (`anchors branch guard`). Merges are not confronted there: they reach the remote as pull
  requests. The pre-push hook refuses a push that lacks an overdue propagation
  (`anchors install-hooks --force` brings the step to a hook installed before it).
- `anchors doctor` warns when a flow is declared and no CI file runs `anchors branch check`: the
  pre-push hook alone is skipped by `--no-verify`.

```yaml
# .github/workflows/branch-flow.yml
on:
  pull_request:
  push:
    branches: [review, production]
jobs:
  flow:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0   # the propagation counts commits: a shallow clone has not got them
      - run: anchors branch check
        env:
          GH_TOKEN: ${{ github.token }}
```

---

## `pipeline` — what each stage of the pipeline asks before it runs

```yaml
pipeline:
  unguarded:                       # workflows that call no stage, with the reason
    build-android.yml: only builds an artifact
  stages:
    review-release:
      branches: [review]
      requires: [flow, { gates: ci }]
      verify: node scripts/smoke-review.mjs
    production-release:
      branches: [production]
      requires:
        - flow
        - any:
            - passed: review-release
            - from: "hotfix/*"
      verify: node scripts/smoke-prod.mjs
```

A requirement is one of these:

- `flow`: the sha is the merge of a pull request `branch_flow` allows.
- `gates: <phase>`: the phase's gates pass.
- `passed: <stage>`: the sha, or else the head it was merged from, passed that stage.
- `from: <branch>`: the sha was merged from that head.
- `version: { product, fresh, listed, same_as_passed, expected }`: what the version the sha carries
  must be (see [`versioning`](#versioning--how-each-product-moves-its-version)).
- `contains: <branch>`: the head of that branch on `origin` is in the sha, so the fixes made there
  came back.
- `any:`: one of several holds. An item that is a list is one path: it holds when all of its
  requirements do, so each path asks its own —
  `any: [[{ passed: review-release }, { version: { same_as_passed: review-release } }], [{ from: "hotfix/*" }, { version: { fresh: true } }]]`.

A stage needs `verify:`, `run:`, or both. A stage the configuration does not declare does not run.

```yaml
jobs:
  guard:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: anchors pipeline can-run review-release
        env: { GH_TOKEN: "${{ github.token }}" }
  deploy:
    needs: guard
    # … the stage's own steps
  done:
    needs: [deploy]
    permissions: { statuses: write }
    steps:
      - uses: actions/checkout@v4
      - run: anchors pipeline record review-release
        env: { GH_TOKEN: "${{ github.token }}" }
```

`record` (alias `done`) runs `verify:` and records the outcome as the commit status `anchors/pipeline/<stage>`.
That record is what `passed:` reads. `anchors pipeline run <stage>` does can-run, `run:`,
`verify:` and the record in one step. The `pipeline-wired` gate reads the workflows. It fails on a
call to an undeclared stage, a declared stage no workflow calls, a stage never recorded, and a
workflow that calls no stage and is not unguarded.

---

## `versioning` — how each product moves its version

```yaml
versioning:
  app:                                   # one product; a repository with several names each
    scheme: semver                       # semver | calver (format:) | number | pattern (pattern:)
    source:                              # the files that hold the version; they must agree
      - file: app/manifest.json
        path: version                    # a dot path into JSON or YAML, or regex: with one group
    tag: "app-v{version}"                # the release record; v{version} when left out
    released:                            # releases made before the project wrote tags
      file: release-policy.json
      keys: versions                     # the map whose keys are versions
      where: { target: production }      # the entries that count
      skip: [default]                    # keys of the map that are not versions
    next: semantic                       # manual (default) | increment (part:) | semantic | none
    branches:                            # only the branches that differ; first match wins
      "hotfix/*":
        next: { strategy: increment, part: patch }
        range: from_base                 # only versions of the release it was cut from; or 1.0.x
      "feat/*":
        next: none
      production:
        release: true                    # its changelog lists releases; others list the candidate
        changelog: true                  # where `anchors changelog --write` writes
    changelog:
      outputs:                           # each written by --write, confronted by changelog-valid
        - path: CHANGELOG.md
          format: { heading: "^## {version} — {date}$", required_sections: [Features] }
        - path: notes
          mode: per_version
          template: notes.tmpl
          format: { file: "{version}.md", max_chars: 500, required: changed }
```

A product with no `source` keeps its version in the tag alone. A commit with a `Version:` footer
forces the next version, which is still confronted. `anchors version` shows where a product stands,
and `anchors version bump` writes the next version into every source. The `version-forward` gate
refuses a commit that moves the version back.

A stage asks the rest of its sha, with `version:` in its `requires`:

- `fresh`: no release has the version, neither a tag of the product nor what `released:` lists.
  A version still in review is not released, so resubmitting it passes.
- `listed: { where: {...} }`: a file gives the version an entry with those fields. By default
  it reads the file and the map of `released:`; `file:` and `keys:` name others.
- `same_as_passed: <stage>`: the version is the one the commit that passed that stage carried.
- `expected`: the version is the one the branch's strategy computes; `manual` asks it be fresh.

The branch's `range:` bounds the version whatever is asked. The tags must be in the checkout
(`fetch-depth: 0`). `anchors branch check` asks the same of a pull request's head, for the stages
of its base, so the refusal shows on the pull request.

A stage with `release: <product>` writes, once it passes, the product's tag on its sha with the
version the sha carries, and the tag's GitHub Release with its changelog; the workflow grants
`contents: write`. A tag already on another sha fails the record: the version was released twice.

The strategies also take `intents` (the largest bump of the change intents waiting),
`{ strategy: promote, from: <branch> }` (the version that branch carries) and
`{ strategy: script, run: <command> }` (the command prints the version, reading the product's
state on its stdin). A branch rule's `label: { name: rc, in: tag | source | both }` makes its
versions prereleases (`1.1.0-rc.3`). A source a path or a regex does not cover names
`updater: <command>`, which gets `get <file>` and `set <file> <version>`. `after_bump: <command>`
runs after a bump. `apply:` says how the version the branch asks for enters the repository, through
`anchors version apply`: `release_pr` (the default) opens the pull request
`anchors/release/<product>` with the bump, the changelog and the intents consumed; `commit` confirms
a bump made by hand; `build` writes it into the CI's workspace for the tag alone to record.

A change intent is a file under `changelog.intents.path` (`.anchors/changes/` by default):

```markdown
---
product: app
bump: minor          # a part of the product's scheme, or none
type: feat           # one of changelog.intents.types (feat and fix by default)
---
Receipts can now be shared from the list.
```

An output with `source: intents` is written from them; a release consumes them, deleting them or,
with `consume: archive`, moving them under `released/<version>/`.

`anchors changelog` reads a product's releases between its own tags. The `changelog-valid` gate
confronts every output: markers that read as versions, newest first, a block for every tag and a
tag for every block, the block of a release unchanged, and the output's `format:`.

---

## `load` — what each run costs, so heavy runs wait for one another

```yaml
load:
  levels:                            # optional: light, medium and heavy have defaults
    heavy: { cpu: 6, memory: 8GB }
  wait_limit: 5m
  ci: false                          # CI skips the queue unless this is true
  tasks:
    mutation:
      default: medium
      wait_limit: 20m
      scopes:                        # the first pattern a run's files match wins
        "packages/backend/**": heavy
        "apps/mobile/**": medium
    test: { default: medium }
    gate: { default: light }
```

The heavy runs — the test and mutation suites, the tools over the whole project or a batch — wait
in a queue shared by every worktree and project on the machine. Each states what it costs, in CPUs
and memory, the same on every machine, and starts when that fits in what the machine has free: its
CPUs and memory, minus a reserve left to whoever uses it. A light run passes while a heavy one holds
most of the machine; a run that waited past its limit stops new runs until it fits. The commit hook
jumps the queue. `anchors load` shows who holds the machine and who waits.

The default costs are light 1 CPU / 512 MB, medium 2 CPU / 2 GB, heavy 4 CPU / 6 GB.
`$ANCHORS_LOAD_CAPACITY=cpu=8,memory=16GB` sets a machine's capacity, and `$ANCHORS_LOAD=off`
turns the queue off.

### The machine's queue — set on the machine, not in anchors.yaml

`load:` weighs one project's runs. When many agents and sessions run several projects on one
machine, the machine itself spaces out their heavy commands, by class, whatever project runs
them. Its rules live in `~/.anchors/machine.yaml`, written by `anchors machine queue set`:

```yaml
queue:
  classes:
    check:     {mode: auto, after: 2m, cpu: 400%, memory: 4GB}   # heavy past any of these
    map-build: {mode: always, slots: 1}                         # always takes a slot
    test:      {mode: always, slots: 2}
```

The classes are `check`, `map-build`, `test`, `mutation`, `verify`, `board` (`anchors board`,
`anchors panel`) and `tool` (a gate's external tool, inside a check). In `never` mode, the
default, a class does not queue. In `always` mode, a command takes one of its slots before it
starts and waits while they are held, saying who holds them every 30 seconds. In `auto` mode, a
command starts at once and takes its slot once it turns heavy: past `after`, or its process tree
above `cpu` (percent of one core) or above `memory`. The next commands of the class then wait
behind it.

`--queue` (or `$ANCHORS_LOAD`) says how a command meets a full class:
- `wait` is the default.
- `try` leaves at once with exit 75 and one JSON line on stderr (`anchors:queue: full`, the
  class, the run holding it, how many wait). It is meant for a loop that tries again later.
- `off` runs at once, holding its slot all the same.

The commit hook's commands run as `off`: a commit never waits, and the others wait for it. A
command its parent already holds the class for (`close` running `test`) does not wait for it.
`anchors machine queue [--json]` shows each class, who holds it and who waits.

---

## `disk` — what the project writes on disk, and how much of it can go

A project writes more than its source: dependencies, builds, caches, worktrees. The stack decides
what they are, so Anchors knows none by itself — the project names them, and Anchors measures,
saves the measure and warns. The block is apart from `load:`, whose presence turns the run
queue on.

```yaml
disk:
  warn_free: 20GB                 # warn when the volume has less free (default 20GB)
  watch:
    - name: dependencies
      paths: ['**/node_modules']  # globs inside the project, and inside each worktree
      level: build                # cache < build < record < work
      regenerate: pnpm install
      max: 10GB                   # optional
      idle: 3d                    # untouched this long counts as idle (default 3d)
  worktrees:
    paths: ['../wt/*']            # beyond `git worktree list`
    stale: 3d
    max_count: 20                 # optional
```

The level says how much an item matters: a `cache` remakes itself, a `build` is remade by a
command, a `record` is evidence someone may read, and `work` may hold what exists nowhere else.
An item with no level is a `record`. A worktree with changes not committed, commits not pushed or
a merge open is never suggested for removal.

`anchors load --disk --measure` walks the project and its worktrees and saves the measure;
`anchors load --disk` says it, and `anchors doctor` warns about what is past a limit, with a
command for each place that can go. `anchors monitor` says the free space in its heartbeat and a
limit past once, and measures again when the measure is older than `disk_every` in its block
(default 6h, `off` never).

`anchors load --disk --clear --dry-run` says what the clearing would remove — only the idle
places of a `cache` or `build` item, never in a worktree with work pending, never where a process
works or git tracks a file — and without `--dry-run` removes and records it. An item with
`clear: auto` is cleared by the monitor on its own once the volume falls below `clear_below`,
until it is back above `warn_free`:

```yaml
disk:
  warn_free: 20GB
  clear_below: 10GB
  watch:
    - name: dependencies
      paths: ['**/node_modules']
      level: build
      regenerate: pnpm install
      clear: auto
```

`anchors init` offers this block and `processes:` from the stack it finds — dependencies, builds,
test workers — as an example to edit. `anchors guide disk` has the whole of it.

---

## `processes` — what the project starts, and what it forgets running

A project starts processes that outlive their purpose: test workers that never exit, a dev server
from yesterday, a watcher an agent left behind. The project names them by a pattern of their
command line, with the limits past which one is stuck or runaway; the monitor closes one past a
limit unless it says `clear: never`.

```yaml
processes:
  watch:
    - name: test workers
      pattern: '^\S*node( -\S+)* \S*/jest-worker/'
      max_age: 2h
      max_memory: 25%           # of the machine's memory, or a size
      max_cpu:                  # by the machine it runs on
        - when: {cpus: "<=2"}
          value: 1
        - when: {cpus: ">6"}
          value: 4
        - value: 2
      sustained: 5m             # over a memory or CPU limit this long to count
  machine:
    warn_free_memory: 10%
    warn_load: 100%             # of the machine's CPUs
```

The memory is what the process answers for, compressed and swapped out included (the physical
footprint on macOS, resident plus swap on Linux). Anchor the pattern at the program: what it matches
is closed, and a bare `jest-worker` also matches a command that only cites the name. The text a
shell takes after `-c` is never read; `anchors doctor` observes a pattern left loose.

Every limit — here and in `disk:` — is one value, a share (`50%` of the machine, or of the volume
for a disk limit), or tiers by the machine's `cpus` and `memory`, the first that holds winning.
A process is closed only when it is the project's — its folder under the root or one of its
worktrees —, never the monitor or what it runs under; where the system does not say the processes'
folders, as Windows, it is only said. Each closing is recorded in `.anchors/procs-closed.jsonl`.
`anchors load --procs` says the limits as they read on this machine; `anchors guide processes` has
the whole of it.

---

## `enabled` — the panic button

```yaml
enabled: false
freeze_reason: 'plan 0002 points at a spec that does not exist — see #42'
```

Freezes the whole project. See [Freezing the project](/docs/freeze/).

**An absent field means ENABLED.** Only an explicit `false` freezes — otherwise
every project that never declared the field would be born stopped.

---

## `dialect.comments` — what a comment is in your files

Gates read code without its comments, so a flag or a name in a comment does not count as
code. Each entry says, for a glob of files, what opens a comment and what opens a string:

```yaml
dialect:
  comments:
    - files: '**/*.rs'
      line: [//]
      block: [[/*, '*/']]
      strings: ['"']          # inside a string, a marker is text
      multiline: ['"']        # the string delimiters that may span lines
```

Always declare `strings:`. Without it, a marker inside a string — a glob `"**/*.pem"` holds
`/*` — opens a comment that is not one, and the code after it is hidden from every gate: a
parameter a rule uses reads as absent. `anchors doctor` warns of such an entry
(`comments-without-strings`). Add `'` only where a quote opens a string, not a lifetime
(`&'a str`) or a character. `anchors init` and `anchors doctor` offer the entries of the
known families.

---

## `dialect.tests` — how your tests are written

The gates that read a test's title (`feature-test-match`, `test-traceable`,
`scenario-coverage`, `flag-covered`) need to know how a test opens in your test library.
That is your project's knowledge, not Anchors', so you declare it — with a fixed pattern or
with a script, whichever fits:

```yaml
dialect:
  tests:
    pattern: '\b(?:it|test)(?:\.only|\.skip)?\s*\('   # the call that opens a test
    # or
    script: "node scripts/anchors-tests.mjs"            # a lister you provide
```

- **`pattern`** — the call that opens a test, up to its parenthesis. The title is the string
  literal right after it. A test written over a table of cases (`it.each([['ABCDX-B01', …]])('%s …')`)
  names its cases' codes in the table: when the pattern matches the table too, a code in what
  it matched counts as named by the test, as one in its title does.
- **`script`** — a command Anchors runs at the project root, once per scan. It can ask your
  test library itself (`jest --listTests`, `pytest --collect-only`, `go/ast`), so when the
  library changes, the answer changes with it. It prints one JSON object:

  ```json
  {"version": 1, "tests": [{"file": "src/a.test.ts", "line": 12, "title": "ABCDX-B01: …"}]}
  ```

  `file` relative to the root, `line` from 1, `title` as written. Optional: `end`, the test's
  last line, and `name`, the name the test runner reports the test under. With `name`,
  `anchors ingest` binds a JUnit case of that name to the test and reads the codes from its
  title, for a runner whose names cannot carry a code (a Rust function). Anything else —
  another field, another version, a script that fails — is reported by the gates, naming the
  problem.

- **`case_template`** — the frame of one new test case in your library, which
  [`anchors rule add`](/docs/cli/commands/rule/) writes at the end of the unit's test file.
  `{{code}}` is the new rule's code, `{{title}}` its text, and `{{ident}}` the code with its dash
  dropped, for a language that wants the name as an identifier:

  ```yaml
  dialect:
    tests:
      pattern: '\bit\('
      case_template: |
        it("{{code}}: {{title}}", () => {
          // TODO
        });
  ```

  Without it, `rule add` writes the spec row and the scenario and says the test case is left to
  write. `anchors doctor` notes a dialect with `tests:` and no `case_template`
  (`case-template-missing`).

Declare `pattern` or `script`, never both. With neither, the gates fall back to finding the code anywhere in
the test file. Anchors knows no language: every pattern a gate reads is one the project
declares, and a gate missing one names the field (`anchors doctor`, `premissa-ausente`).

---

## `dialects` — a project in several languages

A repository can hold apps in one language and services in another, so the gates keep
confronting the spec, the contract and the code across them. Declare each language's lexicon
once, by name, under `dialects:`, and have each layer name the one its files are written in:

```yaml
dialect:
  gherkin_language: en        # what is about no language stays here
dialects:
  ts:
    exported_func: '...'
    tests: { pattern: '...' }
  go:
    exported_func: '...'
    tests: { pattern: '...' }
layers:
  screen:  { pattern: "apps/**/*.tsx",          kind: code, dialect: ts }
  handler: { pattern: "services/**/handler.go", kind: code, dialect: go }
  go-test: { pattern: "services/**/*_test.go",  kind: test, dialect: go }
```

- **A file is read with its layer's dialect alone.** A file already belongs to one layer
  (`priority` settles two matching patterns), and that layer says what it is written in.
- **Beside `dialects:`, `dialect:` holds only `gherkin_language`, `set_promise` and
  `set_slice`**: every feature is written in one language, and a name promises the whole set
  in the same words in any file.
- **With several dialects, every `code` and `test` layer names one**, or the configuration
  does not load: a default would read Go with the TS lexicon and pass it green. Spec, feature
  and doc layers name none.
- A project of one language keeps its one `dialect:` block, with nothing to change.
- `anchors init` proposes one dialect per language it finds, with how its files comment —
  the only thing of a language Anchors knows, to find its own header. The rest of each
  lexicon is the project's to declare.

---

## `changelog` — how `anchors changelog --write` writes

```yaml
changelog:
  mode: incremental          # or per_version
  path: CHANGELOG.md         # the file; per_version: the directory (default changelog/)
  template: doct/changelog.md.tmpl   # optional: your own template for one release
```

- **`incremental`** (the default) — one file; the releases it does not hold yet go on its top,
  below a leading `# ` title, each after a `<!-- anchors:changelog vX -->` marker. What is
  under a marker is yours to edit: it is never rewritten. The unreleased block is the one
  exception — it is replaced on each write, since it grows until the next tag.
- **`per_version`** — one file per release, `<path>/<version>.md`; a release's file that
  exists is kept, and `unreleased.md` is rewritten.
- **`template`** — a Go `text/template` rendering one release, like the docs templates. It
  receives `.Version`, `.Date` and the lists `.Breaking`, `.Features`, `.Bugs`, `.Fixes`, each
  entry with `.Type`, `.Scope`, `.Subject`, `.Hash` and `.Bug`; `{{t "changelog.features"}}`
  and the other `changelog.*` keys translate the headings to `lang`.

This is the technical changelog; see `anchors guide changelog` for the product one.

---

## `push_review` — the evidence each push carries

```yaml
push_review:
  required: true          # each pushed commit is covered by a review whose verdict is ok
  file: REVIEWS.md        # where the reviews are written (the default)
  # dir: reviews/         # or one file per review in this folder, in place of file:
  retention: 30d          # writing a review drops those older; empty keeps them all
  require_judgment: true  # each judgment gate the pushed commits reach has a verdict
  require_gates: true     # the blocking gates pass over what the push sends, no waiver
```

Off unless declared. The pre-push hook runs `anchors push-review verify` with the refs the push
sends (`anchors install-hooks --force` brings the hook up to date):

- **`required`** — whoever pushes reviews the commits it sends (`anchors guide review` is the
  ruler) and records the verdict: `anchors push-review --ok "<what was validated, and how>" --by
  <who>`, or `--fail "<what failed>"`, with `--note` for each observation. The review goes to the
  top of `file` and is committed alone. With `dir:` in place of `file:`, each review is a file of
  its own in that folder, so pull requests reviewed in parallel never conflict over the reviews. A commit no review covers stops the push, and so does one
  whose newest review failed. A review covers a commit by its hash, or by its patch id after a
  rebase; a commit that changes only the reviews' file and the map owes no review.
- **`require_judgment`** — each judgment gate the pushed commits reach has a verdict
  (`anchors judge`) in the map the push sends; an ok review is not recorded over one still
  awaiting. It works with or without `required`.
- **`require_gates`** — the blocking gates a commit or a push charges run over what the pushed
  commits reach, each file read as the pushed tip holds it, and no waiver a commit message
  declared (`[skip-<gate>@<CODE>: why]`) counts: it frees the commit in the middle of the work,
  and is settled before the push. A failure refuses the push naming the gate, the target and the
  commit that waived it. A waiver meant to reach the remote goes in the artifact (`@no-*`).
- **`retention`** — days a review stays in the file; older ones are dropped when one is written.

---

## Advanced blocks

You probably won't need these early on.

| block | for |
| --- | --- |
| `comments` | comment markers per language, when the project uses a dialect Anchors doesn't know |
| `rule_types` | the identity-code letter vocabulary (`B` for rule, `I` for invariant…) |
| `code_lengths` | how many letters an identity code has (default: 5) |
| `codes` | `unique_stem: true` — a code whose stem another unit's codes share is a divergence of `code-conforms`, and `anchors code fix` rewrites it (default: off) |
| `managed` | files another tool keeps (`- files: [pnpm-lock.yaml]`, `by: pnpm`, `ask: "pnpm why <package>"`): the plugin points a Read of one to `ask`, `edit`/`write` refuse it, `anchors doctor` names undeclared lockfiles (`managed-undeclared`) |
| `files` | `max_write: 1048576` — the bytes one `write` or `edit` call may write (default: 1 MB) |
| `obligations` | regulatory duties (GDPR, retention) and which nodes are subject to them |
| `contracts` | external contracts whose status must be declared |
| `regimes` | what each layer regime is expected to be |
| `tools` | external tools `anchors verify` runs per phase |
