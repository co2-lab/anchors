<!-- @anchors
  code: CRDSA
  updated_at: 2026-12-25
  layer: comando
-->
# CardCommands — `anchors move`, `anchors answer`, and the queue's steps in the board's state

> **Code**: `CRDSA`

## Overview

`anchors move <card> <column|transition>` moves a card along its flow when the flow allows it
(FLMVE), writing the move into the board's state (CRDSS) and recording it where
`workflow.events` says (CRDEN). `anchors answer <card> --text` records a person's answer to the
question a card holds: the card no longer waits for a person, and whoever works it next promotes
the answer to a rule and closes it with `anchors decided`. The queue's own steps — `anchors next`
claiming a task, `anchors done` closing it — are written into the state too, so the board shows
where every card is.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the card | an id of the state, the queue or an issue file | none of them | this unit: refused naming `anchors board --json` |
| `--as` | agent, human | anything else | this unit: refused |
| `--text` | the answer | empty | this unit: refused |

## Effects

| Effect | Description |
| --- | --- |
| `CRDSA-B01` | A move the flow allows is written into the state — the card's column, its stays, its last activity, the claim a claiming column takes and a move with `release-claim` or a column without claims releases, whoever implemented it — and recorded as events; it prints the move, or writes it as JSON. (`applyTransition`, `printTransition`, `newTransitionCmd`) |
| `CRDSA-B02` | A move the flow refuses changes nothing, prints every requirement that does not hold — or writes them as JSON —, and exits 5. (`ExitTransitionRefused`) |
| `CRDSA-B03` | An answer is kept on the card with who gave it and when, the card no longer waits for a person, and the answer and the end of the wait are recorded as events; `--json` writes the card's answer. (`newAnswerCmd`) |
| `CRDSA-B04` | A card is found in the state, else among the queue's tasks and the issue files; a card the state does not hold yet is written in the column its backend puts it in, or where its flow has cards of its kind born. (`findCard`, `cardState`) |
| `CRDSA-B05` | A task the queue claims enters the column its flow's first claiming move takes it to, claimed by the worker; a task the queue closes moves to the flow's column that resolves it as done. (`recordQueueStep`, `recordDone`, `flowOf`) |
| `CRDSA-B06` | Outside github mode an escalation is a card of the state, or a question on the card named, waiting for a person when it is a decision. (`escalateLocal`) |
| `CRDSA-B07` | A card of the progress file (`progress:<id>`) is not moved on the board: its state is the file's, and the refusal names the `anchors progress` command that moves it; nothing is written to the board's state. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CRDSA-E01` | The card is none the project holds, `--as` is neither agent nor human, the answer is empty, or the card holds no question. | The command fails naming the cause and how to find the card or ask the question. | A move or an answer on a card nobody can find would be recorded nowhere. |
| `CRDSA-E02` | The events cannot be recorded (a hook that fails). | The change stays written and the failure is said. <!-- @resilient: the state is the truth and holds the change; the events wait in the outbox (CRDEN-B03) and the warning is printed --> | The state already holds the change; losing it for an unreachable hook would undo work that happened. |
