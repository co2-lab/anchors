# language: en
# @anchors
#   code: HSFTH
#   ref: HSTRY
#   updated_at: 2026-12-17
#   layer: feature

@HSTRY
Feature: History — the CI's results commit by commit

  @HSTRY-B01 @unit-level
  Scenario: The history is the notes of the branch's commits, newest first
    Given three commits, the first and the last with a CI note
    When the history is read
    Then it lists the last and the first, newest first, and leaves the middle out

  @HSTRY-B02 @unit-level
  Scenario: A gate's history holds its counts and, when asked, its findings
    Given notes with two gates and findings of each
    When the history of one gate is read with its findings
    Then each entry holds that gate's counts and findings alone, and what the note left out

  @HSTRY-B03 @unit-level
  Scenario: The notes are fetched before they are read
    Given a ledger holding a note of a commit the reader's clone has
    When the history command runs in the reader's clone
    Then it lists the commit with the ledger's note

  @HSTRY-B04 @unit-level
  Scenario: Each commit is a line, and no note says how to keep them
    Given a history of one failed commit with a finding of the gate asked, and a history with no note
    When each is printed
    Then the first prints the commit's line and its finding, and the second how the CI keeps notes

  @HSTRY-E01 @unit-level
  Scenario: A ref that names no commit is refused
    Given a repository
    When the history of a ref that does not exist is read
    Then it is refused saying what to give

  @HSTRY-E02 @unit-level
  Scenario: A configuration that does not load fails the command
    Given a project whose anchors.yaml does not parse
    When the history command runs
    Then it fails naming the configuration

  @HSTRY-E03 @unit-level
  Scenario: A note that does not read as a check's result is left out
    Given two commits, one noted with a check's result and one with text
    When the history is read
    Then it lists the first alone
