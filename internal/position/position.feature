# language: en
# @anchors
#   code: PSTNC
#   ref: PSTNA
#   updated_at: 2026-12-22
#   layer: feature

@PSTNA
Feature: Position — where the work on some files stands now, computed

  @PSTNA-B01 @unit-level
  Scenario: Files fall into their units, or outside the map
    Given a map with the units LOGIN and PAYMT and a new file
    When the position of a login file, a payment file and the new file is computed
    Then there are two units in that order, and the new file is outside the map

  @PSTNA-B02 @unit-level
  Scenario: The map is behind on a file that changed
    Given a file whose content's revision is no longer its node's
    When the position is computed
    Then its unit names it as one the map is behind on

  @PSTNA-B03 @unit-level
  Scenario: What the last check said of a unit
    Given a check older than a change to one file, with blocking, informing, waived, judged and passed findings
    When the position is computed
    Then the unit is behind the check, names the waiver, one judgment, the blocking and informing counts by gate; with no check, nothing

  @PSTNA-B04 @unit-level
  Scenario: A spec committed after its code
    Given a unit whose spec was committed after its code, and one the other way
    When the position is computed
    Then only the first says the spec came after

  @PSTNA-B05 @unit-level
  Scenario: The step of the newest run on the files
    Given journal runs on other files, an older one on the file and the newest one on it with a step
    When the position is computed
    Then the step is the newest run's, with its exits

  @PSTNA-B06 @unit-level
  Scenario: The schema names every field a position writes
    Given the schema anchors.position.v1
    When its fields are compared with the position's
    Then each matches

  @PSTNA-E01 @unit-level
  Scenario: A missing map or missing commit dates leave their part out
    Given no map, and then a map with no commit dates
    When the position is computed
    Then with no map every file is outside it, and with no dates no spec is said to come after

  @PSTNA-B07 @unit-level
  Scenario: Where the work in a worktree was
    Given a test run in the worker flow and then a check, in one worktree, and a run in another
    When where the work was is asked for the first worktree
    Then it is the check's step in the worker flow only

  @PSTNA-B08 @unit-level
  Scenario: Where a result takes the work
    Given the work last in the worker flow
    When a check bars
    Then the move is from WORKR-T07 to WORKR-T08

  @PSTNA-B09 @unit-level
  Scenario: Marks, and a spec after its code declared
    Given the card marked approved then reopened, and the spec's last commit declaring spec-follows-code
    When the position is computed
    Then the mark is reopen and the spec after its code is declared
