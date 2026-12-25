# language: en
# @anchors
#   code: RDFTD
#   ref: RDMPO
#   updated_at: 2026-12-25
#   layer: feature

@RDMPO
Feature: Roadmap — the roadmap perspective, anchors.roadmap/v1

  @RDMPO-B01 @unit-level
  Scenario: The marks of a plan and of its phases
    Given a plan with a target before its first phase, a target under each phase and a second target repeated
    When its marks are read
    Then the plan and each phase have their own, the first value kept

  @RDMPO-B02 @unit-level
  Scenario: A plan carries its planned dates, a date of no precision is warned
    Given a plan whose target is a quarter and whose start is not a date
    When the roadmap is built
    Then the target goes out, the start is left out and a warning names it

  @RDMPO-B03 @unit-level
  Scenario: The baseline is the first declared date, and the slip its difference
    Given a plan committed with a target and committed again with a later one
    When the roadmap is built, and built at the first revision named
    Then the baseline is the first target, the slip the days between them, the same at the revision named

  @RDMPO-B04 @unit-level
  Scenario: The tasks of the progress go out with their dates
    Given a plan tracked with a done task, a task in progress and an unplanned task under a phase
    When the roadmap is built
    Then each task carries its plan, phase, weight, marks, state and the day it was started or done

  @RDMPO-B05 @unit-level
  Scenario: A plan's work and actual dates come from its tasks
    Given a plan with one task done and one open, and a frozen plan with work
    When the roadmap is built
    Then the plan carries its work and an actual start with no end, and the frozen work is out of the forecast

  @RDMPO-B06 @unit-level
  Scenario: Needs and phase dependencies are finish-to-start
    Given a plan that needs another and a phase that depends on another
    When the roadmap is built
    Then both are finish-to-start dependencies with no lag

  @RDMPO-B07 @unit-level
  Scenario: Releases, milestones and the calendar
    Given a declared release named by one plan, an undeclared release named by another, a milestone and no calendar
    When the roadmap is built
    Then the declared release lists its plan, the undeclared one goes out with a warning, the milestone goes out and the calendar is mon to fri

  @RDMPO-B08 @unit-level
  Scenario: The forecast walks the remaining work over the working days
    Given ten points remaining, four done a week for two weeks, and a blocked week ahead
    When the forecast is computed
    Then the velocity is four, the expected day falls after the blocked week, and with nothing done no day is given

  @RDMPO-B09 @unit-level
  Scenario: The document names what it carries
    Given a roadmap
    When it is built
    Then it names anchors.roadmap/v1 and every resource contract it carries

  @RDMPO-E01 @unit-level
  Scenario: A progress file edited by hand leaves the roadmap with no task and a warning
    Given a project whose progress file was edited by hand
    When the roadmap is built
    Then it has no task, its plans still go out, and a warning names the cause

  @RDMPO-E02 @unit-level
  Scenario: A plan with no history has no baseline, an unreadable one is skipped
    Given a plan outside git, a plan of the map whose file is gone, and a revision git does not have
    When the roadmap is built
    Then the first goes out with its target and no baseline, the gone one is skipped, and the unknown revision gives no baseline

  @RDMPO-B10 @unit-level
  Scenario: A release reads its work through its group, and tasks and phases carry their groups
    Given a declared release, a group tied to it holding a plan's first stage, and a done task of the stage with its effort
    When the roadmap is built
    Then the release names the group with its work, effort and real start, the task carries its effort and group, and only the first phase carries the group

  @RDMPO-B11 @unit-level
  Scenario: The progress tasks are read one way
    Given a progress file with a task of a demand, done on a day
    When its tasks are read
    Then it comes with its plan, its weight, its state and the day it ended

  @RDMPO-B12 @unit-level
  Scenario: A plan's judgments weigh in the roadmap as in the progress
    Given a progress file whose demand counts three open judgments and one answered, each weighing 0.5
    When its tasks are read
    Then the counting task weighs 2, carries its counts, and 0.5 of it is done
