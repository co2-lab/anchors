<!-- @anchors
  code: FLMVE
  updated_at: 2026-12-14
  layer: infra
-->
# FlowMove — whether a card may make a move of its flow

> **Code**: `FLMVE`

## Overview

Decides, and only decides, whether a card may make a move: the move exists from the column the
card is in, whoever makes it is allowed, every requirement holds, the column it enters has room
and the branch the flow and the column ask for. Every requirement that does not hold is said with
what would make it hold; the command that moves the card writes the state and the events.

A gate requirement and `blocking-gates-pass` read the result OF THIS COMMIT — what the CI published
for it, else the last check kept here: a result of another commit never authorizes a move.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the move asked | a transition's id, or a column one move of the flow goes to | none or several moves | this unit: refused, listing the moves from here |
| the last check | `.anchors/check-last-*.json` of the commit checked out | none, or of another commit | this unit: the requirement does not hold, saying to run the check |
| the pull request | what `gh pr view` answers for the branch | no PR, no `gh` | this unit: the requirement does not hold, saying why |

## Effects

| Effect | Description |
| --- | --- |
| `FLMVE-B01` | The move is the transition of that id leaving the card's column, else the one move going to that column; none or several is refused, naming the moves from here. (`Resolve`) |
| `FLMVE-B02` | A card waiting for a person moves only once answered. (`Check`) |
| `FLMVE-B03` | Whoever makes the move is one `who` allows; a reviewer is anyone but whoever implemented the card, and a review column refuses whoever implemented it. |
| `FLMVE-B04` | The column entered refuses a card past its WIP limit, and a branch that does not match its pattern — `{card}`, `{kind}`, `{code}` filled from the card —; the flow refuses a branch outside `only` or inside `never`. |
| `FLMVE-B05` | A `comment` requirement needs the reason given; a branch requirement needs the branch to match. |
| `FLMVE-B06` | A gate requirement holds when no finding of a gate the pattern matches is at the level asked or more severe — fail, diverge, pending —, on the card's targets for the card scope and anywhere for the branch and project scopes, in the last check of this commit; `blocking-gates-pass` needs that check passed, and `judged` no target of the card awaiting judgment. |
| `FLMVE-B07` | The pull request checks — open, approved, merged, CI green — read the branch's pull request. (`PRInfo`) |
| `FLMVE-B08` | A gate requirement, `blocking-gates-pass` and `judged` read first what the CI published for this commit — its commit statuses (CMSTC), where `publish:` or the CI's environment names the repository —, and the last check kept here only when the CI published none; read from the CI, a card's scope is the gate as a whole, since a status counts verdicts and names no target, and the refusal says so. (`ciCheck`, `CIStatuses`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `FLMVE-E01` | No check of this commit was kept, or the pull request cannot be read. | The requirement does not hold, saying to run the check, or to open the pull request or sign in to `gh`. | A requirement nobody could measure never authorizes a move. |
