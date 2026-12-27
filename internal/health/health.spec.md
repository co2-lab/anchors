<!-- @anchors
  code: DCTRO
  updated_at: 2026-12-27
  layer: infra
-->
# Doctor — the global health check that hunts the systemic loose ends of a project

> **Code**: `DCTRO`

## Overview

The gates confront one node against one criterion, incrementally. The doctor is the GLOBAL view: it sweeps
the map, the configuration and the disk together and hunts the loose ends no single gate sees: a map that no
longer matches the disk, specs that nothing realizes, one identity owned by two domains, layers and guides
that govern nothing, kinds no gate confronts, configuration that silently does less than it says, a missing
git, plans that can never start, and verification signals the project never ingests.

It PRESENTS and records, but does not block: it runs on demand, outside the merge path. It detects and
presents; it does not arbitrate. Each finding is a warning (an open end that needs attention) or an
information (an observation, not a problem), with the check that found it, the subject and a text.

This unit is also where the doctor's other checks meet: the GitHub environment (`GHEGT`), the pending
decisions (`PNDCP`), the governance opportunities (`GVOPG`) and the spec sections (`SPSCS`) are run by the
same diagnosis and sorted into the same report.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the map | a built graph of nodes and edges | a nil graph | the caller, which builds or loads the map before diagnosing |
| the configuration | the loaded project configuration, with its layers, gates and workflow | a nil configuration | the caller, which loads the configuration first |
| the project root | the directory the map's paths are relative to | — | the caller |
| the plans' needs | plan paths as written in each plan's header | — | the map, which keeps the declared needs even when they point nowhere |

## Effects

### Report

| Effect | Description |
| --- | --- |
| `DCTRO-B01` | `Diagnose`: The diagnosis runs every check and returns the findings sorted by check and then by subject, with the number of nodes, edges and declared layers. |
| `DCTRO-B02` | The warnings of a report are only its findings of warning severity, in order. |

### Map fidelity

| Effect | Description |
| --- | --- |
| `DCTRO-B03` | A node whose file is missing on disk is a warning `no-fantasma`. |
| `DCTRO-B04` | An edge whose source or target is not a node of the map is a warning `aresta-morta` on "source → target". |

### Orphans

| Effect | Description |
| --- | --- |
| `DCTRO-B05` | A spec that is the source of no edge is a warning `spec-sem-realizacao`: a requirement with no incarnation. |
| `DCTRO-B06` | A spec without an identity code is a warning `identidade-ausente`. |

### Duplicate identity

