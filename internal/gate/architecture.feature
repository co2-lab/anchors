# language: en
# @anchors
#   code: AGFRC
#   ref: ARGTR
#   updated_at: 2026-11-30
#   layer: feature

@ARGTR
Feature: Architecture gates

  @ARGTR-B01 @unit-level
  Scenario: An architecture spec whose level, element, parent and details agree with its place passes
    Given a system spec at levels 1-2 and a container spec at level 3 detailing backend
    When each is confronted
    Then both pass

  @ARGTR-B02 @unit-level
  Scenario: The architecture agrees with the code, the contract and itself
    Given containers app and backend with one layer each, a relationship app to backend on getCredits, a component credits of GCRSC, and a store owned by backend
    When the layers, relationships, components, operations and stores are confronted
    Then each passes

  @ARGTR-E01 @unit-level
  Scenario: A tree whose levels, elements, parents or details do not fit fails naming each
    Given seven specs, each with one of those defects
    When each is confronted
    Then each fails naming its defect

  @ARGTR-E02 @unit-level
  Scenario: The architecture and the code disagree
    Given a layer in two containers, a store owned twice, an operation gone, a dependency with no relationship, a component with no spec, and a code layer in no container
    When each is confronted
    Then each fails naming it, and the orphan layer diverges

  @ARGTR-B03 @unit-level
  Scenario: The architecture's sources agree on its containers
    Given specs with app and backend, containers: with the same, and a workspace with the same containers
    When they are confronted in none mode, in dsl mode, and in config mode
    Then the first two pass and the third is skipped

  @ARGTR-E03 @unit-level
  Scenario: A container one source has and the other lacks, or held with other layers, fails naming both sides
    Given containers: with app holding two layers and a queue the specs lack
    When they are confronted in none mode
    Then it fails naming backend, queue, and app's layers
