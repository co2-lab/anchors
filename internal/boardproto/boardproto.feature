# language: en
# @anchors
#   code: BRFTC
#   ref: BRDPS
#   updated_at: 2026-12-26
#   layer: feature

@BRDPS
Feature: BoardProtocol — the project's work in one shape, whatever backend holds it

  @BRDPS-B01 @unit-level
  Scenario: A board names its protocol and maps its terms
    Given a new board of the local mode
    When it is written
    Then it names anchors.board/v1, maps assignedTo to ForgeFed, and its lists are empty, not null

  @BRDPS-B02 @unit-level
  Scenario: An agent's execution is an A2A task state
    Given tickets to do, ready to review, in progress, in review, in test, waiting for a person, in production, resolved and discarded
    When their execution state is asked
    Then they are submitted, submitted, working, working, working, input-required, completed, completed and canceled

  @BRDPS-B03 @unit-level
  Scenario: A GitHub card is a ticket with its relations
    Given a card in progress with an owner, a decision unblocking a card blocked by it, a resolved gate finding and a discarded bug
    When the cards are read as tickets
    Then the first is worked by its owner, the decision waits for input and depends the other way, the finding names its gate, and the bug is canceled

  @BRDPS-B04 @unit-level
  Scenario: A task of the local queue is a ticket of work
    Given a pending task and a claimed one
    When they are read as tickets
    Then the first is to do and submitted, the second in progress and worked by whoever claimed it

  @BRDPS-B05 @unit-level
  Scenario: A local issue is a ticket whose folder is its state
    Given a violation to do, a person's decision in progress and a stale finding done
    When the issue folders are read
    Then the violation names its gate and target, the decision waits for input, and the stale finding is resolved

  @BRDPS-B06 @unit-level
  Scenario: Two reads of the same state are the same document
    Given tickets, plans and phases out of order
    When the board is sorted
    Then tickets are by id, plans by path and phases by code

  @BRDPS-B07 @unit-level
  Scenario: An action's answer names the protocol, the action and its ticket
    Given a claim in local mode with no ticket, a preference asked, and a delivery record
    When the answer is written
    Then it names anchors.board/v1, the action and the mode, a null ticket, the preference, the record and the message

  @BRDPS-B32 @unit-level
  Scenario: A queue task says what it is, where it came from and what answers it
    Given a judgment task of guidance-honored on AGENTS.md with a long reason, and a task from a changed spec
    When they become tickets
    Then the first is a judgment of guidance-honored from a gate, with its action, command, file, since and a capped brief, and the second a change from watch

  @BRDPS-B33 @unit-level
  Scenario: A reader asks the board for the tickets open, those resolved lately, at most a number, and is told how many were left out
    Given a board with two open tickets and two resolved, one an hour ago and one a month ago
    When it is filtered open, then open and resolved within a day, then with a limit of one
    Then the open ones stay; the one resolved within the day joins them; the limit keeps one; each time the rest are counted as omitted

  @BRDPS-B34 @unit-level
  Scenario: A progress task is a ticket that carries the task
    Given four progress tasks, one in each state
    When they are read as tickets
    Then each lands in its column with its execution state, and the done one is resolved on its day

  @BRDPS-B35 @unit-level
  Scenario: The limit cuts the resolved first and never empties a kind
    Given a board with progress tasks first, then judgments, some resolved at different times
    When a reader asks for fewer tickets than the board holds
    Then the oldest resolved go first, then the open are shared among the kinds and no kind is emptied
