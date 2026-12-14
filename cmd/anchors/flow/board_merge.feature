# language: en
# @anchors
#   code: BMFBR
#   ref: BRMRB
#   updated_at: 2026-12-14
#   layer: feature

@BRMRB
Feature: BoardStateMerge — the merge driver of anchors.board.yaml

  @BRMRB-B01 @unit-level
  Scenario: The driver merges the state card by card
    Given a base with one card, ours adding a card and theirs moving the first
    When the driver runs
    Then ours holds both cards, the first in the column theirs moved it to

  @BRMRB-E01 @unit-level
  Scenario: A broken side fails the merge
    Given a side that does not parse
    When the driver runs
    Then it fails
