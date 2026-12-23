# language: en
# @anchors
#   code: MBFTM
#   ref: MCPXX
#   updated_at: 2026-12-23
#   layer: feature

@MCPXX
Feature: MCP — the groups of tools anchors mcp offers

  @MCPXX-B01 @unit-level
  Scenario: The project names its groups, else find and work
    Given an anchors.yaml with no mcp, then one naming units and review
    When it is loaded
    Then find and work are offered, then units and review

  @MCPXX-E01 @unit-level
  Scenario: An unknown or repeated group refuses the file
    Given an anchors.yaml naming a group that does not exist, then one naming find twice
    When it is loaded
    Then each is refused naming the group, the first with the known groups
