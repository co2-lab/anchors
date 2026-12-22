<!-- @anchors
  code: ACESC
  updated_at: 2026-12-22
-->
# Action: `anchors escalate` — open the question the work ran into

> **Code**: `ACESC`

Whoever does the work finds a divergence: the plan contradicts itself, or did not cover something.
Whoever found it INTERPRETS the impact, and the interpretation picks the exit.

The question is not "am I sure?" but **"is there more than one defensible answer, and does
choosing between them change what the product DOES?"**.

## Command

    anchors escalate --for-user   it changes the product's DIRECTION
    anchors escalate --unsure     not sure whether it does
    anchors escalate              it does not: an ordinary card

## Results

### ACESC-O01 — ORDINARY CARD: it does not change the direction

Born in "to do", it enters the queue and an agent takes it. Nobody stops.

### ACESC-O02 — WAITING FOR THE USER: it changes the direction

Born with `anchors:needs-user`; claiming does not hand the card out until the decision comes.

### ACESC-O03 — WAITING FOR FRAMING: unknown whether it changes the direction

Born like the one above, but the card's first question is another: *is this yours?* A reader who
concludes it does not change the direction sends it back to the queue instead of deciding.

Two exits for what stops a card, and the reason is in the command: whoever reads thirty open
decisions needs to know what each ASKS. "Decide between A and B" and "see whether this is yours"
are different work, and mixing them makes the second cost as much as the first.
