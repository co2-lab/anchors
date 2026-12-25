# language: en
# @anchors
#   code: BJFBR
#   ref: BRJSB
#   updated_at: 2026-12-25
#   layer: feature

@BRJSB
Feature: BoardJSON — anchors board --json, the board in the protocol anchors.board/v1

  @BRJSB-B01 @unit-level
  Scenario: In local or manual mode the board holds the local work, the plans and the progress
    Given a manual project with a queued task, an open finding, a plan of two phases and a demand half done
    When the board is built
    Then it holds the task and the finding, the plan with its needs, the two phases with their dependency, and 50% of progress

  @BRJSB-B02 @unit-level
  Scenario: In github mode the board holds the repository's cards
    Given a github project whose repository has a card in review
    When the board is built
    Then it names the repository and holds the card, worked, instead of the local queue

  @BRJSB-E01 @unit-level
  Scenario: A configuration that does not load, or a GitHub board that cannot be read, is an error
    Given a project with no anchors.yaml, and a github project whose collection answers no JSON
    When the board is built
    Then each is an error, the second naming the GitHub board

  @BRJSB-B03 @unit-level
  Scenario: --from reads the board the collection already wrote
    Given a github project and the pipeline's board.json with one card
    When the board is built from that file
    Then it holds the card with its phase and needs, and nothing is collected

  @BRJSB-B04 @unit-level
  Scenario: board serve serves the protocol beside the page
    Given a live read with one card, and one that fails
    When /board.v1.json is asked
    Then the first answers the board in the protocol, and the second the error

  @BRJSB-B05 @unit-level
  Scenario: The phases, the demands and the cards that work a phase carry their progress groups
    Given a plan's demand whose first stage is in a group inside another, and a card working each phase
    When the board's groups are filled
    Then the first phase and its card carry both groups in tree order, the second phase and its card none, and the demand none

  @BRJSB-B06 @unit-level
  Scenario: The progress file's tasks are on the board
    Given a manual-mode project whose progress has a task done on a day and one to do
    When the board is built
    Then both are tickets of kind progress, the done one resolved on its day, each carrying its task with plan and weight
