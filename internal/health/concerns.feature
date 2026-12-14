# language: en
# @anchors
#   code: CNFHC
#   ref: CNHLC
#   updated_at: 2026-12-14
#   layer: feature

@CNHLC
Feature: ConcernsHealth — the doctor tells a project with plans that no concern is declared

  @CNHLC-B01 @unit-level
  Scenario: A project with plans and no concerns is told how to declare them
    Given a map with a plan and no concerns declared, the same map with concerns declared, a map with no plan, and no map
    When the doctor reads each one
    Then only the first yields the concerns-undeclared information, showing the block and naming plan-concerns

  @CNHLC-B02 @unit-level
  Scenario: A project with no board flow is told how to declare it
    Given a project with no flow declared, and one declaring its own
    When the doctor reads each one
    Then only the first yields the workflow-undeclared information, naming the commands
