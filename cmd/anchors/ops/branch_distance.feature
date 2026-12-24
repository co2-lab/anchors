# language: en
# @anchors
#   code: BDFBR
#   ref: BRDSB
#   layer: feature

@BRDSB
Feature: BranchDistance — how far two branches are, told at every stage

  @BRDSB-B01 @unit-level
  Scenario: The distance says each side's commits and the files their merge would conflict in
    Given review and production each changing the same line of app.go, and a repository where production only adds commits
    When their distance is measured
    Then the first is one commit each way with app.go in conflict, and the second three commits one way and no conflict

  @BRDSB-B02 @unit-level
  Scenario: When the conflicts cannot be told, the distance says why
    Given a git that cannot merge in memory, and a branch the copy has not got
    When the distance is measured
    Then it says the conflicts are unknown and why

  @BRDSB-B03 @unit-level
  Scenario: A stage's branch is measured against the branches the propagation ties it to
    Given production propagating to review
    When the distances of production, review and main are asked
    Then production measures against review, review against production, and main against none

  @BRDSB-B04 @unit-level
  Scenario: The stage's report says the distance, and goes to the step summary
    Given the conflicting branches and a step summary file
    When production's report is written
    Then it says one commit each way and app.go in conflict, the summary carries it, and with no propagation there is none

  @BRDSB-B05 @unit-level
  Scenario: A stage's can-run reports its branch's distance
    Given a production-release stage and production propagating to review
    When anchors pipeline can-run runs it
    Then it prints the distance from production to review

  @BRDSB-B06 @unit-level
  Scenario: The merge in memory runs outside the work tree
    Given a repository whose committed attributes give app.go a merge driver that lists the folder it runs in, and two branches that change it
    When the files their merge would leave in conflict are asked
    Then the driver ran in a folder holding its temporary files and not app.go, and no .merge_file_ is left in the work tree
