<!-- @anchors
  code: NGSTI
  updated_at: 2026-12-27
  layer: comando
-->
# Ingest — binds the test and log signals the project produced to the nodes of the map

> **Code**: `NGSTI`

## Overview

Anchors does not run the project's tests. The project's runner produces reports, and this
unit reads them and writes what they say into the map: the execution report (which test
cases passed, failed or were skipped), the line coverage report, and the mutation report.
From the execution it also derives coverage per scenario: a rule code a spec declares is
proven when a passing case names it. The same logic is what the test and mutation commands
call right after running a suite, so running and ingesting become one operation there.

Each report is a suite, keyed so that the key is the same on every machine: a report inside
the repository is keyed by its path from the root, one outside it by its file name. A full
run of a suite inside the repository replaces what an ad-hoc report from outside left in the
map. Report paths are resolved to exactly one node, deterministically.

Ingesting by hand can put an old report in the map as if it were the last run. So a manual
ingestion warns, and the project can declare that it must refuse instead; a project that has
no suite declared, or no configuration, is never asked to use a command it cannot run.

The unit also ingests the application's logs: it scans the declared log files for failure
codes and binds each occurrence to the spec that declares that failure, stamped with the
spec's revision, so the failures review can later ask for a conclusion. A failure code no
spec declares is reported, never bound to an invented owner.

## Effects

