# language: en
# @anchors
#   code: RDFTB
#   ref: RDCMR
#   updated_at: 2026-12-12
#   layer: feature

@RDCMR
Feature: RoadmapCommand — anchors roadmap

  @RDCMR-B01 @unit-level
  Scenario: The roadmap as a person reads it
    Given a roadmap with a plan dated, slipped and half done, a release and a forecast
    When it is printed
    Then each line names the plan's dates, slip and work, the release and the forecast

  @RDCMR-B02 @unit-level
  Scenario: The roadmap as JSON
    Given a project with a dated plan
    When anchors roadmap --json runs
    Then it writes an anchors.roadmap/v1 document with the plan

  @RDCMR-B03 @unit-level
  Scenario: The help explains the dates
    Given the roadmap command
    When its help is read
    Then it names the marks, the precisions, the roadmap block and that the forecast never replaces a planned date

  @RDCMR-E01 @unit-level
  Scenario: With no map the roadmap says how to build it
    Given a project with a configuration and no map
    When anchors roadmap runs
    Then it fails saying to run anchors map build
