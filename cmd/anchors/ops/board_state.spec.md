<!-- @anchors
  code: BRSTB
  updated_at: 2026-12-14
  layer: comando
-->
# BoardState — the board's state laid over the tickets, and the SLE

> **Code**: `BRSTB`

## Overview

Outside github mode, `anchors board --json` lays the board's state (CRDSS) over the tickets of the
queue and the issue files: each card's flow, column, stays, hold, last activity, question and
answer, and the cards that exist only in the state. A card waiting for a person shows in its
flow's attention column, with the column it waits in as its origin. From the events file (CRDEN)
the board gives, by kind of card, the percentiles of the days a card takes from its first doing
column to a final one resolving it as done — the SLE a portal ages cards against.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the state | as CRDSS writes it, or none | a broken one | the board: it lays nothing |
| the events | as CRDEN writes them, or none | — | this unit: no SLE without events |

## Effects

| Effect | Description |
| --- | --- |
| `BRSTB-B01` | A ticket the state holds takes its flow, column, since, stays, last activity, claimer, question and answer; a final column resolves it; a card only the state holds becomes a ticket. (`applyState`, `flowByID`) |
| `BRSTB-B02` | A card waiting for a person shows in the attention column with its column as origin, blocked by needs-user since its flag, its execution waiting for input. |
| `BRSTB-B03` | The SLE gives, by kind, the 50th, 85th and 95th percentiles of the days from a card's first entry into a doing column to its entry into a final column resolving it as done, and how many cards they read; with no such card there is none. (`sleOf`, `pct`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `BRSTB-E01` | The state file or the events file cannot be read. | The board is written without the state, or without the SLE. <!-- @resilient: the board still goes out with the backend's tickets; the doctor and the state's own reads report the broken file --> | One broken file must not take the board away. |