| Effect | Description |
| --- | --- |
| `NGSTI-B01` | In one pass of `IngestArtifacts` (the entry the ingest command and the test commands share), the execution report reaches the test node (passed, failed and skipped counts), the passing case codes are proven on the spec that declares them, and the coverage and mutation reports reach the code node. |
| `NGSTI-B02` | An execution report whose cases name no test node of the map warns that no test file matched. |
| `NGSTI-B03` | When the project declares its code length, the case names of the execution report are read with it, so a rule code of that length is proven by its passing case. |
| `NGSTI-B04` | An ingestion not run by the test commands warns on the error stream and proceeds, by default. |
| `NGSTI-B05` | An ingestion run by the test commands never complains, even when the project refuses manual ingestion. |
| `NGSTI-B06` | A project with no test or mutation suite declared, or with no configuration at all, is not asked to use the test commands. |
| `NGSTI-B07` | The suite key is the report's path from the project root; a report outside the repository is keyed by the external prefix and its file name, the same on every machine — or, inside another working copy, by its path in that copy (`NGSTI-B24`). |
| `NGSTI-B08` | A full run of a suite inside the repository drops, from the suites ingested from outside it, what it measured again — the scenarios its report names, or the files its coverage covers in its own test layer — and says so. |
| `NGSTI-B09` | A partial run, or another report from outside the repository, drops no external suite. |
| `NGSTI-B10` | When two paths of one report name the same node, the path equal to the node id wins, whatever order the report lists them in. |
| `NGSTI-B11` | A line coverage entry for a file changed after the report was written is marked as predating the file; a file older than the report, or one not on disk, is not. |
| `NGSTI-B12` | Log ingestion binds each occurrence of a declared failure code to the spec that declares it, with the number of occurrences, stamped with the spec's current revision. |
| `NGSTI-B13` | Log ingestion reports the failure codes found in the logs that no spec declares. |
| `NGSTI-B14` | A test file's run time in the report is the sum of its cases' times, kept in the map under the report's suite. |
| `NGSTI-B16` | An ingestion that follows a run of `anchors test` or `anchors mutation` first takes the revs of the tree as it is now, so a proof of a spec edited after the last `map build` stays fresh once the map is rebuilt; a manual ingestion keeps the map's revs, since its report may be older than the tree. |
| `NGSTI-B17` | An ingestion that follows a run first adds to the map the governed files it does not have yet — read alone, with their units —, so the proof of a spec created after the last `map build` reaches it. |
| `NGSTI-B18` | A whole-run coverage report a declared test suite names in its `lcov:` marks as omitted every code file the suite covers and the report left out, and says how many; a partial run, or a report no suite declares, marks nothing. (`suiteOfLcov`) |
| `NGSTI-B20` | A file a targeted mutation run handed to the tool (`MutationTargets`) that its report does not list is recorded as measured at its revision with no mutant, so `mutation-score` answers "nothing to mutate". |
| `NGSTI-B21` | A scenario a full in-repository run does not name keeps the proof a report from outside the repository gave it — another layer's run, such as a visual suite, is not replaced by it. |
| `NGSTI-B22` | With no layer named, a report a suite of `tests:` declares (its `junit` or `lcov`) is ingested under that suite's layer; a report no suite declares is read as `unit`. (`layerOfReports`) |
| `NGSTI-B23` | `--junit` may be repeated: each report is ingested in turn as a suite of its own, the coverage and mutation reports with the first. (`newIngestCmd`) |
| `NGSTI-B24` | A report outside the repository but inside another working copy — a worktree or a clone, the nearest folder above it holding a `.git` — is keyed by the external prefix and its path in that copy: two workspaces' reports of one run with the same file name keep each other's proof. (`relToWorkingCopy`) |
| `NGSTI-B32` | A manual ingestion places its run — `--ran-at` (a time, or the commit it measured), else the report's timestamp, else the report file's modification time — and stamps each file its proofs stand on as that run found it: a file not modified since is the same; another is confronted, by the map's evidence, with its content at the last commit at or before the run. The same evidence keeps the proof fresh; another, or a file that commit lacks, stales it. A run `anchors test` just made is ingested as it ended. (`IngestArtifactsLate`, `unchangedSince`) |
| `NGSTI-B33` | A rule's code the spec names only in a sentence, declares on no rule line and no feature tags a scenario of, is not one it declares; a spec with no rule line keeps every code it names, and a code of another shape — a data state — is kept. The scenarios the spec's features declare, with their variants, are given to the map, which drops what none of them asks. (`withoutCitedRules`, `featureScenarios`) |
| `NGSTI-B34` | A rule a feature of the spec tags a scenario of is declared whatever the form of the spec's line for it — a plain list item that opens with the code is one. (`withoutCitedRules`) |
| `NGSTI-B35` | A partial ingestion by hand (`--partial`, no targets) takes its lcov only for the files measured whole by the tests its JUnit reports ran — a file each of whose holding tests of the lcov's suite (those whose evidence closure holds it, among the tests that ran now or that the suite's reports measured before) ran; the suite is `--suite`, else the `junit:` of the declared suite whose `lcov:` is the report, and with neither every holding test counts; every other file in the report is left as it was, the count said with how many test files ran and how to ingest. With no `--junit` no test is known to have run, and every file is left. With several `--junit`, the lcov is read after all of them. (`ranTests`, `Graph.WhollyMeasured`) |
| `NGSTI-B36` | A suite's lcov — one a suite of `tests:` declares — ingested by hand with neither `--partial` nor `--whole` is taken whole only when the run's `--junit` ran every test the suite measured before, and otherwise as a partial run (NGSTI-B35), each said; with no `--junit` it is refused, naming `--junit`, `--partial` and `--whole`: a run of a few tests lists every file it collects, at 0% those no test loaded. `--whole` takes it for a whole run; `--partial` and `--whole` together are refused. A report no suite declares is kept under its own path, as before, and `anchors test` says what it ran. (`AutoPartialLcov`, `SuiteWhollyRan`) |
| `NGSTI-B25` | `--alias OLD=NEW` (repeatable) and `--alias-file` read the report and each file's content at the run's commit with a code renamed since — a unit's, and each of its scenarios, or one scenario's —, in one pass, a whole code at a time: a file whose only change is the rename keeps its proof fresh, and the signal records the aliases. (`remap`, `readReport`) |
| `NGSTI-B27` | A report merged from runs of different times, with no `--ran-at`, places each test file by the earliest suite timestamp of its cases and each proven code by the earliest suite that passed it, each confronted with the tree as its own run found it: a test written and run after the report's first suite is not stamped changed after the run. A report of one moment, or one `--ran-at` dates, is placed as a whole. (`suiteRuns`) |
| `NGSTI-B28` | A report's timestamp with a zone is that instant. One with no zone is read in the zone `--report-zone` names (`utc` or `local`); without it, as UTC or as local time, whichever the report file's modification time allows — the latest reading not after it, by a minute's slack, else the earliest —, so a jest junit (UTC with no zone) and a runner writing local time are both placed where they ran. (`reportTime`) |
| `NGSTI-B29` | A mutation report's path is cut at `/src/` only when, as written, it names no code node — a runner run from a package folder writing its machine's absolute paths —; a path naming a node, or several, is kept whole, so two packages' files of one name do not collide, and a cut landing on a path already in the report is not made. (`srcFallback`, `matchesAnyNode`) |
| `NGSTI-B30` | A JUnit case whose name carries no code is bound to the test the project's lister names the same (`name`, TSTLS-B11) — the whole name, else its last segments after `::`, `.` or `/`; a case naming its file keeps only that file's tests —: the case takes the test's title, so its codes are read, and the test's file when the report gave none. A case matching no test, or two, is left as it came; a lister that fails is warned of and the report is read as it is. (`bindCasesByName`, `sameFile`) |
| `NGSTI-B31` | A full run of a suite the configuration declares (`tests:`, its `junit:` or `lcov:`) drops, besides what reports from outside the repository measured, what reports no suite declares measured again — runs of a few tests under names of their own, which no later run replaced; a run of an undeclared report drops nothing, and its ingestion says it is kept apart under its path and how to make it replace (ingest it as the suite's report, or `--suite`). (`dropSuperseded`, `warnUndeclared`, `DropSupersededProof`, `DropSupersededCoverage`) |
| `NGSTI-B26` | A partial run's coverage is taken for the files its runner was handed — the impact path `anchors test --changed` gives `{{files}}` — and every other file in its report is left as it was, the count said. The tests related to a file are every test that can reach it, so its measurement is whole; another file was measured by a few of its tests, or reported at 0% unloaded (jest's `collectCoverageFrom`). The budget, selection and retry runs hand their batches the same way. A partial ingestion by hand names no targets, and NGSTI-B35 says what it takes. (`CoverageTargets`) |
| `NGSTI-B19` | A JUnit case with no `file` finds its test file from its class and name: the class names a test folder of the map by path suffix (segments split by `/`, or by `.` when it has none, dropped from the front until one exists; the root's folder when none does), and the case's file is the one test file there whose dialect `definition` defines the case's top-level test, the name before `/`; no folder, no file, or two files give the case no file. (`caseFileResolver`) |
| `NGSTI-B15` | A report's signals are kept under its path relative to the root; a report outside the repository is kept under `external/` and its file name. (`SuiteKey`) |
| `NGSTI-B37` | The codes a report passed are crossed with the journey rows (`-J`) and flow legs (`-L`) a product doctrine declares, as with a spec's scenarios: the doctrine's signal holds the ones proven — what `flow-proven` and `journey-proven` read. Its other rules are not: they are proven through the specs that realize them. |

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the report options | at least one of an execution, coverage or mutation report, or the log option | none of them | this unit: refuses with the usage |
| the reports | readable reports in the formats the parsers read; the mutation format is the one the project declares | a missing or malformed report | the report parsers: this unit fails naming the format |
| the map | the project's map | a missing map | this unit: fails asking for the map build |
| the configuration | the project's configuration, or none | — | this unit: without configuration the permissive defaults hold and nothing is demanded |
| the log paths | the globs declared under the logs configuration | a project that declares none | this unit: refuses naming the missing declaration |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `NGSTI-I01` | Ingesting the logs replaces the occurrences bound before on every spec: the same logs ingested twice leave the same counts. | ingest the same log twice with the real command and verify the counts did not double |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `NGSTI-X01` | A failure code no spec declares is bound to no node of the map. | Binding it would invent an owner for an orphan failure; it is reported instead. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `NGSTI-E01` | No report and no log option is given. | The command refuses, naming the options it expects. | There is nothing to ingest. |
| `NGSTI-E02` | A manual ingestion in a project that declares manual ingestion must be refused. | The ingestion is refused, and the message names the test command to use instead. | The project chose that the map only carries signals of the run that just happened. |
| `NGSTI-E03` | Log ingestion in a project that declares no log paths. | The command refuses, naming the declaration to add. | There is no log to scan. |
| `NGSTI-E04` | A report that is missing or cannot be parsed. | The command fails naming which report format could not be read. | A signal read from a broken report would be invented. |
| `NGSTI-E05` | The map cannot be loaded while ingesting reports. | The command fails with a hint to build the map. | The signals are written onto the map's nodes. |
| `NGSTI-E06` | One `--suite` given with several `--junit` reports. | The command refuses before ingesting anything, saying to ingest each report with its own suite. | One name cannot speak for several suites, and a report that silently overwrote another is the defect this refuses. |
| `NGSTI-E07` | An alias that is not OLD=NEW with two different codes, a code renamed twice, a `--ran-at` that is neither a time nor a commit, a `--report-zone` that is neither `utc` nor `local`, or `--alias`/`--ran-at` on the run `anchors test` just made. | The command refuses, naming what it could not read. | A late run read with a wrong alias or placed at a wrong time would stamp a proof nobody measured. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
