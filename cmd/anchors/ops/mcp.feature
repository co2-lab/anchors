# language: en
# @anchors
#   code: MAFTM
#   ref: MCSPM
#   updated_at: 2026-12-23
#   layer: feature

@MCSPM
Feature: MCPServer — anchors mcp, Anchors as MCP tools over stdio

  @MCSPM-B01 @unit-level
  Scenario: initialize answers the server and its instructions
    Given a client asking a protocol version
    When it initializes, notifies and sends a blank line
    Then one answer with the version, the tools capability and the instructions

  @MCSPM-B02 @unit-level
  Scenario: The tools are listed with their schemas
    Given a running server
    When tools are listed
    Then where, refs, unit_show, check, test_changed, rule_add, unit_move, unit_rename, progress and close come with their required parameters and typed lists

  @MCSPM-B03 @unit-level
  Scenario: A call runs the command and answers its output
    Given a server with a recording runner
    When each tool is called, and a failing command too
    Then the command lines are the expected ones, and the failure is an error result

  @MCSPM-B04 @unit-level
  Scenario: --list prints the tools
    Given the command
    When it runs with --list
    Then each tool is named

  @MCSPM-E01 @unit-level
  Scenario: Bad messages are answered and the server goes on
    Given a running server
    When it gets a line that is not JSON, an unknown method and an unknown tool
    Then each gets an error and the next request is answered

  @MCSPM-E02 @unit-level
  Scenario: A missing argument runs nothing
    Given a server with a recording runner
    When where is called with no code
    Then a tool error names the argument and nothing ran
