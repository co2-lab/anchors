<!-- @anchors
  code: STPRS
  updated_at: 2026-12-25
  layer: comando
-->
# SuiteProxy — runs the test and mutation suites the project declared, and binds their reports to the map

> **Code**: `STPRS`

## Overview

Producing a test signal used to take two steps, and the second was the one people forgot: the suite ran,
nobody ingested the report, and the gates went on saying "no signal ingested" as if the run had never
happened. The test and mutation commands close that gap. They are proxies: the command belongs to the
project, declared in its configuration (the tests section for `test`, the mutation section for
`mutation`), and Anchors only runs it at the project root and binds the reports it left to the map.

Anchors does not know the stack. It never builds a runner command and never guesses one; when nothing is
declared it shows what to declare and stops. The positional arguments select layers, and a workspace filter
(and, for mutation, a scope filter) narrows further.

There are two modes, the same as the check's. The full mode runs each suite's declared command. The
incremental mode takes the changed files, computes the same impact path the check's incremental mode
uses, and runs the suite's incremental command with those files in its placeholder — code and tests for
the test command, code only for mutation, since mutating the test would mutate the measuring instrument.
Without an incremental command declared it refuses rather than silently running everything.

Each report the run wrote is ingested even when the suite failed, because a failing run is exactly the one
with something to say; a report older than the run is never ingested, because it would record an earlier
number as if it were now. The first failing suite stops the ones after it. On success the run can chain
coverage, or the check over the run's own scope: the same changed files, or the full sweep.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the declared suites | entries with a layer, a command, and optionally a workspace, a scope, an incremental command and report paths | a configuration that declares none | this unit: it shows how to declare and fails (`STPRS-E02`) |
| the layer, workspace and scope filters | values that some declared suite carries | a value no suite declares; a combination no suite matches | this unit: it refuses (`STPRS-E03`, `STPRS-E04`) |
| the changed files | files of the project | a project without a map | this unit: it refuses (`STPRS-E09`) |
| the target | any text, used only where the command declares its placeholder | an empty target for a command that needs one | this unit: it refuses (`STPRS-E05`) |
| the chain | `coverage` or `check`, comma separated, or nothing | any other name | this unit: it refuses (`STPRS-E10`) |

## Effects

