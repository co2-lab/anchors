# language: en
# @anchors
#   code: FOFFL
#   ref: FLOTF
#   layer: feature

@FLOTF
Feature: FailureOutcomes — each failure a provider declares is answered by who imports it

  @FLOTF-B01 @unit-level
  Scenario: An outcome with no answer fails, named with its provider
    Given a screen whose code imports an invite service declaring three failures, and a screen spec answering none
    When failure-outcomes-answered confronts the screen's spec
    Then it fails naming the three outcomes with the service's spec and the two ways to answer

  @FLOTF-B02 @unit-level
  Scenario: Outcomes answered by name and by the provider's wildcard pass
    Given the screen's spec answering two outcomes by name and the rest with "@answers: INVTS-*: shown as a retry"
    When failure-outcomes-answered confronts it
    Then it passes

  @FLOTF-B03 @unit-level
  Scenario: A wildcard with no reason answers nothing
    Given the screen's spec answering the rest with a bare "@answers: INVTS-*:"
    When failure-outcomes-answered confronts it
    Then the outcomes not named still fail

  @FLOTF-B04 @unit-level
  Scenario: An answer to an outcome the provider does not declare is drift
    Given the screen's spec answering an outcome the service no longer declares
    When failure-outcomes-answered confronts it
    Then it fails naming the answer as drift

  @FLOTF-B05 @unit-level
  Scenario: A resilient failure of the provider asks no answer
    Given the service marking one failure @resilient, and the screen answering the other two
    When failure-outcomes-answered confronts the screen's spec
    Then it passes

  @FLOTF-B06 @unit-level
  Scenario: The providers are the units the specified code imports
    Given a spec whose code imports only its own unit's file, and one whose code imports a unit with no spec
    When failure-outcomes-answered confronts each
    Then each leaves without a verdict

  @FLOTF-B07 @unit-level
  Scenario: Outside a spec, or with no map, there is no verdict
    Given a code node, and a spec with no map
    When failure-outcomes-answered confronts each
    Then the first leaves without a verdict and the second is pending

  @FLOTF-B08 @unit-level
  Scenario: An answer is no cross-unit citation
    Given a spec whose failure line answers another unit's failure with @answers
    When cross-unit-citation confronts it
    Then it passes

  @FLOTF-B09 @unit-level
  Scenario: The catalog holds the gate for specs, informative
    Given the catalog
    When it is read
    Then failure-outcomes-answered confronts specs, informative
