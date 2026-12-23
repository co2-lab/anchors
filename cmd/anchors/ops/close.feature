# language: en
# @anchors
#   code: CLFTC
#   ref: CLSPC
#   updated_at: 2026-12-23
#   layer: feature

@CLSPC
Feature: Close — anchors close, what is staged closed in one command

  @CLSPC-B01 @unit-level
  Scenario: A message the hook would refuse stops the close first
    Given a staged file and a message out of format
    When close runs
    Then it is refused naming the subject, and no step ran

  @CLSPC-B02 @unit-level
  Scenario: The steps follow the suites and the hooks
    Given staged files, with and without run_changed, with and without the hook
    When the plan is made
    Then tests come first when declared, touch and verify only without the hook, and the commit last

  @CLSPC-B03 @unit-level
  Scenario: The first failing step stops the close
    Given a stand-in runner whose tests step fails
    When close runs
    Then it stops naming the tests step and the commit never runs; with every step passing it says it committed

  @CLSPC-B04 @unit-level
  Scenario: A dry run lists the steps
    Given staged files
    When close runs with --dry-run
    Then the steps and their command lines are listed and none runs

  @CLSPC-E01 @unit-level
  Scenario: The message is given once
    Given no message, then both -m and -F
    When close runs
    Then it is refused saying how to give it

  @CLSPC-E02 @unit-level
  Scenario: Nothing staged, nothing closed
    Given an empty index
    When close runs
    Then it is refused naming git add, and no step ran
