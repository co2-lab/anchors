# language: en
# @anchors
#   code: IMFTM
#   ref: MPCTI
#   updated_at: 2026-12-23
#   layer: feature

@MPCTI
Feature: Impact — what a change to one file reaches, in both directions of the map

  @MPCTI-B01 @unit-level
  Scenario: A change to a spec propagates down to the code and the test it specifies
    Given a project whose login spec specifies a login code file and a login test
    When the impact of the login spec is asked
    Then the propagate direction lists the login code file and the login test

  @MPCTI-B02 @unit-level
  Scenario: A change to the code is validated up against its spec and its guide
    Given a project whose login code file is specified by the login spec and governed by the code guide
    When the impact of the login code file is asked
    Then the validate direction lists the login spec and the code guide

  @MPCTI-B03 @unit-level
  Scenario: An empty direction is said explicitly instead of printed as an empty list
    Given a login spec that nobody governs and a login code file nothing depends on
    When the impact of each is asked
    Then the spec reads that it is not governed by anyone and the code reads that no child depends on it

  @MPCTI-B04 @unit-level
  Scenario: A root-relative, native-separator or absolute argument resolves to the same node id
    Given a project with the file packages/backend/services/auth.spec.md
    When the argument is given root-relative with slashes, with the native separator, and absolute
    Then each one resolves to the id packages/backend/services/auth.spec.md

  @MPCTI-B05 @unit-level
  Scenario: A relative argument that does not exist under the root is resolved from the working directory
    Given a project with the file packages/backend/x.spec.md and the command running from its packages folder
    When the argument backend/x.spec.md is resolved
    Then it resolves to the id packages/backend/x.spec.md

  @MPCTI-I01 @unit-level
  Scenario: The resolved node id always uses forward slashes
    Given a native-separator path that names nothing on disk
    When the argument is resolved
    Then the result carries no backslash

  @MPCTI-X01 @unit-level
  Scenario: The impact query leaves the map unchanged
    Given a project with a built map
    When the impact of the login spec is asked
    Then the map is byte for byte what it was

  @MPCTI-E01 @unit-level
  Scenario: When none of the files is a node of the map the query is refused
    Given a project whose map has no node for src/ghost.ts nor src/other-ghost.ts
    When the impact of src/ghost.ts alone, and then of both, is asked
    Then it fails saying the file is not in the map, and then that none of the 2 files is

  @MPCTI-B10 @unit-level
  Scenario: A file outside the map is set aside with a warning and the others are answered
    Given a project with a built map, a config file it has no node for, and a gate whose cache inputs match it
    When the impact of the login spec and the config file is asked
    Then the spec is answered, the config is listed apart as outside, and the warning names the gate whose cached verdict it reaches

  @MPCTI-E02 @unit-level
  Scenario: Without a map the impact query fails and asks for the map build
    Given a directory with no map
    When the impact of a file is asked there
    Then it fails with a hint to run the map build

  @MPCTI-B06 @unit-level
  Scenario: A frozen part the change reaches is listed apart
    Given a project whose anchors.yaml freezes the folder of the spec's test
    When the impact of the spec is asked
    Then the code is among the parts to redo, and the test is under the frozen heading with its freeze

  @MPCTI-B07 @unit-level
  Scenario: Without --propagate only the direct dependents show; indirect and cascade climb with the path of each item
    Given a screen imported by a navigator that an app and, for its types, another screen import
    When impact runs on the screen, with --propagate indirect, and with --propagate cascade --stop-at the navigator
    Then the direct level holds the navigator, the test and the capture; the indirect adds the app with its path and the types-only importer marked; the stop leaves the indirect level empty

  @MPCTI-B08 @unit-level
  Scenario: The tests to run again are grouped by layer, and the files and json formats print them for a runner and an agent
    Given the same project with a unit and a vr suite
    When impact runs on the screen, as text, as files of the vr layer, and as json
    Then the tests show under their layers, the files format prints the capture alone, and the json carries levels, paths and layers

  @MPCTI-B09 @unit-level
  Scenario: More than one file is asked about at once
    Given the same project
    When impact runs on the util and the app together
    Then it names both and lists the dependents and tests of each

  @MPCTI-E03 @unit-level
  Scenario: An unknown --propagate, --format or --stop-at is refused
    Given the same project
    When impact runs with --propagate all, --format yaml, or --stop-at "src/[x"
    Then each is refused

  @MPCTI-B11 @unit-level
  Scenario: impact with no file answers for what the worktree changed
    Given a repository with a mapped file changed
    When impact runs with no file, and again in a clean repository
    Then it answers for the changed file, and clean it is refused

  @MPCTI-B12 @unit-level
  Scenario: What a guide governs is judged again, not run
    Given a guide that governs a test and a code file, read by one judgment gate, and a second guide no judgment gate reads
    When impact runs for each guide
    Then the governed files are listed as dependents, and no test is to run again
    And the first names the judgment gate with the files it governs, and the second is named as a guide no judgment reads
