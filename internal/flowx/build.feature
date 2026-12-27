# language: en
# @anchors
#   code: BLFTB
#   ref: FLBLF
#   updated_at: 2026-12-27
#   layer: feature

@FLBLF
Feature: FlowBuild — assembling the work-flow graph from the project's flow and action files

  @FLBLF-B01 @unit-level
  Scenario: Actions then flows are read in a stable order, and no flows give no graph
    Given a project with no "process/" folder, and a project with the actions "b" and "a" and the flows "z" and "m"
    When each flow graph is built
    Then the first has no graph and no error, and the second reads "a", "b", then "m", "z"

  @FLBLF-B02 @unit-level
  Scenario: Every coded heading is a state of its file
    Given the unblocking flow with five coded headings
    When the flow graph is built
    Then it has 5 states, each recorded with its title and the flow file

  @FLBLF-B03 @unit-level
  Scenario: Exits belong to the state above them
    Given the unblocking flow whose ATTACKING state lists two exits, and a flow with an exit written above every state
    When the flow graphs are built
    Then ATTACKING has two exits, the second to "DSTRV-N04" with its condition, and the stray exit belongs to nobody

  @FLBLF-B04 @unit-level
  Scenario: A line with two codes routes a result
    Given a step whose section says "- `ACTST-O01` STALE → `FLOWX-T01`"
    When the flow graph is built
    Then the step has one transition, on "ACTST-O01", to "FLOWX-T01"

  @FLBLF-B05 @unit-level
  Scenario: Terminal is declared, not inferred
    Given the unblocking flow where FIXED declares "@terminal" and MEASURED has an exit
    When the flow graph is built
    Then FIXED is terminal and MEASURED is not

  @FLBLF-B06 @unit-level
  Scenario: The piece a step fits is read in any language
    Given a step saying "Fits: `ACMAP`", a step with no piece, and a Spanish flow saying "Encaja: `ACTST`"
    When the flow graphs are built
    Then the steps fit "ACMAP", nothing, and "ACTST"

  @FLBLF-B07 @unit-level
  Scenario: A suggested reaction is recorded as a suggestion
    Given an action whose result STALE says "Sugere: `anchors map build`" and whose result FINE suggests nothing
    When the flow graph is built
    Then STALE carries the suggestion and FINE carries none

  @FLBLF-B08 @unit-level
  Scenario: A routed result keeps the prose around its two codes as its condition
    Given a step whose results are "`ACTST-O01` STALE → `FLOWX-T02`", "`ACTST-O02` BLOCKED -> `FLOWX-T03` when the fix is ready." and "on `ACTST-O03` go to `FLOWX-T04`"
    When the flow is built
    Then the conditions are "STALE", "BLOCKED when the fix is ready" and "on go to"

  @FLBLF-E01 @unit-level
  Scenario: A flows folder, actions folder or flow file that cannot be read is an error
    Given a project whose "flows" is a file, one whose "process/actions" is a file, and ones with a flow file and an action file that cannot be read
    When each is built
    Then each build returns an error

  @FLBLF-B09 @unit-level
  Scenario: The project's flows replace Anchors' by code and add to them
    Given Anchors' flows AAAAA and BBBBB, and a project with its own AAAAA and a CCCCC
    When the flows are loaded
    Then the project's AAAAA stands in Anchors' place, BBBBB stays, CCCCC comes after, and a project with no flows follows only Anchors' own

  @FLBLF-B10 @unit-level
  Scenario: A step's slot is read from its section
    Given a step that declares "@slot: before_plan" and one that declares nothing
    When the flow is built
    Then only the first has the slot

  @FLBLF-B11 @unit-level
  Scenario: The project's flows before the plan fill the slot in order
    Given a process whose slot step leads to the plan, and the project's flows PROTO and VALID
    When the flows are loaded with before_plan PROTO, NOPEX and VALID
    Then the slot leads to PROTO, PROTO's end to VALID, VALID's end to the plan, and without project flows the slot still leads to the plan

  @FLBLF-B12 @unit-level
  Scenario: The flows the binary carries have no dangling link, unreachable step or end leading nowhere
    When Anchors' own flows are loaded
    Then no link is dangling, no step is unreached, and no fitted flow's end is left without a way on

  @FLBLF-B13 @unit-level
  Scenario: The process flows at the old place are listed and moved to process/
    Given a project with flows/work.flow.md, flows/actions/check.action.md and an end-to-end script flows/login.yaml
    When the old place is listed and moved
    Then the flow and the action go to process/, the script stays, and a second run finds nothing
