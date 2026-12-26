# language: en
# @anchors
#   code: LKFTL
#   ref: LKPOU
#   updated_at: 2026-12-26
#   layer: feature

@LKPOU
Feature: Lookup — where a code lives, who uses a name, what a unit holds

  @LKPOU-B01 @unit-level
  Scenario: An argument resolves to a file, a rule, a unit or nothing
    Given a map with a unit and its files
    When a file, a rule code, a unit code in lower case, a file's own code and a stranger are resolved
    Then each is named for what it is, with its unit, and the stranger is nothing

  @LKPOU-B02 @unit-level
  Scenario: A unit holds its pieces, rules, citers and open findings
    Given a unit with spec, feature, test and code, a file citing it elsewhere, and a last check
    When the unit is looked up
    Then the pieces come in order, each rule with its places, the citer outside the unit, and only the open findings

  @LKPOU-B03 @unit-level
  Scenario: A rule's places are its spec line, tagged scenarios and tests
    Given a rule written in the spec, tagged in the feature and named in the test
    When the rule is looked up
    Then each place has its file and line

  @LKPOU-B04 @unit-level
  Scenario: A rule's proof says how it stands
    Given a spec whose signal proves one rule, holds another as stale and freezes a third
    When the rules are looked up
    Then they are proven with their suite and date, stale, frozen, and the rest unproven

  @LKPOU-B05 @unit-level
  Scenario: A rule is answered with its citers
    Given a rule cited by a file outside its unit
    When the rule is looked up alone
    Then its places come with the citer

  @LKPOU-B06 @unit-level
  Scenario: A citation is a whole word
    Given files carrying CODE-B1 and CODE-B10
    When the citations of CODE-B1 are asked
    Then only the whole word matches

  @LKPOU-B07 @unit-level
  Scenario: A name is defined once and used elsewhere, outside comments
    Given a definition pattern, a file defining a name, a test using it under a rule title, and a comment naming it
    When the name is looked up
    Then the definition, the test's use with its rule and context, the test of the unit, and no comment hit

  @LKPOU-E01 @unit-level
  Scenario: An unreadable file is left out
    Given a map with a node whose file is gone
    When a citation is asked
    Then the answer comes without it

  @LKPOU-B08 @unit-level
  Scenario: The rules and judge views give each rule alone, cut short or with its tests' bodies
    Given a unit whose rules are proven by a Go subtest and a TypeScript it block
    When its rules are read in the rules view and in the judge view
    Then the rules view cuts the texts and carries the proof; the judge view keeps them whole with each test's body, up to its end; another view is refused

  @LKPOU-B09 @unit-level
  Scenario: A unit shows the reasons kept on its files, stale when the file changed since
    Given a reason kept on a file of the unit given at an older rev, and one on a file outside it
    When the unit is read
    Then it shows its own, marked stale

  @LKPOU-B10 @unit-level
  Scenario: A unit's rules are read without who cites them
    Given a unit with two rules, one proven
    When its rules are read alone
    Then they are the rules UnitOf gives, and an unknown code gives none