| Effect | Description |
| --- | --- |
| `STPRS-B01` | Runs each selected suite's declared command through the shell at the project root, in the file's order, under a header naming the command, the workspace, the layer and the scope. |
| `STPRS-B02` | The reports a suite declares, written by this run, are ingested into the map, resolved against the project root. |
| `STPRS-B03` | A suite that passes and declares no report says it passed and that nothing was ingested. |
| `STPRS-B04` | A failing suite still has its report ingested, fails the command naming its layer, and the suites after it do not run. |
| `STPRS-B05` | Without changed files the full command runs, even when an incremental one is declared. |
| `STPRS-B06` | With changed files the incremental command runs with the files of the impact path in its placeholder, where the command declares it, as absolute paths with forward slashes. |
| `STPRS-B07` | The test command receives the code and test files of the impact path; the mutation command receives only the code files. |
| `STPRS-B08` | A command declaring a target placeholder gets the given target in its place; a command without the placeholder is left as declared. |
| `STPRS-B09` | After every suite passed, a chain naming coverage runs the coverage answer; an empty chain does nothing. |
| `STPRS-B10` | An impact path with no code file runs nothing. |
| `STPRS-B11` | After every suite passed, a chain naming check runs the check over the run's own scope: the changed files of an incremental run, the full sweep otherwise. |
| `STPRS-B13` | A report whose modification time is up to two seconds before the run's start is this run's: a file system's clock is coarser than the process's (Linux stamps from a tick behind `now`, FAT to two seconds), and a report written in the run's first milliseconds must not read as older. |
| `STPRS-B14` | An impact path whose command line would pass the platform's ceiling runs in batches, each under it and each ingested as a partial run, saying how many; a path that fits runs in one invocation. (`batchLabel`) |
| `STPRS-B15` | With `retry_on_load:`, a run whose failed tests ran out of time (`TimedOut`) while the run's highest load passed the threshold (`load`, 2x the CPUs by default) runs those tests' files once more — `retry_on_load.run`, or `run_changed`, over the failed files —, ingests the retry, records each test that passed on it (`passed on retry`, with the load), and passes when every failure ran out of time and passed again; up to `max` retries. (`retryOnLoad`, `sampleLoad`) |
| `STPRS-B16` | A run whose timeouts came under the threshold is not retried, and says the load and the threshold. |
| `STPRS-B17` | A failed assertion is never retried, and a suite without `retry_on_load:` retries nothing. |
| `STPRS-B18` | An argument names a layer when one is declared by that name, and a file of the project otherwise: the file joins `--changed`, as the comma would. One that is neither is refused as an undeclared layer, the error saying what an argument is. |
| `STPRS-B19` | A mutation suite may declare `nothing_to_mutate`, a regular expression over the run's output: a targeted run that passes, writes no report and says it records each file it was handed as measured at its revision, with no mutant — for a tool that writes no report when it finds nothing to mutate; a report that omits the file already records it. A report the run did write is ingested as always. (`standInReport`, `saidNothingToMutate`, `execAtRootTail`) |
| `STPRS-B20` | `test --changed` with no file runs the impact path of the files the worktree changed against HEAD (CMCLC-B13): impact, run and ingest in one command. |
| `STPRS-B21` | By default each run's output goes to `.anchors/<command>-<workspace>-<layer>[-<scope>].log`. The screen gets one line per run with its result, the counts its JUnit report gives, the seconds and the log, then each failing test with its file and the first 8 lines of its message. `--full` streams the output live and prints no such line. (`execSuite`, `reportRun`, `printRun`) |
| `STPRS-B22` | A failed run whose report names no failing test (none written, none read) shows the last 30 lines of its output. |
| `STPRS-B23` | `--json` prints `anchors.<command>/v1` when the command ends — each run's workspace, layer, scope, command, result, counts, seconds, failures, tail and log —, with everything else written to stderr. |
| `STPRS-B24` | With `--changed`, a changed test file runs itself and nothing else, and a test suite is handed only the code that changed, with every test of the impact path: the code the change imports, on the path for the gates, is not handed — `--findRelatedTests` ran the tests of each dependency. Mutation keeps the path's code. (`splitChangedTests`, `keepChangedCode`) |
| `STPRS-B25` | With `--changed`, when every changed file is outside the layers (or is a file Anchors writes) and none is a test, nothing runs: the command says so and ends with success. The exit 3 of "not governed" is for confronting gates, not for tests, and `close` would stop at its tests on a commit of CI files alone. (`newTestCmd`) |
| `STPRS-B12` | An incremental run hands each suite only the impact files its `paths:` cover; a suite the impact path does not reach says so and runs nothing. |
| `STPRS-B26` | `anchors test --changed --skip-fresh` runs nothing, saying so and from which suites the evidence came, when the map is at the staged tree — each changed file's revision in the map is its staged content's —, every code file on the impact path is reached by a test's recorded evidence, and every such test and every test on the path holds passing evidence whose closure is the files as they are; anything short of it runs the tests. `anchors close` passes it, so a suite run elsewhere and ingested is not run again here; the evidence gates still guard the commit. (`freshEvidence`, `stagedContent`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `STPRS-I01` | Only a report written during this run reaches the map; one older than the run's start is left out and named. | a suite whose report predates the run leaves the map with the earlier signal and prints that the report is older than the run |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `STPRS-X01` | The command that runs is exactly the declared one with only its placeholders filled: nothing is appended, reordered or guessed. | The stack is the project's; a proxy that edited the command line would be the framework choosing how the project runs its tests. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `STPRS-E01` | The configuration does not load. | Error naming the configuration file. | The suites are declared there. |
| `STPRS-E02` | The section for this command declares no suite. | Prints how to declare the section, with the report it needs, and fails. | Anchors does not guess how a project runs its tests; the answer is what to declare, not a complaint. |
| `STPRS-E03` | A layer, workspace or scope filter names something no suite declares. | Error naming it and listing the declared layers, workspaces and scopes. | A typo must not pass for "ran nothing and passed". |
| `STPRS-E04` | Declared filters that match no suite together are refused. | Error naming the filters. | A silent success with nothing run would read as a green suite. |
| `STPRS-E05` | The command declares a target placeholder and no target was given. | Error asking for the target. | An empty target would make a mutation tool mutate the whole project. |
| `STPRS-E06` | Changed files were given and the suite declares no incremental command. | Error showing how to declare one. | Falling back to the full run would be expensive and would lie about what ran. |
| `STPRS-E08` | The `retry_on_load.load` threshold does not read as a multiple of the CPUs, or `timeout_pattern` is not a regular expression. | The command fails naming the value. | A threshold guessed would retry what the project did not ask for. |
| `STPRS-E07` | One invocation is longer than the platform's ceiling (overridable by an environment variable): a full run, or a single file of the impact path. | Error before running, with the ceiling and the ways out. | Past the ceiling the command fails without writing anything, and that failure looks like a red test. |
| `STPRS-E10` | The chain names a command other than check or coverage. | Error naming what is accepted. | The chain is not a disguised shell runner. |
| `STPRS-E09` | The incremental mode without a map points at the map build. | Error pointing at `anchors map build`. | The impact path is read from the map. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
