# language: en
# @anchors
#   code: MNFTM
#   ref: CLMNC
#   updated_at: 2026-12-25
#   layer: feature

@CLMNC
Feature: CliMain — the entry point that stamps the build identity, prints a failure once and turns it into the exit code the hooks read

  @CLMNC-B01 @unit-level
  Scenario: A failing command prints its error once and exits 1
    Given an empty directory
    When anchors no-such-command runs
    Then it exits 1
    And stderr starts with "error: " and holds the unknown-command message once

  @CLMNC-B02 @unit-level
  Scenario: A file the project does not govern exits with the not-governed code
    Given a governed project with a map and a package.json no layer matches
    When anchors check --changed package.json --no-record runs
    Then it exits 3
    And stderr says the file is not governed, as a note starting with "· " and not with "error:"

  @CLMNC-B03 @unit-level
  Scenario: The build version reaches the reported version and the map's generator
    Given a build with no link-time values
    When anchors --version runs, then anchors map build
    Then it reports "dev (commit none, built unknown)"
    And the map records generated_by: dev

  @CLMNC-B04 @unit-level
  Scenario: A renamed key in an older config points at migrate
    Given an anchors.yaml in format 1 holding trinca_opcional
    When anchors generated-paths runs
    Then it exits 1 saying `trinca_opcional` was renamed and to run anchors migrate

  @CLMNC-B05 @unit-level
  Scenario: The exit code is the command's own, and the run's record ends with it
    Given no error, a command ending with code 2, a file not governed, and another error
    When the exit code is read for each
    Then it is 0, 2, 3 and 1

  @CLMNC-B06 @unit-level
  Scenario: A command measures what it spends when asked, on the project where it is slow
    Given the two variables naming files
    When a command starts and ends
    Then both profiles are written; with neither variable, nothing is
