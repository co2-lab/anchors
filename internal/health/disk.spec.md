<!-- @anchors
  code: DSHLD
  updated_at: 2026-12-10
  layer: infra
-->
# DiskHealth — the doctor says what the project holds on disk past its limits

> **Code**: `DSHLD`

## Overview

The doctor reads the saved disk measure and the live free space, and says what is past a limit
the project declared in `disk:`, with a command for each place that can go. A project that
declares nothing is told once how to declare it; its free space is still watched.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the configuration and the root | a loaded configuration and the project's folder, or neither | — | the doctor's caller |
| the saved measure | as Disk (DSKIX) writes it, or none | one that does not parse | this unit (`DSHLD-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `DSHLD-B01` | A project with no `disk:` is told, as an observation, that only the volume's free space is watched, and how to name what its stack writes. (`checkDisk`) |
| `DSHLD-B02` | A project that declares `disk:` and has no measure saved is told how to measure. (`checkDisk`) |
| `DSHLD-B03` | Each limit past is a warning with what was measured, the commands for the places that can go, and how long ago the measure was taken. (`diskFindings`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `DSHLD-E01` | The volume cannot be read, or the saved measure does not parse. | The doctor says only whether `disk:` is declared, or reads the measure as none and says how to measure. | A diagnosis does not stop on a measure that broke: it says what it still knows, and the way to measure again. <!-- @resilient: the doctor reports what it could not read as a finding — the undeclared observation or the unmeasured one — and that finding is the record --> |
