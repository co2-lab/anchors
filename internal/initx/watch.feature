# language: en
# @anchors
#   code: WTFTA
#   ref: WTSGW
#   updated_at: 2026-12-10
#   layer: feature

@WTSGW
Feature: WatchSuggestion — what init offers the project to watch, from its stack

  @WTSGW-B01 @unit-level
  Scenario: Every suggestion watches the worktrees and the machine
    Given a folder with no marker of a stack
    When the suggestion is asked
    Then it watches the worktrees and warns on free memory, and names no output

  @WTSGW-B02 @unit-level
  Scenario: A JavaScript project is suggested its dependencies and its test workers
    Given a package.json declaring jest, with a pnpm lockfile
    When the suggestion is asked
    Then it watches node_modules made again by pnpm install, the coverage as a cache, and the jest workers with tiers by CPUs

  @WTSGW-B03 @unit-level
  Scenario: A Rust and a Python project are suggested their builds
    Given a folder with Cargo.toml and requirements.txt
    When the suggestion is asked
    Then it watches target made again by cargo build, the Python environment and its caches

  @WTSGW-E01 @unit-level
  Scenario: A package.json that does not read suggests no workers
    Given a package.json that is not JSON
    When the suggestion is asked
    Then the dependencies are watched and no test worker is suggested
