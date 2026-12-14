<!-- @anchors
  code: OBHLT
  updated_at: 2026-12-14
  layer: infra
-->
# OutboxHealth — the doctor warns of card events the hook did not take

> **Code**: `OBHLT`

## Overview

A card event the hook does not take waits in `.anchors/outbox/` (CRDEN-B03). While it waits, the
system behind the hook has not seen it; the doctor says how many wait and what to check.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the configuration | events to a hook, or not | — | the configuration (FLWSO) |

## Effects

| Effect | Description |
| --- | --- |
| `OBHLT-B01` | With events to a hook and events waiting in the outbox, one Warn finding `events-waiting` says how many and what to check; with none waiting, or no hook, nothing is said. (`checkOutbox`) |
