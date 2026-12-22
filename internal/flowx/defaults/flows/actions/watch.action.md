<!-- @anchors
  code: ACWTC
  updated_at: 2026-12-22
-->
# Action: the WATCHER — turn "it changed" into "there is work"

> **Code**: `ACWTC`

Runs in the background after `anchors watch start`. On every file change it classifies the change
and QUEUES a task, with the suggested next step.

It neither executes nor calls an AI: that is the inversion. It only says there is work; whoever
works pulls it with `anchors next`.

It is the piece that closes the `worker` cycle on its own: when a task closes, the watcher already
queued the next one (spec → implement, feature → test). That is why nobody has to remember what
comes after.

## Trigger

    (any file changes)     while `anchors watch start` is running

## Results

### ACWTC-O01 — TASK QUEUED: the change became pending work

### ACWTC-O02 — IGNORED: the change asks for no work

A file outside the governed layers, or a change that does not alter what the map confronts.
