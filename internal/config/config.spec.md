<!-- @anchors
  code: CNFGO
  updated_at: 2026-12-26
  layer: config
-->
# Config — loads the project's anchors.yaml, refuses what it cannot honour, and answers every setting with its default

> **Code**: `CNFGO`

## Overview

Every command of Anchors starts by reading the project's `anchors.yaml`. This unit is that reading: it turns
the file into the project's configuration, and it is the one place that sees the whole file at once, so it is
where a wrong declaration has to be caught.

The governing decision is that a declaration the tool cannot honour is a load error, never silence. An
unknown key, a gate enum with a typo, a workflow mode nobody knows, a pattern that does not compile or a
language that is not translated would each load as "nothing declared" and turn a protection off without a
word. Refusing at load names the field and the line before any gate answers for it. When the refusal is an
unknown key, the message also names the hypotheses the reader cannot see alone: the key may be misspelled,
the binary may be older than the file, or the file may be in an older format whose key was renamed, in which
case the fix is to migrate, not to update the binary.

The second decision is that silence keeps the behaviour a project already had. A gate the framework ships
(a canonical gate) may be declared by name only, and its omitted fields are filled from the framework's
declaration while every field the project wrote wins. An undeclared severity never blocks, an undeclared
phase list runs everywhere, an absent `enabled` never freezes, and the workflow, branch and approval
settings each have one default kept in one place.

The unit also answers the project's own vocabulary (section titles, placeholder words, rule letters, scenario
tags, identity code lengths), selects the test suites a command asked for, and resolves the derived-file
patterns a spec governs.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the configuration file | a YAML file whose every key is a field the tool knows | unknown keys, invalid YAML, a file that cannot be read | this unit: the load fails naming the cause |
| gate declarations | gates with distinct IDs (the name stands in when there is no ID) and scope, full-scan scope, cost, phase and skipped-perspective values from their closed lists | a repeated ID, an enum value outside its list | this unit: the load fails naming the gate and the value |
| the workflow block | an absent block, `local`, `manual`, or `github` with an `owner/name` repository and at least one label | GitHub fields in local or manual mode, an unknown mode | this unit: the load fails naming what is missing or extra |
| declared patterns | dialect and derived regular expressions that compile | a pattern that does not compile | this unit: the load fails naming the field |
| the language | a supported language, or none | a language the catalog does not translate | this unit: the load fails listing the supported ones |
| identity code lengths | lengths from 2 to 8, or none (the default, 5) | lengths outside that range | this unit: the load fails naming the length |
| suite filters | any names, in any case and spacing | nothing is outside: an unknown name is reported, not refused | this unit: it labels each missing name by its axis |

## Effects

### Loading the file

