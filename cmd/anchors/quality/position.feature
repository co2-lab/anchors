# language: en
# @anchors
#   code: PSTNG
#   ref: PSTNE
#   updated_at: 2026-12-22
#   layer: feature

@PSTNE
Feature: PositionCommand — where the work on these files stands now

  @PSTNE-B01 @unit-level
  Scenario: The branch's files when none is named
    Given a repository whose branch changed one file since main and has a new untracked one
    When the branch's files are asked
    Then both come, once each

  @PSTNE-B02 @unit-level
  Scenario: The position read from the project's map and last check
    Given a project with a map, a last check barring a file, and the card 303
    When its position is asked as JSON
    Then the unit carries the blocking gate and the answer the card

  @PSTNE-B03 @unit-level
  Scenario: The position in text
    Given the same project, and one with no file changed
    When the position is printed
    Then the unit shows its blocking gate; with no file, it says how to name them

  @PSTNE-E01 @unit-level
  Scenario: A root that cannot be resolved fails
    Given a root whose path cannot be made absolute
    When the position is asked
    Then the command fails

  @PSTNE-B04 @unit-level
  Scenario: The card's marks in the position
    Given a project with a mark on card 303
    When its position is asked with --card 303
    Then the mark comes in the answer
