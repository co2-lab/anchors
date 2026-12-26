# language: en
# @anchors
#   code: WRFTC
#   ref: WRBSW
#   updated_at: 2026-12-26
#   layer: feature

@WRBSW
Feature: Work base — the one base the progress, the board and the roadmap read

  @WRBSW-B01 @unit-level
  Scenario: The map says which judgments are asked and which are answered
    Given a judgment gate over specs and a map with two specs, one judged at its revision
    When the judgments are read
    Then both are asked, the judged one answered and the other open

  @WRBSW-B02 @unit-level
  Scenario: A judgment counts in its task's demand, else its plan's, else none
    Given a demand whose plan seeds one spec, another demand with a task, and a spec that recorded that task
    When the judgments are counted
    Then the seeded spec counts in the plan's demand, the recorded one in the task's, and a third in none

  @WRBSW-B03 @unit-level
  Scenario: The counts are written in the progress file
    Given a progress file with one demand and counts for it and for no demand, judgments weighing 0.5
    When the counts are written, and written again with the demand counting none
    Then the demand and the Unplanned work demand carry their tallies, and the second time the demand's tally is gone

  @WRBSW-B04 @unit-level
  Scenario: An open judgment records the task in progress
    Given progress files with one task in progress, with two held by different actors, and with none
    When the task a judgment asked now counts in is read
    Then it is the one task, the actor's of the two, and none

  @WRBSW-E01 @unit-level
  Scenario: A progress file edited by hand is not counted in
    Given a project whose progress file was changed outside anchors progress
    When the judgments are counted again
    Then an error says it was edited, and the file is as it was

  @WRBSW-B05 @unit-level
  Scenario: The findings in issues/ are counted by their target's demand
    Given a finding of a plan's spec to do, one done, one deferred and one of the project
    When the progress is refreshed
    Then the plan's demand counts 1 open and 1 answered finding, the project's falls in the unplanned demand, and the deferred one is not counted
