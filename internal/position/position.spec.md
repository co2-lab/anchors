<!-- @anchors
  code: PSTNA
  updated_at: 2026-12-22
  layer: apoio
-->
# Position — where the work on some files stands now, computed

> **Code**: `PSTNA`

## Overview

Whoever shows the work asks, of a card or a branch, "where is it, and what holds it". This unit
answers for some files, computing on each call from the map, the last check, git and the journal,
and storing nothing: the step the latest run on them was the work of and its exits, and per unit,
what is stale, what bars, what was waived, what waits for judgment, and a spec committed after its
code. `anchors.position/v1`.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the files | paths relative to the root, with forward slashes | — | `PSTNE` normalizes them |
| the commit dates | ISO dates in one zone, comparable as text | — | `gitmeta` |

## Effects

| Code | Effect |
| --- | --- |
| `PSTNA-B01` | The position names its protocol, when it was computed, the files and the flows' fingerprint; each file the map has a node with a code for belongs to that code's unit, in the order the files came, and the rest are outside the map. (`Compute`) |
| `PSTNA-B02` | A unit's file whose content's revision differs from its node's is one the map is behind on. |
| `PSTNA-B03` | With a last check, a unit says when it ran, whether one of its files changed after it, and of the check's findings on its files: those a waiver spared, with the gate, file and who; how many judgments wait; how many bar and how many inform, by gate, most first; passes and skips count for nothing. With no check, nothing is said of it. |
| `PSTNA-B04` | A unit whose newest spec was last committed after its newest code says so, naming both and their dates; with either missing or undated, nothing. |
| `PSTNA-B05` | The step is the one of the newest journal run that names steps and was given one of the files: each candidate with its title, flow and exits, and the run, command, result and time; with no such run, no step. |
| `PSTNA-B06` | `protocols/anchors.position.v1.schema.json` names every field a position writes. |
| `PSTNA-B07` | Where the work in a worktree was is the step of its newest journal run that names steps; when the same command serves several flows, only the candidates in the flow the newest earlier run there was in are kept; with no run, nothing. (`Where`) |
| `PSTNA-B08` | Where a result of a command takes the work is, from each step the command is the work of — only those in the flow the work was last in, when an earlier run tells —, the exit that result takes, with the titles. (`Next`) |
| `PSTNA-B09` | A position carries the newest mark of each of the card's steps; a spec after its code is declared when the spec's last commit message says spec-follows-code for the unit. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `PSTNA-E01` | The map or the commit dates are missing. | Every file is outside the map with no map; with no dates, no unit says its spec came after its code. Nothing fails. @resilient: the part that could not be read is absent from the answer, and the reader sees it absent | A position must answer with what is known, and say nothing of what it could not read. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
