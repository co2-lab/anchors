# language: en
# @anchors
#   code: PCFPL
#   ref: PLCNP
#   updated_at: 2026-12-12
#   layer: feature

@PLCNP
Feature: PlanConcerns — an open plan answers every concern the project declares

  @PLCNP-B01 @unit-level
  Scenario: A declared concern the plan does not answer fails
    Given a project declaring the concerns security and performance, with a question for security
    And an open plan answering only performance
    When the gate confronts it
    Then it fails, naming security and its question

  @PLCNP-B02 @unit-level
  Scenario: An answer is a marked line, and a TODO answer is not one
    Given a plan whose answers sit in a list item, a quote and in bold, and one answer that is TODO
    When its answers are read
    Then each marked line is an answer, and the TODO one is named as still TODO

  @PLCNP-B03 @unit-level
  Scenario: A plan answering every declared concern passes
    Given an open plan answering every declared concern, one with "does not apply" and its reason
    When the gate confronts it
    Then it passes, saying how many concerns were answered

  @PLCNP-B04 @unit-level
  Scenario: An answer naming an undeclared concern fails
    Given an open plan answering every declared concern and also one the project does not declare
    When the gate confronts it
    Then it fails, naming the undeclared one and the declared ones

  @PLCNP-B05 @unit-level
  Scenario: A closed plan is not charged, a plan with no demand is
    Given a plan silent on every concern, whose demand has all its work done
    And another silent plan with no demand
    When the gate confronts each one
    Then the closed plan is skipped and the one with no demand fails

  @PLCNP-B06 @unit-level
  Scenario: No declared concern, or no plan, is skipped
    Given a project with no concerns declared, and a spec in a project that declares them
    When the gate confronts a plan of the first and the spec of the second
    Then both are skipped

  @PLCNP-B07 @unit-level
  Scenario: The failing message shows how to answer
    Given an open plan silent on a declared concern
    When the gate confronts it
    Then the message shows the carrier form and the "does not apply" form, and points at the plan guide
