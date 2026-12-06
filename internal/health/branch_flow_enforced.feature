# language: en
# @anchors
#   code: BFEFB
#   ref: BFEBR
#   layer: feature

@BFEBR
Feature: BranchFlowEnforced — the doctor says when a declared branch flow is run by no CI

  @BFEBR-B01 @unit-level
  Scenario: A declared flow no CI runs is warned
    Given a project declaring a branch flow, whose workflow runs only the tests
    When the doctor diagnoses it
    Then it warns branch-flow-unenforced, saying --no-verify skips the hook

  @BFEBR-B02 @unit-level
  Scenario: A flow a CI runs, or no flow, leaves no finding
    Given a GitHub workflow running anchors branch check, a GitLab CI running it, and a project with no flow
    When the doctor diagnoses each
    Then none is warned