| Effect | Description |
| --- | --- |
| `DCTRO-B07` | A code owned by units of DIFFERENT domains is a warning `identidade-duplicada` on the code, naming the owning units. A domain is the `features/<name>` segment of the path, or its top directory outside `features/`. |
| `DCTRO-B08` | Units of the same domain sharing one code are deliberate and give no finding. |
| `DCTRO-B09` | Only specs, features, tests and code own a code; documents, guides and plans only reference it and never collide. |
| `DCTRO-B10` | The files of one unit (its spec, feature, test and code, same folder and unit name — what the layers' templates add to a name taken off, `config.UnitName`) count as one owner. |
| `DCTRO-B11` | A file that declares its codes as shared (`@anchors-shared-code`) is not an owner of them. |

### Structure

| Effect | Description |
| --- | --- |
| `DCTRO-B12` | A declared layer with no node of its kind is a warning `camada-vazia`, unless it declares `may_be_empty: true` — a layer empty on purpose most of the time. |
| `DCTRO-B13` | A guide that is the source of no `governs` edge is a warning `guide-sem-governo`. |
| `DCTRO-B14` | A spec, feature or test kind present in the map that no gate confronts is a warning `kind-sem-gate`; code and documents may legitimately have no gate of their own; an implicit gate, which confronts every kind with Anchors' own grammar, covers none. |

### Configuration

| Effect | Description |
| --- | --- |
| `DCTRO-B15` | A perspective in a gate's `skip_on` other than `change` or `all` is a warning `skip-on-invalido` on the gate, quoting the value. |
| `DCTRO-B16` | A gate whose required tool is not on the PATH is a warning `ferramenta-ausente` on the gate, carrying its install hint when there is one. |

### Git

| Effect | Description |
| --- | --- |
| `DCTRO-B17` | Without the git binary, the warning `git-ausente` is on `git` and asks to install it, never to initialize a repository. |
| `DCTRO-B18` | With git but no repository, the warning `git-ausente` asks to initialize one, and does not point at the PATH. |
| `DCTRO-B19` | A `.git` in the root or in any ancestor counts as a repository, whether it is a folder or a file (a worktree or submodule pointer). |
| `DCTRO-B20` | In GitHub mode the missing repository's text says the work queue has nowhere to come from. |

### Plans

| Effect | Description |
| --- | --- |
| `DCTRO-B21` | A plan whose `needs` names a plan that does not exist is a warning `needs-quebrado` on it, naming the missing target. |
| `DCTRO-B22` | A cycle of `needs` between plans gives one warning `needs-ciclo` on a plan of the cycle, whose path names only the cycle's plans, closing on the first; plans are walked in path order, so the same map always gives the same finding. |
| `DCTRO-B23` | A chain of needs in order, or a project without plans, gives no finding. |

### Signals

| Effect | Description |
| --- | --- |
| `DCTRO-B24` | Tests in the map with no ingested result at all, and code with no ingested coverage at all, are each a warning `sinal-ausente`. One node with the signal is enough. |
| `DCTRO-B26` | Tests with no result when a JUnit report WAS ingested — the specs hold scenarios it proved — are the warning that the report reached no test file, saying the report names no file the map knows and how to make it; with no report ingested, the warning is the one to run the ingest. |
| `DCTRO-B27` | A declared gate whose `presupposes` names a field the project neither declares nor waives in `dialect.opt_out` is a warning `premissa-ausente` on the gate, naming the field and how to declare or waive it. |
| `DCTRO-B30` | A `family:` a dialect declares — in `dialect:` or in a dialect of `dialects:` — is a note `familia-ignorada` at its place: it has no effect, since Anchors knows no language beyond how its files comment (GVOPG-B09). (`checkFamilyIgnored`) |
| `DCTRO-B31` | A demand of `anchors.progress.md` whose plan file is not on disk is a warning `demand-plan-missing`, and one developing a plan an earlier demand develops is a warning `demand-plan-shared` naming both, each on the demand and with the way out (`anchors progress replan`, `move`, `drop`); a project with no progress file, or one that does not read — `progress-intact` fails it —, gives nothing. (`checkLooseDemands`) |
| `DCTRO-B32` | A gate declared `cost: slow` and charged at the pre-commit — no `when:`, or one naming it — is a note `slow-on-commit` on the gate, with the ways out: `when: [pre-push, ci]`, `cache.inputs`, `verify.fail_fast`; a slow gate kept for other phases, a gate of no declared cost, a switched-off gate, or no configuration give nothing. (`checkSlowOnCommit`) |
| `DCTRO-B34` | A map git tracks whose signals file is on disk and untracked is a warning `signals-untracked` on the signals file, with the command that stages it: a commit of the map alone leaves the other clones and the CI without the proofs. No signals file, a map git does not track, or both tracked give nothing. (`checkSignalsUntracked`) |
| `DCTRO-B35` | Each propagation pair whose source has not come back to its destination is a warning `propagation-pending` on `branch_flow.propagate`, naming what to bring where, the mode or the window, and `anchors branch propagation`; a mode warn is said on every diagnosis until it comes back. No flow, or no confrontation set by the branch commands, gives nothing. (`checkPropagationPending`, `PropagationPending`) |
| `DCTRO-B33` | A configuration that declares no `min_version` is a note `min-version-missing` on anchors.yaml, saying that an older binary refuses a newer key and that the floor makes it ask for the update; a declared floor, or no configuration, gives nothing. (`checkMinVersion`) |
| `DCTRO-B28` | A pre-commit Anchors installed with no commit-msg of its own beside it is a warning `hooks-desatualizados`: a waiver in the commit message is never read; the way out is `anchors install-hooks --force`. A repository whose pre-commit is not Anchors', or that has both, or no git, gives nothing. (`checkCommitMsgHook`) |
| `DCTRO-B29` | A `core.hooksPath` left in the configuration that points to a folder with no Anchors pre-commit, while the repository's own hooks folder holds the ones Anchors installed, is a warning `hooks-desviados` naming where it points: every commit skips the gates on the machine. The ways out are unsetting it or installing the hooks there. Hooks where git runs them, Anchors' hooks installed where it points, no Anchors hook anywhere, or no git give nothing. A one-off `git -c core.hooksPath=…` leaves nothing to read: the CI confronts that commit. (`checkHooksPathAway`) @realizes DWODC-R07 |
| `DCTRO-B25` | Code with no mutation signal is an informational `sinal-ausente`; code where only some files have it is an informational `sinal-ausente` on the partial mutation, carrying how many of how many. |
| `DCTRO-B36` | A signal delta git does not track, where git tracks the map, is a `signals-untracked` warning with the `git add` to run; more than 50 deltas is an informational `signals-to-compact`, saying to run `anchors map compact-signals` on the default branch and never on a feature branch. (`checkSignalsUntracked`, `SignalDeltasToCompact`) |
| `DCTRO-B50` | A git project whose `.gitignore` lacks Anchors' working area (`.anchors/`, the map's write lock) — or has no `.gitignore` — is a warning `working-area-not-ignored` naming the missing lines; a project with no git, or with both lines, gives nothing. (`checkWorkingAreaIgnored`) |
| `DCTRO-B51` | A formatter configured at the root whose exclusions do not name Anchors' files is a warning `formatter-over-anchors`, one per tool, saying what to exclude and where: run over the project, it rewrites the progress file and its sum fails. (`checkFormattersOverAnchors`) |
| `DCTRO-B52` | A lockfile of a known package manager at the project's root that `managed:` does not declare is information `managed-undeclared`, with the entry to add. (`checkManagedUndeclared`) |
| `DCTRO-B53` | When the guard holds snapshots of discarded work, their count, the room they take and the date of the oldest are informed, with the commands that list, restore and prune them: kept in the git dir, they are out of sight of the tree. (`checkSnapshotsHeld`) |
| `DCTRO-B54` | When the project's Claude Code settings deny a native tool that writes a file (Edit, Write, MultiEdit, NotebookEdit) and `mcp.toolsets` does not offer `files`, a warning names the denied tools and the two ways out: add `files`, or `install-hooks --plugin --deny-native off`. With `files` offered, or nothing denied, nothing is said. (`checkNativeDenied`) |
| `DCTRO-B55` | When a navigation gate is declared, a screen layer (named `screen` or tagged so) whose dialect reads imports but not the names each brings (`import_names`) is told of, as an info naming the layers: a file its screens import counts whole for their navigation. (`checkNavImportNames`) |
| `DCTRO-B37` | A gate whose command is typos and names no signal deltas folder is a `spellcheck-reads-anchors` warning carrying the seeded line and the `_typos.toml` way out, unless the project's typos configuration names the folder. (`checkSpellcheckExcludes`) |
| `DCTRO-B38` | The CI's notes in the project's own repository with no `ledger:` are an informational `ledger-undeclared` saying how to declare one; a ledger with no `keep` an informational `ledger-keeps-forever` saying how to keep days. (`checkLedger`) |
| `DCTRO-B39` | A `comments` entry of `dialect:` or of a named dialect that declares a line or block marker and no `strings:` is a `comments-without-strings` warning naming the entry and its files: a marker inside a string opens a comment that is not one and hides the code after it from the gates; it says how to declare the strings. (`checkCommentsWithoutStrings`) |
| `DCTRO-B40` | A project that works with Claude Code — it keeps `.claude/` or a `CLAUDE.md` — and whose `.claude/settings.json` has no `anchors@anchors` in `enabledPlugins` is informed (`plugin-not-offered`, info) that `anchors install-hooks --plugin` recommends the Anchors plugin; a plugin the team turned off is a decision and is not spoken of, nor is a project with no sign of Claude Code. (`checkPluginOffered`) |
| `DCTRO-B41` | A code in `process.before_plan` that no flow declares — neither Anchors' own nor one under the project's `process/` — is warned (`process-flow-unknown`, warn) with the way out: write the flow with that code, or take the code out. A project with no `process:` block is not spoken of. (`checkProcessFlows`) |
| `DCTRO-B42` | A project whose `journal.session_env` names a variable the environment does not have is informed (`journal-session-unset`, info) that its runs go to the journal without the hosting session; a journal turned off, no `session_env`, or the variable set, is not spoken of. (`checkJournalSession`) |
| `DCTRO-B43` | `derived.mock_member_detect` declared where no dialect declares both `imports` and `import_names` is warned (`mock-member-unresolvable`): every member double would drop out. (`checkMemberDoubles`) |
| `DCTRO-B44` | A spec whose `ref:` makes another code its unit's, and that numbers no rule from that code, is warned (`spec-ref-not-unit`), naming both codes: its rules belong to no unit and no test proves them. A spec that numbers rules from the code its `ref:` names is not. (`checkSpecRefUnit`) |
| `DCTRO-B45` | A `key:` line of a file's `@anchors` block that Anchors does not read — not one of its keys (`mentions:` among them), an obligation trigger's, nor a key the project's `obligations` read — is warned (`header-key-unknown`), one finding per key with how many files carry it and the first three. The block's keys are the `key:` and `@flag` lines after `@anchors`, up to the first line that is neither. (`checkHeaderKeys`) |
| `DCTRO-B49` | A project whose `progress.require` asks of new items what older ones lack is warned once per requirement, `progress-required-missing`: how many items lack it, the first three, and that `anchors progress missing` lists each with the command that fills it. Without `progress.require`, or with no progress file, nothing is said. (`checkProgressRequired`) |
| `DCTRO-B48` | A project with an `.mcp.json` whose `mcpServers` run no `anchors mcp` is a `mcp-not-offered` note, saying the entry to add — unless its Claude Code settings recommend the Anchors plugin, which brings the server. With no `.mcp.json`, or one that cannot be read, nothing is said. (`checkMCPOffered`) |
| `DCTRO-B47` | A dialect, `dialect:` or a named one, whose `tests:` declares a `pattern` or a `script` and no `case_template` is a `case-template-missing` note: `anchors rule add` then leaves the test case to write. It says the placeholders and an example. (`checkCaseTemplate`) |
| `DCTRO-B46` | A progress file of format v1 is a warning `progress-format-v1`: it still reads, converted when loaded, and `anchors migrate` writes it with the codes, recording old → new. (`checkLooseDemands`) |
| `DCTRO-B56` | With `ANCHORS_MAP_CACHE=off`, the doctor tells, as an info, that the map's cache is off — each command parses the whole map — and how to turn it on again. (`checkMapCache`) |
| `DCTRO-B57` | When `nav-reachable` is declared and two or more screen layers are measured from the same entry routes, with no `navigation.entry_layers`, the doctor tells it as an info naming the layers: a site's pages, opened by their URL, are reached by no navigation of the app. (`checkNavEntryLayers`) |
| `DCTRO-B58` | A file whose mentions cite a code that resolves to no file — a unit no file declares, a rule its spec does not define — is warned of (`mentions-unknown`), with the codes: no change of what it meant to cite reaches the place. (`checkMentionsUnknown`) |
| `DCTRO-B59` | A project with a judgment gate and a progress file that declares no `progress.weights.judgment` is told once (`judgments-unweighed`, info) that the file counts each plan's judgments and weighs none, and how to weigh them; a weight declared — 0 included — says nothing. (`checkJudgmentsUnweighed`) |
| `DCTRO-B60` | A machine file (`~/.anchors/machine.yaml`) that does not read is warned (`machine-queue-invalid`), with the error and the commands that fix it: until then every command runs unqueued. No file, or one that reads, says nothing. (`checkMachineQueue`) |
| `DCTRO-B61` | A project with a progress file and a finding in `issues/` that declares no `progress.weights.finding` is told once (`findings-unweighed`, info) that the file counts each plan's findings and weighs none, and how to weigh them; a weight declared — 0 included — says nothing. (`checkFindingsUnweighed`) |
| `DCTRO-B62` | A `query.dir` declared whose folder the project does not hold is warned (`query-dir-missing`), saying the folder and how to create it or fix the key; a folder there, or no `query.dir`, says nothing. (`checkQueryDir`) |
| `DCTRO-B63` | Process flows or actions still at their old place under `flows/` are warned (`process-flow-legacy`, warn), counted, naming the first and where it goes: they are not read, and `anchors migrate` moves them to `process/`. Other files under `flows/` are not spoken of. (`checkProcessFlows`) |
| `DCTRO-B64` | A project with product doctrines and specs that declare an Out table, and no `## Flow:` in any doctrine, is informed (`product-flow-none`, info) with the command that drafts one — `anchors flow plan <the first doctrine> --entry <the first entry route>`. A project whose doctrines have flows and whose `rule_types` has no `L` is warned (`product-flow-letter`, warn) with the entry to add. With no doctrine, nothing is said. (`checkProductFlows`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `DCTRO-I01` | A project with nothing wrong gives the doctor no warning: each check that finds nothing adds nothing. | a small project with its files on disk, realized specs, a governing guide, gated kinds, a repository and every signal is diagnosed |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `DCTRO-X01` | Code without a spec is never reported. | Utilities, constants and pure libraries need no spec; the direction that matters is the reverse, a spec without code. Reporting every file without a spec would be noise. |

## Errors

none — every missing file, tool, repository or plan the doctor meets is itself a finding it presents; the diagnosis has no failure of its own to report.

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
