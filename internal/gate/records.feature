# language: en
# @anchors
#   code: RCFTA
#   ref: RCGTR
#   updated_at: 2026-12-05
#   layer: feature

@RCGTR
Feature: Record gates

  @RCGTR-B01 @unit-level
  Scenario: Records in shape, each code once, each citation of a standing record, and each accepted decision realised or a process one pass
    Given a log with D-14 accepted, D-15 superseded by D-21, D-16 a process decision, and code citing D-14 and D-21
    When the log and the code are confronted
    Then every record gate passes

  @RCGTR-B02 @unit-level
  Scenario: A record file that keeps every record it had at the base passes
    Given a committed log with D-14 and D-15
    When D-14 is revised and D-15 superseded by a new D-16
    Then the history is kept

  @RCGTR-E01 @unit-level
  Scenario: Records out of shape, codes twice, citations of missing or superseded records fail; an accepted decision nothing realises is pending
    Given D-14 declared in two files, records with no status, an unknown status and no successor, a file citing D-15 and D-99, and D-14 cited by nothing
    When each is confronted
    Then each fails naming its defect, and D-14 is pending

  @RCGTR-E02 @unit-level
  Scenario: A record the file had at the base and no longer has fails naming it
    Given the committed log with D-14 and D-15
    When D-15 is deleted
    Then it fails naming D-15
