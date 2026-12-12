# language: en
# @anchors
#   code: RDFTC
#   ref: RDCNR
#   updated_at: 2026-12-12
#   layer: feature

@RDCNR
Feature: RoadmapConfig — releases, milestones, the calendar and the forecast's window

  @RDCNR-B01 @unit-level
  Scenario: A roadmap date has a precision and a last day
    Given a day, a month, a quarter, a half, a year and a text that is none
    When their precision and last day are read
    Then each has its precision and the last day it covers, and the text has none

  @RDCNR-B02 @unit-level
  Scenario: The forecast's window
    Given a roadmap with forecast_weeks 4, and none
    When the window is read
    Then it is 4, and 6

  @RDCNR-B03 @unit-level
  Scenario: A roadmap a reader could not draw is refused
    Given a release with no name, a release twice, a milestone with no date, a bad weekday and an inverted window
    When each is loaded
    Then each is refused naming the field
