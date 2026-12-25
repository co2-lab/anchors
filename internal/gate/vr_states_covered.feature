# language: en
# @anchors
#   code: VSCFV
#   ref: VSCVR
#   updated_at: 2026-12-25
#   layer: feature

@VSCVR
Feature: VRStatesCovered — each state of a visual unit tied to its visual regression, both ways

  @VSCVR-B01 @unit-level
  Scenario: Nothing to confront leaves every gate without a verdict
    Given a spec node, a code file with no spec beside it, and a spec with no code
    When the four VR gates confront each
    Then each leaves without a verdict

  @VSCVR-B02 @unit-level
  Scenario: Every state needs a VR scenario
    Given a spec with states S01 and S02 and a feature with a VR scenario of S01 only
    When vr-states-covered confronts the unit's code
    Then it fails naming BUTTN-S02 and the regime tag

  @VSCVR-B03 @unit-level
  Scenario: Every VR scenario needs a VR test
    Given VR scenarios of S01 and S02 and a test naming BUTTN-VR-S01 only
    When vr-scenarios-tested confronts the unit's code
    Then it fails naming BUTTN-VR-S02 as untested

  @VSCVR-B04 @unit-level
  Scenario: Every VR scenario needs its baseline image, in any image format
    Given VR scenarios of S01 and S02, tests of both, and only Button.BUTTN-VR-S01.svg
    When vr-scenarios-tested confronts the unit's code
    Then it fails naming BUTTN-VR-S02 and the name to save it under

  @VSCVR-B05 @unit-level
  Scenario: A VR scenario of a state the spec does not register
    Given a VR scenario of S03 in a unit whose spec registers S01 and S02
    When vr-scenarios-of-states confronts the unit's code
    Then it fails naming BUTTN-S03

  @VSCVR-B06 @unit-level
  Scenario: A VR scenario of no state
    Given a VR scenario tagged @BUTTN-VR alone
    When vr-scenarios-of-states confronts the unit's code
    Then it fails naming BUTTN-VR as a scenario of no state

  @VSCVR-B07 @unit-level
  Scenario: A VR test of a scenario the feature does not declare
    Given a test naming BUTTN-VR-S01 and BUTTN-VR-S03, and a VR scenario of S01 only
    When vr-tests-of-scenarios confronts the unit's code
    Then it fails naming BUTTN-VR-S03 and the test

  @VSCVR-B08 @unit-level
  Scenario: A VR scenario carries the regime tag and the state's code, in either form
    Given scenarios tagged "@BUTTN-S01 @vr-level" and "@BUTTN-VR-S02 @vr-level", and "@BUTTN-S01 @unit-level"
    When the unit is read
    Then the VR scenarios are of S01 and S02, and the unit-level one is not a VR scenario

  @VSCVR-B09 @unit-level
  Scenario: Which tests are of the unit
    Given a flow in a folder named Button, a test beside the unit, a flow named by the code, an unrelated test, and an image
    When the unit is read
    Then the first three are of the unit, and the unrelated test and the image are not

  @VSCVR-B10 @unit-level
  Scenario: The State letter comes from the project's rule types
    Given rule_types where the letter E is the term "Estado"
    When the State letter is read
    Then it is E, and S without rule types

  @VSCVR-B11 @unit-level
  Scenario: vr-baseline accepts other image formats
    Given a VR scenario whose baseline is a jpg
    When vr-baseline confronts the feature
    Then it passes

  @VSCVR-I01 @unit-level
  Scenario: One state never answers for another
    Given S01 with scenario, test and image, and S02 with none
    When the four VR gates confront the unit's code
    Then the failures name S02 alone

  @VSCVR-E01 @unit-level
  Scenario: A code file with no spec beside it leaves without a verdict
    Given Button.styles.ts with no spec of its own
    When vr-states-covered confronts it
    Then it leaves without a verdict, saying there is no spec beside it

  @VSCVR-E02 @unit-level
  Scenario: A unit with no feature has no VR scenario
    Given a visual unit with states and no feature file
    When vr-states-covered confronts the unit's code
    Then it fails naming every state

  @VSCVR-E03 @unit-level
  Scenario: A baseline that cannot be found counts as none
    Given a VR scenario whose image is not on disk
    When vr-scenarios-tested confronts the unit's code
    Then it fails naming that scenario's image

  @VSCVR-E04 @unit-level
  Scenario: A test that cannot be read is read by its path
    Given a flow BUTTN-VR-S01.yaml the map lists and the disk does not have
    When vr-scenarios-tested confronts the unit's code
    Then the flow still counts as the VR test of S01

  @VSCVR-B12 @unit-level
  Scenario: A state with no visual value is exempted with @no-vr and a reason
    Given a spec whose states table exempts S02 with "@no-vr: transient", and whose S03 heading carries "@no-vr" with no reason
    When vr-states-covered and vr-scenarios-of-states confront the unit's code
    Then S01 and S03 are asked for a scenario, S03 is named as an exemption with no reason, and a VR scenario of S02 fails

  @VSCVR-B13 @unit-level
  Scenario: Every message is captured like a state
    Given a spec with states S01 and S02, a message M01, and VR scenarios of the two states
    When vr-states-covered confronts the unit's code
    Then it fails naming BUTTN-M01

  @VSCVR-B14 @unit-level
  Scenario: The states registered are those of the States section
    Given a spec whose "## States (Estados da Tela)" lists S01, and whose State Flow cites S09
    When vr-states-covered confronts the unit's code with a VR scenario of S01
    Then it passes: S09 is no registered state


  @VSCVR-B15 @unit-level
  Scenario: A @no-vr exempts the code of its own row, never a code its reason mentions
    Given a spec whose S02 row and S03 heading are exempt with reasons that mention S01, and a VR scenario of S01
    When vr-scenarios-of-states and vr-states-covered run
    Then S01's capture is no contradiction, and S02 and S03 are the exempt ones

  @VSCVR-B16 @unit-level
  Scenario: A VR scenario of a unit in a directory with brackets finds its baseline
    Given a Button unit in the directory `app/[topic]`, its VR scenario tested and its baseline beside it
    When its VR scenarios are confronted
    Then every scenario is tested and captured
