<!-- @anchors
  code: CRDSS
  updated_at: 2026-12-14
  layer: infra
-->
# CardState — the board's current state, anchors.board.yaml

> **Code**: `CRDSS`

## Overview

Anchors keeps the board's current state in a versioned file at the project's root,
`anchors.board.yaml`, whatever the events' destination: where each card is — its flow and
column, since when, the columns it passed through —, who claimed it and when it was last worked,
whether it waits and why, and the question and answer it holds. A reader that moves a card reads
the state here, and the board's JSON is built from it. Two branches change it at once, so it is
merged by a driver, card by card.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the file | the format this unit writes, or none | a newer format, or YAML that does not parse | this unit: refused naming the file (`CRDSS-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `CRDSS-B01` | With no file the state is empty; a file is read back as written, and its cards are written sorted by id, so one state is one text. (`Load`, `Parse`, `Render`, `Path`) |
| `CRDSS-B02` | A card is found by id; `Ensure` creates it in the column given, its first stay opened, and returns the existing one untouched. (`Card`, `Ensure`) |
| `CRDSS-B03` | Moving a card closes the stay in the column it leaves, opens one in the column it enters, sets since, and keeps the last N stays when N is not 0. (`Enter`, `Stamp`) |
| `CRDSS-B04` | The cards of a flow in a column are counted. (`CountIn`) |
| `CRDSS-B05` | A change is made under the state's lock, over the file as it is now, and written whole. (`Update`) |
| `CRDSS-B06` | Two sides merge over their base card by card: a card one side added or changed keeps that side; a card both changed keeps the side moved last, with the stays of both joined and in order; a card one side removed and the other left as it was goes. (`Merge`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CRDSS-E01` | The file is of a format newer than this binary, or does not parse. | The read fails naming the file, and the newer format says to update Anchors. | Writing over a state this binary cannot read would lose it. |
