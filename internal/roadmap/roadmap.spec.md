<!-- @anchors
  code: RDMPO
  updated_at: 2026-12-25
  layer: infra
-->
# Roadmap — the roadmap perspective, anchors.roadmap/v1

> **Code**: `RDMPO`

## Overview

The roadmap perspective composes the resource contracts (RSRCP) into one document a portal draws
as cards per release and a timeline: the plans, phases and tasks with their planned, baseline and
actual dates and the slip between them, the dependencies, the releases and milestones, the working
calendar and a forecast. It stands alone — a reader of the roadmap needs no board.

Each date comes from where the project already keeps it:

| Date | Source |
| --- | --- |
| planned | the plan: `@start:`, `@target:`, `@release:` before its first phase, or under a phase's heading |
| baseline | git: what the plan said when it first declared the date, or at a revision named |
| actual | `anchors.progress.md`: the first task started or done; the last one done, once every task is |

A date is as precise as it is known — a day, a month, a quarter, a half or a year (CNFRD) — so a
plan does not claim a day nobody chose. The forecast is linear on the velocity of a window of
weeks, labelled by its method, and never replaces a planned date; its inputs go out with it, for a
reader that runs its own (a Monte Carlo, percentiles).

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a plan's marks | `@start:`, `@target:`, `@release:` lines, after list, quote or emphasis marks | a date of no precision | this unit: left out and said in the warnings |
| the progress | the file as `anchors progress` writes it, or none | a file edited by hand | the progress unit; this unit warns and reads none |
| git | a repository, or none | — | this unit: with no history there is no baseline |
| the configuration | `roadmap:` as the configuration validates it | — | the configuration (RDCNR) |

## Effects

| Effect | Description |
| --- | --- |
| `RDMPO-B01` | The marks before a plan's first phase are the plan's and the marks under a phase's heading are the phase's; the first value of each mark is kept. (`PlanMarks`) |
| `RDMPO-B02` | A plan and a phase carry their planned dates and release; a date of no precision is left out and said in the warnings. (`Build`) |
| `RDMPO-B03` | The baseline is what the plan said at the first commit that declared each date, or at the revision named; the slip is the planned target's last day minus the baseline target's, in days. |
| `RDMPO-B04` | Every task of the progress goes out with its demand, plan, phase (the stage's code), weight, estimate and unplanned marks, state, and the day it was started or done. |
| `RDMPO-B05` | A plan and a phase carry their work done and total, and their actual start (the first task started or done) and end (the last task done, once no counted task is open); a frozen demand's work is left out. |
| `RDMPO-B06` | Each plan's `needs` and each phase's dependency is a finish-to-start dependency with no lag. |
| `RDMPO-B07` | The releases are the declared ones with the plans that name them; a release a plan names and the project does not declare goes out too, said in the warnings. The milestones and the calendar are the declared ones, the calendar mon to fri with no blocked window by default. |
| `RDMPO-B08` | The forecast gives each day's done weight and the remaining weight, the velocity of the window and its slowest and fastest week, and the days the remaining work ends at each — walked over the working days, around the blocked windows; with nothing done in the window it gives no day. (`forecast`) |
| `RDMPO-B09` | The document names its protocol and every resource contract it carries. (`Contracts`) |
| `RDMPO-B10` | A release declared in `roadmap.releases` that a progress group ships (`anchors progress release`) names the group, and reads through it its work: the weight done and counted, the effort its done tasks recorded beside what they were estimated at (`spent`, `spentEstimate`), and its real dates, the first task started and, once nothing is open, the last one done. Each task carries its effort and the groups it falls in, inherited ones counted; each phase the groups of the stage that develops it. A release no group ships, a task or a phase in no group, goes out as before. (`tasksAndActuals`, `releases`) |
| `RDMPO-B11` | The progress file's tasks are read as `anchors.task/v1` one way, for the roadmap and the board: each demand's own tasks, then each stage's with the stage's phase, with the demand, plan, weight, state, the day it started or ended, who and the groups. (`WorkTasks`, `workTaskOf`) |
| `RDMPO-B12` | A task that counts judgments is listed with every judgment's weight and its counts (`tally`: open, answered, the weight of each); its plan's and phase's work, and the forecast, count the answered ones as done, as the progress file does. (`DoneWeight`, `TaskTally`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RDMPO-E01` | The progress file cannot be read (edited by hand). | The roadmap is built with no task, and a warning names the cause. <!-- @resilient: the warning goes out in the document, and the progress gates and the doctor report the edited file --> | The plans and their dates are still worth drawing. |
| `RDMPO-E02` | A plan that cannot be read, a plan git does not know, or a revision git does not have. | The plan is skipped, or has no baseline. <!-- @resilient: a plan with no baseline shows its planned dates with no slip, which is what is known --> | One plan with no history must not hide the others. |
| `RDMPO-E03` | REF[RDMPO-B02]: a date of no precision is left out and said in the warnings | — <!-- @resilient: the warning goes out in the document and the doctor reports it (roadmap-date-invalid) --> | — |
| `RDMPO-E04` | REF[RDMPO-B08]: with nothing done in the window, or no working day, the forecast gives no day | — <!-- @resilient: the forecast still goes out with its inputs and an empty expected day, and the command says there is no day to give --> | — |

