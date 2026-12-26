# language: en
# @anchors
#   code: MQCMC
#   ref: MCQUM
#   updated_at: 2026-12-25
#   layer: feature

@MCQUM
Feature: Machine queue — `anchors machine queue`, the queue of the machine's heavy commands

  @MCQUM-B01 @unit-level
  Scenario: The queue shows each class, who holds it and who waits
    Given a machine whose check class always queues, held by one run and waited for by another
    When the queue is shown, and shown as JSON
    Then the check class says one of one slot held, the run holding it and the run waiting, and the JSON is anchors.queue/v1 with them

  @MCQUM-B02 @unit-level
  Scenario: A class's rule is set and cleared
    Given a machine with no rule
    When check is set to auto after 2m, then its slots to 2, then a bad mode is set, then it is cleared
    Then the file holds auto after 2m, then with 2 slots and the same after, the bad mode is refused writing nothing, and the class is never

  @MCQUM-E02 @unit-level
  Scenario: A machine file that does not read fails the command
    Given a machine file with a key the queue does not know
    When the queue is shown
    Then the command fails naming the file
