# language: en
# @anchors
#   code: RCFRM
#   ref: RMCMR
#   updated_at: 2026-11-30
#   layer: feature

@RMCMR
Feature: Remote command

  @RMCMR-B01 @unit-level
  Scenario: remote list says each machine, its role, and its Anchors version
    Given a machine ec2 for tests answering with the leader's version
    When the machines are listed
    Then ec2 is listed with its role and its version

  @RMCMR-B02 @unit-level
  Scenario: remote run brings back the declared reports the run changed, each with the command that ingests it at the commit sent
    Given a project declaring a junit and an lcov report, and a machine whose run writes the junit
    When a unit test run is sent there
    Then the junit is brought back with its ingest command at the commit sent, and the lcov is not

  @RMCMR-E01 @unit-level
  Scenario: A machine not declared is refused naming the declared ones
    Given the same machines file
    When a run is sent to gone
    Then it is refused naming ec2

  @RMCMR-B03 @unit-level
  Scenario: remote run says what the run left there
    Given a run that committed a fix and left a file, and a files-mode run that changed a file brought back
    When the arrival is printed
    Then the commit, the file left, the changed file and where it was copied are said
