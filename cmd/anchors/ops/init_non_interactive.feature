# language: en
# @anchors
#   code: INIFN
#   ref: ININT
#   updated_at: 2026-12-24
#   layer: feature

@ININT
Feature: InitNonInteractive — the init that an agent answers with flags: it asks in JSON, and writes only a complete, valid set of answers

  @ININT-B01 @unit-level
  Scenario: Without answers the command only asks
    Given an empty directory
    When init runs with --non-interactive and no answer
    Then it prints JSON with escrito false, precisa_descobrir true and the artifacts, colocation and workflow questions
    And no anchors.yaml is written

  @ININT-B02 @unit-level
  Scenario: The given answers reach the configuration
    Given an empty directory
    When init runs with --artifacts=spec,feature,test --colocation --workflow=manual
    Then the configuration has the spec, feature and test layers, default gates and the manual workflow
    And guides/HEADER_GUIDE.md exists

  @ININT-B03 @unit-level
  Scenario: A false flag is a deliberate no
    Given an empty directory
    When init runs with --gates=false --header=false among its answers
    Then no gate is seeded
    And no header guide is written

  @ININT-B04 @unit-level
  Scenario: The github workflow carries the repository and labels
    Given an empty directory
    When init runs with --workflow=github --repo=acme/app --labels=anchors,work
    Then the workflow is github for acme/app with the labels anchors and work

  @ININT-B05 @unit-level
  Scenario: One invalid answer refuses the whole set
    Given an empty directory
    When init runs with --artifacts=spec --workflow=github and no repository
    Then it fails
    And the JSON has escrito false and marks repo as refused
    And no anchors.yaml is written

  @ININT-B06 @unit-level
  Scenario: Defaults writes when asked to
    Given an empty directory
    When init runs with --defaults and the work mode, the gate blocking and the severity
    Then it writes a configuration that loads

  @ININT-B08 @unit-level
  Scenario: Layers prunes the other code layers
    Given a project with code in src/api and src/web
    When init runs with --layers naming one of the two
    Then only the chosen layer remains
    And and with a preset and no --layers, every preset layer remains

  @ININT-B09 @unit-level
  Scenario: The success document names the file and the next step
    Given an empty directory, then a project with code
    When the answers are accepted
    Then escrito is true and arquivo is the anchors.yaml path
    And the next step is anchors guide project for the empty one and anchors map build for the one with code

  @ININT-I01 @unit-level
  Scenario: Either the whole set is written or nothing is
    Given a set with one refused answer
    When init runs
    Then no anchors.yaml exists

  @ININT-X01 @unit-level
  Scenario: The non-interactive mode never prompts
    Given no terminal
    When init runs with --non-interactive
    Then the only output is one JSON document

  @ININT-E01 @unit-level
  Scenario: A malformed governs rule is refused with the expected form
    Given an empty directory
    When init runs with --governs guides/A.md
    Then it fails naming GUIDE=tag1,tag2

  @ININT-B10 @unit-level
  Scenario: The governs rules reach the configuration, one rule per tag
    Given an empty project
    When init runs with --governs guides/STYLE.md=backend,web and --governs guides/API.md=backend
    Then the written anchors.yaml has the governs rules API.md=backend, STYLE.md=backend and STYLE.md=web

  @ININT-B11 @unit-level
  Scenario: CONTRIBUTING.md is seeded when absent, and an existing one is left as it is
    Given a project with no CONTRIBUTING.md
    When init runs with --artifacts=spec
    Then CONTRIBUTING.md exists, names the spec-first order, and the success JSON says it was written
    And in a project whose CONTRIBUTING.md says "ours", the file still says only "ours" and the success JSON carries the section that would be added
    And with --contributing=false no CONTRIBUTING.md is written

  @ININT-B12 @unit-level
  Scenario: Seeding the gates tells to write gate steps in the project's language
    Given a project with a go.mod
    When init runs with --artifacts=spec, gates seeded by default
    Then the success JSON's gate_scripts names `go run ./tools/gates <gate>` and shell
    And with --gates=false it carries no gate_scripts

  @ININT-B13 @unit-level
  Scenario: The agents' entry files are seeded beside the contributing guide
    Given a project with no agent file, and one whose CLAUDE.md does not mention the guide
    When init runs with the contributing answer yes
    Then the first gets AGENTS.md and CLAUDE.md, and the second keeps its CLAUDE.md and is given the line to add

  @ININT-B14 @unit-level
  Scenario: What init writes passes its own gates
    Given a TS app and a Go service
    When init writes the configuration with the guide layer
    Then the configuration loads with a dialect per family, and the header guide carries its header and governs

  @ININT-B15 @unit-level
  Scenario: --watch writes what to watch, or not
    Given a project with a package.json declaring jest
    When init runs with --watch=true and, in another, --watch=false
    Then the first writes the dependencies and the jest workers, and the second neither block

  @ININT-B16 @unit-level
  Scenario: Defaults does not answer the decisions only the user makes
    Given an empty directory
    When init runs with --defaults only
    Then nothing is written, and the refusal names workflow, gate_blocking and severity as the user's to decide
    And with the three answered it writes, the mode local written out

  @ININT-B17 @unit-level
  Scenario: The configuration is born in the current format, its floor the release that wrote it
    Given an empty directory
    When init writes its configuration
    Then its version is the current format, the one the map is written in
    And a release seeds its version as min_version, a development build none, and a declared floor is kept
