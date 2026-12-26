<!-- @anchors
  code: LDQUS
  updated_at: 2026-12-25
  layer: infra
-->
# LoadQueue — the machine's runs admitted by what they cost

> **Code**: `LDQUS`

## Overview

A run states what it costs in CPUs and memory (LDOAA), and starts when that fits in what the
machine has free. The leases of every run on the machine — every worktree, every project — live in
one file (`~/.anchors/load/leases.json`, or `$ANCHORS_LOAD_DIR`), under a lock, so the processes see
each other. A light run passes while a heavy one holds most of the machine. A run that waited past
its limit stops the admission of every run that came after it until it fits, so a stream of light
runs never starves a heavy one. A lease whose process died is reclaimed.

The capacity is the machine's CPUs and memory minus a reserve left to whoever uses it: one CPU, and
2 GB or a quarter of the memory, whichever is less. `$ANCHORS_LOAD_CAPACITY` (`cpu=8,memory=16GB`)
sets it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a request | a project, a task, a level, its cost and its wait limit | — | the caller |
| the leases file | the JSON this unit writes; none | a file that is not one | this unit: an error, and the caller runs at once |
| `$ANCHORS_LOAD` | `off`, `0`, `false` turn the queue off for the process and its children — a class's slot is still held —; `try` leaves a full class at once; `wait` | — | the commit hook sets it; `--queue` sets it |
| `~/.anchors/machine.yaml` | `queue.classes.<class>`: mode, slots, after, cpu, memory | another key, class, mode or limit | this unit: an error naming it (`LDQUS-E01`) |
| `$ANCHORS_LOAD_CAPACITY` | `cpu=<n>,memory=<size>`, either part | another key | this unit: the machine's detected capacity |

## Effects

| Effect | Description |
| --- | --- |
| `LDQUS-B01` | A run starts when its cost fits in CPU and in memory beside the leases; with nothing running it starts whatever its cost, so a run costlier than the machine runs alone; an unread memory does not bound the queue. (`Admit`, `Used`) |
| `LDQUS-B02` | A run that waited past its limit stops the admission of every run that came after it, and starts once it fits; within its limit it holds no one. |
| `LDQUS-B03` | The queue admits a project that declares `load:`, unless `$ANCHORS_LOAD` turns it off or the run is in CI and `load.ci` is not set. (`Enabled`) |
| `LDQUS-B04` | The capacity is the machine's CPUs and physical memory minus the reserve, or what `$ANCHORS_LOAD_CAPACITY` says; sizes are written in the largest unit they reach. (`MachineCapacity`, `ParseCapacity`, `Size`, `totalMemory`) |
| `LDQUS-B05` | Runs share the machine's leases through one file under a lock: a run that does not fit is recorded as waiting and says, then every 30 seconds, what holds the machine; a released lease admits it. (`Acquire`, `Read`, `Sorted`, `Dir`) |
| `LDQUS-B06` | A lease or a waiter whose process died is dropped at the next read under the lock. |
| `LDQUS-B07` | The machine's queue tells seven classes of command apart — check, map-build, test, mutation, verify, board, tool —, each with a mode in `~/.anchors/machine.yaml` (beside the leases' folder): `never` when not given, `always` or `auto`, and its slots (1 when not given); an `auto` class names when a run turns heavy (`after`, `cpu` in percent of one core, `memory`). A file that names an unknown class, mode or limit, or an `auto` class with no limit, does not load, naming what to write. (`Classes`, `MachineConfig`, `ClassRule`, `MachineFile`, `LoadMachine`, `SaveMachine`, `Rule`, `validate`, `Thresholds`) |
| `LDQUS-B08` | A command of an `always` class takes one of its slots before it starts; with them all held — by the class's heavy runs and by the runs of the class that waited longer — it is recorded as waiting and says, then every 30 seconds, the class, the project and command holding it, since when, its pid and how many more wait; a released slot admits it. (`AcquireClass`, `tryClass`, `AdmitClass`, `fullOf`, `waitingLine`) |
| `LDQUS-B09` | A command of an `auto` class starts at once, light, and is measured every two seconds: once it ran past `after`, or its process tree — the process and every one under it, as `ps` says — is above `cpu` or `memory`, it turns heavy, takes the class's slot and says so; the next runs of the class wait behind it. (`watchHeavy`, `heavyBecause`, `treeUsage`, `sumTree`) |
| `LDQUS-B10` | How a command meets a full class is `$ANCHORS_LOAD` (`--queue`): `wait`, the default; `try`, which leaves at once — recording no waiter — with the class, the run holding it and how many wait, as one JSON line (`anchors:queue: full`), exit 75; `off`, which runs at once holding its slot all the same, as the commit hook's commands do. A slot taken inside a running command (a gate's tool) waits even under `try`; a class a parent process holds is not waited for; a `never` class neither waits nor leaves. (`QueueMode`, `ErrFull`, `Full`, `Holder`, `ExitFull`, `held`, `markHeld`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `LDQUS-E01` | REF[LDQUS-B07]: the machine's file does not read, or says what the queue does not know | — <!-- @resilient: the command says the queue could not be read and runs at once (LDOAX, the root command); `anchors machine queue` and the doctor name the file --> | The queue spaces runs out; it must not stop them. |

A leases file that cannot be locked or read lets the run start at once, saying so (LDOAX): the queue
spaces runs out, it must not stop them.
