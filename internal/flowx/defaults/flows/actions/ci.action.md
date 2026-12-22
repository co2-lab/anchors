<!-- @anchors
  code: ACCIP
  updated_at: 2026-12-22
-->
# Action: CI — the confrontation nobody can skip

> **Code**: `ACCIP`

Fires on `pull_request`. The pre-commit can be bypassed (`--no-verify`); CI cannot. Its last steps
are Anchors over the project: is the map up to date, do the gates pass, did the check leave an
issue behind.

## Trigger

    pull_request        (the project's CI workflow)

## Results

### ACCIP-O01 — PR GREEN: it builds, the tests pass, the gates pass

### ACCIP-O02 — STALE MAP: the map does not reflect what the PR brings

The gates of this PR would confront an expired picture; the verdict may be wrong both ways.

Suggests: `anchors map build`, and commit the map with the change.

### ACCIP-O03 — GATE FAILED: a blocking gate failed in the full confrontation

### ACCIP-O04 — ISSUE LEFT BEHIND: the check opened a finding the PR did not close

The work is done and something stayed open. It is not the same as a red gate: the
confrontation passed and left a recorded pending item.

Suggests: treat what stayed, or say why it stays.
