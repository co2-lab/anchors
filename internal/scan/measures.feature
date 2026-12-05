# language: en
# @anchors
#   code: MSFTA
#   ref: MSRSE
#   updated_at: 2026-12-05

@MSRSE
Feature: Measures, triggers and decision values

  @MSRSE-B01 @unit-level
  Scenario: A measure and the forms of a trigger are read
    Given a requirements row with a measure, a trigger by pattern, a judged and a never trigger
    When the annotations are read
    Then each says its record, report, field or pattern, comparison and line, or its form

  @MSRSE-B02 @unit-level
  Scenario: The value comes from the report and meets the target
    Given a JSON report with the value under an index, and a text report with a decimal comma
    When each measure reads its value
    Then 52.5 meets 50, and 12.5 is under 60

  @MSRSE-B03 @unit-level
  Scenario: A decision's value is marked in the code
    Given a constant marked as D-14's value 100
    When the marks are read
    Then D-14's value is 100 on line 2, and 100 is no token of 1000

  @MSRSE-E01 @unit-level
  Scenario: An annotation that does not read says its problem
    Given measures with no report, two sources, no comparison, a target that is no number, a pattern with no group
    When they are read, and a measure reads reports without its field
    Then each names its problem, and each read fails

  @MSRSE-B04 @unit-level
  Scenario: A limit's headroom is read, and a misplaced one is a problem
    Given measures "<= 4096 warn_at=80% fail_at=90", ">= 50 warn_at=80%", "<= 10 warn_at=95% fail_at=90%" and a trigger with a headroom
    When they are read
    Then the first has its headroom, and each of the others has a problem
