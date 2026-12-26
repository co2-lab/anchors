<!-- @anchors
  code: MCQUM
  updated_at: 2026-12-25
  layer: cli
-->
# Machine queue — `anchors machine queue`, the queue of the machine's heavy commands

> **Code**: `MCQUM`

## Overview

Agents and sessions of many projects run their heavy commands on one machine, and they fought
over it: a check, a map build, a test suite and a gate's scanners from several projects at once
took the load of a ten-core machine to 472 (reported from a project). The machine's queue (LDQUS)
spaces them out by class of command, whatever project runs them; this command shows and sets it.

The rules are the machine's, not a project's: they live in `~/.anchors/machine.yaml`, beside the
leases every project's runs share, and no `anchors.yaml` changes them.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a class | check, map-build, test, mutation, verify, board, tool | another name | LDQUS: refused, naming the classes |
| `--mode` | always, auto, never | another word | LDQUS: refused |
| `--after`, `--cpu`, `--memory` | a duration, a percent of one core, a size | another form | LDQUS: refused, naming the form |

## Effects

| Effect | Description |
| --- | --- |
| `MCQUM-B01` | `anchors machine queue` shows each class with its rule, how many of its slots are held, and each run of it — project, command, light or holding a slot, for how long, pid — and each run waiting; `--json` writes the same as `anchors.queue/v1` (`protocol`, `file`, `classes` with `class`, `rule`, `holders`, `running`, `waiting`). (`newMachineQueueCmd`, `queueView`, `printQueue`, `queueClass`, `queueRun`, `queueDoc`) |
| `MCQUM-B02` | `anchors machine queue set <class>` changes only the flags given of the class's rule and writes the file, saying the rule as it now reads; `clear <class>` takes the rule off, so the class does not queue. A rule the queue does not accept is refused and nothing is written. (`newMachineQueueSetCmd`, `newMachineQueueClearCmd`, `ruleText`, `newMachineCmd`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MCQUM-E01` | REF[MCQUM-B02]: a rule the queue does not accept | — <!-- @resilient: refused before writing, naming the key and its form --> | — |
| `MCQUM-E02` | The machine's file or the leases do not read. | The command fails naming the file. <!-- @resilient: the error says the file; `anchors doctor` reports it too --> | A queue shown wrong is worse than none. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
