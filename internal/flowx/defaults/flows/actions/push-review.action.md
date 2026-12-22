<!-- @anchors
  code: ACPSR
  updated_at: 2026-12-22
-->
# Action: `anchors push-review` — review what a push sends

> **Code**: `ACPSR`

Records the review of the commits a push sends, in the file the project names (`REVIEWS.md` by
default), and commits it. With `push_review.required`, the pre-push hook refuses a commit no
review covers, or whose latest review failed; with `push_review.require_judgment`, also one that
reaches a judgment gate no verdict answers.

`anchors guide review` is the ruler for the review itself.

## Command

    anchors push-review --ok "<what was validated, and how>" --by <who>
    anchors push-review --fail "<what failed>" --by <who>

## Results

### ACPSR-O01 — APPROVED: the review covers the commits, and the push may go

### ACPSR-O02 — FAILED: the review is recorded as failed, and the push is refused while it is the latest
