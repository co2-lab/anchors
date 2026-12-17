# language: en
# @anchors
#   code: PBFTP
#   ref: PBCNP
#   updated_at: 2026-12-17
#   layer: feature

@PBCNP
Feature: PublishConfig — where each gate's commit status goes

  @PBCNP-B01 @unit-level
  Scenario: A gate's status is named by the context
    Given no publish block, and one whose context is ci/{gate}
    When the status of the gate unit-complete is named
    Then it is anchors/unit-complete, and ci/unit-complete

  @PBCNP-B02 @unit-level
  Scenario: A publish block no forge could take is refused
    Given a forge named bitbucket, a context with no {gate}, and a repository with no owner
    When each is loaded
    Then each is refused naming the field

  @PBCNP-B03 @unit-level
  Scenario: The result goes to a git note unless notes is false, with 200 findings per gate unless note_findings says
    Given no publish block, an empty one, one with notes false and one with note_findings 5 or -1
    When each is read
    Then the note is on but for false, the cap is 200 or 5, and -1 is refused

  @PBCNP-B04 @unit-level
  Scenario: A ledger names its remote, and keeps notes a count of days or forever
    Given ledger blocks with no remote, with a keep in months or a bare number, and a valid one
    When each is read
    Then the first three are refused naming the key, the valid one is taken and keeps 90 days
