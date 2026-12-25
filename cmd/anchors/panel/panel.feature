# language: en
# @anchors
#   code: PNFTP
#   ref: CLPNC
#   updated_at: 2026-12-25
#   layer: feature

@CLPNC
Feature: CliPanel — what a project's panel reads, written in one process, each part in its own command's protocol

  @CLPNC-B01 @unit-level
  Scenario: Each part is the document its command writes, and a part with none is in errors
    Given a project with no check kept yet
    When the panel is written
    Then the board and the runs are their commands' documents, the check is in errors with what it said, and each part has its time

  @CLPNC-B02 @unit-level
  Scenario: The parts are chosen
    Given a project
    When the panel is written with only the board, then skipping the board
    Then only the board is there, then every part but the board

  @CLPNC-B03 @unit-level
  Scenario: A part runs as a part of the panel
    Given a project
    When the panel runs its parts
    Then no part is marked as a run of its own once it ended, and the process's output is the panel's again
