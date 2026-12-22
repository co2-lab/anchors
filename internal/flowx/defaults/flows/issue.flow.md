<!-- @anchors
  code: ISSUE
  updated_at: 2026-12-22
-->
# Issue — the work a failed gate leaves behind

> **Code**: `ISSUE`

A result does not always die in the step that produced it. A blocking gate that fails does not
only send the work back: it OPENS AN ISSUE, and the issue outlives the round, with an owner, a
state and an end of its own.

The folder an issue lives in IS its state, so moving it is changing state. The difference between
`todo` and `future` holds the rest: whoever looks at `todo/` asks "what do I do now", and flooding
that list with what is only due later is the shortest way to nobody looking at it again.

## Assembly

### ISSUE-T01 — detected, nobody took it

The issue was born of a failed gate or a judgment's verdict. It is in `todo/`.

- `ISSUE-T02` (someone resolves it now)
- `ISSUE-T05` (it is debt with a deadline, not due now)

### ISSUE-T02 — someone is resolving it

Fits: `ACAUD` (`anchors audit <file>`)

If you are going to open the file, fix EVERYTHING it has open.

Results:

- `ACAUD-O01` SOMETHING OPEN → `ISSUE-T03`
- `ACAUD-O02` NOTHING OPEN → `ISSUE-T04`

### ISSUE-T03 — fix, and confront again

Fits: `ACHCK` (`anchors check --changed`)

Results:

- `ACHCK-O01` PROMOTABLE → `ISSUE-T04`
- `ACHCK-O02` BARRED → `ISSUE-T03` (not yet)

### ISSUE-T04 — treated

A dated fact: the `check` that opened the issue resolves it when it runs again.

> @terminal

### ISSUE-T05 — debt assumed, with a deadline

Neither `todo` (not what is done now) nor `done` (not done). A known duty, still valid, with a
declared moment to be met. The delivery names it in `--uncovered`, so it is assumed and not
forgotten.

When the deadline comes, it is work for now again.

- `ISSUE-T01` (the deadline came)

> @terminal
