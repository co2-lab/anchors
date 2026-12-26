<!-- @anchors
  code: WRBSW
  updated_at: 2026-12-26
  layer: infra
-->
# Work base — the one base the progress, the board and the roadmap read

> **Code**: `WRBSW`

## Overview

The progress file, the board and the roadmap show the same work, each in its own shape. The
tasks people plan are in the progress file; the judgments the gates ask are many, and are not
listed one by one there: each demand counts its own in one line (a tally, DMLDD-B36), and this
unit keeps that count true. It reads which judgments the map asks and which hold an answer,
places each in a demand, and writes the counts; the board and the roadmap read the same line
through the progress file. The details of each judgment stay derived — the queue, the map.

A judgment counts in, in this order:

1. the demand of the task that was in progress on the machine that first asked a judgment of
   that file — recorded on the map's node, so every machine counts it in the same place;
2. the demand that develops a plan seeding the file's unit;
3. the demand of the work no plan takes, `Unplanned work` (read too under its old title,
   `Unplanned judgments`), created when it first has one.

The findings recorded in `issues/` are counted the same way, by their target, in a line of
findings per demand; their details stay in `issues/`.

Each judgment weighs `progress.weights.judgment` (CNFGO-B105); undeclared, it weighs 0: the
counts are shown and move no percentage.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the map | the nodes, their judgments and the seeds edges | a project with no map: nothing is counted | `anchors map build` |
| the progress file | its demands and tasks | a project with no progress file: nothing is written | `anchors progress` |

## Effects

| Effect | Description |
| --- | --- |
| `WRBSW-B01` | The judgments of a project are, for each judgment gate, each node it applies to — of a gate that judges per edge, each node with such an edge —, answered when its verdict holds at the node's revisions against the same ruler and open otherwise. (`Judgments`) |
| `WRBSW-B02` | A judgment counts in the demand of the task its file recorded, else in the demand that develops a plan seeding the file's unit, else in no demand. (`DemandOf`, `CountJudgments`) |
| `WRBSW-B03` | The counts are written in each demand's tally of judgments, those of no demand in the `Unplanned work` demand (or the one a file keeps under its old title, `Unplanned judgments`) — created when it has one —, a tally whose demand counts none dropped, each judgment weighing `progress.weights.judgment`; it says whether the file changed, and a project with no progress file is left as it is. (`WriteTallies`, `WriteKind`, `unplannedDemand`) |
| `WRBSW-B05` | The findings of a project are those recorded in `issues/`: to do or being done, open; done, handled; deferred (`future/`), not counted until they fall due; one whose file names no target, left out. Each counts in the demand of its target as a judgment does — a target the map does not hold, in none —, and the counts are written as the judgments' are, in a tally of findings (`findings · <weight> each · <n> open · <n> answered`), each weighing `progress.weights.finding`. A check and a verdict write both tallies. (`Findings`, `targetOf`, `CountFindings`, `Refresh`) |
| `WRBSW-B04` | An open judgment of a file that recorded no task records the task in progress here — the only one, or the only one the actor holds —, so every machine counts it there; when that does not decide, none is recorded. (`TaskInProgress`, `Refresh`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `WRBSW-E01` | The progress file was edited by hand (it does not read), or the map cannot be written. | `Refresh` returns the error: the command that asked says it in a warning and goes on, and nothing in the file changes. <!-- @resilient: the warning goes out, and progress-intact reports the edited file --> | Counting judgments must not stop a check or a verdict. |
| `WRBSW-E02` | REF[WRBSW-B03]: a project with no progress file, no map or no configuration | — <!-- @resilient: nothing is counted and nothing is written; the project that keeps no progress has nothing to count in --> | — |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
