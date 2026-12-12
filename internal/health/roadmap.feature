# language: en
# @anchors
#   code: RDFHR
#   ref: RDHLT
#   updated_at: 2026-12-12
#   layer: feature

@RDHLT
Feature: RoadmapHealth — the doctor warns of a plan date that is no date

  @RDHLT-B01 @unit-level
  Scenario: A plan date that is no date is warned
    Given a plan whose target is a quarter and whose phase's target is "soon"
    When the doctor reads it
    Then only the phase's target is warned, naming the plan, the phase and the mark

  @RDHLT-E01 @unit-level
  Scenario: An unreadable plan is skipped
    Given a plan of the map whose file is gone
    When the doctor reads it
    Then nothing is said about it
