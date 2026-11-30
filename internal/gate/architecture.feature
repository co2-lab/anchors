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
