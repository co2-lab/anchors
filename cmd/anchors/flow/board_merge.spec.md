<!-- @anchors
  code: BRMRB
  updated_at: 2026-12-14
  layer: comando
-->
# BoardStateMerge — the merge driver of anchors.board.yaml

> **Code**: `BRMRB`

## Overview

`anchors merge-board-state <base> <ours> <theirs>` is the git merge driver of the board's state:
git calls it instead of merging the file as text, and it merges card by card over the common
base (CRDSS-B06). `anchors install-hooks` registers it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| each side | a state file, empty or missing | one that does not parse | this unit: the merge fails, and git leaves it to a person (`BRMRB-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `BRMRB-B01` | The three sides are read — an empty or missing one as an empty state —, merged card by card, and the result written to <ours>. (`newBoardStateMergeCmd`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `BRMRB-E01` | A side does not parse. | The driver fails, and git leaves the file to a person. | A merge that guesses over a broken state would lose cards. |
