# language: en
# @anchors
#   code: MSGFM
#   ref: MSGMA
#   updated_at: 2026-12-22
#   layer: feature

@MSGMA
Feature: MockStampGenerator — writes the missing `@contract` stamps, and never rewrites one

  @MSGMA-B01 @unit-level
  Scenario: A generated stamp passes the gate, and a change to its snippet fails it
    Given a test doubling `useBalance` with no stamp
    When the generator stamps it
    Then the gate passes
    And after `useBalance` changes, the gate fails

  @MSGMA-B02 @unit-level
  Scenario: An ambiguous specifier resolves to the test's workspace, or is skipped
    Given the same module path in two workspaces
    When a test in one of them is stamped
    Then the stamp points at its own workspace's module
    And a test outside both is skipped

  @MSGMA-B03 @unit-level
  Scenario: A stamp per factory key covers only that export
    Given a double whose factory names `useBalance`
    When another export of the module changes
    Then the stamp still passes

  @MSGMA-B04 @unit-level
  Scenario: An automock gets one stamp over the whole module
    Given a double with no factory
    When it is stamped
    Then one stamp covers the whole module

  @MSGMA-B05 @unit-level
  Scenario: A third-party double is not stamped
    Given a double of a library outside the map
    When the generator runs
    Then nothing is written

  @MSGMA-B08 @unit-level
  Scenario: A package that shares a project file's basename is not stamped
    Given a double of the package `stripe`, and the project's own infra/stripe.ts
    When the generator runs
    Then nothing is written, because a package is not a file that shares its name

  @MSGMA-B06 @unit-level
  Scenario: The header stays out of a whole-module stamp
    Given a module that opens with an @anchors header
    When it is stamped whole and only its updated_at changes
    Then the stamp still passes the gate

  @MSGMA-B07 @unit-level
  Scenario: A key added to a stamped double gets a stamp
    Given a double already stamped for one export
    When a key naming another export is added to its factory and the generator runs
    Then only the new export gets a stamp, and the existing one is untouched

  @MSGMA-I01 @unit-level
  Scenario: An existing stamp is never rewritten
    Given a test whose stamp diverges from the module
    When the generator runs
    Then the test is left untouched

  @MSGMA-I02 @unit-level
  Scenario: A repeated line never anchors a stamp
    Given a module whose first line occurs twice
    When it is stamped
    Then the anchor is a unique line and the gate passes

  @MSGMA-X01 @unit-level
  Scenario: Generator does not refresh a divergent stamp
    Given a test whose stamp diverges from the module
    When the generator runs
    Then the divergent stamp is not refreshed or rewritten, preserving the signal for human review

  @MSGMA-E01 @unit-level
  Scenario: A double detector that does not compile stops the generator with an error
    Given a project whose mock_detect pattern does not compile, or has no capture group
    When the generator runs
    Then it returns the error and writes no stamp

  @MSGMA-E02 @unit-level
  Scenario: An undeclared double detector stops the generator with an error
    Given a project that does not declare mock_detect
    When the generator runs
    Then it returns an error naming mock_detect and writes no stamp

  @MSGMA-E03 @unit-level
  Scenario: A module missing from disk is skipped and the other doubles are still stamped
    Given a test doubling a module that is gone from disk and a module that is present
    When the generator runs
    Then the missing module is listed as skipped naming its file, and the present one is stamped

  @MSGMA-B09 @unit-level
  Scenario: A member double of an imported binding is stamped for the member it names
    Given a test spying on useLimits of the hooks it imported, and on Date
    When the stamps are generated
    Then one stamp covers useLimits and the gate passes
