<!-- @anchors
  code: MCHNA
  updated_at: 2026-12-10
  layer: infra
-->
# Machine — the machine a limit is read against

> **Code**: `MCHNA`

## Overview

Reads the machine a run, a process or a limit is measured on: its CPUs, its physical memory and its
memory free for new work, on each system. A limit that depends on the machine (LMTSI) is read
against what this unit says.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the system | macOS, Linux, Windows; any other | — | this unit: on another system the memory is not read (`MCHNA-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `MCHNA-B01` | The machine's free memory is read on each system — what it can give without swapping on macOS, `MemAvailable` on Linux, the available physical memory on Windows —, and its total. (`FreeMemory`, `TotalMemory`, `parseVMStat`, `parseMeminfo`) |
| `MCHNA-B02` | The machine a limit is read against is its CPUs and its physical memory. (`This`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MCHNA-E01` | The system does not say its memory, or reading it fails. | The memory reads as 0, and the free memory as not read. | A limit on memory then reads against nothing and is not past; a number made up would warn or close in error. <!-- @resilient: a limit that reads no memory is said as not set by whoever reads it --> |
