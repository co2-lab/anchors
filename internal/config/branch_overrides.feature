# language: en
# @anchors
#   code: BOFBR
#   ref: BROVB
#   updated_at: 2026-11-28
#   layer: feature

@BROVB
Feature: Branch overrides

  @BROVB-B01 @unit-level
  Scenario: A branch a pattern matches runs only the gates it names, with the fields it gives, and the push asks what it says
    Given three blocking gates and push_review asking a review and the gates, and an override of feat/* naming two gates, turning line-coverage informative at 40%, and the gates off the push
    When the override of feat/agent-1 is applied
    Then two of three gates run, line-coverage informative at 40%, the push asks the review alone, and the declared gate is as it was

  @BROVB-B02 @unit-level
  Scenario: A branch no pattern matches, or no branch known, runs as the project declares
    Given the same override of feat/*
    When the override of develop, and of no branch, is applied
    Then nothing is taken, and the three gates and the push's demands are the declared ones

  @BROVB-E01 @unit-level
  Scenario: An override of a protected branch, of a gate not declared, or with a field the gate or push_review lacks refuses the configuration
    Given a pattern matching production, a gate named that is not declared, a field misspelled, a gate renamed, and a retention that is no number of days
    When the configuration is loaded
    Then it does not load, naming why

  @BROVB-E02 @unit-level
  Scenario: A branch two patterns match is refused naming both
    Given overrides of feat/* and feat/agent-*
    When the override of feat/agent-1 is applied
    Then it fails naming both patterns
