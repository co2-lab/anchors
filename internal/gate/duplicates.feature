# language: en
# @anchors
#   code: DPFTA
#   ref: DPLCT
#   layer: feature

@DPLCT
Feature: Duplicates — each gate confronts the repeats of what it declares

  @DPLCT-B01 @unit-level
  Scenario: A key declared twice turns the gate's verdict into a failure naming the lines, unless switched off or skipped
    Given a spec defining a rule code twice, and a gate with the rule-types reader
    When the gate's verdict is confronted with the repeats, then with duplicates false, then on a skipped node, then with a reader that measures repeats as a divergence
    Then it fails naming the code and both lines beside the gate's own finding; switched off or skipped it stays; the divergence reader diverges, and a failure stays a failure

  @DPLCT-B02 @unit-level
  Scenario: rule-types counts the rule codes a file defines, not those it cites
    Given a spec defining B01 in two sections, and citing it in what rules use, an Out table, the state flow, an events table under the title the project declares, an open decision, an alias, a retired line and a prose bullet, with a heading followed by its own row
    When its occurrences are read
    Then B01 is counted at its two definitions only, and the heading with its own row once

  @DPLCT-B03 @unit-level
  Scenario: The spec catalogue's gates count their declarations
    Given a spec repeating an environment variable, a Domain entry in another case, an open question code after it was answered, a revision code, and a section under the same parent
    When each gate's occurrences are read
    Then each names its repeated key, and each line is the row's

  @DPLCT-B04 @unit-level
  Scenario: The gates of flags, code and features count their declarations
    Given a flag file declaring a scenario twice, a symbol under two used-by flags, a test ID in two inventory rows and cited in a third, and an outline repeating an Examples row
    When each gate's occurrences are read
    Then each names its repeated key, and the cited test ID and a used-by on another symbol are not counted

  @DPLCT-B05 @unit-level
  Scenario: A code two rows of one table open is declared twice
    Given a states table under a plain heading where two rows open with ORUIU-S08, a row ORUIU-S09#02 after ORUIU-S09, and a heading ORUIU-B01 with a row of its own code
    When rule-types reads what the spec defines
    Then ORUIU-S08 is declared twice, ORUIU-S09 and its variant once each, and ORUIU-B01 once
