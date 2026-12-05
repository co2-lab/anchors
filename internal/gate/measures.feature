# language: en
# @anchors
#   code: MSFTM
#   ref: MSGTR
#   updated_at: 2026-12-05
#   layer: feature

@MSGTR
Feature: Measure gates

  @MSGTR-B01 @unit-level
  Scenario: A fresh report that meets the target evidences the requirement
    Given RNF-02 measured by load/k6.json at 52 against 50, written after the code citing it
    When requirement-evidenced confronts the requirements file
    Then it passes

  @MSGTR-E01 @unit-level
  Scenario: A missing, stale or short measure is said
    Given RNF-03 with no measure, then the report missing, at 42, and older than the code
    When requirement-evidenced confronts the requirements file
    Then it is pending naming RNF-03 and the missing report, fails at 42, and is pending when stale

  @MSGTR-B02 @unit-level
  Scenario: A functional requirement is cited by a feature
    Given RF-01 cited by a feature, then RF-02 cited by none
    When requirement-accepted confronts the requirements file
    Then it passes, then it is pending naming RF-02

  @MSGTR-B03 @unit-level
  Scenario: A trigger that holds sends its decision to be revisited
    Given D-18's trigger lag_seconds > 60 over a report of 75
    When trigger-fired confronts the decisions file
    Then it is pending saying D-18 to revisit, passes over 90, and skips a never trigger

  @MSGTR-E02 @unit-level
  Scenario: A trigger over a field the report lacks fails
    Given a trigger over a field the report does not have
    When trigger-fired confronts it
    Then it fails

  @MSGTR-B04 @unit-level
  Scenario: A decision's value is the record's and the code's
    Given D-14 says a batch of 100, and the code marks 100 on its line or the one above
    When decision-parameter confronts the code
    Then it passes

  @MSGTR-E03 @unit-level
  Scenario: A tuned constant diverges
    Given the constant tuned to 200 under a mark of 100, a mark of 200 the record does not say, and a mark of a record nobody declares
    When decision-parameter confronts each
    Then the first two diverge saying which side differs, and the last fails naming D-99

  @MSGTR-B05 @unit-level
  Scenario: trigger-judged asks the judge about each judged trigger
    Given the catalog Anchors seeds
    When its trigger-judged is read
    Then it is a non-blocking judgment whose question reads each judged trigger, never ones not asked

  @MSGTR-B06 @unit-level
  Scenario: A limit past its headroom fails or diverges before it breaks
    Given a measure "<= 4096 warn_at=80% fail_at=90%" whose report reads 3000, then 3500, then 3800
    When requirement-evidenced confronts it
    Then it passes, then diverges naming 85% of the limit, then fails naming 93% of it
