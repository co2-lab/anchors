# language: en
# @anchors
#   code: FLPCF
#   ref: FLPCS
#   updated_at: 2026-12-24
#   layer: feature

@FLPCS
Feature: FileOpsCommands — anchors read, write and edit

  @FLPCS-B01 @unit-level
  Scenario: read prints the hashes, then the lines numbered
    Given a.go
    When anchors read a.go --offset 7 --limit 1 runs
    Then it prints the whole file's hash, the range's hash and line 7 numbered

  @FLPCS-B05 @unit-level
  Scenario: --json prints the result as the MCP tool gives it
    Given a.go
    When anchors read a.go --hash-only --json runs
    Then it prints content with the hashes alone, structuredContent anchors.read/v1 and isError false

  @FLPCS-B02 @unit-level
  Scenario: write takes its content from a file or the flag, creating or overwriting
    Given in.txt
    When b.txt is written from in.txt, then with --content and no hash, then with its hash
    Then b.txt is created, the second ends with exit 1, and the third overwrites it

  @FLPCS-E01 @unit-level
  Scenario: write with no content is refused
    Given a project
    When anchors write b.txt runs with neither --content-file nor --content
    Then it is an error

  @FLPCS-B03 @unit-level
  Scenario: edit takes pairs for one file, or --file for each of several
    Given a.go and b.go
    When a.go is edited with an unpaired --old, then with a pair; b.go through an edits file naming c.go, then through a request file; and a.go with --file b.go
    Then the unpaired one is refused, the pair applies, the call naming c.go writes nothing, the request file applies, and the last is refused

  @FLPCS-B04 @unit-level
  Scenario: The project's own and managed files are refused; the header date is set
    Given go.sum declared managed, anchors.progress.md and files.max_write 200
    When each is edited, a.go is edited and 201 bytes are written
    Then go.sum and the progress file are refused never by hand, a.go carries today's updated_at, and the big write is refused
