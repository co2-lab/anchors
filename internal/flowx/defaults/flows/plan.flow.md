<!-- @anchors
  code: PLANO
  updated_at: 2026-12-22
-->
# Plan — from the scope to the file

> **Code**: `PLANO`

The flow with an explicit GOLDEN RULE, and it exists because writing the file already starts the
machine: the watcher detects the plan and queues the first task.

The guide says it in capitals: do not write the file to show how it looks and ask afterwards. As a
flow, that stops being discipline: `PLANO-T01` has no exit to `PLANO-T03`. The file is reached only
through the approval.

## Assembly

### PLANO-T01 — draft the scope IN THE CONVERSATION

Fits: `ACGDE` (`anchors guide plan`)

With the user, draft IN TEXT: the goal, the reason, the LIST of specs that are born or change, the
phases, what is out of scope, and the definition of done. No file yet.

Results:

- `ACGDE-O01` RULER READ → `PLANO-T02`
- `ACGDE-O02` GUIDE WITH NO CONFORMANCE POINTS → `PLANO-T02`

### PLANO-T02 — iterate until the user APPROVES

The scope is the user's, not the writer's. Iterating here is cheap; iterating after the line
started costs a round of queued work over the wrong decision.

- `PLANO-T01` (the user asked for a change)
- `PLANO-T03` (the user APPROVED the scope)

### PLANO-T03 — write the plan file

Fits: `ACNPL` (`anchors new plan`)

Results:

- `ACNPL-O01` PLAN SEEDED → `PLANO-T04`

### PLANO-T04 — the line started

The watcher queued the first task. From here the work flows through the queue.

> @terminal
