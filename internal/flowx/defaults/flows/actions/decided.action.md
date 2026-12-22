<!-- @anchors
  code: ACDEC
  updated_at: 2026-12-22
-->
# Action: `anchors decided` — release the card that waited for a decision

> **Code**: `ACDEC`

The decision came. Removes the `anchors:needs-user` label (the one that makes claiming skip the
card), comments the resolution, and the card goes back to the queue.

The resolution is written on the card, not only announced: whoever picks it up next needs to know
what changed without rebuilding the conversation.

## Command

    anchors decided --card <n> --resolution "<what was decided>"

## Results

### ACDEC-O01 — CARD RELEASED: back to the queue with the resolution written
