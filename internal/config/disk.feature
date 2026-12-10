# language: en
# @anchors
#   code: DSFTE
#   ref: DSWTD
#   updated_at: 2026-12-10
#   layer: feature

@DSWTD
Feature: DiskWatch — what the project writes on disk and asks Anchors to watch

  @DSWTD-B01 @unit-level
  Scenario: The project declares its outputs and its worktrees
    Given a configuration declaring an output with its paths, level, command, limit and idle window, and a worktree folder with its limits
    When the configuration is loaded
    Then each field is read as written

  @DSWTD-B02 @unit-level
  Scenario: The ruler orders the levels, and an unclassified item is a record
    Given an item with no level
    When its level and the ruler's order are asked
    Then it is a record, and cache comes before build, record and work

  @DSWTD-B03 @unit-level
  Scenario: What the project leaves unsaid takes the default
    Given a configuration declaring no free-space limit and no windows
    When the limit and the windows are asked
    Then they are 20 GB and 3 days

  @DSWTD-E01 @unit-level
  Scenario: A declaration the domain does not accept refuses the configuration
    Given declarations with a size with no unit, a level off the ruler, a name twice, no path, a path leaving the project, and a negative count
    When each configuration is loaded
    Then each is refused naming the key

  @DSWTD-B04 @unit-level
  Scenario: A cache or build allows the clearing, with a threshold to start it
    Given a build item with clear auto and clear_below under warn_free, and the same with the threshold above it, missing, or on a record
    When each configuration is loaded
    Then the first loads and allows the clearing, and the others are refused naming the key

  @DSWTD-B05 @unit-level
  Scenario: The disk limits read against the machine and the volume
    Given warn_free at 10% and a max in tiers by memory
    When they are read for a volume of 1000 GB, on machines of 16 GB and 64 GB
    Then warn_free is 100 GB, and the max is the tier of each machine
