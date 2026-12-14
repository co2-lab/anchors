# language: en
# @anchors
#   code: BSFBA
#   ref: BRSTB
#   updated_at: 2026-12-14
#   layer: feature

@BRSTB
Feature: BoardState — the board's state laid over the tickets, and the SLE

  @BRSTB-B01 @unit-level
  Scenario: The state is laid over the tickets
    Given a ticket of the queue the state moved to in-progress, and a card only the state holds, done
    When the state is laid over the board
    Then the first is in in-progress with its stays and claimer, and the second is a resolved ticket

  @BRSTB-B02 @unit-level
  Scenario: A card waiting for a person shows in the attention column
    Given a card in in-review flagged needs-user
    When the state is laid over the board
    Then it shows in needs-user, from in-review, blocked since its flag, waiting for input

  @BRSTB-B03 @unit-level
  Scenario: The SLE from the events
    Given events of two specs that took one and three days from in-progress to done, and of a card still open
    When the SLE is read
    Then spec has p50 1, p85 3 and p95 3 over two cards, and no events give no SLE

  @BRSTB-E01 @unit-level
  Scenario: A broken state file does not take the board away
    Given a project whose anchors.board.yaml does not parse
    When the board is built
    Then it is written with the backend's tickets and no state
