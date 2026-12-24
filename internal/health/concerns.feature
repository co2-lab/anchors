# language: en
# @anchors
#   code: CNFHC
#   ref: CNHLC
#   updated_at: 2026-12-24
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

  @CNHLC-B03 @unit-level
  Scenario: What of the setup nobody decided is told, and bars nothing
    Given a configuration with no work mode, and of its enabled gates two inform and one blocks, beside a signal gate and a disabled one
    When the doctor reads it
    Then it informs that the work mode is undeclared and that 2 of 3 gates only inform
    And with the mode declared and the gates mostly blocking it says nothing

  @CNHLC-E01 @unit-level
  Scenario: With no configuration, the setup check tells nothing
    Given no configuration
    When the doctor reads it
    Then the setup check yields no finding

  @CNHLC-B04 @unit-level
  Scenario: unique_stem with divergences that inform is said
    Given codes.unique_stem on and a blocking code-conforms
    When its divergence informs, and then bars
    Then doctor says unique-stem-informs the first time and nothing the second
