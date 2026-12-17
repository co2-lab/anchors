<!-- @anchors
  code: HSTRY
  updated_at: 2026-12-17
  layer: comando
-->
# History — the CI's results commit by commit

> **Code**: `HSTRY`

## Overview

`anchors history` reads, along a branch's first-parent history, the result the CI kept of each
commit — the git note `anchors check --publish` writes, in the ledger the project declares
(`ledger:`) or in origin. A gate's history is its counts commit by commit, and its findings when
asked.

The history lives in the notes, keyed by commit: no file of the project grows with it, and two
branches never merge it — a merge brings the other branch's commits, and their notes with them.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `--ref` | a branch, a tag or a commit | a name that resolves to no commit | this unit: refused, saying what to give |
| `--gate` | any gate's name | — | a commit where the gate did not run says so |
| the notes | notes `check --publish` wrote | a note this binary cannot read | this unit: left out |

## Effects

| Effect | Description |
| --- | --- |
| `HSTRY-B01` | The history is the notes of the last `--limit` first-parent commits of `--ref`, newest first; a commit with no note is left out. (`readHistory`) |
| `HSTRY-B02` | With `--gate`, each entry holds that gate's counts alone, and with `--findings` its findings at that commit and how many the note left out. |
| `HSTRY-B03` | The notes are fetched from the ledger, or origin, before they are read. (`newHistoryCmd`) |
| `HSTRY-B04` | Printed, each commit is a line — its short hash, when it was checked, passed or not, and the failures, divergences and pendings —, the gate's findings under it; with no note at all it says how the CI keeps them. `--json` writes the contract `anchors.history/v1`. (`printHistory`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `HSTRY-E01` | A `--ref` that names no commit. | Refused, saying to give a branch, a tag or a commit. | A history of nothing would read as no commit ever checked. |
| `HSTRY-E02` | The configuration does not load. | The command fails naming the cause. | The ledger is declared there. |
| `HSTRY-E03` | A note that does not read as a check's result. | It is left out and the rest listed. <!-- @resilient: one unreadable note must not hide the others --> | A note from another tool or a later format says nothing this binary can show. |
