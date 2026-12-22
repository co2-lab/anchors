<!-- @anchors
  code: ACNXT
  updated_at: 2026-12-22
-->
# Action: `anchors next` — pull the next task from the queue

> **Code**: `ACNXT`

ATOMICALLY claims the next pending task and prints it. Two workers in different terminals never
get the same one, so they can run in parallel.

## Command

    anchors next

## Results

### ACNXT-O01 — TASK PULLED: claimed, and only this session's

Whoever pulled it owns it until closing it (`done`) or handing it back (`reclaim`, if the session
dies).

### ACNXT-O02 — QUEUE EMPTY: no pending work

Exits 0, measured. Not an error or a failure: the legitimate end of the round.
