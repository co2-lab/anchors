<!-- @anchors
  code: PIPEL
  updated_at: 2026-12-22
-->
# Pipeline — from the open pull request to the published version

> **Code**: `PIPEL`

What the MACHINE does. No step here is a typed command: everything fires on its own, from an open
pull request or a pushed tag.

It is the flow with the most awkward property: when it bars, whoever must act is not looking. So
every result that bars points back to whoever works.

## Assembly

### PIPEL-T01 — CI confronts the pull request

Fits: `ACCIP` (CI, which fires on `pull_request`)

Results:

- `ACCIP-O01` PR GREEN → `PIPEL-T02`
- `ACCIP-O02` STALE MAP → `PIPEL-T05`
- `ACCIP-O03` GATE FAILED → `PIPEL-T05`
- `ACCIP-O04` ISSUE LEFT BEHIND → `PIPEL-T05`

### PIPEL-T02 — the pull request is ready for review

The automatic confrontation passed. What is left is human, and not this flow's.

- `PIPEL-T03` (the pull request was approved and merged)

### PIPEL-T03 — merged into the target branch

- `PIPEL-T04` (the version tag was pushed)

### PIPEL-T04 — publish

Fits: `ACREL` (the release, which fires on the tag's push)

Results:

- `ACREL-O01` PUBLISHED → `PIPEL-T06`
- `ACREL-O02` FAILED → `PIPEL-T07`

### PIPEL-T05 — the ball is back with whoever works

The pipeline barred, and nobody is looking at it. Whoever opened the pull request has to act, and
the way back is the delivery flow: fix, and commit again.

> @terminal

### PIPEL-T06 — version published

> @terminal

### PIPEL-T07 — the tag exists and the release does not

The fix is to correct and tag again. Deleting the published tag would break whoever already
fetched it.

> @terminal
