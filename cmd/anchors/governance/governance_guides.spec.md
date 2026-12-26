<!-- @anchors
  code: GVGDG
  updated_at: 2026-12-26
  layer: comando
-->
# GovernanceGuides — the guides an agent reads to operate Anchors, and the contracts other code relies on

> **Code**: `GVGDG`

## Overview

Anchors does not call an AI; the AI, in its own client, calls Anchors as a tool. `anchors guide` is how it learns to: with no subcommand it prints the operating playbook (the development flow, the commands, what to report), and each subcommand prints the ruler for one artifact or one phase — plan, spec, code, feature, test, guide, header, product doctrine, feature flag, flow, the discover phase of a new project, reviewing a PR and working a card. The texts are embedded in the binary on purpose: a guide that travels with the version is read as it is today, while an instruction copied into a card freezes on the day the card was born.

This spec governs the set as a whole: `register.go` (the four commands this package adds to the root), `guide.go` (the playbook and the command tree), and the files that each hold one guide's text. Most of those texts are prose with no rule of their own. A few are not: they carry facts that other code or the pipeline depends on, and a text that drifts from them sends every reader the wrong way with no error anywhere. Those facts are stated here as rules:

- every `anchors <command>` a guide tells the reader to run must exist;
- the review guide teaches the exact verdict line the pull-request pipeline parses, and who counts;
- the work guide uses the real label names the workflows create;
- the review guide's conformance points are continuous and each one is anchored in the prose above it;
- the work and review guides state the board facts an agent must not break: the claim comes first, the CI verdict is waited for, and nobody moves or closes a card by hand.

The review and work guides are also the two that tell an agent what to do with what it does not know, so they append the autonomy section (`AutonomyGuide`), read from the role declared in the project the reader points at.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the subcommand | none, or one of the thirteen guide names | a name that is not a guide | the command tree refuses it as an unknown command |
| the root of `guide review` and `guide work` | any directory; by default the project found from the current directory | — | the autonomy section: a directory with no declaration reads as no role |

## Effects

