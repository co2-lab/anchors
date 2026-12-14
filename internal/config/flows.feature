# language: en
# @anchors
#   code: FLFTE
#   ref: FLWSO
#   updated_at: 2026-12-14
#   layer: feature

@FLWSO
Feature: Flows — the board's workflows

  @FLWSO-B01 @unit-level
  Scenario: The declared flows, or Anchors' own
    Given a project with no flow declared, and one declaring a flow
    When its flows are read
    Then the first gets Anchors' own, valid, with its twelve columns, and the second its own

  @FLWSO-B02 @unit-level
  Scenario: A card follows the flow its kind or label picks
    Given a flow for hotfix labels, a flow for judgments and a default flow
    When the flow of a hotfix card, a judgment and a spec is read
    Then each gets its flow, and a judgment is born in the column initial for its kind

  @FLWSO-B03 @unit-level
  Scenario: The moves that leave a column
    Given Anchors' own flow
    When the moves leaving in-review and leaving done are read
    Then in-review has approve, reject, give-back and discard, and done has none

  @FLWSO-B04 @unit-level
  Scenario: A requirement is a name or a map
    Given a flow whose requirements are a check, a gate with its level and a branch
    When it is loaded and written back
    Then each requirement keeps its form

  @FLWSO-B05 @unit-level
  Scenario: A flow a board could not follow is refused
    Given flows with a repeated column, no final column, an unreachable column, a dead end, a final column left without reopen, an unknown check and a gate pattern matching nothing
    When each is loaded
    Then each is refused, naming what is wrong

  @FLWSO-B06 @unit-level
  Scenario: A column's label
    Given the column in-review, and Anchors' own flow
    When its label and the flow's labels are read
    Then it is anchors:in-review, and done is no label of the flow while discarded is

  @FLWSO-B07 @unit-level
  Scenario: One attention column per flow
    Given Anchors' own flow, a flow with two attention columns, and one whose attention column is final
    When each is validated
    Then the first has needs-user as its attention column, and the other two are refused

  @FLWSO-B08 @unit-level
  Scenario: Where the cards' events go
    Given events to files and a hook command with a trail of 5, and malformed event blocks
    When each is loaded
    Then the first goes to both with 5 stays kept, the default keeps 20, and each malformed block is refused

  @FLWSO-B09 @unit-level
  Scenario: Anchors' own flow speaks the project's language
    Given a run in Portuguese and a run in English
    When Anchors' own flow is read in each
    Then its names are Portuguese in the first and English in the second, with the same ids
