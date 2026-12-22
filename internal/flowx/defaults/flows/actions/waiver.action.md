<!-- @anchors
  code: ACWVR
  updated_at: 2026-12-22
-->
# Action: declare a waiver — what is spared, on the record

> **Code**: `ACWVR`

A waiver goes in the commit message, beside the why of the change: `[skip-<gate>@<CODE>: reason]`.
It is how work honestly moves past a gate it cannot satisfy here: a gate that needs a device, a
service or a long run this machine does not have, measured in a project with visual regression,
mutation and a cloud emulator.

The reason is the point: whoever reads the change must see what was not measured, and why.
`anchors commit-msg -m` checks the message in a second, with no gate run.

## Command

    anchors commit-msg -m "<type>(<scope>): what changed [skip-<gate>@<CODE>: reason]"

## Results

### ACWVR-O01 — WAIVER ACCEPTED: the marker names a declared gate and a code the map carries

### ACWVR-O02 — WAIVER REFUSED: the marker would spare nothing

A marker read as nothing, a gate the project does not declare, a code no file carries, or no
reason after the colon. Committing with it would leave the gate failing and the reader believing
it was spared.

Suggests: `anchors guide waivers`, and fix the marker.
