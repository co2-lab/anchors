# language: en
# @anchors
#   code: UCFNT
#   ref: UNCMA
#   updated_at: 2026-12-21
#   layer: feature

@UNCMA
Feature: UnitComplete — the pieces that realise a spec EXIST

  @UNCMA-B01 @unit-level
  Scenario: An artifact that is not a spec leaves without a verdict
    Given a node whose kind is code, feature or test
    When the gate confronts it
    Then it returns Skip, because only a spec has a unit to demand

  @UNCMA-B02 @unit-level
  Scenario: A recognised layer leaves without a verdict
    Given a spec whose layer is declared with the declarative regime
    When the gate confronts it
    Then it returns Skip, because a recognised layer has neither spec nor unit by definition

  @UNCMA-B03 @unit-level
  Scenario: Without a map the verdict is undetermined
    Given a spec and no graph built
    When the gate confronts it
    Then it returns Pending, because approving without being able to look would assert
      what was never measured

  @UNCMA-B04 @unit-level
  Scenario: A spec with the three pieces linked passes
    Given a spec linked to its code, to its feature and to the test that proves it
    When the gate confronts it
    Then it returns Pass

  @UNCMA-B05 @unit-level
  Scenario: A spec missing a piece is failed, and the verdict names which
    Given a spec linked to its code and to nothing else
    When the gate confronts it
    Then it returns Fail
    And the verdict names the feature and the test, and says where each one is born

  @UNCMA-B06 @unit-level
  Scenario: The layer may waive a piece for every spec in it
    Given a layer declaring that the test edge is optional
    And a spec of that layer linked to its code and its feature only
    When the gate confronts it
    Then it returns Pass, because the waiver is declared in the Structure, in plain sight

  @UNCMA-B07 @unit-level
  Scenario: The unit may waive a piece in its own spec, with a written reason
    Given a spec carrying a waiver marker for the test, followed by the reason
    And the spec is linked to its code and its feature
    When the gate confronts it
    Then it returns Pass, because the decision belongs to the unit and is written where
      whoever reads the spec will see it

  @UNCMA-I01 @unit-level
  Scenario: The test is reached in two hops, through the feature
    Given a spec linked to a feature, and that feature linked to the test
    And no edge going straight from the spec to the test
    When the gate confronts it
    Then it returns Pass, because who points at the test is the FEATURE — checking it
      straight on the spec would report a missing test across the whole project

  @UNCMA-I02 @unit-level
  Scenario: Waiving the test while the feature carries a scenario is a contradiction
    Given a spec whose test is waived
    And a linked feature carrying one scenario
    When the gate confronts it
    Then it returns Fail, because either the scenario is real and someone must prove it,
      or it should not exist

  @UNCMA-I03 @unit-level
  Scenario: Waiving the test demands saying where the proof is, and the place must exist
    Given a spec whose test waiver points at a target that no file realises
    When the gate confronts it
    Then it returns Fail, because an orphan reference proves nothing

  @UNCMA-I04 @unit-level
  Scenario: A waiver covers only the piece it declares
    Given a spec that waives the feature and is linked to its code only
    When the gate confronts it
    Then it returns Fail naming the test, because waiving one piece never waives the others

  @UNCMA-X01 @unit-level
  Scenario: The gate does not confront whether the pieces MATCH one another
    Given a spec whose linked feature describes a behaviour the test does not prove
    And the three pieces exist and are linked
    When the gate confronts it
    Then it returns Pass, because matching is the work of the relational gates — this one
      exists precisely because they fail open when the piece is absent

  @UNCMA-B09 @unit-level
  Scenario: A per-rule waiver in a table row does not waive the unit
    Given a spec whose only waiver sits inside a rule's table row
    When the gate reads the unit's waivers
    Then no piece of the unit is waived

  @UNCMA-B08 @unit-level
  Scenario: A piece declared TO BE DEVELOPED leaves the verdict undetermined
    Given a spec declaring `@TBD` for a piece it has not written yet, with the reason
    When the gate confronts it
    Then it returns a divergence and never Pass, because `@TBD` is DEBT while `@no-<piece>`
      is a permanent waiver — treating them alike erased the divergence work from the radar
      for the honest declaration of whoever assumed it

  @UNCMA-X02 @unit-level
  Scenario: The gate does not judge the QUALITY of any piece
    Given a spec linked to a feature with no scenarios and to an empty test
    When the gate confronts it
    Then it returns Pass, because the ruler here is EXISTENCE — confronting the content
      belongs to another gate, and mixing the two would fail by a criterion this one
      cannot measure

  @UNCMA-E01 @unit-level
  Scenario: A test missing from disk does not orphan a reference another test resolves
    Given the map lists a test that is gone from disk, and a test on disk citing the code the @no-test points at
    When the gate confronts the spec
    Then it returns Pass

  @UNCMA-E02 @unit-level
  Scenario: A feature missing from disk does not hide the scenario of the covered feature
    Given the spec is covered by a feature that is gone from disk and by a feature with a scenario
    And the spec waives the test with @no-test
    When the gate confronts the spec
    Then it fails, naming the feature whose scenario contradicts the waiver

  @UNCMA-B10 @unit-level
  Scenario: A waiver in a rule's body is the rule's, not the unit's
    Given a spec whose rule XXXXX-B01 ends its body with @no-code, then the same spec with @no-code outside any rule
    When the unit's waivers are read
    Then the first waives nothing of the unit, and the second waives its code

  @UNCMA-B11 @unit-level
  Scenario: The contradiction with the feature's scenarios names the marker the spec wrote, at its line
    Given a spec with `@no-code` on its third line and a feature with a scenario, then a spec with `@no-feature` on its second line
    When the gate confronts each
    Then each fails naming its own marker and line, and the `@no-code` one says what the marker waives

  @UNCMA-B12 @unit-level
  Scenario: A spec that waives its code while a module is tied to it fails
    Given a spec with `@no-code`, once with a module tied to it as its code and once with none
    When the gate confronts each
    Then the first fails naming the line and the module, and the second keeps the waiver
