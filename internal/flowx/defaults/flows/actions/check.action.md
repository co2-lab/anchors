<!-- @anchors
  code: ACHCK
  updated_at: 2026-12-22
-->
# Action: `anchors check` — confront what was written

> **Code**: `ACHCK`

Runs the gates over what changed (`--changed`) or over the whole project (`--all`).

An ACTION is a puzzle piece: it says what it does and which RESULTS it offers. The flow decides
where each result goes next. The action does not know what comes after it, which is what lets
more than one flow fit it.

## Command

    anchors check --changed <file>     incremental: what the change touched
    anchors check --all                the whole project

## Results

### ACHCK-O01 — PROMOTABLE: no blocking gate failed

Informative findings may stay open: they do not bar promotion. They do not go away on their own
either; they are where lives what the blocking gates do not confront.

### ACHCK-O02 — BARRED: a blocking gate failed

Each failing gate opens an issue. While a blocking gate is red the work does not move on, and
`done` must not go around it.

Suggests: fix what the verdict points at, or declare a waiver with its reason written down.

Both are legitimate, and each gate's verdict names its own way out. What it does NOT offer is the
third exit, closing the work anyway.

### ACHCK-O03 — JUDGMENT PENDING: a gate no script computes

`check` does not compute these: it marks the target `⏳` and queues it. The verdict is an AI's,
against the conformance points of the guide.

### ACHCK-O04 — OUTSIDE THE STRUCTURE: the target matches no layer

It neither passed nor failed: there was nothing to confront. Measured while writing this flow:
`check --changed internal/flowx/build.go` answered "is not governed by the Structure (matches no
layer in `layers:`) — nothing to confront".

It is a legitimate, actionable result: either the file belongs to a layer still to declare, or it
should not be there. Reading it as "passed" is the silence the gates exist to end.

### ACHCK-O05 — STALE MAP: the map is older than the files

`check` confronts the picture the map holds, and that picture aged. The work may be right and the
verdict wrong.

Suggests: `anchors map build`, then confront again.
