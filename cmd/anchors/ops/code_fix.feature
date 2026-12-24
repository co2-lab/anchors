# language: en
# @anchors
#   code: CFFCD
#   ref: CDFXC
#   layer: feature

@CDFXC
Feature: CodeFix — every code that leaves Anchors' rules, rewritten into the one they give

  @CDFXC-B01 @unit-level
  Scenario: --dry lists each wrong code with the code that replaces it, and what no rule fixes apart, writing nothing
    Given a project whose spec owns a code made by hand, whose feature cites "PQRST-B01#2" and "PQRST-B2", and whose spec numbers a rule past 999
    When anchors code fix runs with --dry
    Then the three fixes are listed with their codes, the rule past 999 apart saying why, and nothing is written

  @CDFXC-B02 @unit-level
  Scenario: Without --dry every fix is written and the map is rebuilt
    Given the same project
    When anchors code fix runs
    Then the unit's code is renamed in its spec, its rules, the feature and the code file, the feature's sub-codes are fixed, the rule past 999 is renamed with its unit and left as numbered, and the map carries the new code

  @CDFXC-B03 @unit-level
  Scenario: --only fixes only what it names and --skip leaves what it names
    Given the same project
    When anchors code fix runs skipping the unit's code and the features, and again with only "PQRST-B2"
    Then what --skip names is left as written, and only "PQRST-B2" is fixed in the second
    And a fix is named by its code, its path and a glob over it, and --skip wins over --only

  @CDFXC-B04 @unit-level
  Scenario: --json writes the report as anchors.codefix/v1
    Given the same project
    When anchors code fix runs with --dry and --json
    Then the report says nothing was written and carries the three fixes, the one with no fix, and the unit's fix marked as the unit's

  @CDFXC-B05 @unit-level
  Scenario: A project whose codes all follow the rules is said so
    Given a plan with no fix
    When the report is written
    Then it says every code follows Anchors' rules

  @CDFXC-B06 @unit-level
  Scenario: A renamed code follows into the configuration and the tracked files the map does not govern, never into an untracked one
    Given the same project in git, its configuration citing the unit's code, a progress file with the unit's phase and the bare word, and an untracked draft citing a rule
    When anchors code fix runs
    Then the configuration and the progress file follow the new code, the bare word stays, and the untracked draft is left as written

  @CDFXC-E01 @unit-level
  Scenario: With no map the command says to build it
    Given a project with no map
    When anchors code fix runs
    Then it fails saying to run anchors map build

  @CDFXC-B07 @unit-level
  Scenario: An applied fix keeps the proofs and the evidence
    Given a map proving a unit's scenario and a test file the fix rewrites
    When the fixes are applied
    Then the rebuilt map holds the proof under the new code and the test's evidence fresh

  @CDFXC-B08 @unit-level
  Scenario: A file --skip names and the history are never written, and their mentions are listed, in --dry too
    Given a code to fix, cited in a file --skip names, in the configuration, the progress file, an old push review, and listed in an @used-by
    When code fix runs with --dry, then for real
    Then the dry run lists each kept mention by file and line, the kept files stay as written, and the @used-by follows

  @CDFXC-B09 @unit-level
  Scenario: The report lists the files the fix writes, in --dry too
    Given a code to fix, cited in a file --skip names, the progress file and an @used-by beyond the fixed file
    When code fix runs with --dry --json, then for real with --json
    Then both list as writes the fixed file and the one with the @used-by, with the lines each changes
    And neither lists the file --skip names nor the progress file
