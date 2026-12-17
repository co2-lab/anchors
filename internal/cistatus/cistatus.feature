# language: en
# @anchors
#   code: CSFTC
#   ref: CMSTC
#   updated_at: 2026-12-17
#   layer: feature

@CMSTC
Feature: CommitStatus — each gate's outcome as a commit status, on GitHub, Gitea and Forgejo

  @CMSTC-B01 @unit-level
  Scenario: The target comes from anchors.yaml, else from the runner
    Given a GitHub runner, a Forgejo runner, and a declared target
    When the target is resolved in each
    Then each has its forge, API, repository, token and run address

  @CMSTC-B02 @unit-level
  Scenario: A gate's status and its counts
    Given a blocking gate that failed, a gate awaiting judgment, an informative gate that diverged, and a gate that passed
    When their statuses are made on github and gitea
    Then they are failure, pending, success or warning on gitea, and success, and the counts read back

  @CMSTC-B03 @unit-level
  Scenario: Statuses are posted with the forge's authorization
    Given a github and a gitea forge
    When two statuses are published on a commit
    Then each is POSTed on the commit's statuses with a bearer token, or a token on gitea

  @CMSTC-B04 @unit-level
  Scenario: The latest status of each gate is read back
    Given a commit with two statuses of one gate, one of another tool, and one of a second gate
    When they are read with the prefix anchors/
    Then the latest of each gate comes back and the other tool's does not

  @CMSTC-E01 @unit-level
  Scenario: Nothing to publish on, or a forge that refuses
    Given no repository, no token, and a forge answering 403
    When statuses are published
    Then each fails saying what is missing or what the forge answered

  @CMSTC-B05 @unit-level
  Scenario: The result is a git note of the commit, pushed past another job's notes and fetched over the local ones
    Given two clones of a remote noting two commits, and a third clone reading
    When both push their notes, the second after the first, and the reader fetches
    Then the reader reads both notes, and a rewritten note replaces the old one
