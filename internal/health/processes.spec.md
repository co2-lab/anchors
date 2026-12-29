<!-- @anchors
  code: PRHLP
  updated_at: 2026-12-29
  layer: infra
-->
# ProcessHealth — the doctor says the project's processes past their age

> **Code**: `PRHLP`

## Overview

The doctor reads the system once and says each watched process of the project that lived past its
`max_age`, with its limits as they read on this machine; whether one stays over a memory or CPU
limit takes the monitor's ticks, and it is the monitor that closes. A project that declares no
`processes:` is told how to.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the configuration and the root | a loaded configuration and the project's folder, or neither | — | the doctor's caller |
| the process table | the system's, as the monitor reads it | one that cannot be read | this unit (`PRHLP-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `PRHLP-B01` | A project with no `processes:` is told, as an observation, how to name the processes it starts and their limits. (`checkProcesses`) |
| `PRHLP-B02` | Each watched process past its `max_age` is a warning with its age, its limits on this machine, its command and how to end it. (`checkProcesses`) |
| `PRHLP-B03` | A kind the monitor closes whose pattern is not anchored at the program is observed, with how to anchor it; one with `clear: never` is not. (`checkProcesses`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `PRHLP-E01` | The process table cannot be read. | Nothing is said of the processes running. | The diagnosis goes on with what it can read; the monitor, which reads the table on each tick, says when it cannot. <!-- @resilient: the monitor reports an unreadable process table on every tick --> |
