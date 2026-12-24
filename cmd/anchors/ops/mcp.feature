# language: en
# @anchors
#   code: MAFTM
#   ref: MCSPM
#   updated_at: 2026-12-24
#   layer: feature

@MCSPM
Feature: MCPServer — anchors mcp, Anchors as MCP tools over stdio

  @MCSPM-B01 @unit-level
  Scenario: initialize answers the server and its instructions
    Given a client asking a protocol version
    When it initializes, notifies and sends a blank line
    Then one answer with the version, the tools capability and instructions saying when to call each tool

  @MCSPM-B02 @unit-level
  Scenario: The tools are listed with their schemas
    Given a running server
    When tools are listed
    Then each tool of each group comes with a description of one sentence, its required parameters and typed lists

  @MCSPM-B03 @unit-level
  Scenario: A call runs the command and answers its output
    Given a server with a recording runner
    When each tool is called, and a failing command too
    Then the command lines are the expected ones, and the failure is an error result

  @MCSPM-B04 @unit-level
  Scenario: --list prints the tools
    Given the command
    When it runs with --list
    Then each tool is named with its group, the offered ones marked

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

  @MCSPM-B05 @unit-level
  Scenario: The project offers its groups of tools
    Given no anchors.yaml, then one naming find and review, then a flag naming units, an unknown group, and an anchors.yaml that does not load
    When the groups to offer are resolved
    Then the default, the project's, the flag's; the unknown group refused; the default, said

  @MCSPM-B06 @unit-level
  Scenario: The guides are resources
    Given a root command with a guide topic
    When the resources are listed and one is read, and an unknown one too
    Then the playbook and the topic are listed, the read runs the guide, and the unknown one is an error that runs nothing

  @MCSPM-B07 @unit-level
  Scenario: A long tool reports progress and stops when cancelled
    Given a long tool that writes two lines at once, a short tool, and a long tool that waits
    When they are called with progress tokens and the waiting one is cancelled
    Then one progress notification names the token and the first line, the short tool reports none, and the cancelled call says it was stopped

  @MCSPM-B08 @unit-level
  Scenario: Many verdicts in one judge call
    Given the judge tool called with a list of two verdicts, with an empty list, and with a gate beside the list
    When the calls are answered
    Then the first runs "judge --from-file" once, over a file of one JSON line per verdict that is removed after the run
    And the other two are tool errors that run nothing

  @MCSPM-B09 @unit-level
  Scenario: The files tools run read, write and edit, and pass their result on as it is
    Given a server of the files group whose edit answers a conflict
    When read, edit with file, edit with file and files, and write are called
    Then read runs with its range, edit names its file as --file and passes its hash in the request file, the conflict keeps its structured result, file and files together run nothing, and write passes its content through a file
