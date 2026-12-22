<!-- @anchors
  code: DCLRA
  updated_at: 2026-12-22
  layer: apoio
-->
# Declare — what the agent declares because nothing can deduce it

> **Code**: `DCLRA`

## Overview

Most of where the work stands is deduced: the journal, the map, the last check. Some of it only the
one who works knows: that a spec rule changed to match the code on purpose, that a turn fixes what
a check said, that a step with no machine evidence — a prototype a person approved — was done. This
unit reads the first two as commit-message markers, in the waiver's form, and keeps the third as
marks, one file per event under `anchors.marks.d/`.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a commit message | any text | — | this unit names what reads as a marker and is not one |
| a mark | a card, a step of the process, a state, who | a step the process does not know | `FLWOX` refuses it |

## Effects

| Code | Effect |
| --- | --- |
| `DCLRA-B01` | A message's markers are `[spec-follows-code@<CODE>: why]`, the code a unit's or a rule's, and `[fix-turn]` or `[fix-turn: what the check said]`; the journal keeps each as `kind@CODE` or `kind`, never the reason. (`Markers`, `Marker.String`, `Writes`) |
| `DCLRA-B02` | A message's markers that would not do what they say are named: one that reads as a marker and is not, a spec-follows-code with no why, and one whose code — or its unit's — no file of the map carries, when the map is known. (`Problems`) |
| `DCLRA-B03` | A message declares that a unit's spec follows its code when a spec-follows-code names the unit or one of its rules. (`Declares`) |
| `DCLRA-B04` | A mark is written as one file of its own under `anchors.marks.d/`, with its protocol, an id that sorts in the order marks were made, and when; marks are read oldest first, of one card or all, and the newest of each card's step is its state. (`Write`, `Read`, `Latest`) |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `DCLRA-E01` | A file under `anchors.marks.d/` does not read as a mark, or cannot be read. | Reading fails naming the file. | A mark lost in silence would let a step read as never done. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
