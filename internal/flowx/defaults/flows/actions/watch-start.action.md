<!-- @anchors
  code: ACWCH
  updated_at: 2026-12-22
-->
# Action: `anchors watch start` — put the line in motion

> **Code**: `ACWCH`

The background watcher: every file change becomes a task in the queue, yours included.

It is redundant when you made the change (you already knew). But it is the SAME path as when the
change comes from outside: the user edited in the editor, a `git pull` brought something. One
mechanism for every origin, which is what lets the queue be trusted instead of memory.

## Command

    anchors watch start

## Results

### ACWCH-O01 — WATCHER RUNNING: changes become tasks

### ACWCH-O02 — ALREADY RUNNING: nothing to do

Not an error: two watchers over the same project would queue the same task twice.
