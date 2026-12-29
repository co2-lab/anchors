# language: en
# @anchors
#   code: PRFTG
#   ref: PRCSS
#   updated_at: 2026-12-29
#   layer: feature

@PRCSS
Feature: Processes — the processes the project starts and may forget, and the machine's limits

  @PRCSS-B01 @unit-level
  Scenario: The project names its processes and the machine's limits
    Given a kind with a pattern, an age, a memory and a CPU limit, a window, and machine limits
    When the configuration is loaded
    Then each is read, and the window is 5 minutes when unsaid

  @PRCSS-B02 @unit-level
  Scenario: A process past a limit is closed unless the project says never
    Given a kind with no clear and one with clear never
    When whether each closes is asked
    Then the first closes and the second does not

  @PRCSS-B03 @unit-level
  Scenario: A pattern is anchored when every way it matches starts the command line
    Given patterns starting with ^, in a group and in each alternative, and patterns with a way that does not
    When each is asked whether it is anchored
    Then the first ones are, and the others are not

  @PRCSS-E01 @unit-level
  Scenario: A kind that cannot be watched refuses the configuration
    Given kinds with no name, a name twice, no pattern, a pattern that does not compile, no limit, an age that does not read, and a clear misspelled
    When each is loaded
    Then each is refused naming the field
