# language: en
# @anchors
#   code: MGFMA
#   ref: MTGTM
#   updated_at: 2026-11-30
#   layer: feature

@MTGTM
Feature: Matrix gates

  @MTGTM-B01 @unit-level
  Scenario: A radar on the floor passes; an ADR with none is skipped
    Given a radar of three weighted criteria and two scored options with evidence, X the winner
    When X is chosen, Y is chosen with an adjustment, and an ADR has no radar
    Then the first two pass and the third is skipped

  @MTGTM-B02 @unit-level
  Scenario: The table between the markers being the one the data computes passes
    Given the radar with its derived table between its markers
    When it is confronted
    Then it passes

  @MTGTM-B03 @unit-level
  Scenario: A module's method guide with its four sections passes; another file is skipped
    Given the architecture module's guide with Escala, Critérios, Pesos and Vetos
    When it and another file are confronted
    Then the guide passes and the other is skipped

  @MTGTM-B04 @unit-level
  Scenario: A module's severity caps what its gates' verdicts do
    Given the architecture module with a fail that informs
    When matrix-floor and unit-complete fail blocking
    Then matrix-floor informs and unit-complete still bars

  @MTGTM-E01 @unit-level
  Scenario: A radar off the floor fails naming each defect
    Given six radars, each with one of the floor's defects
    When each is confronted
    Then each fails naming its defect

  @MTGTM-E02 @unit-level
  Scenario: No markers, or a table other than the one the data computes, fails
    Given the radar with no markers, and with a mean edited by hand
    When each is confronted
    Then both fail, pointing to anchors radar

  @MTGTM-E03 @unit-level
  Scenario: A guide missing one of its sections fails naming it
    Given a guide with no vetoes section
    When it is confronted
    Then it fails naming vetoes
