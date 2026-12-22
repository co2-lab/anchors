<!-- @anchors
  code: ACDON
  updated_at: 2026-12-22
-->
# Action: `anchors done` — close the task

> **Code**: `ACDON`

Moves the claimed task to the history (`.anchors/done/`).

## Command

    anchors done <id>

## Results

### ACDON-O01 — CLOSED: the task went to the history

Saving the artifact already made the watcher queue the NEXT step (spec → implement, feature →
test). The cycle sustains itself: nobody has to remember what comes after.

### ACDON-O02 — NO ID: the action does not know what to close

Measured: with no `<id>` the action fails asking for the identifier or a filter (`--file`,
`--kind`, `--all`). Closing the wrong task is worse than closing none: the queue would start to
lie.
