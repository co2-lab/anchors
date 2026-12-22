<!-- @anchors
  code: ACRVW
  updated_at: 2026-12-22
-->
# Action: `anchors review` — record a review of a target

> **Code**: `ACRVW`

Records who reviewed a target for a gate, at the target's current revision. Reviews inform; they
never block. `--by` names who reviewed (`human:<name>`, `agent:<vendor>/<model>`).

`--findings` is the whole report: each finding with what, WHERE (`file:line`) and why. It opens an
issue, the way a failing judgment does, and each finding then becomes a failing test and a fix, or
is dismissed with its reason in the issue.

## Command

    anchors review <target> --gate <g> --by <who>
    anchors review <target> --gate <g> --by <who> --findings "<report>"

## Results

### ACRVW-O01 — REVIEWED, NOTHING FOUND: the review holds until the target changes

### ACRVW-O02 — REVIEWED WITH FINDINGS: the issue is open with the report
