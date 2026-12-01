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

  @MTGTM-B05 @unit-level
  Scenario: A winner that hangs on one weight is seen
    Given a radar whose winner moves with equal weights and without its decisive criterion
    When matrix-fragile confronts it
    Then it diverges naming who wins each time, and a radar whose winner holds passes

  @MTGTM-B06 @unit-level
  Scenario: An accepted decision reweighed keeps its history
    Given an accepted ADR committed, then reweighed with a revision row
    When matrix-history confronts it
    Then it passes saying the revision's date, and a proposed decision is free

  @MTGTM-E04 @unit-level
  Scenario: An accepted decision reweighed in place fails
    Given an accepted ADR committed, then reweighed with no revision row
    When matrix-history confronts it
    Then it fails saying no revision row says when and why

  @MTGTM-E05 @unit-level
  Scenario: A radar's chart is the one its data computes
    Given a radar naming its svg, first missing, then written from its data
    When radar-rendered confronts it
    Then the first fails naming the chart, the second passes

  @MTGTM-B07 @unit-level
  Scenario: matrix-honours-guide judges the radar against the method guide
    Given the catalog Anchors seeds
    When its matrix-honours-guide is read
    Then it is a non-blocking judgment whose question reads the radar against the method guide, the default method carried in it

  @MTGTM-B08 @unit-level
  Scenario: The guide Anchors ships keeps its shape
    Given the architecture module's default method guide
    When matrix-guide-shape confronts it as the module's guide
    Then it passes, and the default URL names that file
