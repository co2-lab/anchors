# language: en
# @anchors
#   code: STFTD
#   ref: STPRS
#   updated_at: 2026-12-25
#   layer: feature

@STPRS
Feature: SuiteProxy — runs the test and mutation suites the project declared, and binds their reports to the map

  @STPRS-B01 @unit-level
  Scenario: The selected suite runs at the root under a header naming it
    Given a project declaring a backend unit suite and an e2e suite
    When the test command runs for the unit layer
    Then the output shows "━━━ test [backend/unit] ━━━"
    And the e2e suite does not run

  @STPRS-B02 @unit-level
  Scenario: The report this run wrote is ingested into the map
    Given a unit suite whose command writes an lcov with one of two lines of a.go covered
    When the test command runs for the unit layer
    Then the map's a.go node carries 2 total lines and 1 covered line

  @STPRS-B03 @unit-level
  Scenario: A passing suite with no report says nothing was ingested
    Given an e2e suite that declares no report
    When the test command runs for the e2e layer
    Then it prints "[e2e] passed, but the suite declares no report — nothing was ingested."

  @STPRS-B04 @unit-level
  Scenario: A failing suite is still ingested and stops the rest
    Given a unit suite that writes an lcov and exits with failure, followed by an e2e suite
    When the test command runs for unit and e2e
    Then it fails naming the unit layer
    And the unit report reached the map
    And the e2e suite did not run

  @STPRS-B05 @unit-level
  Scenario: Without changed files the full command runs
    Given a suite declaring the full command "jest" and an incremental one
    When the command is picked with no changed file
    Then it is "jest"

  @STPRS-B06 @unit-level
  Scenario: The incremental command receives the impact path where it declares it
    Given a suite whose incremental command places the files before "--ci"
    When the command is picked for a/x.ts and b/y.ts
    Then it is "jest --findRelatedTests a/x.ts b/y.ts --ci"
    And a file of the impact path is passed as an absolute path with no backslash

  @STPRS-B07 @unit-level
  Scenario: Tests get code and tests, mutation gets only code
    Given a map where a.spec.md specifies a.go, tested by a_test.go
    When the test and the mutation commands run incrementally for a.go
    Then the test command received a.go and a_test.go as absolute paths
    And the mutation command received a.go and not a_test.go

  @STPRS-B08 @unit-level
  Scenario: The target fills the placeholder and is ignored without one
    Given a command with a target placeholder and a command without one
    When each is built with the target business-logic/dedup.ts
    Then the first reads "stryker run --mutate business-logic/dedup.ts"
    And the second is unchanged

  @STPRS-B09 @unit-level
  Scenario: A passing run chains coverage, and an empty chain does nothing
    Given a unit suite that passes
    When the test command runs chaining coverage
    Then the output shows "━━━ then: anchors coverage ━━━" and the line coverage section
    And an empty or blank chain runs nothing and returns no error

  @STPRS-B10 @unit-level
  Scenario: An impact path with no code file runs nothing
    Given a map holding only a spec, and a mutation suite with an incremental command
    When the mutation command runs incrementally for that spec
    Then it prints "the impact path reaches no code file — nothing to run."
    And the suite does not run

  @STPRS-B11 @unit-level
  Scenario: A passing run chains the check over the suite's own scope
    Given a unit suite that passes and a gate that passes
    When the test command runs chaining check, once in full and once for the changed a.go
    Then the full run's check reads "check --all" and the incremental run's check does not

  @STPRS-B13 @unit-level
  Scenario: A report stamped by a coarse clock just before the start is this run's
    Given a report whose modification time is half a second before the run's start
    When the run's reports are ingested
    Then it reaches the map, and a report from years before still does not

  @STPRS-I01 @unit-level
  Scenario: A report older than the run is never ingested
    Given a suite whose declared report was last written before the run
    When the test command runs for that suite
    Then it prints "report OLDER than this run"
    And the map keeps the signal it had

  @STPRS-X01 @unit-level
  Scenario: The declared command runs as declared
    Given a suite declaring "yarn test:unit" with no placeholder
    When the command is built with a target
    Then it is exactly "yarn test:unit"

  @STPRS-E01 @unit-level
  Scenario: The suite commands without configuration fail
    Given a directory with no anchors.yaml
    When the test command runs
    Then it fails naming "load anchors.yaml"

  @STPRS-E02 @unit-level
  Scenario: A section with no suite shows how to declare it and fails
    Given a project with no mutation section and no tests section
    When the mutation and the test commands run
    Then the mutation command fails with "no suite declared in `mutation:`" after showing the mutation report to declare
    And the test command shows the junit and lcov reports to declare

  @STPRS-E03 @unit-level
  Scenario: A filter that names nothing declared is refused with what is declared
    Given a project declaring only the backend unit suite
    When the test command runs for the e2e layer, and for the mobile workspace
    Then the first fails naming e2e and listing "declared layers:     unit"
    And the second fails

  @STPRS-E04 @unit-level
  Scenario: Declared filters that match no suite together are refused
    Given a project declaring a backend unit suite and a mobile e2e suite
    When the test command runs for the unit layer in the mobile workspace
    Then it fails with "no suite matches layer(s) unit, workspace(s) mobile"

  @STPRS-E05 @unit-level
  Scenario: A target placeholder without a target is refused
    Given the command "npx stryker run --mutate {{target}}"
    When it is built with no target
    Then it fails asking for --target

  @STPRS-E06 @unit-level
  Scenario: The incremental mode without an incremental command is refused
    Given a suite declaring only "yarn test:unit"
    When the command is picked for a changed file
    Then it fails showing how to declare run_changed with {{files}}

  @STPRS-E07 @unit-level
  Scenario: A command line over the ceiling is refused before running
    Given the argv ceiling set to 10 characters and a longer declared command
    When the test command runs
    Then it fails with "(ceiling 10 on this platform)"

  @STPRS-E10 @unit-level
  Scenario: A chain naming another command is refused
    Given the chain "deploy"
    When the chain runs
    Then it fails saying check is what is accepted

  @STPRS-E09 @unit-level
  Scenario: The incremental mode without a map points at the map build
    Given a project with a suite and no map
    When the test command runs incrementally for a.go
    Then it fails with an error naming "anchors map build"


  @STPRS-B12 @unit-level
  Scenario: An incremental run hands each suite only its own impact files
    Given two suites whose paths split the project, and a change whose impact path reaches only the first
    When the incremental run goes
    Then the first receives its files and the second says the impact path does not reach it

  @STPRS-B14 @unit-level
  Scenario: An impact path over the ceiling runs in batches
    Given the argv ceiling set so one impact file fits and two do not
    When the test command runs with --changed
    Then it says it runs in 2 batches, and run_changed runs twice, one file each

  @STPRS-B15 @unit-level
  Scenario: A test that ran out of time under load runs once more, and says so
    Given a suite with retry_on_load whose run fails a test on a hook past its timeout, under a load far past the CPUs
    When the test command runs, whole and with --changed
    Then only the failed file runs again, the retry passes, the run passes, and the test is recorded as passed on retry with the load

  @STPRS-B16 @unit-level
  Scenario: Without load a timeout is not retried
    Given the same failure under a load below the threshold
    When the test command runs
    Then it fails, saying the load stayed under 2x the CPUs

  @STPRS-B17 @unit-level
  Scenario: A failed assertion is never retried, and without retry_on_load nothing is
    Given a failed assertion under load with retry_on_load, and a timeout under load without it
    When the test command runs on each
    Then both fail with no retry

  @STPRS-E08 @unit-level
  Scenario: A load threshold that does not read fails naming it
    Given retry_on_load with the load "lots"
    When the test command runs after a timeout under load
    Then it fails naming "lots"

  @STPRS-B18 @unit-level
  Scenario: An argument that is no declared layer and names a file joins --changed
    Given a project with a unit suite of the backend workspace, with no run_changed, and a test file a_test.go
    When the test command runs for layer unit, workspace backend and a_test.go, and again for "e2e"
    Then the first goes to the incremental mode, refused for its missing run_changed, and the second is refused saying an argument is a declared layer or a file

  @STPRS-B19 @unit-level
  Scenario: A run that had nothing to mutate records its files as measured
    Given a mutation suite declaring nothing_to_mutate, whose run prints that phrase and writes no report
    When anchors mutation runs for a code file
    Then the file is recorded as measured at its revision, with no mutant

  @STPRS-B20 @unit-level
  Scenario: test --changed alone runs what the worktree changed
    Given a clean repository with a declared suite
    When test runs with --changed alone
    Then it takes the worktree's changes, and with none it is refused saying to name the files

  @STPRS-B21 @unit-level
  Scenario: The runner's output goes to a log and the screen gets the suite's line and its failures
    Given a suite whose run prints, writes a JUnit report with a failure, and fails
    When test runs, then with --full
    Then the screen has the suite's line, the failing test and its message, the log has the output, and --full streams it

  @STPRS-B22 @unit-level
  Scenario: A failed run whose report names no test shows the end of its output
    Given a suite that fails before writing a report
    When test runs
    Then the screen shows the end of its output

  @STPRS-B23 @unit-level
  Scenario: --json prints anchors.test/v1 alone on stdout
    Given a suite that fails with one failing test
    When test runs with --json
    Then stdout is the JSON alone, with the run's counts, failure and log

  @STPRS-B24 @unit-level
  Scenario: A changed test runs itself, and changed code hands no code it imports
    Given a changed test, and a changed code file whose impact path holds a dependency and another test
    When the test suite is handed its files
    Then it gets the changed test, the changed code and the path's test, and not the dependency
    And mutation keeps the whole path's code

  @STPRS-B25 @unit-level
  Scenario: Changed files all outside the layers run nothing, and that is no failure
    Given a project whose suite declares run_changed
    When test --changed names .github/ci.yml and anchors.yaml
    Then it says there is nothing to run, runs no suite, and ends with success

  @STPRS-B26 @unit-level
  Scenario: A change's tests already proven at the staged tree are not run again
    Given a map whose code file a passing test reaches, both at their current revisions, and the same with the test failed, with no test reaching the code, and with the code edited since
    When fresh evidence is asked for the change of the code file
    Then only the first holds, naming the suite; the others run the tests
