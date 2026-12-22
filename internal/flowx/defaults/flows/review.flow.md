<!-- @anchors
  code: REVIS
  updated_at: 2026-12-22
-->
# Review — confront what was delivered, from the outside

> **Code**: `REVIS`

The gates check what is DECLARABLE. What is left over shows up only to whoever attacks from the
outside: mutating the rule, running with edge input, reading the delivery's decisions and asking
whether each was the user's to take.

The review starts from the delivery record (`anchors deliver`), which is what gives it scope. It
informs and never blocks; what it finds becomes an issue, and each finding a failing test and a
fix, or a dismissal with its reason.

## Assembly

### REVIS-T01 — see what is to review

Fits: `ACRVP` (`anchors review --pending`)

Results:

- `ACRVP-O01` TARGETS TO REVIEW → `REVIS-T02`
- `ACRVP-O02` NOTHING TO REVIEW → `REVIS-T06`

### REVIS-T02 — read the delivery and the ruler

Fits: `ACGDE` (`anchors guide review`)

Read the delivery record first: the intent says what to check, the decisions say where someone
chose alone, the uncovered say what is already known not to be proved.

Results:

- `ACGDE-O01` RULER READ → `REVIS-T03`
- `ACGDE-O02` GUIDE WITH NO CONFORMANCE POINTS → `REVIS-T03`

### REVIS-T03 — attack the target

Mutate the rule and see whether a test fails. Run it with the input the spec does not mention.
Confront each declared decision with the spec: was it the writer's to take?

- `REVIS-T04` (the attack is done and its report written)

### REVIS-T04 — record the review

Fits: `ACRVW` (`anchors review <target> --gate <g> --by <who>`)

Results:

- `ACRVW-O01` REVIEWED, NOTHING FOUND → `REVIS-T05`
- `ACRVW-O02` REVIEWED WITH FINDINGS → `REVIS-T07`

### REVIS-T05 — reviewed, nothing found

The review holds until the target changes.

> @terminal

### REVIS-T06 — nothing to review

> @terminal

### REVIS-T07 — reviewed with findings

The issue is open with the report. Each finding becomes a failing test and its fix, or is
dismissed with the reason written in the issue.

> @terminal
