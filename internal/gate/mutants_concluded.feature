# language: en
# @anchors
#   code: MCFMT
#   ref: MTCNM
#   layer: feature

@MTCNM
Feature: MutantsConcluded — every surviving mutant carries its answer

  @MTCNM-B01 @unit-level
  Scenario: A survivor with no conclusion fails, naming its lines and the ways out
    Given a code file with survivors on two lines and no mark
    When mutants-concluded confronts it
    Then it fails naming the two lines, a test citing the rule, @equivalent and @spec-gap

  @MTCNM-B02 @unit-level
  Scenario: A survivor marked equivalent is concluded
    Given a survivor whose line carries "@equivalent: the log text changes nothing", and another whose line above carries it
    When mutants-concluded confronts it
    Then it passes

  @MTCNM-B03 @unit-level
  Scenario: A survivor marked as a spec gap waits for the spec
    Given a survivor marked "@spec-gap: #42", then the same with another survivor left open
    When mutants-concluded confronts each
    Then the first waits naming the line, and the second fails for the open one

  @MTCNM-B04 @unit-level
  Scenario: A mark with no reason concludes nothing
    Given a survivor marked with a bare "@equivalent"
    When mutants-concluded confronts it
    Then it fails saying the mark has no reason, naming its line

  @MTCNM-B05 @unit-level
  Scenario: A file with no survivor passes
    Given a code file whose run reported no survivor
    When mutants-concluded confronts it
    Then it passes

  @MTCNM-B06 @unit-level
  Scenario: What has no current run leaves without a verdict
    Given a spec, a code file with no mutation run, and one whose run is of another revision
    When mutants-concluded confronts each
    Then each leaves without a verdict, saying why

  @MTCNM-B07 @unit-level
  Scenario: The catalog holds the gate, informative, waiting for an ingested signal
    Given the catalog and the gates that wait for an ingested signal
    When they are read
    Then mutants-concluded confronts code, informative, among them

  @MTCNM-B08 @unit-level
  Scenario: The survivors are read by the current scope, not by the last run
    Given a file whose isolated run left survivors on a line and whose last run, full, left them on another
    When mutants-concluded confronts it
    Then the isolated run's line is the one asked a conclusion
