# language: en
# @anchors
#   code: JRNLG
#   ref: JRNLE
#   updated_at: 2026-12-22
#   layer: feature

@JRNLE
Feature: JournalCommand — the runs of Anchors' commands here

  @JRNLE-B01 @unit-level
  Scenario: The latest runs in text
    Given a journal with three runs, one failed with a blocking gate
    When the journal is listed with a limit of two
    Then the two newest show, the failed one with its blocking gate, and the cursor; an empty journal says so

  @JRNLE-B02 @unit-level
  Scenario: The runs after a cursor as anchors.journal/v1
    Given a journal with three runs
    When it is listed as JSON after the first with a limit of one
    Then only the second comes, and the cursor is its id

  @JRNLE-B03 @unit-level
  Scenario: The journal's folder
    When the journal is asked where it lives
    Then only the folder is printed

  @JRNLE-E01 @unit-level
  Scenario: A run file that cannot be read fails the listing
    Given a journal whose run file cannot be read
    When the journal is listed
    Then the command fails

