# language: en
# @anchors
#   code: RSFTA
#   ref: RSRCP
#   updated_at: 2026-12-14
#   layer: feature

@RSRCP
Feature: Resources — the contracts the perspectives share

  @RSRCP-B01 @unit-level
  Scenario: The board names the resources it carries
    Given a new board
    When it is written
    Then contracts names plan, phase, ticket, date and workflow at v1

  @RSRCP-B03 @unit-level
  Scenario: Every contract has its schema
    Given the resource contracts and the two perspectives
    When protocols/ is read
    Then each has a valid schema, and the task schema's properties are the task's fields

  @RSRCP-B02 @unit-level
  Scenario: A plan with no date is written as before
    Given a plan with no date and a plan with a target and a slip
    When each is written
    Then the first holds only code, path, title and needs, and the second adds its target and slip
