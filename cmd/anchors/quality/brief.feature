# language: en
# @anchors
#   code: BRFIX
#   ref: BRFIE
#   updated_at: 2026-12-22
#   layer: feature

@BRFIE
Feature: Brief — where a session stands, in a few lines

  @BRFIE-B01 @unit-level
  Scenario: The brief says the branch and how many gates run there
    Given a project whose override of hotfix/* runs one of its two gates, on hotfix/x
    When the brief is read
    Then it names the branch, the pattern and one of two gates

  @BRFIE-B02 @unit-level
  Scenario: The brief names where the branch merges and how to check it as the merge will
    Given the same project, whose branch_flow merges hotfix/* into production and develop
    When the brief is printed
    Then it names both and `anchors ready production`

  @BRFIE-B03 @unit-level
  Scenario: The brief says the versions and warns when they differ
    Given a map written by 0.2.100, a min_version and a CI note written by 0.2.90
    When the brief is read with the binary at 0.2.101
    Then each version is named, the CI's with its commit, and the brief warns that they differ; a dev build alone does not

  @BRFIE-B04 @unit-level
  Scenario: The brief asks to name the session
    Given no ANCHORS_SESSION
    When the brief is printed
    Then it says to give each agent a name of its own

  @BRFIE-B05 @unit-level
  Scenario: The brief in JSON
    Given the same project
    When the brief runs with --json
    Then it writes the protocol anchors.brief/v1 with the branch and the versions

  @BRFIE-B06 @unit-level
  Scenario: The brief says where the work was
    Given a journal whose newest run here was a check in the worker flow
    When the brief is printed
    Then it names WORKR-T07 and the check that put the work there
