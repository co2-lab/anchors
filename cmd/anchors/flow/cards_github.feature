# language: en
# @anchors
#   code: CGFCR
#   ref: CRGTC
#   updated_at: 2026-12-14
#   layer: feature

@CRGTC
Feature: CardsOnGitHub — the flow in github mode: moves by labels, and the guard

  @CRGTC-B01 @unit-level
  Scenario: An issue's column comes from its labels
    Given an open issue labelled anchors:in-review, a closed issue, and an issue with no column label
    When their columns are read
    Then they are in-review, done and to-do

  @CRGTC-B02 @unit-level
  Scenario: A move changes the issue's labels
    Given an issue in to-do, and one in production
    When the first moves to in-progress and the second closes
    Then the first loses anchors:to-do and gains anchors:in-progress, and the second is closed

  @CRGTC-B03 @unit-level
  Scenario: A refused move changes nothing
    Given an issue in in-progress
    When it moves to done
    Then it is refused and no label changes

  @CRGTC-B04 @unit-level
  Scenario: The guard undoes a column label the flow has no move to
    Given a project with declared flows, and issues given a label by a person
    When an issue in to-do gets anchors:ready-to-release, an issue in to-do gets anchors:in-progress, and an issue gets a label of no column
    Then the first is undone and told why, the second and the third are left as they are

  @CRGTC-E01 @unit-level
  Scenario: An issue that cannot be read fails the command
    Given an issue gh cannot read, and the guard in local mode
    When a move and the guard run
    Then both fail naming the cause
