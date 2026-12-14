# language: en
# @anchors
#   code: CRFTA
#   ref: CRDEN
#   updated_at: 2026-12-14
#   layer: feature

@CRDEN
Feature: CardEvents — what happens to the board's cards, where the project says

  @CRDEN-B01 @unit-level
  Scenario: Events appended to the file
    Given a project with no destination, and one with files
    When an event is emitted in each
    Then the first records nothing and the second appends a line with its protocol, time and project

  @CRDEN-B02 @unit-level
  Scenario: Events handed to a hook
    Given a project whose hook is a command and one whose hook is a URL
    When an event is emitted in each
    Then the command reads it on its standard input and the URL receives it as a POST

  @CRDEN-B03 @unit-level
  Scenario: A hook that fails loses nothing
    Given a hook that fails, then works
    When an event is emitted while it fails, and another once it works
    Then the first waits in the outbox, and the second emit hands both, in order

  @CRDEN-B04 @unit-level
  Scenario: The events file is read oldest first
    Given an events file written out of order, with a broken line
    When it is read
    Then the events come oldest first and the broken line is skipped
