<!-- @anchors
  code: JRNLE
  updated_at: 2026-12-22
  layer: comando
-->
# JournalCommand — `anchors journal`, the runs of Anchors' commands here

> **Code**: `JRNLE`

## Overview

`anchors journal` lists the events the journal keeps (`JRNLA`): in text, the latest runs with
their result, duration, steps and session; in `--json`, `anchors.journal/v1` after a cursor, for a
reader that keeps its own history. `--where` names the folder.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `--since` | the id of a run, or empty | — | `JRNLA` |
| `--limit` | 0 or more | — | this unit: 0 lists all |

## Effects

| Code | Effect |
| --- | --- |
| `JRNLE-B01` | In text, the newest runs up to the limit, oldest first, each with ✓ or ✗, its time, command, duration, steps and session, each gate that blocked under it, and the cursor; with no run, it says so and names the folder. |
| `JRNLE-B02` | With `--json`, `anchors.journal/v1`: the runs after `--since`, the oldest up to the limit, and the cursor of the last one listed. |
| `JRNLE-B03` | With `--where`, only the journal's folder. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `JRNLE-E01` | The project root cannot be resolved, or a run file in the journal exists and cannot be read. | The command fails with the error; a missing folder is an empty journal, not an error. | A listing that skipped a run it could not read would move the reader's cursor past it in silence. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
