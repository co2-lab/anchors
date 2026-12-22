<!-- @anchors
  code: PSTNE
  updated_at: 2026-12-22
  layer: comando
-->
# PositionCommand — `anchors position`, where the work on these files stands now

> **Code**: `PSTNE`

## Overview

`anchors position [file...]` reads the map, the newer of the last checks, git's commit dates, the
journal and the flows, and prints the position of the files (`PSTNA`): in text for whoever works,
as `anchors.position/v1` with `--json` for whoever shows the work.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the files | paths relative to the root or absolute inside it; none for the branch's | — | this unit normalizes them |
| `--base` | a branch or commit | — | git |

## Effects

| Code | Effect |
| --- | --- |
| `PSTNE-B01` | The files given, made relative to the root with forward slashes; with none, the files the branch changed since it left `--base` (the remote's default branch, else `main`) and those not yet tracked. (`branchFiles`) |
| `PSTNE-B02` | The position is computed from the map, the newer of the two last checks, the commit dates, the journal and the flows, and carries `--card`, the branch and the commit. (`positionInputs`) |
| `PSTNE-B03` | With `--json`, `anchors.position/v1`; in text, the step with its exits (only the steps' names when several share the command), and per unit what the map is behind on, a check older than a change, what bars, what was waived, what waits, a spec after its code, and the files outside the map; with no file, it says how to name them. (`printPosition`) |
| `PSTNE-B04` | With `--card`, the card's marks are read and carried; the spec's last commit message is read to say whether a spec after its code was declared, and the text asks for the marker when it was not. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `PSTNE-E01` | The project root cannot be resolved. | The command fails with the error. | There is nothing to compute the position of. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
