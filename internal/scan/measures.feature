# language: en
# @anchors
#   code: MSFRS
#   ref: MSURS
#   updated_at: 2026-11-30

@MSURS
Feature: Measures, triggers and decision values

  @MSURS-B01 @unit-level
  Scenario: A measure and the forms of a trigger are read
    Given a requirements row with a measure, a trigger by pattern, a judged and a never trigger
    When the annotations are read
    Then each says its record, report, field or pattern, comparison and line, or its form

  @MSURS-B02 @unit-level
  Scenario: The value comes from the report and meets the target
    Given a JSON report with the value under an index, and a text report with a decimal comma
    When each measure reads its value
    Then 52.5 meets 50, and 12.5 is under 60

  @MSURS-B03 @unit-level
  Scenario: A decision's value is marked in the code
    Given a constant marked as D-14's value 100
    When the marks are read
    Then D-14's value is 100 on line 2, and 100 is no token of 1000

  @MSURS-E01 @unit-level
  Scenario: An annotation that does not read says its problem
    Given measures with no report, two sources, no comparison, a target that is no number, a pattern with no group
    When they are read, and a measure reads reports without its field
    Then each names its problem, and each read fails
