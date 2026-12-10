# language: en
# @anchors
#   code: DSFTB
#   ref: DSKIX
#   updated_at: 2026-12-10
#   layer: feature

@DSKIX
Feature: Disk — what a project holds on disk, measured and saved

  @DSKIX-B01 @unit-level
  Scenario: The volume's free space is read live
    Given a project folder
    When the volume is read
    Then its free space is positive and no more than its total

  @DSKIX-B02 @unit-level
  Scenario: Each declared output is measured once where it lies, with its idle share
    Given a project with a dependencies folder nested in another and an old cache file
    When the project is measured
    Then the outer folder is measured once with what it holds, the old cache counts as idle, and .git is left out

  @DSKIX-B03 @unit-level
  Scenario: The worktrees are listed with what in each exists nowhere else
    Given a project with a clean worktree, a worktree with a change not committed, and a folder with no repository
    When the project is measured
    Then each is listed once, the changed one says its pending work, and the folder says it has no repository

  @DSKIX-B04 @unit-level
  Scenario: The measure is saved and read back
    Given a measure
    When it is saved and read back, and when none was saved
    Then it reads as it was, and none reads as none

  @DSKIX-B05 @unit-level
  Scenario: A limit past is said, with commands only for what can go
    Given a measure with an item over its limit and stale worktrees, one of them with pending work
    When the warnings are asked
    Then the item and the stale worktrees are warned, with a command for the clean one and none for the pending one

  @DSKIX-B06 @unit-level
  Scenario: The measure is said as lines
    Given a measure, and no measure
    When the lines are asked
    Then they say the volume, when it was measured, each item and the worktrees, or how to measure

  @DSKIX-E01 @unit-level
  Scenario: A volume that is not there, and a path that cannot be read
    Given a root that does not exist, and a tree with a folder that cannot be read
    When the volume is read and the tree is measured
    Then the volume read fails, and the measure leaves the folder out and keeps the rest

  @DSKIX-E02 @unit-level
  Scenario: A worktree whose repository does not answer is pending
    Given a worktree folder whose repository is broken
    When the project is measured
    Then the worktree says its content is unreadable, and no command suggests removing it

  @DSKIX-E03 @unit-level
  Scenario: A saved measure that does not parse
    Given a saved measure that is not JSON
    When it is read
    Then the read fails

  @DSKIX-X01 @unit-level
  Scenario: Measuring removes nothing
    Given a project with a declared output over its limit
    When it is measured and warned about
    Then every file is still there

  @DSKIX-X02 @unit-level
  Scenario: No stack's output is known by itself
    Given a project with a dependencies folder and no declared output
    When it is measured
    Then no item is reported

  @DSKIX-B07 @unit-level
  Scenario: The clearing plans the least important and largest idle places first
    Given a measure with an idle cache, an idle build, a fresh build, a record, and a build inside a worktree with changes
    When the clearing is planned, with all asked and with a few bytes asked
    Then it plans the cache then the build, keeps the fresh, the pending and says why, never plans the record, and stops once the bytes are freed

  @DSKIX-B08 @unit-level
  Scenario: Each place is confronted again before it goes, and recorded
    Given a plan of three places: one idle and free, one a process works in, one under which git tracks a file
    When the clearing runs
    Then only the first is removed and recorded, and the others are kept saying why

  @DSKIX-B09 @unit-level
  Scenario: The saved measure forgets what was cleared
    Given a measure with two places of an item
    When one is cleared and forgotten
    Then the item counts only the other

  @DSKIX-B10 @unit-level
  Scenario: The project's folders are its root and its worktrees
    Given a project with a git worktree and a declared folder of copies
    When its folders are asked
    Then they are the root, the worktree and the copy, each once
