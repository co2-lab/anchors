# language: en
# @anchors
#   code: DRFDA
#   ref: DCRCD
#   updated_at: 2026-11-30
#   layer: feature

@DCRCD
Feature: Decision records

  @DCRCD-B01 @unit-level
  Scenario: A log's rows whose first cell is a code are records, with the status in the project's words, the successor of a superseded one and why one is realised by no code
    Given a log in Portuguese with an accepted, a superseded and a process decision, and a row that is no code
    When its records are read
    Then three come, with their statuses, the successor and the reason

  @DCRCD-B02 @unit-level
  Scenario: A document whose title names a code is one record, its status and successor read from its text
    Given an ADR superseded by ADR-0015, and the same text in a layer with no code pattern
    When each is read
    Then the first is one superseded record naming its successor, the second has none

  @DCRCD-B03 @unit-level
  Scenario: The record codes a file names are its citations; a record file's own codes are not
    Given a comment citing D-14 twice and ADR-0011, and an ADR citing the one it supersedes
    When their citations are read
    Then the first cites ADR-0011 and D-14 once each, the second only the superseded one
