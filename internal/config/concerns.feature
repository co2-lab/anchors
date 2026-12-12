# language: en
# @anchors
#   code: CNFTF
#   ref: CNCRN
#   updated_at: 2026-12-12
#   layer: feature

@CNCRN
Feature: Concerns — the subjects every open plan answers

  @CNCRN-B01 @unit-level
  Scenario: A concern declares its name and an optional question
    Given an anchors.yaml declaring security with a question and performance without one
    When it is loaded
    Then the names come in the declared order, security's question is read, and performance and an undeclared name have none

  @CNCRN-B02 @unit-level
  Scenario: A malformed or repeated name refuses the file
    Given an anchors.yaml declaring a concern named in upper case, and another declaring the same name twice
    When each is loaded
    Then each is refused, naming the concern
