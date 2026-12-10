# language: en
# @anchors
#   code: MCFTM
#   ref: MCHNA
#   updated_at: 2026-12-10
#   layer: feature

@MCHNA
Feature: Machine — the machine a limit is read against

  @MCHNA-B01 @unit-level
  Scenario: The machine's free memory is read
    Given the output of vm_stat and of /proc/meminfo
    When the free memory is read from each, and from this machine
    Then each gives its pages or MemAvailable in bytes, and this machine says a positive value no larger than its total

  @MCHNA-B02 @unit-level
  Scenario: The machine is its CPUs and memory
    Given this machine
    When it is read for a limit
    Then it says at least one CPU and the same memory as its total

  @MCHNA-E01 @unit-level
  Scenario: Memory the system does not say reads as nothing
    Given outputs with no memory lines
    When they are read
    Then each reads as 0
