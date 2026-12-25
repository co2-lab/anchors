# language: en
# @anchors
#   code: CRFCC
#   ref: CRDSA
#   updated_at: 2026-12-25
#   layer: feature

@CRDSA
Feature: CardCommands — anchors move, anchors answer, and the queue's steps in the board's state

  @CRDSA-B01 @unit-level
  Scenario: A move the flow allows is written and recorded
    Given a card in to-do of Anchors' own flow, with events to files
    When it moves to in-progress, and then gives back to to-do
    Then the state has it claimed in in-progress and then released in to-do, and the events record each move

  @CRDSA-B02 @unit-level
  Scenario: A move the flow refuses changes nothing
    Given a card in in-progress with no pull request
    When it moves to ready-to-review, as JSON
    Then the command exits 5, the state is as it was, and the JSON lists pr-open as unmet

  @CRDSA-B03 @unit-level
  Scenario: An answer lets the card go on
    Given a card waiting for a person with a question
    When the answer is recorded as JSON
    Then the card holds the answer, no longer waits, and the events record the answer

  @CRDSA-B04 @unit-level
  Scenario: A card of the queue enters the state where the queue puts it
    Given a pending task of the queue the state does not hold
    When it moves
    Then the state writes it from the flow's initial column

  @CRDSA-B05 @unit-level
  Scenario: The queue's claim and close follow the flow
    Given a task the queue claims and later closes
    When the claim and the close are recorded
    Then the card is claimed in in-progress, and then done

  @CRDSA-B06 @unit-level
  Scenario: An escalation outside github mode is a card of the state
    Given a project in manual mode
    When a decision is escalated with an option
    Then the state holds a card waiting for a person with the question

  @CRDSA-E01 @unit-level
  Scenario: A card nobody can find, or a bad argument, is refused
    Given a project with no card
    When a move names an unknown card, a move says --as robot, and an answer is empty or on a card with no question
    Then each is refused naming the cause

  @CRDSA-E02 @unit-level
  Scenario: A hook that fails does not undo the move
    Given a project whose events go to a hook that fails
    When a card moves
    Then the state holds the move, the event waits in the outbox, and the failure is said

  @CRDSA-B07 @unit-level
  Scenario: A progress task is moved by the progress
    Given a project with a progress task on the board
    When anchors move is asked to take it to in-progress
    Then it is refused, naming anchors progress, and the board state is unchanged
