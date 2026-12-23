# language: en
# @anchors
#   code: UOFNT
#   ref: UOSNT
#   updated_at: 2026-12-23
#   layer: feature

@UOSNT
Feature: Unit operations — move, rename, remove a unit, and add a rule

  @UOSNT-B01 @unit-level
  Scenario: Move takes every piece of the unit into the folder
    Given a unit of four files and a plan in the progress file
    When unit move runs
    Then the four files are in the folder, the plan path follows and the map is rebuilt

  @UOSNT-B02 @unit-level
  Scenario: The lines that still name an old path are listed
    Given a file importing the old path
    When the unit is moved
    Then that line is listed to fix

  @UOSNT-B03 @unit-level
  Scenario: Rename gives each piece the new name in its folder
    Given login.spec.md, login.feature, login_test.go and login.go
    When unit rename runs with signin
    Then they become signin.spec.md, signin.feature, signin_test.go and signin.go

  @UOSNT-B04 @unit-level
  Scenario: Remove is refused while another file cites the unit
    Given a unit cited by another file
    When unit remove runs
    Then it is refused naming the citer, and an uncited unit is removed

  @UOSNT-B05 @unit-level
  Scenario: rule add writes the next code in the spec, the feature and the test
    Given a spec up to LOGIN-B02 and a declared case template
    When rule add runs
    Then LOGIN-B03 is a row, a scenario and a test case

  @UOSNT-E01 @unit-level
  Scenario: The rule is one line, after a first one written by hand
    Given a rule with a pipe, a unit with no spec, a spec with no rule
    When rule add runs
    Then each is refused saying why
