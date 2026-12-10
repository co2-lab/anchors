# language: en
# @anchors
#   code: LDFTL
#   ref: LDCMS
#   updated_at: 2026-12-10
#   layer: feature

@LDCMS
Feature: LoadCommand — what the machine lends its runs, and who holds it

  @LDCMS-B01 @unit-level
  Scenario: anchors load shows the capacity, what is in use, the runs holding the machine and the runs waiting, and which waited past their limit
    Given 5 CPU and 8 GB, app's test unit holding 4 CPU and 6 GB for 90 seconds, and web's mutation unit waiting 10 minutes past a limit of 5
    When anchors load runs, and on an idle machine
    Then it shows each of them with the waiter past its limit, and dashes when idle

  @LDCMS-B02 @unit-level
  Scenario: The load as JSON, for another machine to read
    Given a machine of 8 CPUs, one run holding 3 and one waiting
    When the load is printed as JSON
    Then it says 8 CPUs, 3 used, one running and one waiting

  @LDCMS-B03 @unit-level
  Scenario: The disk the project holds, measured and said
    Given a project declaring an output, with a folder of it on disk
    When anchors load --disk --measure runs, and then anchors load --disk
    Then it says the volume and the output, and the second run reads the saved measure

  @LDCMS-B04 @unit-level
  Scenario: The disk is cleared, dry first
    Given a measured project with an idle build folder
    When anchors load --disk --clear --dry-run runs, then anchors load --disk --clear
    Then the dry run says it would remove the folder and leaves it, and the clearing removes it and records it

  @LDCMS-B05 @unit-level
  Scenario: The project's processes and the machine, with their limits
    Given a project declaring a kind of process with tiers, and one with no processes block
    When anchors load --procs runs in each
    Then the first says the machine and the kind's limits for it, and the second says how to declare

  @LDCMS-B06 @unit-level
  Scenario: A place reached through a link is in use when a process works in it
    Given a process working in a folder, and a link to that folder
    When the clearing's guard confronts the place through the link
    Then it is in use
