<!-- @anchors
  code: ACUNB
  updated_at: 2026-12-22
-->
# Action: `anchors unblock` — the decision that CREATES work

> **Code**: `ACUNB`

Sometimes the user's decision does not release the card: it CREATES work first, a spec that gains
a rule, a contract that changes, a defect elsewhere.

That work becomes a card of its own, and the blocked card waits FOR IT instead of waiting forever
for someone who already decided.

## Command

    anchors unblock --card <n> ...

## Results

### ACUNB-O01 — UNBLOCKING CARD OPENED: the blocked card waits for work, not for a person

When the unblocking card closes, the blocked one goes back to the queue.
