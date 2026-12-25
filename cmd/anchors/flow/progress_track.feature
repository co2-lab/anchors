# language: en
# @anchors
#   code: PCFPR
#   ref: LDCML
#   updated_at: 2026-12-25
#   layer: feature

@LDCML
Feature: LedgerCommand — anchors progress

  @LDCML-B01 @unit-level
  Scenario: Demands, stages and tasks are added
    Given a project with a plan declaring two phases
    When a demand is added by title, the plan by --plan, a stage and a weighted task
    Then each says its id, and the plan's demand has its two stages

  @LDCML-B02 @unit-level
  Scenario: Tasks move by command
    Given a task
    When an agent starts it, another starts it without and with --take, it is done, reopened, cancelled with a reason and weighed
    Then the second agent is refused until it takes it over, and the file records who and when

  @LDCML-B03 @unit-level
  Scenario: The summary shows demands and stages
    Given a project naming its unit hours, with a demand of two stages
    When the summary is printed, and as JSON, and for an empty project
    Then it shows the whole progress in hours and one line per demand and stage, never a task, the JSON has the rows, and the empty project is told how to start

  @LDCML-B04 @unit-level
  Scenario: Show prints the tasks
    Given two demands with tasks
    When show runs for the file and for one demand
    Then every task line is printed, without the header and the sum, and only that demand's for one

  @LDCML-B05 @unit-level
  Scenario: The unit is the project's
    Given a project naming no unit
    When a task is added
    Then the file counts in points

  @LDCML-B06 @unit-level
  Scenario: A stage is renamed by command
    Given a demand with a stage holding a task
    When the stage is renamed
    Then the summary shows the new title under the same id, with its task

  @LDCML-B07 @unit-level
  Scenario: Unplanned work is marked and shown
    Given a demand with a stage holding a planned task
    When a task is added unplanned, the planned one is marked unplanned and then unmarked
    Then the summary says the unplanned weight of the demand and the stage, and show marks the task

  @LDCML-B08 @unit-level
  Scenario: Found work moves into the stage it arose in
    Given a demand with a stage of its work and a separate stage of found work holding an unplanned task
    When the task is moved to the stage of its work and the emptied stage is dropped
    Then the summary shows the unplanned weight inside that stage, and the separate stage is gone

  @LDCML-E01 @unit-level
  Scenario: A refused change writes nothing
    Given a progress file
    When a task that does not exist is done, and a demand is added with neither title nor plan
    Then each command fails with the cause, and the file is unchanged

  @LDCML-B09 @unit-level
  Scenario: The summary leaves a frozen plan out of the total
    Given two demands, one whose plan's header is frozen
    When the summary is printed
    Then the total counts the other alone, and the frozen demand's row says it is out of the total

  @LDCML-B10 @unit-level
  Scenario: A settled demand is one line
    Given a demand all done with a stage, one none started with a stage, and one with a task in progress
    When the summary and show are printed, and show of the settled one
    Then the settled demands are their own lines alone and the one in motion shows its stage and tasks, and show of the settled one details it

  @LDCML-B11 @unit-level
  Scenario: replan points a demand at another plan file
    Given a progress file with a demand and a plan file plans/videos.md
    When progress replan runs for the demand with plans/videos.md, and again with plans/ghost.md
    Then the demand points at plans/videos.md, and the missing file is refused

  @LDCML-B12 @unit-level
  Scenario: A demand born by mistake is dropped, and a loose one is warned
    Given a project with a plan tracked by one demand, a demand replanned to it, and a demand whose plan is deleted
    When the second is replanned to the tracked plan, the summary and the show are read, and the empty demand is dropped
    Then the replan is refused naming the first demand, both reads warn of the gone plan with the way out, and the drop says it removed the demand

  @LDCML-B13 @unit-level
  Scenario: Groups are managed by command
    Given a project with a plan tracked as a demand
    When a group is added with a group inside it, a stage and a task are put in, one is taken out, and the groups are printed
    Then each command says what it did, the groups show their progress with each demand's local and whole progress, the summary ends with the groups, and --json gives the rows

  @LDCML-B14 @unit-level
  Scenario: An old id still works
    Given a project whose progress file is of format v1
    When a command is given an old task id
    Then the change is made on the task it names now, and the new id is said

  @LDCML-B15 @unit-level
  Scenario: progress --json answers anchors.progress/v1
    Given a demand with a stage put in a group
    When progress runs with --json, then with no flag
    Then the tree names its protocol, its unit, the group with the stage and the task's group, and with no flag the help

  @LDCML-B16 @unit-level
  Scenario: done --spent and spent record the effort, and the summary shows it
    Given a task of 3 hours
    When it is done with --spent 4, the summary printed, and spent corrects it, then with an effort that is no number
    Then each says the effort, the summary gives 4 hours against 3 estimated, and the bad effort is refused

  @LDCML-B17 @unit-level
  Scenario: progress.require refuses a change that lacks what it asks, and missing lists the older items
    Given a task added with an estimate and done without its effort, then anchors.yaml requiring a weight, a group, the effort and plan dates
    When a task, a demand and a done are tried without them, then a task with its group, then missing
    Then each is refused naming what to add, the task with its group goes in, and missing lists the old task and the plan with their commands

  @LDCML-B18 @unit-level
  Scenario: A group ships in a release roadmap.releases declares
    Given a project that declares no release, then one that declares two
    When a group is added with a release, then tied to an undeclared one, to the second, and untied
    Then with none declared it says where to declare it, the undeclared one names the declared, and each change says what it did

  @LDCML-B19 @unit-level
  Scenario: weigh --from-file weighs many tasks at once, or none
    Given a task with an estimate and a done task, and a file with a header, a comment and a line for each
    When the file is applied, then a file whose second line fails, then one whose line does not read
    Then both tasks take their weights and the done one its effort, the failing file writes nothing naming its line, and the bad line is refused

  @LDCML-B20 @unit-level
  Scenario: Flags are managed by command
    Given a demand with a stage and two tasks
    When a flag is described, put on the stage, a task is added with two flags, one flag taken off and another dropped
    Then each command says what it did, flags lists them with their progress, a flag lists its tasks, and the json is the tree's flags
