# language: en
# @anchors
#   code: ASFRC
#   ref: ARSPR
#   updated_at: 2026-11-30
#   layer: feature

@ARSPR
Feature: Architecture spec

  @ARSPR-B01 @unit-level
  Scenario: An architecture spec's header gives its C4 level, element and details, and its tables its containers, components and relationships
    Given a system spec at levels 1-2 with Portuguese tables of containers, components and relationships, and a child detailing backend
    When each is read
    Then the level, element, containers with layers and data, the component, the relationship's operations and the child's details come

  @ARSPR-B02 @unit-level
  Scenario: A spec whose header declares no c4-level is no architecture spec
    Given a spec with a Containers section and no c4-level
    When it is read
    Then it gives no architecture
