<!-- @anchors
  code: LDCMS
  updated_at: 2026-12-10
  layer: comando
-->
# LoadCommand — what the machine lends its runs, and who holds it

> **Code**: `LDCMS`

## Overview

A run that waits looks like a hang unless something says what it waits for. `anchors load` reads
the machine's leases (LDQUS) and shows the capacity, what is in use, the runs holding the machine
and the runs waiting, from every worktree and project on the machine.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the leases file | the queue's JSON, or none | a file that is not one | this unit: the read error |

## Effects

| Effect | Description |
| --- | --- |
| `LDCMS-B01` | The command shows the capacity and what is in use, each run holding the machine — project, task, level, cost, for how long, pid — and each run waiting, oldest first, marking those that waited past their limit; an idle machine shows a dash for each. (`printLoad`) |
| `LDCMS-B02` | With `--json` the capacity and what the runs hold — CPU and memory, used, running and waiting — are printed as JSON: what another machine's Anchors reads to place a run there (RMRNR). (`printLoadJSON`) |
| `LDCMS-B03` | With `--disk` the command says what the project holds on disk — the volume, the saved measure of its declared outputs and worktrees, and what is past a declared limit with its commands —; `--measure` walks the project and saves the measure first. Outside a project it is refused. (`runDisk`, DSKIX) |
| `LDCMS-B04` | With `--disk --clear` the command removes, guarded, the idle places the clearing plans and says what it removed and what it kept and why; `--dry-run` says it and removes nothing; `--auto` is the monitor's — only `clear: auto` items, only below `clear_below`, until above `warn_free`. A project with no `disk:` or no measure is refused, saying how to have one. (`runDiskClear`, `diskGuard`) |
| `LDCMS-B05` | With `--procs` the command says the machine — CPUs, memory, free memory —, the limits declared for it, each watched kind with its limits for this machine, and the project's watched processes with their age and memory, marking those past `max_age`. A project with no `processes:` is told how to declare. (`runProcs`) |
| `LDCMS-B06` | A place a process works in is in use however the path reaches it: the place is confronted by its real path, links resolved, as the system says a process's folder. (`diskGuard`) |

## Errors

none — a leases file that cannot be read is the command's error.
