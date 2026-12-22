<!-- @anchors
  code: ACRVP
  updated_at: 2026-12-22
-->
# Action: `anchors review --pending` — see what is to review

> **Code**: `ACRVP`

A gate that declares `review:` marks its targets TO REVIEW, apart from how it measures. A target
stays to review until a review is recorded at its current revision; a change to it makes the
review due again.

## Command

    anchors review --pending [--gate <g>]

## Results

### ACRVP-O01 — TARGETS TO REVIEW: each comes with the gate and the question

### ACRVP-O02 — NOTHING TO REVIEW: every target has a review at its current revision
