# language: en
# @anchors
#   code: PBFTP
#   ref: PBCNP
#   updated_at: 2026-12-14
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
