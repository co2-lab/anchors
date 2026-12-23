# language: en
# @anchors
#   code: CCFCM
#   ref: CMCLC
#   updated_at: 2026-12-23
#   layer: feature

@CMCLC
Feature: CommonCLI — the contract every command shares: how a path becomes a node, how "not governed" is signalled, what the binary says it is

  @CMCLC-B01 @unit-level
  Scenario: The not-governed error names the path
    Given the path "docs/notes.txt" that no layer governs
    When the not-governed error is built and read
    Then its message contains "\"docs/notes.txt\"" and "not governed", and the path can be read back from the error

  @CMCLC-B02 @unit-level
  Scenario: The not-governed exit code is 3
    Given the exit code the commands use for a path that is not governed
    When a script reads it
    Then it is 3

  @CMCLC-B03 @unit-level
  Scenario: A root-relative path is kept, cleaned
    Given a project root holding "pkg/a/x.spec.md"
    When the argument "pkg/a/../a/x.spec.md" is resolved
    Then the node identifier is "pkg/a/x.spec.md"

  @CMCLC-B04 @unit-level
  Scenario: A path absent under the root is resolved from the working directory
    Given a project root that has no "ghost.ts"
    When the argument "ghost.ts" is resolved
    Then the result is the working directory's "ghost.ts" expressed relative to the root, with forward slashes

  @CMCLC-B05 @unit-level
  Scenario: A node exists only by its exact identifier
    Given a map holding "a/x.spec.md" and "a/x.ts"
    When "a/x.ts", "a/y.ts", and "a/x.ts" against no map are looked up
    Then the answers are true, false and false

  @CMCLC-B06 @unit-level
  Scenario: A task slug drops only the last extension
    Given the paths "pkg/a/x.ts", "pkg/a/x.spec.md" and "Makefile"
    When each is turned into a task slug
    Then the slugs are "pkg/a/x", "pkg/a/x.spec" and "Makefile"

  @CMCLC-B07 @unit-level
  Scenario: An unstamped build says it is a development build
    Given a binary built with no version stamp
    When its version, commit and date are read
    Then they are "dev", "none" and "unknown"

  @CMCLC-I01 @unit-level
  Scenario: Root-relative and absolute names of one file resolve to one node
    Given a project root holding "pkg/a/x.spec.md"
    When the file is resolved by its root-relative path and by its absolute path
    Then both give "pkg/a/x.spec.md"

  @CMCLC-E01 @unit-level
  Scenario: A path that cannot be related to the root is kept as given
    Given the relative root "relroot" and the absolute argument "/abs/x"
    When the argument is resolved
    Then the result is "/abs/x"

  @CMCLC-B08 @unit-level
  Scenario: A list of files is read the same way by every command
    Given arguments with a file, a comma-separated list with blanks, and a file named twice
    When they are read as files, directly and through a command that takes files
    Then each file comes once, in order, and the command is marked as taking files

  @CMCLC-B09 @unit-level
  Scenario: An exit code is an error carrying the code
    Given the exit code 4
    When it is read as an error
    Then it says exit status 4 and keeps its code

  @CMCLC-B10 @unit-level
  Scenario: A configuration that does not load is an error, an absent one is not
    Given a root with no anchors.yaml, one with a valid one, and one with a field the binary does not know
    When the configuration is loaded for each
    Then the first is nil without error, the second loads, and the third answers its error

  @CMCLC-B11 @unit-level
  Scenario: A folder argument is replaced by the map's files inside it
    Given a map with two flows under apps/mobile/.maestro and a file elsewhere
    When the folder, the file and a name of nothing are expanded
    Then the two flows come sorted, then the file and the name as they were

  @CMCLC-B12 @unit-level
  Scenario: A command that takes files reads them from a list too
    Given a list file with two paths, a blank line and a comment, and a command that asks for one file at least
    When the command runs with the list alone, with the list from the standard input, and with a list that does not exist
    Then it gets the two paths in both readings, and fails naming the missing list

  @CMCLC-B13 @unit-level
  Scenario: --changed alone takes what the worktree changed
    Given a repository with a committed file, a changed one, a staged one and an untracked one
    When --changed is resolved alone, beside a file, and in a clean repository
    Then alone it names the three changed files, beside a file it names that file, and clean it is refused
