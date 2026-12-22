<!-- @anchors
  code: ACNPL
  updated_at: 2026-12-22
-->
# Action: `anchors new plan` — write the plan file

> **Code**: `ACNPL`

Emits the plan's skeleton and writes it.

Writing it is an IRREVERSIBLE act of scope: as soon as the file exists in the plan layer, the
watcher detects it and QUEUES the first task. The machine starts moving.

That is why the user's approval comes BEFORE the file exists, not after.

## Command

    anchors new plan <Name> --out plans/<nnnn>-<name>.md

## Results

### ACNPL-O01 — PLAN SEEDED: the file exists and the line started

The watcher queued the first task ("specify"). From here the work flows through the queue, and the
`worker` flow does it.
