<!-- @anchors
  code: JUDGE
  updated_at: 2026-12-22
-->
# Judge — the verdict no script computes

> **Code**: `JUDGE`

Some gates measure what no script knows: "does this screen decompose into atomic design?", "does
the spec describe behaviour and not implementation?". `check` does not compute them: it marks the
target `⏳` and queues it. An AI judges, against the guide's conformance points.

What the shape guarantees here is one thing, the one most forgotten: **reading the guide is the
only way to the verdict**.

## Assembly

### JUDGE-T01 — see what awaits judgment

Fits: `ACJPN` (`anchors judge --pending`)

Results:

- `ACJPN-O01` TARGETS WAITING → `JUDGE-T02`
- `ACJPN-O02` NOTHING WAITING → `JUDGE-T05`

### JUDGE-T02 — read the ruler that governs this target

Fits: `ACGDE` (`anchors guide <what governs it>`)

Go straight to the conformance points: they are the list to check. When the checklist is GROUPED
BY TARGET, apply only this layer's group and the group for every target: a point for a screen does
not apply to a model.

Results:

- `ACGDE-O01` RULER READ → `JUDGE-T03`
- `ACGDE-O02` GUIDE WITH NO CONFORMANCE POINTS → `JUDGE-T03`

### JUDGE-T03 — judge the target against EACH point

Do not return a sentence: return the REPORT, point by point. For each one, met, or the
non-conformance: what, WHERE (`file:line`), which point it breaks, and how to fix it.

That text becomes the issue's body. Without it, someone processes the target again later only to
find out what to fix, and the judgment is paid twice.

- `JUDGE-T04` (the report is written)

### JUDGE-T04 — record the verdict

Fits: `ACJVD` (`anchors judge --verdict`)

The stamp carries the target's revision: the verdict AGES when the target changes.

Results:

- `ACJVD-O01` PASSED → `JUDGE-T06`
- `ACJVD-O02` FAILED → `JUDGE-T06`
- `ACJVD-O03` WAIVED → `JUDGE-T06`

### JUDGE-T05 — nothing to judge

> @terminal

### JUDGE-T06 — verdict recorded

`check` runs again: the judgment gate has its answer, and the target goes back to the flow that
confronted it.

> @terminal
