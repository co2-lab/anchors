# language: en
# @anchors
#   code: CCFCA
#   ref: CDCNC
#   layer: feature

@CDCNC
Feature: CodeConforms — every code is one Anchors' rules give

  @CDCNC-B01 @unit-level
  Scenario: An own code the generator gives for one of the file's names passes, and any other fails naming what it gives
    Given a code file whose own code is the generator's for its name and type, a collision's variation of it, the unit name's, a spec whose code comes from its title, and a code file under a layer with a module prefix
    When code-conforms confronts each
    Then each passes
    And a code written by hand fails naming it, the generated code and the two ways out

  @CDCNC-B02 @unit-level
  Scenario: A renamed file keeps the code it was born with
    Given a file committed with the code its name gives, then renamed with git
    When code-conforms confronts it at its new path
    Then it passes, and without the history it would fail

  @CDCNC-B03 @unit-level
  Scenario: @code-chosen with a reason waives the own code, and with none waives nothing
    Given a code chosen by hand, once with `@code-chosen: <why>` and once with a bare `@code-chosen`
    When code-conforms confronts them
    Then the first passes and the second fails saying the reason is missing

  @CDCNC-B04 @unit-level
  Scenario: A code of no declared shape is header-valid's, and a file with no header still has its sub-codes read
    Given a header whose code is "foo-1", and a file with no header citing a malformed rule code
    When code-conforms confronts them
    Then the first passes this gate, and the second fails for its sub-code

  @CDCNC-B05 @unit-level
  Scenario: A sub-code of a unit out of the grammar fails, naming it, its line and what leaves
    Given a feature with well-formed rule, scenario and revision codes, a rule numbered past 99, and "WDGTX-B1", "WDGTX-B01#2", "wdgtx-B01", "WDGTX-b02", "WDGTX-B003", "WDGTX-ABC01", "WDGTX-B1000", and tokens whose prefix is no unit
    When code-conforms confronts it
    Then each malformed code of the unit is named with its line and what of it leaves the grammar
    And the well-formed codes and the tokens of no unit are not named

  @CDCNC-B06 @unit-level
  Scenario: A spec defining a rule under another unit's code fails, naming it and its own unit
    Given a spec defining its own rule, which cites another unit's rule, and defining a rule under the other unit's code
    When code-conforms confronts it
    Then only the rule defined under the other unit's code is named, with its line and the spec's unit

  @CDCNC-B07 @unit-level
  Scenario: A binary file leaves without a verdict
    Given an image
    When code-conforms confronts it
    Then it leaves without a verdict

  @CDCNC-B08 @unit-level
  Scenario: The gate runs undeclared, from the catalog
    Given the implicit gates and the registered checks
    When they are read
    Then code-conforms is among the implicit gates and its check is registered

  @CDCNC-B09 @unit-level
  Scenario: An own code is given the generator's code for the file now, unique, and an owner's fix is the unit's
    Given a spec and a feature whose own codes were written by hand
    When the fixes are planned
    Then the spec is given its unit name's code, marked as the unit's, and the feature a code from its name and type, another one

  @CDCNC-B10 @unit-level
  Scenario: A malformed sub-code is given the code it stands for
    Given a spec with "PQRST-b02" and "PQRST-B007", and a feature with "PQRST-B01#2"
    When the fixes are planned
    Then they are given "PQRST-B02", "PQRST-B07" and "PQRST-B01#02"

  @CDCNC-B11 @unit-level
  Scenario: What no rule can fix is given no code, with what a person decides
    Given a rule numbered past 999, a token whose rule and the code it stands for are both defined, a rule defined under another unit's code, and a code file holding its unit's code as its own
    When the fixes are planned
    Then none is given a code, and each says what a person decides

  @CDCNC-B12 @unit-level
  Scenario: RewriteSubCodes rewrites only the tokens it is given
    Given a text with three malformed codes and fixes for two of them
    When it is rewritten
    Then the two are rewritten and the third is left as written

  @CDCNC-B13 @unit-level
  Scenario: An incremental check judges only the files the change edited
    Given a file with a code by hand in the impact radius of a change that did not edit it
    When the gate confronts it with the changed files named, and again with none named
    Then the first is skipped, saying the change did not edit it, and the second fails

  @CDCNC-B14 @unit-level
  Scenario: A file anchors docs build generated is not judged
    Given a generated doc carrying the docs build marker and a malformed code
    When the gate confronts it
    Then it is skipped, saying the codes are judged at their source, and no fix is planned in it

  @CDCNC-B15 @unit-level
  Scenario: A link's destination is not read for codes
    Given a doc linking a heading's slug, and naming a malformed code in a link's text
    When the gate confronts it
    Then only the code in the link's text is named

  @CDCNC-B16 @unit-level
  Scenario: A generic file name passes with a code of the climb, and the fix climbs too
    Given two handler files in sibling function folders whose parent folder codes are taken
    When the gate confronts a climbed code and the fixes are planned for codes by hand
    Then the climbed code passes, and each file is given a distinct free code of its climb

  @CDCNC-B17 @unit-level
  Scenario: A changed file is charged only for the codes the change wrote
    Given a committed file with a code by hand and a malformed sub-code
    When a change edits a word in it, then adds another malformed sub-code, then changes its own code
    Then the edit passes, the added sub-code is charged alone, and the written own code is charged

  @CDCNC-B18 @unit-level
  Scenario: The codes offered are free: not another file's, and not the unit's to a file of a unit with a spec
    Given a code file with a code by hand, in a unit whose spec carries the unit's code, then another file carrying the code its name gives, then a unit with no spec
    When the gate confronts the code file each time
    Then the unit's code is not offered while the unit has a spec, the code another file carries is not offered, and a unit with no spec is offered its name's code

  @CDCNC-B19 @unit-level
  Scenario: A code in stem form conforms
    Given the hook useAdminCommand.ts in the layer admin-hook, and Audit.vr.test.go in the layer test
    When the gate confronts "UCMHK", "UADCH" and "UCMAH" on the hook, and "ADTVR" on the visual test
    Then they conform, and "SIDHK" and "UCMZZ" on the hook fail

  @CDCNC-B20 @unit-level
  Scenario: The fix gives each unit a stem of its own
    Given three units useAdminCommand, useAdminConfig and useAwaitingCommands, each with a hook, a feature and a test of codes made by hand, and another unit whose code begins with UAC
    When the fixes are planned
    Then every file is given a code, the files of a unit share one stem, no two units share one, and none takes UAC

  @CDCNC-B21 @unit-level
  Scenario: With codes.unique_stem, a stem another unit keeps diverges and the fix rewrites it
    Given useAdminCommand's feature coded UACFT and useAdminConfig's coded UACFE, both in stem form
    When code-conforms judges them with codes.unique_stem off, and then on
    Then off both pass and the fix rewrites nothing
    And on useAdminConfig's code diverges naming useAdminCommand, which keeps the stem, and the fix gives it a stem of its own
