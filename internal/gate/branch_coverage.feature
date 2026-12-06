# language: en
# @anchors
#   code: BCFBR
#   ref: BRCVB
#   updated_at: 2026-12-06
#   layer: feature

@BRCVB
Feature: BranchCoverage — the tests take the branches the code has

  @BRCVB-B01 @unit-level
  Scenario: Below the floor fails naming the lines
    Given a file with 4 branches, 2 never taken on two lines
    When it is confronted with no floor, with a floor of 50 and with a floor of 60
    Then with no floor and at 60 it fails naming 50% and both lines, and at 50 it passes

  @BRCVB-B02 @unit-level
  Scenario: A waived branch is left out
    Given the same file with @no-branch and a reason above one line, and a bare @no-branch on the other
    When it is confronted
    Then only the unwaived line is missed

  @BRCVB-B03 @unit-level
  Scenario: A branch no test reaches is likely dead
    Given a missed branch on a line where the mutation found a mutant no test ran
    When it is confronted with a floor of 0, and again with the mutation measured at another revision
    Then the first fails as likely dead naming the line, and the second passes

  @BRCVB-B04 @unit-level
  Scenario: Nothing to measure is skipped or pending
    Given a spec, a code file with no coverage, one with stale coverage, and one whose coverage has no branch
    When each is confronted
    Then the spec and the branchless file are skipped, and the other two are pending

  @BRCVB-B05 @unit-level
  Scenario: Branch coverage reads a file with nothing to cover as line coverage does
    Given a file listed with no line, and a file a whole run of its suite left out
    When branch coverage confronts each
    Then the first is skipped and the second is a divergence

  @BRCVB-B06 @unit-level
  Scenario: An isolated mutation marks no branch dead
    Given a missed branch on a line where an isolated mutation run left a mutant unrun
    When branch coverage confronts the file
    Then no branch is likely dead, and the same lines from a full run mark it dead
