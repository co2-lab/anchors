<!-- @anchors
  code: CRDEN
  updated_at: 2026-12-14
  layer: infra
-->
# CardEvents — what happens to the board's cards, where the project says

> **Code**: `CRDEN`

## Overview

Every change to a card — created, moved, claimed, released, worked on, flagged, asked, answered —
is an event (`anchors.event/v1`), recorded where `workflow.events.store` says: appended to
`anchors.events.jsonl` (`files`), handed to a command's standard input or POSTed to a URL
(`hook`), or both. The board's current state is kept apart (CRDSS); an event is the history a
timeline, a cycle time or a flow diagram is read from. Each event names the project it happened
in — the repository's remote and the branch.

A hook that does not take an event loses nothing: the event waits in `.anchors/outbox/` and is
handed again, in order, before the next one.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the destination | `files`, `hook`, both, or none | — | the configuration (FLWSO) |
| the hook | a command, or a URL answering 2xx | one that fails or does not answer | this unit: the event waits in the outbox |

## Effects

| Effect | Description |
| --- | --- |
| `CRDEN-B01` | With no destination nothing is recorded; with `files` each event is a JSON line appended to anchors.events.jsonl, carrying its protocol, time and project. (`Emit`, `Path`) |
| `CRDEN-B02` | With `hook` each event is handed to the command's standard input, or POSTed to the URL. |
| `CRDEN-B03` | An event the hook does not take waits in the outbox, and the next emit hands what waits, in order, before the new one; the failure is returned to be said. |
| `CRDEN-B04` | The events file is read oldest first, skipping a line that does not parse; a project with none has none. (`Read`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CRDEN-E01` | REF[CRDEN-B03]: a hook that fails keeps the events in the outbox and the failure is said | — | — |
