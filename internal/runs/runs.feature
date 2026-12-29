# language: en
# @anchors
#   code: RNFTA
#   ref: RNSUX
#   layer: feature

@RNSUX
Feature: ProcessRuns — the record of the project's long processes, and the operating system's view of them

  @RNSUX-B01 @unit-level
  Scenario: A record is written whole and read back as written
    Given two records and a file that does not read as a record
    When they are saved and listed
    Then both are read back as written, oldest first, and the other file is skipped

  @RNSUX-B02 @unit-level
  Scenario: Finishing a run records how it ended
    Given a running record
    When it is finished with an exit code, and another with none
    Then the first is finished with its exit, and the second ended with none

  @RNSUX-B03 @unit-level
  Scenario: Pruning keeps the runs going and the latest ended ones
    Given a running record, three recent ended ones and one ended long ago
    When the records are pruned to two within a week
    Then the running one and the two latest ended ones are kept

  @RNSUX-B04 @unit-level
  Scenario: The process table is read as the system prints it
    Given CPU times in the forms ps prints, a ps listing and an lsof working-directory listing
    When they are read
    Then each gives its seconds, its processes and their folders

  @RNSUX-B05 @unit-level
  Scenario: A process belongs to the project by its folder or its command line
    Given processes in the root, under it, in a sibling folder sharing its prefix, and with no folder
    When their belonging is asked
    Then the first two belong, the sibling does not, and the last belongs only when its command names the root

  @RNSUX-B06 @unit-level
  Scenario: The process tree gives descendants, ancestors and the tree's CPU time
    Given a parent with a child and a grandchild
    When the tree is asked
    Then the descendants, the ancestors and the summed CPU time are given

  @RNSUX-B07 @unit-level
  Scenario: Listing the system's processes includes the process asking
    Given the running test process
    When the system's processes are listed
    Then its own process is among them

  @RNSUX-B08 @unit-level
  Scenario: The system gives a process's folder, whether it lives, and the load
    Given the running test process
    When its folder, its life and the load are asked, and the life of process 0
    Then its folder is the current one (none on Windows), it lives, process 0 does not, and the load is given where the system has one

  @RNSUX-I01 @unit-level
  Scenario: A reader never sees half a record
    Given a record saved over an existing one
    When it is read back
    Then it is whole and no temporary file is left

  @RNSUX-E01 @unit-level
  Scenario: Finishing a run that has no record fails
    Given no record
    When a run is finished
    Then the error is returned and nothing is written

  @RNSUX-B09 @unit-level
  Scenario: A session's last activity is kept
    Given a project with no mark
    When session a is marked twice and session b once, and an empty session is marked
    Then a reads its latest mark, b its own, and the empty one is not there

  @RNSUX-B10 @unit-level
  Scenario: The working directories are read with a short PATH too
    Given a PATH without the system's sbin
    When the lsof to run is chosen
    Then it is the system's own, which exists

  @RNSUX-B11 @unit-level
  Scenario: A process's memory and age are read, and it is asked to end, then forced
    Given the output of ps with memory and elapsed time, and two processes started for the test
    When the stats are read, the first is asked to end and the second is forced
    Then each process says its memory and age, and both end

  @RNSUX-B12 @unit-level
  Scenario: A process's memory counts what was swapped out
    Given a Linux status with resident and swapped memory, and this process holding 64 MB it touched
    When the memory they answer for is read
    Then the status gives the sum, this process at least the 64 MB, and a process the system does not say keeps its resident memory
