<!-- @anchors
  code: ENTRG
  updated_at: 2026-12-22
-->
# Delivery — from finished work to an open pull request

> **Code**: `ENTRG`

What whoever WORKS does after the tasks close. It goes as far as the pull request and stops
there: what comes after is the pipeline's, and has a flow of its own (`PIPEL`).

Two flows and not one because the owners differ: here a person (or an agent) decides, there a
machine does. Joining them would hide from whoever waits where the ball is.

The target branch is merged in BEFORE the pull request opens: what the other branch changed may
break what this one proved, and finding it here is cheaper than finding it in CI.

## Assembly

### ENTRG-T01 — commit the work

Fits: `ACPRC` (the pre-commit, which fires on its own)

Results:

- `ACPRC-O01` COMMIT PASSED → `ENTRG-T05`
- `ACPRC-O04` IGNORED → `ENTRG-T05`
- `ACPRC-O02` BARRED BY A GATE → `ENTRG-T02`
- `ACPRC-O03` BARRED FOR A MISSING MAP → `ENTRG-T04`

### ENTRG-T02 — fix what the gate pointed at

Fits: `ACHCK` (`anchors check --changed`)

Results:

- `ACHCK-O01` PROMOTABLE → `ENTRG-T01`
- `ACHCK-O02` BARRED → `ENTRG-T03`
- `ACHCK-O03` JUDGMENT PENDING → `ENTRG-T01` (the judgment informs here; the worker flow judges it)
- `ACHCK-O04` OUTSIDE THE STRUCTURE → `ENTRG-T01`
- `ACHCK-O05` STALE MAP → `ENTRG-T04`

### ENTRG-T03 — fix it, or declare the waiver

Fits: `ACWVR` (`anchors commit-msg -m "… [skip-<gate>@<CODE>: reason]"`)

Results:

- `ACWVR-O01` WAIVER ACCEPTED → `ENTRG-T01`
- `ACWVR-O02` WAIVER REFUSED → `ENTRG-T02`

### ENTRG-T04 — put the new file in the map

Fits: `ACMAP` (`anchors map build`)

Results:

- `ACMAP-O01` MAP UP TO DATE → `ENTRG-T01`
- `ACMAP-O02` STAMP LOST → `ENTRG-T01`

### ENTRG-T05 — merge the target branch in

Fits: `ACMRG` (`git merge <target>`)

Results:

- `ACMRG-O01` MERGED CLEANLY → `ENTRG-T07`
- `ACMRG-O02` CONFLICT → `ENTRG-T06`

### ENTRG-T06 — resolve the conflict

Resolve each file by what both sides MEANT. Commit the merge, then test it as if it had merged
cleanly.

- `ENTRG-T07` (every file resolved and the merge committed)

### ENTRG-T07 — run the tests the merge can break

Fits: `ACTSR` (`anchors test --changed <files the merge brought>`)

Results:

- `ACTSR-O01` PASSED AND INGESTED → `ENTRG-T08`
- `ACTSR-O02` FAILED → `ENTRG-T02`
- `ACTSR-O03` NOTHING TO RUN → `ENTRG-T08`
- `ACTSR-O04` NO SUITE DECLARED → `ENTRG-T08`
- `ACTSR-O05` PASSED, NOTHING INGESTED → `ENTRG-T08`

### ENTRG-T08 — confront the branch with the target's gates

Fits: `ACHCK` (`anchors ready`, which runs the target branch's gates over what the branch changed)

Results:

- `ACHCK-O01` PROMOTABLE → `ENTRG-T09`
- `ACHCK-O02` BARRED → `ENTRG-T02`
- `ACHCK-O03` JUDGMENT PENDING → `ENTRG-T09`
- `ACHCK-O04` OUTSIDE THE STRUCTURE → `ENTRG-T09`
- `ACHCK-O05` STALE MAP → `ENTRG-T04`

### ENTRG-T09 — review what the push sends

Fits: `ACPSR` (`anchors push-review`)

Results:

- `ACPSR-O01` APPROVED → `ENTRG-T10`
- `ACPSR-O02` FAILED → `ENTRG-T02`

### ENTRG-T10 — push and open the pull request

The work is committed, merged with its target, confronted and reviewed.

- `ENTRG-T11` (the pull request is open)

### ENTRG-T11 — the ball is with the pipeline

From here CI decides. The `PIPEL` flow says what happens.

> @terminal
