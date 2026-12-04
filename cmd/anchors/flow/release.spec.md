<!-- @anchors
  code: RLSAC
  updated_at: 2026-12-04
  layer: comando
-->
# ReleaseAndActions — the board's actions answered in the protocol anchors.board/v1

> **Code**: `RLSAC`

## Overview

An orchestrator acts on the board without knowing the backend: it claims work (`anchors next`),
hands back the work an agent holds (`anchors release`) and records a delivery (`anchors
deliver`). Each answers, with `--json`, in the protocol `anchors.board/v1` (BRDPS): the action,
the mode, the ticket it acted on, or none, and what the backend said; the text a person reads goes
to stderr. Who decides stays where it was: the claim pipeline hands the work in github mode, and
an agent only asks.

`anchors release` hands back the work this agent holds. In the local queue it is the task named,
which becomes pending and of no one. In github mode it is the card this agent holds, released by
the ownership comment the pipelines already write (`anchors-owner: (liberado) — <reason>`).

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the target | a task id in the local queue; in github mode nothing, or the number of the card the agent holds | a task another worker holds, a card another number | this unit: refuses, naming the holder or the card held |
| the reason | any text | an empty reason | this unit: refuses (`RLSAC-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `RLSAC-B01` | In the local queue `release` turns the task its holder names back to pending, of no one; a task another worker holds, or one not claimed, is refused. (`releaseTask`) |
| `RLSAC-B02` | In github mode `release` writes `anchors-owner: (liberado) — <reason>` on the card this agent holds, and answers it free; a number other than the card held, or no card held, is refused. (`releaseCard`) |
| `RLSAC-B03` | `next --json` answers the claim: the ticket claimed — the local task, or the GitHub card held by the agent — or none, and the preference asked with whether it was honored. (`claimAction`, `ticketOfCard`, `preferredCard`) |
| `RLSAC-B04` | `deliver --json` answers the delivery: where it was recorded — the record file, or the card it was posted on, with its ticket —, and the unit and stage. |
| `RLSAC-B05` | `next --only <work>` claims that work or nothing: in the local queue every other pending task is left as it is, and when the asked one cannot be claimed the answer's `refusal` says why — held by another worker, of a frozen part, or not in the queue —; in github mode the claim is asked strictly (BRCRB-B10), an agent holding another card is refused before asking, and the reason is read from the run (BRCRB-B11). `--only` and `--prefer` together are refused. (`localRefusal`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `RLSAC-E01` | `release` with no reason, or in the local queue with no task named. | Refused before anything moves, saying what is missing. | Whoever takes the work next reads why it came back. |
