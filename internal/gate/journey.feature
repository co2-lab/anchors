# language: en
# @anchors
#   code: JRFTJ
#   ref: JRNYO
#   layer: feature

@JRNYO
Feature: Journey — the combinations no single unit decides, each decided by a rule

  @JRNYO-B01 @unit-level
  Scenario: A journey's section is read into dimensions and rows
    Given a doctrine with a journey of entries, two dimensions — one critical — and three rows
    When its journeys are parsed
    Then the entries are the dimension entry, the critical mark is read, and each row has what it fixes and what decides it

  @JRNYO-B02 @unit-level
  Scenario: The required combinations are the pairs, and the critical dimensions whole
    Given a journey of three dimensions of two values, then one with three critical dimensions, then one of a single dimension
    When its required combinations are read
    Then the first asks the twelve pairs, the second also every combination of the three, the third each value

  @JRNYO-B03 @unit-level
  Scenario: A decided row holds what it leaves free, an impossible one only what it fixes
    Given a row decided by a rule fixing one dimension, and an impossible row fixing the same
    When the open combinations are read
    Then the decided row holds the pairs with any value of the other dimensions, and the impossible one only its own value's pairs within what it fixes

  @JRNYO-B04 @unit-level
  Scenario: Open combinations fail, named
    Given a journey whose rows leave pairs open
    When journey-decided confronts it
    Then it fails naming the open pairs and how to write the rows

  @JRNYO-B05 @unit-level
  Scenario: An undecided row, an undeclared value and a missing rule fail
    Given rows decided by nothing, fixing an undeclared value, and naming a rule no spec defines, and a journey with no dimension
    When journey-decided confronts them
    Then each is named

  @JRNYO-B06 @unit-level
  Scenario: A decided row asks a scenario tagged with its code
    Given two rows decided by rules, one tagged in a feature, and an impossible row
    When journey-proven confronts the doctrine
    Then only the untagged decided row is named

  @JRNYO-B07 @unit-level
  Scenario: No journey, no verdict; no map, pending
    Given a doctrine with no journey, and one with a journey and no map
    When both gates confront them
    Then the first leaves without a verdict and the second is pending

  @JRNYO-B08 @unit-level
  Scenario: The plan's rows leave nothing open, and avoid what is impossible
    Given a journey with an impossible row and open pairs
    When the plan is made and its rows decided
    Then nothing is left open, each row fixes every dimension, and none falls in the impossible combination

  @JRNYO-B09 @unit-level
  Scenario: A journey's rows realize no doctrine and use no field
    Given a doctrine whose only codes are journey rows
    When doctrine-realized confronts it
    Then it asks no spec to realize them

  @JRNYO-B10 @unit-level
  Scenario: The catalog holds both gates for product doctrines
    Given the catalog
    When it is read
    Then journey-decided and journey-proven confront product doctrines, informative

  @JRNYO-B11 @unit-level
  Scenario: A journey's row may be decided by a product flow's leg
    Given a journey row decided by a leg of the goals flow, and another by a leg no flow has
    When journey-decided confronts them
    Then the first is decided, the second names the missing leg
