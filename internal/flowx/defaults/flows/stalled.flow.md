<!-- @anchors
  code: TRAVA
  updated_at: 2026-12-22
-->
# Stalled — what to do when the work stops

> **Code**: `TRAVA`

The commands exist (`escalate`, `decided`, `unblock`, `discard`, `reclaim`), each with its
doctrine in `--help`; this flow draws the SEQUENCE between them. Stalling is exactly when nobody
remembers the procedure: whoever is stalled is stalled because something left the plan.

## Assembly

### TRAVA-T01 — the work stopped: why?

The first framing, and it decides everything after it. A divergence in the plan or the spec (a
contradiction, a gap), or a target the Structure does not govern, is a question to open. A card
that no longer makes sense leaves the board. A session that died without closing its task is
mechanical.

- `TRAVA-T02` (a divergence, or a target outside the Structure)
- `TRAVA-T07` (the card no longer makes sense)
- `TRAVA-T08` (the worker died without closing)

### TRAVA-T02 — open the question, choosing the exit

Fits: `ACESC` (`anchors escalate`)

The framing question: is there more than one defensible answer, and does choosing between them
change what the product DOES?

Results:

- `ACESC-O01` ORDINARY CARD → `TRAVA-T06`
- `ACESC-O02` WAITING FOR THE USER → `TRAVA-T03`
- `ACESC-O03` WAITING FOR FRAMING → `TRAVA-T03`

### TRAVA-T03 — the card waits for a person

While `anchors:needs-user` is on the card, claiming skips it. Nobody takes it by mistake, and
nobody decides in the place of whoever must.

- `TRAVA-T04` (the decision came and RELEASES the card)
- `TRAVA-T05` (the decision came and CREATES work first)
- `TRAVA-T07` (the decision was: this no longer makes sense)

### TRAVA-T04 — release the card with the resolution written

Fits: `ACDEC` (`anchors decided`)

Results:

- `ACDEC-O01` CARD RELEASED → `TRAVA-T06`

### TRAVA-T05 — open the card that unblocks it

Fits: `ACUNB` (`anchors unblock`)

The blocked card now waits for WORK, not for a person: a wait with an owner instead of an endless
one.

Results:

- `ACUNB-O01` UNBLOCKING CARD OPENED → `TRAVA-T06`

### TRAVA-T06 — back in the queue

The card can be taken again.

> @terminal

### TRAVA-T07 — take it off the board

Fits: `ACDIS` (`anchors discard`)

Only for what no longer makes sense. Delivered work is CLOSED: discarding what was done would
erase the past the roadmap draws.

Results:

- `ACDIS-O01` CARD DISCARDED → `TRAVA-T09`

### TRAVA-T08 — hand back the dead worker's tasks

Fits: `ACRCL` (`anchors reclaim`)

Results:

- `ACRCL-O01` TASKS RETURNED → `TRAVA-T06`
- `ACRCL-O02` NOTHING STUCK → `TRAVA-T10`

### TRAVA-T09 — closed without delivery

The card left the board with its reason recorded. Neither a failure nor a delivery: a decision
taken, and written down.

> @terminal

### TRAVA-T10 — that was not it

No orphan claim: the stall has another cause, and the framing of `TRAVA-T01` was wrong. Go back
to it with what is now known.

- `TRAVA-T01` (frame again with what was found)
