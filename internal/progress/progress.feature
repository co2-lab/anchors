# language: en
# @anchors
#   code: PRFTP
#   ref: DMLDD
#   updated_at: 2026-12-26
#   layer: feature

@DMLDD
Feature: DemandLedger — the project's progress file

  @DMLDD-B01 @unit-level
  Scenario: The file is rendered and read back
    Given a demand tied to a plan, with a stage-less task and a stage of tasks to do, in progress, done, cancelled and estimated
    When the file is rendered and parsed again
    Then it opens with its header and the whole progress, each record has its line, it closes with the sum, and it reads back the same

  @DMLDD-B02 @unit-level
  Scenario: Progress counts the done weight over the weight not cancelled
    Given tasks of weight 3 done, 2 done, 8 in progress and 5 cancelled
    When the progress is computed
    Then it is 38% of 13, and with nothing counted it is a dash

  @DMLDD-B03 @unit-level
  Scenario: Records are numbered in order
    Given a demand with two stages and tasks added to each and to the demand
    When the ids are read
    Then the stages are S1 and S2, the tasks T1 to T3 across the demand, and a weight of zero is refused

  @DMLDD-B04 @unit-level
  Scenario: A task moves through its states
    Given a task
    When one agent starts it, another tries, takes it over, it is done, reopened, cancelled and weighed
    Then the second agent is refused until it takes it over, and each state carries who, when or why

  @DMLDD-B05 @unit-level
  Scenario: Changes made at once are all kept
    Given twenty goroutines each adding a task through the lock
    When they all finish
    Then the file holds the twenty tasks

  @DMLDD-B06 @unit-level
  Scenario: The summary shows demands and stages, not tasks
    Given a demand with two stages and a demand with none
    When the summary is made
    Then it has a row per demand and per stage, with their progress and open tasks

  @DMLDD-B07 @unit-level
  Scenario: Two branches merge by id
    Given a base with one task, our side finishing it and adding T2, their side adding a different T2 and a stage
    When the sides are merged
    Then the task is done, both T2 tasks stay with theirs renumbered T3, and their stage joins

  @DMLDD-B08 @unit-level
  Scenario: A plan becomes a demand
    Given a plan titled Checkout declaring two phases
    When it is tracked
    Then the demand is titled Checkout with two stages, and tracking it again is refused

  @DMLDD-B09 @unit-level
  Scenario: Per-plan progress files are migrated
    Given a plan's -progress.md with a phase, a checked item, an open item and a TODO placeholder
    When the project is migrated
    Then the plan is a demand titled as the plan, with a stage, two tasks weighing 1 as estimates, one done, the file is deleted, and a dry run writes nothing

  @DMLDD-B10 @unit-level
  Scenario: A task in progress says when it was started
    Given a task started at a minute, and a line of an older file with only the date
    When the file is written and read back
    Then the minute is kept and read, and the older line reads as the start of its day

  @DMLDD-B11 @unit-level
  Scenario: A demand, a stage or a task is renamed
    Given a demand with a stage holding a done task
    When each is renamed, then an id that names nothing, then a title with the separator
    Then the titles change and the ids, the task's state and history stay, and the last two are refused

  @DMLDD-B12 @unit-level
  Scenario: A task is marked unplanned
    Given a demand with a stage holding a task marked unplanned, an estimate also unplanned, a cancelled unplanned one and a planned one
    When the file is written and read back, a mark is taken off, the other side of a merge marks a task, and a line with an unknown mark is read
    Then the marks are kept in the lines, the summary says the unplanned weight without the cancelled, the mark comes off, the merge keeps it, and the unknown mark is refused

  @DMLDD-B13 @unit-level
  Scenario: A task moves within its demand, and an empty stage is removed
    Given a demand with a stage of found work holding a done unplanned task, another stage, and a second demand
    When the task moves to the other stage, then to the demand, then to the second demand; the emptied stage is removed, and the other stage, still holding a task, is not
    Then it keeps its id, state and mark wherever it goes within the demand, the other demand is refused, and only the empty stage goes

  @DMLDD-E01 @unit-level
  Scenario: A hand edit is refused
    Given a progress file with a line added by hand
    When it is read or changed
    Then the read fails as edited by hand and nothing is written over it

  @DMLDD-E02 @unit-level
  Scenario: What the format cannot read back is refused
    Given a title holding the separator, an empty reason and an unknown task
    When they are added or used
    Then each change is refused naming its cause

  @DMLDD-B14 @unit-level
  Scenario: A frozen plan's demand is out of the count
    Given three demands, one whose plan a frozen folder covers, one whose plan's header is frozen, and one live
    When the file is loaded
    Then the first two carry their freezes, their tasks leave the counted ones, their rows say so, and the file written back is unchanged

  @DMLDD-B15 @unit-level
  Scenario: A demand with nothing in motion is settled
    Given a demand all done, one none started, one with a task in progress, and one half done
    When each is asked whether it is settled
    Then the first two are, and the last two are not

  @DMLDD-B16 @unit-level
  Scenario: A demand points at another plan, by hand or by the plan's move
    Given a demand developing plans/review/videos.md, with a stage and a task
    When its plan moves to plans/videos.md, and then it is replanned to plans/videos-v2.md, and an unknown demand and an empty plan are replanned
    Then the demand follows the move and says so, takes the new plan with its stage kept and written back, and the last two are refused

  @DMLDD-B17 @unit-level
  Scenario: A demand with no task is removed, and stays removed across a merge
    Given a demand with a task and a demand born by mistake, with an empty stage
    When the first and an unknown one are dropped, the second is dropped, and the file is merged with a side that left it, and with one that gave it a task
    Then the first two are refused, the second goes with its stage and stays gone across the merge, and comes back with the task given to it

  @DMLDD-B18 @unit-level
  Scenario: A plan is developed by one demand
    Given a demand developing plans/18-gates.md and a demand with no plan
    When the second is replanned to ./plans//18-gates.md, then to ./plans/19-portal.md, and the first to its own plan, and ./plans/19-portal.md is tracked as a new plan
    Then the shared plan is refused naming the first demand, the new plan is kept clean, the own plan is no conflict, and the plan already developed is refused

  @DMLDD-B19 @unit-level
  Scenario: A demand whose plan is gone, or developed by another, is loose
    Given demands on a plan on disk, on a plan that is gone, on no plan, and again on the plan on disk
    When the loose demands are read
    Then the one on the gone plan and the second one on the shared plan are loose, each with its way out

  @DMLDD-B20 @unit-level
  Scenario: A plan whose work is over, or frozen, is closed
    Given demands on a plan with every counted task done, on a plan with a task still to do, on a plan with no task, and on a frozen plan
    When each plan is asked whether it is closed
    Then the done one and the frozen one are closed, and the plan with work left, the one with no task and a plan with no demand are open

  @DMLDD-B21 @unit-level
  Scenario: A file of format v1 is converted to the codes
    Given a file of format v1 with a demand on a plan with a code, its stage of the plan's first phase and a stage of no phase, and a demand of no plan
    When the project loads it, writes it with a change, and converts it
    Then the demands take the plan's code and a generated one, the stages the phase's code and the numbers after the coded ones, the tasks their numbers under the codes, the writes keep v1 under the old ids with no group and no record, and the conversion writes the codes, the renames file records each old demand and stage, and an old task id resolves to its new one

  @DMLDD-B22 @unit-level
  Scenario: A group gathers work at any level and counts each task once
    Given a demand with two stages and a group holding a group
    When a demand, a stage and one of its tasks are put in the groups, one is taken out, and a group is moved and removed
    Then each group counts its tasks and its groups' once, the file's total is unchanged, and the removed group's groups go up a level

  @DMLDD-B23 @unit-level
  Scenario: The grouped view gives local beside global
    Given a group holding one stage of a demand with work in two stages
    When the grouped view is read
    Then the group's progress is the stage's, and the demand shows its progress in the group beside the whole demand's

  @DMLDD-B24 @unit-level
  Scenario: Groups are written, read back and merged
    Given a file with nested groups and members, and two sides that change them
    When it is rendered and read back, and the sides are merged over their base
    Then the groups read back the same, each side's additions are kept, a member one side took out stays out, and a group id both created is renumbered

  @DMLDD-E03 @unit-level
  Scenario: A group in a loop or a member that names nothing is refused
    Given a group holding another
    When the outer is put inside the inner, an unknown item is put in, a member not in the group is taken out, and a file whose group holds an unknown item is read
    Then each is refused, naming the cause

  @DMLDD-B25 @unit-level
  Scenario: The tree is the whole progress as anchors.progress/v1
    Given nested groups, the inner holding a stage and the outer a demand, then a task put in the inner and taken out
    When the tree is read
    Then the groups nest with their members, stages and loose task, each item lists its groups with the inherited ones, and the task taken out counts in ungrouped

  @DMLDD-B26 @unit-level
  Scenario: A done task records the effort it took beside its estimate
    Given a task done with an effort and one done without, then a correction on one side of a merge
    When the file is written, read, summarized, reopened and merged
    Then the effort is on the line and read back, the summary gives estimate against spent, a reopened task keeps none, and the merge keeps the correction

  @DMLDD-B27 @unit-level
  Scenario: A group is tied to the release its work ships in
    Given two groups
    When the first is tied to a release, the second to the same one, to a name with spaces, and a missing group to any
    Then only the first holds, it is written on the group's line and read back, a merge keeps the side that changed it, and an empty release unties it

  @DMLDD-B28 @unit-level
  Scenario: The items that lack what the project requires of new ones are listed
    Given a demand with no plan, a task still estimated, a task in no group, a done task without its effort and a cancelled one
    When the missing items are listed with every requirement, then with none
    Then each is listed with its requirement and its fix, the cancelled task is not, and with nothing required nothing is

  @DMLDD-B29 @unit-level
  Scenario: A task in progress is kept on this machine, the file changing only when it is done
    Given a progress file with one open task
    When an agent starts it
    Then the versioned file is as it was, and the task reads in progress held by that agent
    And when it is done the file records it and the mark on this machine is dropped

  @DMLDD-B30 @unit-level
  Scenario: A plan's stages follow its phases, the template's left out
    Given a plan whose two phases still carry the template's TODO titles, tracked as a demand
    When the first phase is named Workspace in the plan
    Then the demand has no stage before, and FNDTN-W01 titled Workspace after
    And a stage added by hand takes the next number

  @DMLDD-B31 @unit-level
  Scenario: The sum ignores blank lines and the spaces that end a line
    Given a sealed progress file with one task of weight 2
    When a formatter adds blank lines and trailing spaces, or the weight is changed to 3, or the file carries the older raw sum
    Then the spaced file parses, the changed weight is refused as edited, and the older seal parses

  @DMLDD-B32 @unit-level
  Scenario: A flag labels work, and a task carries its stage's and demand's
    Given a demand with a stage, a task in the stage and a task of the demand
    When a flag is listed with a description, put on the stage and on the demand's task, another put on the demand, one taken off and one dropped
    Then the file lists the flags, each task carries its own and those of its stage and demand, each flag counts its tasks once, and a dropped one is off every item

  @DMLDD-B33 @unit-level
  Scenario: Flags are written, read back and merged
    Given a file with a described flag on a stage
    When it is written and read, then one side adds a member and a flag while the other takes the member off and describes the flag anew
    Then the line holds the description, the progress and the members, the read gives the same file, and the merge keeps each side's change

  @DMLDD-B34 @unit-level
  Scenario: The tree lists the flags and what each item carries
    Given a flag on a demand and a flag on a task
    When the tree is built
    Then flags gives each with its progress, members and tasks, flagged gives each item its flags, and a demand with none has an empty list

  @DMLDD-E04 @unit-level
  Scenario: A flag that reads as a code or names nothing is refused
    Given a file with one flag on a task
    When a flag in capitals is listed, a flag is put on an unknown item, taken off an item it is not on, an unknown flag dropped, and a file whose flag names nothing read
    Then each is refused naming the cause

  @DMLDD-B35 @unit-level
  Scenario: A v1 file keeps its phases' stages across writes, and the empty copies are dropped
    Given a v1 file whose plan's first heading grew a dependency, then a file an earlier version left with a stage retitled, a title moved and three empty copies
    When it is written three times, then read and written twice
    Then it keeps three stages, the retitled one with its code at its head; the empty copies are dropped, each stage of work is back on its phase, and the repaired file stays as it is

  @DMLDD-B36 @unit-level
  Scenario: A plan counts its judgments in one line
    Given a progress file whose demand has two tasks
    When its judgments are counted, three open and one answered, each weighing 0.5, and later none open
    Then the file reads back the same line, the demand weighs 2 more with 0.5 done, the line is done when none is open, and marking it done by hand is refused

  @DMLDD-B37 @unit-level
  Scenario: The tree says the progress of a demand's tasks outside its stages
    Given a demand with two stages and two tasks of no stage, one done, and a demand whose tasks all sit in stages
    When the tree is built
    Then the first demand's own says 1 of 3, one open and its unplanned weight, and the second carries no own

  @DMLDD-B38 @unit-level
  Scenario: A group's part of a plan says the progress of its tasks outside the stages
    Given a demand with two tasks of no stage, one put in a group, and a stage put in another group
    When the tree is built
    Then the first group's part says 1 of 1 outside the stages, and the second group's part carries no own

  @DMLDD-B39 @unit-level
  Scenario: A tally is merged by its kind
    Given a tally at K02 on the base and ours, and on their side a new task at K02 with the tally at K03
    When the sides merge
    Then the new task stays with its weight under another id, and there is one judgment tally, with its weight

  @DMLDD-B40 @unit-level
  Scenario: Two tasks under one id of the base are both kept
    Given a base task at K02 that each side moved to K03, putting its own new task at K02
    When the sides merge
    Then both new tasks stay, theirs under another id, and a title changed on one side only is merged as a rename

  @DMLDD-B41 @unit-level
  Scenario: A task started in another worktree is seen in progress
    Given a repository and a worktree of it, each with the same progress file
    When a task is started in the worktree, the repository's file is written, and the worktree marks it done
    Then the repository reads it in progress until it is done, without keeping the mark itself
