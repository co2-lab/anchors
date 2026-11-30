# language: en
# @anchors
#   code: OGFPR
#   ref: OPGTP
#   updated_at: 2026-11-30
#   layer: feature

@OPGTP
Feature: Operations

  @OPGTP-B01 @unit-level
  Scenario: Every failure a spec declares that a runbook names passes; no runbook, or no failure, is skipped
    Given a runbook naming CRDTS-E01, and the spec declaring it
    When the spec is confronted, then with no runbook layer, then declaring no failure
    Then it passes, then is skipped twice

  @OPGTP-B02 @unit-level
  Scenario: An incident that names a rule of a spec that exists is closed
    Given an incident naming CRDTS-E01 and CRDTS-B07
    When it is confronted
    Then it is closed by both

  @OPGTP-E01 @unit-level
  Scenario: A failure no runbook names fails naming it
    Given a spec declaring CRDTS-E01 and CRDTS-E02, and a runbook naming the first
    When the spec is confronted
    Then it fails naming CRDTS-E02 alone

  @OPGTP-E02 @unit-level
  Scenario: An incident that names no rule of a spec that exists fails
    Given an incident naming only an unknown unit's rule
    When it is confronted
    Then it fails