| Effect | Description |
| --- | --- |
| `GVGDG-B01` | `anchors guide` with no subcommand prints the operating playbook. |
| `GVGDG-B02` | `anchors guide` has its subcommands — changelog, code, codes, evidence, feature, flag, flow, gates, guidance, guide, header, journey, measure, merge, monitor, navigation, plugin, plan, product, project, query, report-bug, review, spec, test, units, waivers, work, workflow — each with a short description, each printing its own guide. |
| `GVGDG-B51` | The operation guides answer what agents rediscovered on every branch: `waivers` — the marker's form, that the reason is mandatory, where it counts (the commit-msg hook, the branch's commits under `--base` and the push, the CI with `--branch-waivers`, one run with `--skip-rule`) and `commit-msg -m` to check it first; `evidence` — touch, stamp, map build, then the tests and their ingestion, and what stales a proof; `codes` — `code`, `code --check`, `code list`, `recode`, `code-conforms`, `@code-chosen`; `merge` — `brief` and `ready` before merging, the merge drivers and, where a forge does not run them, how to resolve the map and the progress; `units` — `derived.files` ties a file of another language to its spec, `@no-code` waives code, feature and test together; `plugin` — what the Claude Code plugin's hooks and skills do, that they call `anchors agent-guard`, and `install-hooks --plugin` to recommend it to a project. |
| `GVGDG-B03` | `guide review` and `guide work` print their guide followed by the autonomy section of the root given by `--root`; a root that is not a project still prints, with the section for no role declared. |
| `GVGDG-B04` | Registering this package adds exactly `guide`, `audit`, `governs` and `compliance` to the root. |
| `GVGDG-B05` | The review guide teaches that only the reviewer the claim assigned counts, only with a line posted after the assignment, that the last line wins, and that a line inside a code block is an example, not a verdict. |
| `GVGDG-B06` | The review guide says the reviewer does not move the card: the checks move it to `ready-to-review` and the merge to `ready-to-test`, and a wrong state costs more than a late one. |
| `GVGDG-B07` | The review guide carries a conformance points section, under a heading the `guide-checklist` gate recognises, with points `REV-CK1` to `REV-CK19` and no gap, each anchored in the prose above the list, and says the list is not a substitute for the checks. |
| `GVGDG-B08` | The work guide teaches the claim (`anchors next`, with `ANCHORS_SESSION` declared) before the board order, and why: a card that never enters the review column leaves the next agent finding it empty. |
| `GVGDG-B09` | The work guide says pushing is not a stopping point: the agent waits for the CI with `--watch`, and the only exits are green or an escalation. |
| `GVGDG-B10` | The work guide says the agent does not close the card — the merge does — and what closing early breaks. |
| `GVGDG-B11` | The work guide sends a finding that is not the card's own through `anchors escalate` tied to the card, and has the open decision queue read before a new `--for-user` escalation is taught. |
| `GVGDG-B12` | The project guide covers the discover phase — `PROJECT.md`, `INSIGHTS.md`, the five technical stages, one question at a time — and the playbook points to it before the plan phase. |
| `GVGDG-B13` | The test guide names the proving instrument for each shape of input space and teaches the stamp refresh for a doubled function. |
| `GVGDG-B14` | `anchors guide --help` lists every subcommand once, with what it teaches, and lists nothing that is not a subcommand. |
| `GVGDG-B16` | The changelog guide says `anchors changelog` builds a technical changelog, not the product's, and recommends a product changelog an agent synthesizes from it: breaking changes, visible features and bugs fixed go in, fixes without `Bug:` stay out, and chores only when they matter to the product. |
| `GVGDG-B17` | The spec guide asks for the spec in four passes — every section, with its questions (every input, every effect and its limit, every failure, every state shared with another unit); the variations of each rule; the generalization of cases into an invariant; a review that each rule states the intent and not the mechanism —, and says a defect is a rule not written, to be written with its invariant before the fix. |
| `GVGDG-B22` | The spec guide asks every unit that reads environment variables to declare them — type, required, default, values, deprecated — as the contract `env-declared` confronts with the code and the variables page is compiled from. |
| `GVGDG-B23` | The spec guide asks a unit that loads data for four states at least — loading, empty, load error and loaded —, the load error its own and never written as "no data" or "not found", its failure a rule naming the source it answers (`failure-declared`), each fallible call reading its error beside it (`failure-handled`), and points at the screen preset that writes them. |
| `GVGDG-B24` | The header guide names the flags beside the code — the dependency flag on each import line and its waiver, the kinded dependency on a call that is no import (`@dep` with a kind the project declares), the used-by flag above each imported symbol (naming its symbol above an export list), the navigation flag on each call and its waiver —, the gates that confront each, and that the fixer writes what the code proves; the navigation guide, a subcommand of its own, shows a screen spec's In and Out tables, the flag on every navigation call, a back navigation included, the four navigation gates, the entry routes, and the page and command that show the map. Their examples are written so this repository does not read them as its own flags. In a language that names modules with no import line, the header guide says the flags are the file's, one per module on lines of their own below the header. |
| `GVGDG-B25` | The spec guide says a spec names no file, method or file code — the files a unit imports are declared where the import is, in the code and the tests —, that a rule another unit shares lives in the product doctrine and is realized, not cited, and that the rule uses cite fields and the spec's own codes. |
| `GVGDG-B26` | The header guide names the freeze marks — `frozen:` in a header, `@frozen:` on a rule's or a heading's line —, says they are written by `anchors freeze`, listed by `freeze show` and removed by `thaw`, and that a frozen part is not changed without an order from a person; the product guide says the doctrine records each freeze as an entry of the letter F with its reason, under a section of its own, and that a freeze entry is not a rule to realize. |
| `GVGDG-B27` | The review guide asks a rejection to register each item it asks to change as a finding of its own under the card (`anchors escalate … --card`), before the verdict line, because the text of a review is no state the next reviewer follows; and an approval to close the findings the PR answered. |
| `GVGDG-B28` | `anchors guide guidance` says what each guidance file is for — `CONTRIBUTING.md` holds the agreement, `AGENTS.md` and `CLAUDE.md` send the agent to it and `CLAUDE.md` imports `AGENTS.md`, `README.md` points to it —, the five things the agreement says (the order of the work, the declared layers, `next` and `work`, what bars a commit and never `--no-verify`, watching long work with the monitor), what contradicts it, and the two gates; `anchors guide --help` lists it. |
| `GVGDG-B29` | The plan guide says that work the plan does not list, found on the way, is recorded in the progress before it is done, marked unplanned, and the plan is not rewritten for it. |
| `GVGDG-B30` | `anchors guide gates` lists the gates the project declares, each with what it measures and whether it bars or informs, and with `--all` the catalog's others; `anchors guide gates <gate>` explains one — what it measures, whether it bars here or is not declared, what measures it, what it confronts, its question when it is a judgment, the ways out of a failure with the waiver in the gate's name, and its page on the site; a name in neither the project nor the catalog is refused, pointing to `--all`. (`newGuideGatesCmd`) |
| `GVGDG-B31` | The spec guide says a layer may declare the sections its code calls for (`requires_sections`), that `section-required` fails a spec missing one its code triggers, and that a unit with none of it writes the section saying so. |
| `GVGDG-B32` | The review guide says that with `push_review` whoever pushes reviews what the push sends: runs the judgment gates the commits reach and commits the map, reviews with the guide's ruler, and records the verdict with `anchors push-review --ok` or `--fail`, saying what was validated and how; a failed review stops the push until an ok one; and with `require_gates`, a commit-message waiver is settled before the push, a waiver meant for the remote going in the artifact. |
| `GVGDG-B33` | `anchors guide gates <gate>` says an implicit gate runs without being declared, whether it bars or informs, and how a declaration turns that around and `enabled: false` switches it off — and the list of gates says that the implicit gates run undeclared and that `enabled: false` switches any gate off; a gate the project declares `enabled: false` is said to be switched off. (`explainGate`) |
| `GVGDG-B34` | `anchors guide spec` teaches how codes are written — the unit's code the generator's, `@code-chosen: <why>` for one chosen by hand, a rule `CODE-<letter><number>` with two digits up to 99 and three from 100, a scenario's `#NN`, a revision's `R0001`, rules defined only under the unit's own code, and `anchors code fix` — and what each side of an interaction says: each failure of an import answered (`@answers: <UNIT>-E03`, or `@answers: <UNIT>-*: <why>` for a generic handling), combinations decided by `@variants` or a journey, shared data under a product rule, a cache's `present, gone`, a surviving mutant that no rule decided going back to a rule. |
| `GVGDG-B35` | `anchors guide header` teaches that a file's code is the generator's, that `@code-chosen: <why>` keeps one chosen by hand, and that `anchors code fix` lists and renames the others. |
| `GVGDG-B36` | `anchors guide test` teaches the three answers a surviving mutant takes — a test citing the rule of its line, `@equivalent: <why>`, `@spec-gap: <issue>` after `anchors escalate` — and the audit of the past: the map's history of survivors, the tests of each drop, whether a rule changed with them, and the judgment recorded by `anchors review` or escalated. |
| `GVGDG-B37` | `anchors guide journey` teaches where a journey lives (a section of the product doctrine), how its entries, dimensions — `@critical` among them — and rows `<CODE>-J<NN>` are written, what an impossible row decides, what `journey-decided` and `journey-proven` ask, and `anchors journey plan`; `anchors guide product` and `anchors guide spec` point at it. |
| `GVGDG-B38` | `anchors guide header` teaches `caches:` beside `writes:` and `reads:`, and `anchors guide product` teaches the shared-data rule — the data named on the rule's line with `@data:`, each writing unit realizing it —, each naming the gate that asks it. |
| `GVGDG-B39` | `anchors guide measure` teaches the `@measure:` annotation — report, field or pattern, comparison —, a limit's headroom `warn_at=` and `fail_at=` with a budget measured on the artifact as deployed, the triggers and `@param:`, each with the gate that asks it. |
| `GVGDG-B40` | `anchors guide spec` teaches how a failure that happened is concluded on its line — `@cause: <what> → <CODE>-B07` naming the rule that now decides the case, with the gate that asks it, `@resilient: <why>`, `@observing: <what was ruled out>`. |
| `GVGDG-B41` | `anchors guide work` teaches what to do when a push or a pull request is refused for propagation: bring the source into the destination first, never `--no-verify`, and `anchors branch propagation` to see what is missing. |
| `GVGDG-B42` | `anchors guide gates` teaches how a costly gate runs only where and when it is needed — `when`, `cost`, `skip_on`, `scope`, and `cache` with `inputs`, `inputs_only`, `per_file`, `failures` and `ci` —, that a tool depending on something outside the project declares no cache, that a tool which measured nothing exits 77, `--no-cache`, `--timing`, `--fail-fast` with `verify.fail_fast`, and that the commit-msg replays the pre-commit's verdict; `anchors guide gates <gate>` says the phases that charge a gate, what keeps its verdict when it declares a cache, and points a costly tool with no cache to it. (`listGates`, `explainGate`) |
| `GVGDG-B43` | The plan guide says how a plan answers each concern the project declares in `concerns:` — `@concern <name>: <answer>`, the carrier or "does not apply" with the reason —, that `plan-concerns` asks every open plan, and that a closed plan is revised by a new plan, which `anchors drift concerns` lists. |
| `GVGDG-B44` | The spec guide says that any unit with a budget writes it in `Limits` — value, what happens past it and why —, and that a unit carrying a threat's control or a classified datum cites the record's code, naming `threat-controlled`, `data-class-honoured` and the plan's `@concern` lines. |
| `GVGDG-B45` | The guide guide says that a judgment records its ruler — the guide, the question and the Anchors guides it names — that changing the guide asks every target it judged again, saying the ruler changed, a batch of `judgment_batch` at a time, and that `anchors drift <guide>` lists them. |
| `GVGDG-B46` | The Anchors guides are handed to the gates by the name `anchors guide <name>` prints them under, so a judgment whose question names one records it in its ruler. (`EmbeddedGuides`) |
| `GVGDG-B47` | The plan guide says how a plan writes its dates and release — `@start:`, `@target:`, `@release:`, before the first phase or under a phase —, the precisions a date may have, that the first target is the baseline and `anchors roadmap` shows the slip, and that `roadmap:` declares releases, milestones and the calendar. |
| `GVGDG-B48` | `anchors guide workflow` says where the flows live and how to start from Anchors' own, why each column and move has an id and a name, every column role, a move's who, requires — a check, a gate with its level and scope, a branch — and then, several flows and their branches, and what refuses the file. |
| `GVGDG-B49` | `anchors guide workflow` says where the board's state lives and that it is read before moving a card, `anchors move` and its exit, how the queue's claim and close follow the flow, that a card waiting for a person stays in its column, marked, `anchors escalate` with `--option` and `anchors answer`, and where `workflow.events` records the events — files, a hook, the trail —, and how github mode follows the flow: a card's column is its label, `anchors move` changes the labels, `anchors doctor --fix` creates them and the guard undoes a move the flow has no transition for. |
| `GVGDG-B50` | The gates guide says that a gate kept for `when: [ci]` leaves developers' machines, that `anchors check --publish` posts each gate as a commit status of its own and `anchors check --last --ci` reads them back, and that `publish:` says where. |
| `GVGDG-B21` | The spec guide ties every validation of a visual unit to a State Flow transition (or `@no-state: <reason>`) and every error to the message it shows (or `@no-message: <reason>`), and the test and feature guides ask a visual-regression capture of every message as of every state. |
| `GVGDG-B20` | The test guide strongly recommends a contract test for every API unit, validating the API against the OpenAPI compiled from the specs with the language's own tool, named by `{CODE}-CT`, loading the document instead of copying it, and asserting each error response's status, code and message. |
| `GVGDG-B19` | The test guide strongly recommends a visual-regression test for every state a visual unit's spec registers, tied both ways — a VR scenario per state, a VR test naming `{CODE}-VR-<state>` and a baseline image per scenario, every scenario of a state and every test of a scenario, a state with no visual value exempted by `@no-vr: <reason>` on its line —, the spec guide points every state of a visual unit to it, and the feature guide asks for one VR scenario per state. |
| `GVGDG-B18` | The report-bug guide tells a bug in Anchors from a problem of the project, asks for a made-up minimal case in Anchors' terms because the repository is public, a `--dry-run` before sending, and while the fix does not come: no hand edits to Anchors' files, a waiver that names the issue, and the user told. The playbook points to it and to `anchors report-bug`. |
| `GVGDG-B15` | The work guide, in every mode, tells a fix from a bug — a bug is a defect that shipped —, asks for each fix as its own `fix` commit with a `Bug:` footer only on a bug, and for the failing test first; the code and review guides point to it. |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `GVGDG-I01` | Every `anchors <command>` that the playbook or any guide cites is a command of the real command tree. | builds the whole tree from every package's registration and confronts each command every guide prints |
| `GVGDG-I02` | The work guide names the labels by the names the workflows create — `anchors:under-` and `anchors:needs-user` — and never the old `anchors:sob-`. | confronts the printed work guide with the label constants the workflows are seeded from |
| `GVGDG-I03` | Each verdict line the review guide teaches, with a name in place of `<you>`, is read by the pull-request pipeline as that verdict by that name. | extracts the verdict expression from the seeded `anchors-pr-checks.yml` and applies it to the lines the guide prints |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `GVGDG-X01` | Only `guide review`, `guide work` and `guide gates` depend on the project: they alone take `--root`, and every other guide prints its text alone. | The other rulers are the framework's and read the same everywhere; only the autonomy section, and which gates the project declares and whether they bar, depend on the project. |

## Errors

none — every guide prints an embedded text and has no failure to handle; a `--root` that is not a project is not a failure either, and `GVGDG-B03` states what it prints.

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
