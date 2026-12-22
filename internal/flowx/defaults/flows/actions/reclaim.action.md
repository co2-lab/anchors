<!-- @anchors
  code: ACRCL
  updated_at: 2026-12-22
-->
# Action: `anchors reclaim` — hand back the tasks of a worker that died

> **Code**: `ACRCL`

A task claimed by a session that died without closing it is stuck: nobody has it, and nobody can
take it. This action returns them to the queue, and `anchors next` reaches them again.

It is the only cause of a stall that goes through no decision: it is mechanical, and so is the fix.

## Command

    anchors reclaim

## Results

### ACRCL-O01 — TASKS RETURNED: the queue reaches them again

### ACRCL-O02 — NOTHING STUCK: no orphan claim

Not an error: the absence of the problem.
