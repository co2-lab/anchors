# language: en
# @anchors
#   code: FLPSF
#   ref: FLPSS
#   updated_at: 2026-12-24
#   layer: feature

@FLPSS
Feature: FileOps — read and write a project's files with a hash in between

  @FLPSS-B01 @unit-level
  Scenario: A path that leaves the root is refused
    Given a project with src/a.go
    When src/../src/a.go, its absolute path, ../x, a path elsewhere and a link out of the root are resolved
    Then the first two give src/a.go and the others are refused

  @FLPSS-B02 @unit-level
  Scenario: A read gives the lines numbered and the hashes
    Given a text file of ten lines, an image and a notebook
    When lines 2 to 4 are read, then the whole file, the image and the notebook
    Then the range gives its lines numbered and both hashes, the image comes whole and the notebook as its cells

  @FLPSS-E01 @unit-level
  Scenario: A file that does not exist is refused
    Given a project without none.txt
    When none.txt is read
    Then it is refused

  @FLPSS-B03 @unit-level
  Scenario: A write creates, or overwrites with the whole file's hash
    Given a.txt
    When new.txt is written with no hash, a.txt with no hash, with a range's hash, with its hash, and again with the old hash
    Then new.txt is created, the next two are refused, the overwrite applies, and the last is a conflict

  @FLPSS-B04 @unit-level
  Scenario: An edit is checked against the hash: whole file, or the lines read
    Given a.txt of ten lines
    When it is edited as read, then with the old whole hash, then with no hash; and with the hash of lines 6 to 8 after lines were added above, for a text outside them, and after line 7 changed
    Then the first applies, a conflict, a refusal pointing to a read; rebased, refused as not read, and a conflict showing what line 7 holds now

  @FLPSS-B05 @unit-level
  Scenario: An edit of several files writes all or none
    Given a.txt and b.txt
    When one edit changes both and the change of b.txt does not find its text, then both find it
    Then nothing is written the first time, and both the second

  @FLPSS-B06 @unit-level
  Scenario: Forbidden files and writes over the cap are refused
    Given a policy forbidding go.sum, capping 10 bytes and stamping each content
    When go.sum is edited, 11 bytes written and a.txt edited
    Then go.sum is refused with the reason, the write refused naming max_write, and a.txt written stamped

  @FLPSS-B07 @unit-level
  Scenario: Two calls with the same hash never both pass
    Given a.txt read once
    When eight edits with that hash run at once
    Then one applies and the others are conflicts

  @FLPSS-B08 @unit-level
  Scenario: An applied edit answers its diff and the lines it touched
    Given the edit that applied
    When its answer is read
    Then it counts one line added and one removed, its diff replaces l5 by five, and the touched lines show line 5

  @FLPSS-B09 @unit-level
  Scenario: Each call leaves a line per file, refused ones too
    Given no ANCHORS_SESSION, then ANCHORS_SESSION=s1
    When a refused edit and an applied write are logged
    Then the log holds two lines, the first with a null session and its reason, the second with s1

  @FLPSS-E02 @unit-level
  Scenario: A lock that cannot be taken refuses the call
    Given a project whose .anchors is a file
    When a file is written
    Then the call is refused
