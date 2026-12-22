# language: en
# @anchors
#   code: JRNLC
#   ref: JRNLA
#   updated_at: 2026-12-22
#   layer: feature

@JRNLA
Feature: Journal — one event for each command run, kept outside the tree

  @JRNLA-B01 @unit-level
  Scenario: The journal lives in git's common folder, or in the user's cache
    Given a project inside git and a folder outside it
    When their journal folders are asked
    Then the first is under the common folder and the second under the user's cache

  @JRNLA-B02 @unit-level
  Scenario: A run is opened with its command, session and parent
    Given ANCHORS_SESSION, a hosting session variable and a parent run set
    When a run is opened
    Then it carries all three and nothing is written yet

  @JRNLA-B03 @unit-level
  Scenario: Findings sum per gate, waivers are kept by name
    Given a run under way
    When the same gate adds findings twice and a waiver is added
    Then the gate's counts are summed and the waiver kept; with no run, nothing is added

  @JRNLA-B04 @unit-level
  Scenario: Ending a run writes it with its result
    Given a run opened in a project
    When it ends with exit 1
    Then one file is written whose result is failed, with its duration

  @JRNLA-B05 @unit-level
  Scenario: The journal keeps the newest runs and none too old
    Given five runs, one of them older than the age kept
    When the journal is trimmed to three
    Then the three newest remain and the old one is gone

  @JRNLA-B06 @unit-level
  Scenario: Reading after a cursor
    Given three runs and a broken file
    When the runs after the first are read, and then from a cursor older than all
    Then the later runs come oldest first with the next cursor, the broken file is unreadable, and the old cursor answers a gap

  @JRNLA-B07 @unit-level
  Scenario: Opening keeps only the project's files and the command's steps
    Given a project with a file, and arguments naming it twice, a file outside and free text
    When a run of anchors check is opened
    Then the file is kept once, and the steps are the ones that fit the check action

  @JRNLA-B08 @unit-level
  Scenario: The schemas name every field written
    Given the schemas anchors.run.v1 and anchors.journal.v1
    When their fields are compared with what a run and a listing write
    Then each matches

  @JRNLA-E01 @unit-level
  Scenario: A journal that cannot be written costs the command nothing
    Given a journal folder that is a file
    When a run ends
    Then nothing is written and nothing panics
