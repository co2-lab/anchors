<!-- @anchors
  code: MRNJN
  updated_at: 2026-12-04
  layer: comando
-->
# MonitorRuns — the long runs going now and those ended lately, in one read

> **Code**: `MRNJN`

## Overview

An orchestrator that shows what executes now on a project — a test suite, a mutation round, a
build, a check, with or without an agent session — cannot read `.anchors/runs/`. `anchors monitor
runs` reads the records once, with the process table, and lists the runs still going, those
ended within `--since`, and the latest ended run of each kind however old; with `--json` it
writes `anchors.runs/v1`, in the envelope the board's protocol uses (BRDPS). No monitor loop has
to run: whether a process is alive is read now, and a stall is the monitor's last reading.

Progress and the run's target are not recorded yet, and are left out, never guessed. The output
of a run is never sent, beyond the summary line its record keeps.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the records | the runs of `.anchors/runs/` | a file that does not read as a record | `runs.List`: skips it |
| `--since` | a Go duration, zero or more | anything else | this unit: refuses it (`MRNJN-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `MRNJN-B01` | The report names `anchors.runs/v1`, the time and `since`, and lists by start time the runs not ended, those ended within since, and the latest ended run of each kind however old. A run with no end and no live process is listed while the latest of its start and its output's last change is within since. (`runsReport`, `lastSign`, `endedOf`) |
| `MRNJN-B02` | Each run says its id, kind (`other` when none), name, command, who wrote it, session, agent, process, start, end, exit, summary, when its output last changed, and the stall its command gets. (`runsReport`) |
| `MRNJN-B03` | The state is closed: `ended` for a run with an end recorded (`died` when the monitor read it so); `died` for a process gone with no end; `ended` for a run recorded with no process and none found now; else `running`, or `stalled` when the monitor last read it so — and only a running or stalled run is alive. The outcome of an ended run is `passed` (exit 0), `failed`, `killed` (exit -1, a signal) or `unknown` (no exit). (`runsReport`, `outcomeOf`) |
| `MRNJN-B04` | A run recorded with no process is looked for in the process table, as the monitor does, before its state is said; the processes other runs hold are not taken. (`runsReport`, `liveProbe`) |
| `MRNJN-B05` | `monitor runs --json` writes the report alone on stdout; without `--json` it lists one line a run, or says none ran in the window. (`newMonitorRunsCmd`, `runsText`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MRNJN-E01` | `--since` is not a duration, or is negative. | The command fails naming the value. | A window guessed would hide runs or list them all. |
