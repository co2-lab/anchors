# language: en
# @anchors
#   code: SNPFT
#   ref: SNPSH
#   updated_at: 2026-12-24
#   layer: feature

@SNPSH
Feature: Snapshot — a copy of the uncommitted work a command is about to discard

  @SNPSH-B01 @unit-level
  Scenario: The commands that discard uncommitted work are recognized
    Given a repository with a.txt and dir/c.txt changed and new.txt untracked
    When checkout, restore, reset --hard, switch --discard-changes, stash, clean, rm, cp and mv are looked at
    Then each names the changed files it would discard, stash -u and clean the untracked one too, and stash drop its stash
    And git log, restore --staged, clean -n, ls and rm --cached discard nothing

  @SNPSH-B02 @unit-level
  Scenario: A snapshot keeps the files and their hashes in the git dir
    Given a.txt and b.txt changed
    When a snapshot is taken of them and of a file that does not exist
    Then it holds the two files, in the worktree's git dir, and a command with nothing to keep takes none

  @SNPSH-B04 @unit-level
  Scenario: Restore writes back what the command discarded, not what changed after
    Given a snapshot before a reset --hard, settled after it, and b.txt changed by someone after
    When it is restored, and then restored with force
    Then a.txt comes back and b.txt is refused, and forced, b.txt comes back too

  @SNPSH-B05 @unit-level
  Scenario: Snapshots are listed with the latest first
    Given two snapshots a second apart
    When they are listed
    Then the later one comes first

  @SNPSH-B03 @unit-level
  Scenario: Snapshots are capped in size and age
    Given a cap of 250 bytes and an hour, and a snapshot two hours old
    When a new snapshot is taken
    Then the old one is pruned

  @SNPSH-E02 @unit-level
  Scenario: Files that do not fit the cap are refused
    Given a cap of 250 bytes
    When a file of 300 bytes is to be kept
    Then the snapshot is refused as too large

  @SNPSH-E01 @unit-level
  Scenario: Outside a git work tree there is nowhere to keep them
    Given a folder with no git
    When a snapshot is taken
    Then it is an error
