# language: en
# @anchors
#   code: DRFDA
#   ref: DCRCD
#   updated_at: 2026-12-01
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

  @DCRCD-B04 @unit-level
  Scenario: A layer that names its columns reads each field under its header
    Given a risk table whose headers are Prob., Impacto, Exposição, Dono and Situação, a row citing D-03
    When it is read with those columns
    Then each field is the cell under its header, the status comes from its column, and D-03 is the row's citation

  @DCRCD-B05 @unit-level
  Scenario: Each kind of record has its own canonical statuses
    Given a vulnerability written "Corrigida", mapped to fixed, and one written "Aberta"
    When they are read
    Then the first is fixed and the second open, statuses a decision does not have
