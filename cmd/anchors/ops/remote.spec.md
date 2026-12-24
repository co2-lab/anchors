<!-- @anchors
  code: RMTEO
  updated_at: 2026-12-23
  layer: comando
-->
# Remote — run a project's command on another machine you keep, and bring its reports back

> **Code**: `RMTEO`

## Overview

`anchors remote list` says each machine the user declares (RMRNR), its role, and whether it answers
with its Anchors version. `anchors remote run <machine> -- <anchors args>` sends HEAD there, runs
the command, and brings back the reports the project's suites declare (`tests:` and `mutation:` —
junit, lcov, report) that the run changed, each with the command that ingests it placed at the
commit sent (`anchors ingest … --ran-at <sha>`, NGSTI-B24).

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the machine | a name the user's file declares | another | this unit: refuses, naming the declared (`RMTEO-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `RMTEO-B01` | `remote list` says each machine, its role, its ssh destination and the first line of its `anchors --version`, or that it is unreachable. (`newRemoteListCmd`) |
| `RMTEO-B02` | `remote run` brings back the declared reports the run changed, each with the ingest command and flag that fits it — `--junit`, `--lcov`, `--mutation` — at the commit sent: a suite's lcov brought with its JUnit in one command with both, and brought alone with `--partial`, `--whole` named for a whole run; a run that ends non-zero fails the command, naming the exit. (`newRemoteRunCmd`, `declaredReports`, `ingestFlag`, `ingestLines`) |
| `RMTEO-B03` | `remote run` says what the run left there — the commits it made and where `--bring` fetched them, what it left uncommitted, the files it changed in files mode and where `--bring-files` copied them —; `--role` places the run on the machine of that role with the most CPUs free, `--sync` brings a files-mode workspace in step. (`printArrival`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RMTEO-E01` | The machine named is not declared. | The command fails naming the declared machines. | A run sent nowhere is a run nobody measured. |