| Effect | Description |
| --- | --- |
| `CNFGO-B01` | A key the configuration does not know, at the top level or inside a list item, is a load error that names the key. |
| `CNFGO-B02` | The error for an unknown key adds two hypotheses: the key is misspelled, or the binary is older than the file, with the command that updates it and the `min_version` floor that makes the next older binary ask for the update. |
| `CNFGO-B03` | When the file's format is older than the current one (a file with no `version:` is format 1) and the migration registry says the key was renamed, the error advises running the migration and does not advise updating the binary. |
| `CNFGO-B04` | The migration advice needs both conditions: a file already in the current format, a key the registry does not know as renamed, or no registry at all gets the general hint. The top-level `version:` is read with or without a trailing comment. |
| `CNFGO-B05` | An error that is not about an unknown key (a YAML syntax error) carries no version hint. |
| `CNFGO-B06` | Every gate has a distinct ID, the name standing in when no ID is declared; two gates with the same ID fail the load naming both. |
| `CNFGO-B07` | A gate's `scope`, `scope_full` (`batch` or `project`), `cost`, each `when` phase and each `skip_on` perspective (`change`, `all`) must come from their closed lists; a value outside fails the load naming the gate, the value and the valid ones. |
| `CNFGO-B08` | With no workflow block, or mode `local` or `manual`, the workflow is local; a `repo` or `labels` declared in those modes fails the load (`ManualMode`). |
| `CNFGO-B09` | Mode `github` fails the load without a `repo`, with a `repo` not in `owner/name` form, or without at least one label (`GitHubMode`). |
| `CNFGO-B10` | An unknown workflow mode fails the load, saying there is no fallback between modes. |
| `CNFGO-B11` | A declared dialect or derived pattern that does not compile fails the load naming the field (list patterns name their index), and a valid pattern loads. |
| `CNFGO-B12` | The declared language becomes the language of every message from the load on; an unsupported language fails the load listing the supported ones. |
| `CNFGO-B13` | A code length outside 2 to 8 fails the load; valid lengths become the lengths the engine recognizes and are handed to the code generator's hook when one is registered (`SetCodeLengths`, `SetSlotsHook`). |
| `CNFGO-B42` | A file that declares no code lengths sets the default length, 5, in the engine and the generator's hook, whatever lengths an earlier load in the same process set. |
| `CNFGO-B43` | The language is set before any other check of the load, so every refusal of the load comes out in the language the file declares; the header `Save` writes on top of the file is in the language of the configuration being saved, English when it declares none (`Save`). |
| `CNFGO-B44` | A test level declared on a gate (`levels`) accepts every code when it declares nothing, only the codes matching one of `allow` when it declares it, and never a code matching one of `exclude`; a filter pattern that does not compile fails the load naming the gate, the level, the list and the index (`TestLevel.Accepts`). |
| `CNFGO-B45` | `dialect.tests` that declares both a pattern and a script fails the load, and a tests pattern or assertion that does not compile fails it naming `dialect.tests.pattern` or `dialect.tests.assertion`; a `dialect.definition` that does not compile fails it naming `dialect.definition`. |
| `CNFGO-B46` | A layer's `support` list is a list of globs among its files; a glob that is not valid fails the load naming the layer and the index. |
| `CNFGO-B47` | A gate's `timeout_ceiling` is a share between 0 and 1, 0.2 when not declared; a value outside that range fails the load. |
| `CNFGO-B48` | A gate's `no_signal` maps globs of targets to the reason they have nothing to measure; an invalid glob or an empty reason fails the load, and a target matching two globs always gets the reason of the first in sorted order. |
| `CNFGO-B49` | A suite's `paths` are globs of the files it runs: with none it runs any file, otherwise only a file one of them matches; a glob that is not valid fails the load naming the section, the suite and the index. |
| `CNFGO-B51` | A gate's `letters` lists rule letters, one letter A to Z each, any case; anything else fails the load naming the gate and the index. |
| `CNFGO-B52` | A gate's `invocations` must each compile and carry a capture group — the first one names the unit the call reaches; one that does not compile, or has no group, fails the load naming the gate and the index. |
| `CNFGO-B53` | A gate's `min_percent` must be between 0 and 100; outside it fails the load naming the gate, and inside it loads. |
| `CNFGO-B54` | The file's declared format is read from a `version:` line ending in `\r\n` as from one ending in `\n`, trailing comment included. |
| `CNFGO-B55` | Each verdict level of a gate — `fail`, `divergence`, `pending`, and `awaiting` apart (`CNFGO-B80`) — takes a state under `severity`: `block`, `inform` or `ignore`; unset, a blocking gate blocks its failures and informs its divergences and pending items, and an informative gate informs all three. A level stronger than a more serious one (pending ≤ divergence ≤ fail) or an unknown state fails the load naming the gate. (`ActionFor`) |
| `CNFGO-B56` | A project-wide `severity` is the default of every blocking gate: each level a gate entry does not declare takes the project's state, and a level the entry declares keeps its own; informative gates are not touched. The project default is refused if it names an unknown state or breaks the order, and a gate whose merged levels break the order fails the load naming it. (`applyProjectSeverity`) |
| `CNFGO-B57` | A gate's `min_coverage` and each `coverage_floors` floor is a percentage from 0 to 100, and every floor carries a `why`; anything else is refused at load, naming the gate and the field. |
| `CNFGO-B58` | `Declares` says whether the configuration holds a non-empty value at a dotted path of anchors.yaml (`derived.mock_detect`); a gate entry with no `presupposes` takes the canonical one, with the question it presupposes for. |
| `CNFGO-B59` | A gate may declare `review:` apart from how it measures; its review question (`ReviewAsk`) is the review's own `ask`, else the gate's `ask`, else what it `measures`, and a gate with no `review:` has none; an entry with no `review:` takes the canonical one. What a gate measures, in a sentence (`Describe`), is its `measures`, or for a judgment gate the first sentence of its question. |
| `CNFGO-B61` | `Premises` splits what a gate presupposes that the project does not declare into `missing` (a field to declare) and `waived` (a field the project's `dialect.opt_out` names); a catalog gate with a waived premise is never applicable undeclared. |
| `CNFGO-B62` | `data_states.required` (`DataStates`) makes the data states a spec defines requirements of its unit; undeclared, or with no config, it is off (`DataStatesRequired`). |
| `CNFGO-B63` | A layer may be marked `fallible: true` (`Fallible`): its files reach what can fail, and a unit depending on one consumes a fallible source. |
| `CNFGO-B64` | `navigation.entry` (`Navigation`) declares the routes the app opens on — the roots from which every screen is reachable. |
| `CNFGO-B65` | A gate confronts the repeats of what it declares unless the project wrote `duplicates: false` on it (`DuplicatesOn`). |
| `CNFGO-B66` | `dependency_kinds:` declares the kinds of what the code reaches that is no import — `db`, `api`, `queue` —, read as a list. (`DependencyKinds`) |
| `CNFGO-B67` | `evidence.no_side_effect` names, as the project writes them, what changes nothing a test observes: its `flags` — `@navigates` and `@dep[type]` when not given — and its spec `sections`; a list given replaces its default. (`NoSideEffectFlags`, `NoSideEffectSections`) |
| `CNFGO-B68` | Every loaded configuration has the canonical `guidance` layer — `{README,CONTRIBUTING,AGENTS,CLAUDE}.md`, kind `doc`, regime `declarativo`, tag `guidance`, headless, with a priority above any declared pattern —, unless the project declares a layer of that name, which replaces it, or `guidance: false`; it is never written back by a save, it is not counted among the declared layers, and a catalog gate relates to it only when the gate carries its tag. (`CanonicalGuidance`, `IsCanonicalLayer`, `DeclaredLayers`, `LayerHeadless`) |
| `CNFGO-B69` | A loaded configuration has the revision of its file (`Rev`), the same on every platform's line endings; a gate may declare `stale_on_config` — its judgment is about the configuration too —, and a project declaring a canonical gate keeps that from the catalog. (`Rev`) |
| `CNFGO-B101` | `progress.require` names, per `anchors progress` command, what a change must carry. `add_task` takes `weight` (a real weight, not `--estimate`) and `group` (`--group`). `done` takes `spent` (`--spent`). `add_demand` takes `plan_dates` (a plan whose header declares `@start:` and `@target:`). A fact a command cannot carry refuses the file, naming the ones it can. Without the block, nothing is required. (`ProgressRequire`, `Requires`, `validateProgressRequire`) |
| `CNFGO-B70` | `progress.unit` names what a task's weight measures; with none declared the unit is empty, and the progress file counts in `points`. (`ProgressUnit`, `ProgressConfig`) |
| `CNFGO-B71` | A suite's `retry_on_load` reads its threshold as a multiple of the CPUs — `2x` when absent —, refusing a value that is not one, and its retries as `max` — 1 when absent. (`RetryOnLoad`, `Factor`, `Retries`) |
| `CNFGO-B72` | A file's unit name is its basename without the longest suffix a layer adds to a unit's name — the part after `{{name}}` in a `derived.files` template, `{{ext}}` standing for any extension, or Anchors' `.spec.md` and `.feature` —, else without its last extension; the core knows no language's way to name a test. (`UnitName`) |
| `CNFGO-B73` | The code extensions are those the code layers' patterns end with — `*.go`, `*.{ts,tsx}` —, layer by layer in name order, each once. (`CodeExtensions`) |
| `CNFGO-B74` | The example runners — jest, vitest, go test, pytest, maestro, playwright, stryker, gremlins — each say how their command line and output read, with a kind and a quiet time, and none is applied by itself; a unit's piece paths are the `derived.files` patterns of the piece, the overrides of its layer first, rendered for it — its folder, unit name, module and extension, a spec taking its layer's —, and a layer's extensions are those its pattern ends with. (`ExampleRunners`, `PiecePaths`, `LayerExtensions`) |
| `CNFGO-B75` | A layer's `requires_sections` names, per entry, a `section` and exactly one trigger in `when` — `exposes: test_handles`, `depends_on_layer` (layers of the project), `flag` (starting with `@`) or `code_matches` (a pattern that compiles) —, and `kinds` (`value`, `type`) only beside `depends_on_layer`; anything else refuses the config, naming the entry. (`SectionRequirement`, `SectionTrigger`) |
| `CNFGO-B76` | `frozen_paths` lists freezes by folder — each a freeze (its code, or the reason itself) and the globs it covers —; `FrozenPathOf` is the freeze of the first entry whose glob matches a file, in the order declared, or empty. (`FrozenPath`, `FrozenPathOf`) |
| `CNFGO-B77` | A gate may declare `legacy` — a `before` date and a `severity` for the targets last changed before it, each level falling back to the gate's own, and an `until` date from which the legacy ends — and `cache` — the `inputs` its tool reads besides its targets, whether a failure (`failures`) and a CI (`ci`) keep its verdict, whether a project-scope run is keyed on the inputs alone (`inputs_only`), and whether a batch run keeps its pass per file (`per_file`). (`LegacySeverity`, `LegacyActionFor`, `ToolCache`) |
| `CNFGO-B78` | `required_states` maps a spec layer to the names of the states every spec of it registers; the names are the project's. (`RequiredStates`) |
| `CNFGO-B79` | A suite's `exclude` globs leave out files its `paths` cover — or, with no `paths`, files it would run otherwise; a glob that is not valid fails the load naming the section, the suite and the index. (`Suite.Covers`) |
| `CNFGO-B80` | The `awaiting` level — a choice registered on purpose, waiting for a person's decision — takes a state like the others and stands outside their order: unset, it blocks on a blocking gate and informs on an informative one; a project-wide `severity` reaches it; an unknown state fails the load naming it. (`ActionFor`, `LevelAwaiting`) |
| `CNFGO-B81` | `coverage_directives` lists the patterns of the comments that steer a coverage tool; unset, the common tools' (istanbul, c8, v8, coverage.py, gcov/lcov, tarpaulin); set, they replace them; a pattern that does not compile fails the load naming it. (`CoverageDirectivesOrDefault`) |
| `CNFGO-B60` | A gate relates to the project (`Relates`) when a declared layer is of a kind it measures and, for a gate scoped by tags, carries one of them; the catalog gates (registered by `SetGateCatalog`) that relate and that the project declares by neither name nor checker are its applicable undeclared gates (`ApplicableUndeclared`), in catalog order. |
| `CNFGO-B50` | The `changelog` block is written `incremental` into `CHANGELOG.md` when it declares nothing, and into `changelog/` when its mode is `per_version`; a declared path wins; a mode outside `incremental` and `per_version` fails the load naming both. |

### Canonical gate declarations

| Effect | Description |
| --- | --- |
| `CNFGO-B14` | A gate the framework's catalog knows inherits, from the catalog's declaration, every field the project omitted, severity included (`SetCanonicalGateResolver`). |
| `CNFGO-B15` | A field the project declared wins over the catalog's, including an explicit `blocking: false` over a blocking canonical gate. |
| `CNFGO-B16` | `run` and `check` are one pair: when the project declares either, neither is inherited. |
| `CNFGO-B17` | A gate the catalog does not know loads exactly as declared. |

### Gate fields

| Effect | Description |
| --- | --- |
| `CNFGO-B18` | A gate whose severity nobody declared does not block (`IsBlocking`). |
| `CNFGO-B19` | The scope is one run per target unless `batch` or `project` is declared; in a full scan the gate uses `scope_full` only when it is `batch` or `project`, and its ordinary scope otherwise (`EffectiveScope`, `ScopeForScan`). |
| `CNFGO-B20` | A gate with no phases runs in every phase; a gate with phases runs only in those it lists (`RunsIn`); an unnamed phase admits every gate except one declared for `manual` alone (`OnlyManual`), which runs only when the manual phase is asked for. |
| `CNFGO-B21` | A gate takes part in both perspectives (change and all) unless `skip_on` lists the perspective (`SkipsOn`). |
| `CNFGO-B22` | The mutation report format is read from the `mutation-score` gate only, trimmed and lower-cased, and is the Mutation Testing Elements format when none is declared (`MutationFormat`). |
| `CNFGO-B23` | A gate checks the language of section titles unless it declares that check off (`ChecksSectionLanguage`). |

### Workflow defaults

| Effect | Description |
| --- | --- |
| `CNFGO-B24` | The integration branch is `main` when undeclared; the protected branches are the declared list, else the integration branch and `main` (only `main` when they are the same) (`IntegrationBranchOrDefault`, `ProtectedBranchesOrDefault`). |
| `CNFGO-B25` | A pull request needs one approval when the number is undeclared; a declared number, zero included, is kept (`RequiredApprovalsOrDefault`). |
| `CNFGO-B26` | A stale pipeline and an ingest run outside the test command only warn, unless the project declares that they block (`PipelineVelhoBarra`, `IngestManualBarra`). |

### Freeze

| Effect | Description |
| --- | --- |
| `CNFGO-B27` | Only an explicit `enabled: false` freezes the project; an absent value, `true`, or a configuration that did not load does not (`Frozen`). |
| `CNFGO-B28` | The freeze reason is shown trimmed; a missing or blank reason is replaced by a message that asks for `freeze_reason` (`FreezeReasonText`). |

### Project vocabulary

| Effect | Description |
| --- | --- |
| `CNFGO-B29` | A section title comes from the layer's rename, then the project's, then the framework's default; a blank rename does not count (`SectionTitle`). |
| `CNFGO-B30` | The placeholder words are the declared ones, trimmed and without blanks, or the templates' single default marker word when none remain (`Placeholders`). |
| `CNFGO-B31` | The rule letters are the declared rule types' letters, upper-cased, one character each, without repeats, in declaration order; with none valid they are the canonical `SRVAXBNMDEIQWGPFJ` — `J` a journey's combination (`RuleLetters`). |
| `CNFGO-B32` | A scenario tag maps to every letter whose rule type declares it, ignoring case and surrounding spaces; a tag no rule type declares is reported as unknown (`TagLetters`). |
| `CNFGO-B33` | The code length pattern, placed after one character class, matches exactly the declared lengths: the one length, the contiguous range, or each of lengths that are not contiguous and nothing between them (`CodeLengthPattern`). |
| `CNFGO-B41` | A rule type catalogues a section when the section's title is one it declares as requiring a code, ignoring case and surrounding spaces (`RequiresCodeIn`). |

### Suite selection

| Effect | Description |
| --- | --- |
| `CNFGO-B34` | With no filter, every declared suite is selected; a suite with no workspace or no scope is not excluded by an axis nobody filtered (`SelecionaSuites`). |
| `CNFGO-B35` | The layer, workspace and scope filters each keep the suites that match one of their names, and the axes combine as an intersection. |
| `CNFGO-B36` | The selected suites keep the order of the file, not the order of the request. |
| `CNFGO-B37` | Names match ignoring case and surrounding spaces. |
| `CNFGO-B38` | A requested name that no suite declares comes back labelled with its axis, all of them together; names that exist but never together are an empty selection, not a missing name. |
| `CNFGO-B39` | The declared layers, workspaces and scopes are listed once each, in file order, leaving out the empty ones (`DeclaredLayers`, `DeclaredWorkspaces`, `DeclaredScopes`). |

### Derived file patterns

| Effect | Description |
| --- | --- |
| `CNFGO-B40` | When the derived files declare `patterns`, those patterns become the code patterns, the other derived files are kept, and `patterns` never becomes a derived file of its own; without it the declared files are used as they are (`PadroesDe`). |
| `CNFGO-B82` | A layer declares where its artifacts hold their items (`items:` — kind, `select`, the fields of name, code and version, the map of its fields, and the list of the versions it serves) and the converter that reads a format that is not YAML or JSON (`converter:`); a layer's kind may name an artifact's: `contract`, `schema`, `architecture`, `design`, `adr`, `decision`, `requirement`, `principle`. (`ItemSelector`) |
| `CNFGO-B83` | A contract layer says which side rules it (`mode:` — `spec`, `contract`, `code`, `none`, and for a data model `dbml` or `migrations`) and, in the generated modes, the command that prints what the file must hold (`generate:`); an item selector may name the contract's kind its items are twins of (`twin:`). (CNMDC) |
| `CNFGO-B84` | A layer declares a severity (`severity:`, the levels of a gate's) that caps what its gates' verdicts do on its files: it lowers, never raises (GTENG-B42). (`Layer.CapAction`) |
| `CNFGO-B85` | A record layer declares the regular expression of its codes (`code_pattern:`) and the project's words for a status, each mapped to its canonical name (`statuses:`). (DCRCD) |
| `CNFGO-B86` | The project says which source of its architecture rules (`architecture_mode:` — `config`, the default, `spec`, `dsl`, `none`). (ARGTR, C4CNC) |
| `CNFGO-B87` | `notify:` routes events — by name, or by family (`monitor.*`) — to a channel, through the webhook whose URL the environment variable it names holds (NTFYO). (`NotifyRoute`, `NotifyRoute.Takes`, `NotifyEvents`) |
| `CNFGO-B88` | A design layer declares the regular expression of a use of its tokens in the code (`token_pattern:`, its first group the token's path), and an item selector may find its items at every depth (`select: "**"` with `leaf:`). (DSGTD, ARITR) |
| `CNFGO-B89` | The project adopts a conformance module (`modules:` — `architecture`), with the method guide its judged gates read (`method:`) and the severity that caps its gates; each gate's module is known. (MTGTM, `Module`, `ModuleOf`) |
| `CNFGO-B90` | A module's judgment gate that names no guide reads the module's method guide: the judge reads the method the project declared, else the default guide Anchors ships for the module, by URL. (`moduleGuides`, `MethodOf`, `DefaultMethods`) |
| `CNFGO-B91` | A record layer says which of its codes must carry a measure (`measured:`) and which a feature scenario must cite (`accepted:`), each a regular expression of codes (MSGTR). |
| `CNFGO-B92` | A record layer of the risk module says, in the project's words, the header of each field (`columns:`), the number of each word of its scale (`scale:`), the exposure from which an open risk must respond (`respond_at:`), the roles that may own a risk (`owners:`), its severities' canonical names (`severities:`) and each canonical severity's deadline in days (`deadlines:`) (RSKIX). (`DeadlineDays`) |
| `CNFGO-B93` | An implicit gate (`ImplicitGates`) runs in every project without being declared, from the catalog's entry, and is never written by `Save`; declared, it runs once, as declared, inheriting what the declaration leaves out. (`applyImplicitGates`) |
| `CNFGO-B94` | A gate declared `enabled: false` does not run — it is dropped at load —, no catalog suggestion names it again, and `Save` writes its declaration back as it was. (`GateDisabled`) |
| `CNFGO-B95` | A rule's number in its code is two digits up to 99 and three from 100 — `CODE-B01` … `CODE-B999` —, never three with a leading zero; it is one pattern every reader of the grammar uses, and a reader with no boundary after the number reads the three digits whole. (`RuleNumber`) |
| `CNFGO-B102` | `managed:` lists files another tool writes and keeps, each entry with its globs (`files`), the tool (`by`) and the command that answers about them (`ask`); a path is the entry's whose glob covers it, and none otherwise. (`ManagedFiles`, `ManagedBy`) |
| `CNFGO-B103` | `files.max_write` caps the bytes one `write` or `edit` call writes. With no `files:`, or no `max_write`, the cap is the tools' default of 1 MB. (`Files`, `MaxWrite`) |
| `CNFGO-B96` | `verify.fail_fast: true` turns fail-fast on for the automatic phases; off unless declared. (`Verify`, `VerifyFailFast`) |
| `CNFGO-B97` | `judgment_batch` is how many judgments asked again because their ruler changed a check queues per gate: 20 when undeclared, no limit at 0 or below. (`JudgmentBatchSize`) |
| `CNFGO-B98` | `process.before_plan` lists, in order, the codes of the project's flows that run between adoption and the plan; with no `process:` block there are none. (`BeforePlanFlows`) |
| `CNFGO-B99` | `journal:` keeps the journal of command runs by default and none only with `enabled: false`; it names the variable holding the hosting session's id (`session_env`), how many runs are kept (`keep`, 1 or more) and the oldest kept (`max_age`, a duration); a `max_age` that is no duration or a negative `keep` is refused naming the key. (`JournalOff`) |
| `CNFGO-B100` | `derived.mock_member_detect` finds the doubles written over a member of an imported binding: its `binding` group is resolved through the file's imports (the dialect's `imports` path and `import_names` names, `default` included) to the module, with the `member` group when captured; a binding no import brings is left out, and a pattern with no `binding` group does not load. (`MemberDoubles`, `MemberDouble`) |
| `CNFGO-B104` | A gate's `judges:` names the type of edge each of whose edges its judgment answers; on a gate that is no judgment gate it stops the configuration from loading, and a declared canonical gate inherits it. (`Gate.Judges`, `validateJudges`) |
| `CNFGO-B105` | `progress.weights` gives the weight of one item of each kind the progress counts without listing it — `judgment`, `finding` —, 0 for a kind not declared; a kind it does not count, or a weight below 0, stops the configuration from loading. (`ProgressConfig.Weights`, `ProgressWeight`, `ProgressKinds`, `validateProgressWeights`) |
| `CNFGO-B106` | `query.dir` names the folder, from the root, of the project's named queries — one `<name>.sql` each, run by `anchors query <name>` —; not declared, it is `queries`. (`QueryConfig`, `QueryDir`, `DefaultQueryDir`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `CNFGO-I01` | What the configuration writer saves, the loader reads back with the same layers and gates (`Save`). | saves a loaded configuration and loads the written file again |
| `CNFGO-I02` | Refusing unknown keys never refuses a known one: a file that uses only declared keys loads complete. | loads a file with layers, governs, gates and touch settings and counts what came back |
| `CNFGO-I03` | Every reader of the configuration answers its default on a configuration or workflow that is absent, never a failure (`GitHubMode`, `ManualMode`, `RouteRegistry`). | calls the readers on absent values and checks each default |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `CNFGO-X01` | Does not infer the GitHub repository from the git remote. | In a fork, inferring would send issue writes to the wrong repository, and a write in the wrong place is not undone by a revert. |
| `CNFGO-X02` | Does not validate suite layer, workspace or scope names against a fixed list. | The test vocabulary belongs to the project; a fixed list would be the framework deciding it. |

## Errors

Most failures of the load are the refusals stated as behaviours; the rows below catalogue them and add the two I/O failures.

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CNFGO-E01` | The configuration file cannot be read. | The load fails with the read error and no configuration. | A command must not run on a configuration it never read. |
| `CNFGO-E02` | The path the configuration is saved to cannot be written. | Saving returns the write error. | A save that failed silently would leave the project believing its file changed. |
| `CNFGO-E03` | REF[CNFGO-B01]: an unknown key is the refusal B01 states: the load fails naming the key | — | — |
| `CNFGO-E04` | REF[CNFGO-B06]: a repeated gate ID is the refusal B06 states: the load fails naming both gates | — | — |
| `CNFGO-E05` | REF[CNFGO-B07]: a gate enum outside its list is the refusal B07 states | — | — |
| `CNFGO-E06` | REF[CNFGO-B09]: an incomplete GitHub workflow is the refusal B09 states | — | — |
| `CNFGO-E07` | REF[CNFGO-B10]: an unknown workflow mode is the refusal B10 states | — | — |
| `CNFGO-E08` | REF[CNFGO-B11]: a pattern that does not compile is the refusal B11 states | — | — |
| `CNFGO-E09` | REF[CNFGO-B12]: an unsupported language is the refusal B12 states | — | — |
| `CNFGO-E10` | REF[CNFGO-B13]: a code length out of range is the refusal B13 states | — | — |
| `CNFGO-E11` | The configuration file exists and is not valid YAML. | The load fails naming the line, says the file exists and is fixed at that line — never recreated with `anchors init` —, and, when that line or the one before holds a single quote, that a quote inside a single-quoted string is written twice; only a missing file is advised to run `anchors init`. (`InitHint`) | Recreating a file that only needed a fix replaces the configuration written by hand. |
| `CNFGO-E12` | A `frozen_paths` entry with no freeze, no paths, or a glob that is empty or does not compile. | The configuration is refused, naming the entry and what is missing. | A folder frozen by nothing, or by a glob that matches nothing, keeps quiet a part no decision covers. |
| `CNFGO-E13` | A `legacy` whose `before` or `until` is no date, whose `until` does not come after its `before`, that names no severity, or whose severity is stronger than the gate's at any level; a `cache` with no inputs or a glob that is none, with `inputs_only` on a gate with no project scope, with `per_file` on a gate with no batch scope, or with both. | The configuration is refused, naming the gate and the field. | A legacy that answered stronger than the gate would bar the old code harder than the new, a cache with no inputs would replay a verdict over files the tool never read, and a batch or node run keyed without its targets would replay one file's verdict for another. |
| `CNFGO-E14` | A layer's item has no kind or no path (`select`). | The configuration does not load, naming the layer and the item. | An item with no path finds nothing, and one with no kind names nothing it found. |
| `CNFGO-E15` | A layer's `mode` is none of `spec`, `contract`, `code`, `none`, `dbml`, `migrations`, or is a generated one (`code`, `dbml`, `migrations`) with no `generate` command. | The configuration does not load, naming the layer. | A mode nobody can honour would leave the contract with no side confronted. |
| `CNFGO-E16` | A layer's severity has its levels out of order — a lesser level stronger than a graver one. | The configuration does not load, naming the layer's severity. | A cap stronger where the verdict is milder would read as a mistake nobody meant. |
| `CNFGO-E17` | A layer's `code_pattern`, `token_pattern`, `measured` or `accepted` is no regular expression. | The configuration does not load, naming the layer's pattern. | A pattern that cannot match makes every record of the layer invisible. |
| `CNFGO-E18` | A layer maps a severity to a name that is not critical, high, medium or low, or keys a deadline by one, or writes a deadline that is not a number of days (`30d`). | The configuration does not load, naming the layer's field. | A deadline nobody can count lets every vulnerability stay open. |
| `CNFGO-E21` | `architecture_mode` is another word. | The configuration does not load, naming the modes. | A mode nobody can honour would leave the architecture with no source confronted. |
| `CNFGO-E19` | A notify route takes no event or one Anchors does not produce, or its `webhook_env` is no variable's name — a URL written in its place included. | The configuration does not load, naming the route. | The URL is a secret, and the file is versioned. |
| `CNFGO-E20` | A module Anchors does not have, or a module's severity out of order. | The configuration does not load, naming the module. | A module nobody ships, or a cap that reads backwards, would confront nothing as declared. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
