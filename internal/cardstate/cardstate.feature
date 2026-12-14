# language: en
# @anchors
#   code: CRFTB
#   ref: CRDSS
#   updated_at: 2026-12-14
#   layer: feature

@CRDSS
Feature: CardState — the board's current state, anchors.board.yaml

  @CRDSS-B01 @unit-level
  Scenario: The state is read back as written, cards by id
    Given no state file, and a state with two cards written out of order
    When each is read and written
    Then the first is empty and the second is written sorted by id and reads back the same

  @CRDSS-B02 @unit-level
  Scenario: A card is found, or created in a column
    Given an empty state
    When a card is ensured twice
    Then it is created once, in the column given, with its first stay open

  @CRDSS-B03 @unit-level
  Scenario: Moving a card records its stays
    Given a card in to-do and a trail limit of two
    When it moves to in-progress and then to done
    Then the left stays are closed, since is the last entry, and only the last two stays are kept

  @CRDSS-B04 @unit-level
  Scenario: The cards in a column are counted
    Given two cards in in-progress of one flow and one of another
    When the column is counted for the first flow
    Then it holds two

  @CRDSS-B05 @unit-level
  Scenario: A change is written whole under the lock
    Given a project with no state
    When a card is added in a change
    Then the file holds it

  @CRDSS-B06 @unit-level
  Scenario: Two sides merge card by card
    Given a base with three cards, ours moving one and adding one, theirs moving the same one later, removing one it did not change
    When the sides are merged
    Then the added card stays, the removed one goes, and the card both moved keeps theirs with both stays

  @CRDSS-E01 @unit-level
  Scenario: A newer or broken state is refused
    Given a state of a newer format, and one that does not parse
    When each is parsed
    Then each is refused naming the file, the newer one saying to update
