# language: en
# @anchors
#   code: GGFGV
#   ref: GVGDG
#   updated_at: 2026-12-21
#   layer: feature

@GVGDG
Feature: GovernanceGuides — the guides an agent reads to operate Anchors, and the contracts other code relies on

  @GVGDG-B01 @unit-level
  Scenario: Bare guide prints the operating playbook
    Given the governance commands registered on a root
    When anchors guide runs with no subcommand
    Then it prints "# Operating Anchors (guide for AI agents)" with the development flow and the command reference

  @GVGDG-B14 @unit-level
  Scenario: guide --help lists every subcommand
    Given the governance commands registered on a root
    When the help of anchors guide is read
    Then its list names each of the thirteen subcommands exactly once, and nothing else

  @GVGDG-B02 @unit-level
  Scenario: Each guide subcommand prints its own guide
    Given the governance commands registered on a root
    When each subcommand of anchors guide runs
    Then the subcommands are exactly changelog, code, feature, flag, flow, guide, header, plan, product, project, report-bug, review, spec, test, work and workflow, each with a short description
    And each prints a different text opening with its own title, such as "# Work guide" for work

  @GVGDG-B03 @unit-level
  Scenario: The review and work guides append the autonomy section of the root they are given
    Given a directory whose local settings declare the role dev, and a path that is not a project
    When anchors guide review and anchors guide work run with --root on each
    Then with the first they print their guide followed by "**Your role (Dev) does NOT decide"
    And with the second they print their guide followed by "**You did not declare a role**"

  @GVGDG-B04 @unit-level
  Scenario: Register adds exactly the four governance commands
    Given an empty root command
    When the governance package registers its commands
    Then the root holds exactly audit, compliance, governs and guide

  @GVGDG-B05 @unit-level
  Scenario: The review guide teaches who counts and which verdict wins
    Given the review guide as anchors guide review prints it
    When a reviewer reads the verdict section
    Then it says "Only the reviewer the claim assigned counts", "only a line posted after the assignment" and "the last one wins"
    And that a line inside a code block is an example, not a verdict

  @GVGDG-B06 @unit-level
  Scenario: The review guide says the reviewer does not move the card
    Given the review guide as anchors guide review prints it
    When a reviewer reads it
    Then it says "YOU DO NOT MOVE THE CARD", that the checks and the MERGE move the states
    And that the wrong state is "more expensive than the late state"

  @GVGDG-B07 @unit-level
  Scenario: The review guide carries continuous conformance points anchored in its prose
    Given the review guide as anchors guide review prints it
    When its conformance points are read
    Then the heading "## Pontos de conformidade" is one the guide-checklist gate recognises
    And the points run from REV-CK1 to REV-CK19 with no gap, each with its anchor in the prose above the list

  @GVGDG-B08 @unit-level
  Scenario: The work guide teaches the claim as the first step
    Given the work guide as anchors guide work prints it
    When an agent reads it from the top
    Then "anchors next" appears before "## The order", with ANCHORS_SESSION and the reason "find it empty"

  @GVGDG-B09 @unit-level
  Scenario: The work guide makes the agent wait for the CI verdict
    Given the work guide as anchors guide work prints it
    When an agent reads what follows the push
    Then it reads "is not a stopping point", "--watch", "work review" and "half the work"

  @GVGDG-B10 @unit-level
  Scenario: The work guide forbids closing the card by hand
    Given the work guide as anchors guide work prints it
    When an agent reads it
    Then it reads "YOU DO NOT CLOSE THE CARD" and "Who closes it is the MERGE", with "25 green PRs" as the measured cost

  @GVGDG-B11 @unit-level
  Scenario: The work guide sends a finding through escalate and reads the decision queue first
    Given the work guide as anchors guide work prints it
    When an agent looks for what to do with a finding that is not its card
    Then it reads "anchors escalate" with "--card"
    And "gh issue list --label anchors:needs-user" appears before "--for-user"

  @GVGDG-B12 @unit-level
  Scenario: The project guide covers the discover phase and the playbook points to it before planning
    Given the project guide and the playbook as anchors guide prints them
    When an agent starts a project that does not exist yet
    Then the project guide covers PROJECT.md, INSIGHTS.md and "Stage 1 — Purpose and form" through "Stage 5 — Tooling and formatting"
    And the playbook's "### 0.5. DISCOVER" comes before "### 1. PLAN"

  @GVGDG-B13 @unit-level
  Scenario: The test guide names the instrument per input shape and teaches the stamp refresh
    Given the test guide as anchors guide test prints it
    When a boundary rule is to be proven
    Then it names "SMALL AND CLOSED", "LARGE BUT STRUCTURED" and "OPEN" with their instruments
    And it teaches "anchors stamp --refresh" in the "same commit"

  @GVGDG-I01 @unit-level
  Scenario: Every command a guide cites exists in the command tree
    Given the whole command tree, built from every package's registration
    When every `anchors <command>` cited by the playbook and the thirteen guides is looked up
    Then each one is a registered command

  @GVGDG-I02 @unit-level
  Scenario: The work guide uses the real label names
    Given the work guide as anchors guide work prints it
    When its labels are compared with the workflow label constants
    Then it contains "anchors:under-" and "anchors:needs-user" and never "anchors:sob-"

  @GVGDG-I03 @unit-level
  Scenario: The verdict line the review guide teaches is the one the pipeline parses
    Given the verdict expression of the seeded anchors-pr-checks.yml
    When it reads "anchors-review: approved by agent-b" and "anchors-review: rejected by agent-b" as the guide teaches them
    Then it extracts approved and rejected, each by agent-b

  @GVGDG-X01 @unit-level
  Scenario: Only the review, work and gates guides depend on the project
    Given the guide subcommands
    When their flags and output are inspected
    Then only review, work and gates take --root
    And no other guide prints the autonomy section

  @GVGDG-B15 @unit-level
  Scenario: The guides tell a fix from a bug and ask for the marker
    Given the work, code and review guides
    When they are printed
    Then the work guide says a bug is a defect that shipped, shows the fix commit with its Bug footer and asks for the failing test first, and the code and review guides point to it

  @GVGDG-B16 @unit-level
  Scenario: The changelog guide tells the technical changelog from the product one
    Given the changelog guide
    When it is printed
    Then it says the generated changelog is technical and recommends a product changelog synthesized from it, with bugs but not fixes, and chores only when they matter to the product

  @GVGDG-B17 @unit-level
  Scenario: The spec guide asks for four passes and a review
    Given the spec guide
    When it is read
    Then it walks every section with its questions, derives the variations, generalizes into invariants, reviews intent against mechanism, and has a defect's rule written before its fix

  @GVGDG-B18 @unit-level
  Scenario: The report-bug guide says how to tell, report and go on
    When `anchors guide report-bug` runs, and `anchors guide`
    Then the guide tells Anchors' bugs from the project's, asks for a made-up minimal case and a dry run, and says what to do while the fix does not come
    And the playbook points to the guide and to anchors report-bug

  @GVGDG-B19 @unit-level
  Scenario: The guides recommend visual regression for every state of a visual unit
    When the test, spec and feature guides are printed
    Then the test guide asks for the VR scenario, a baseline per state and a capture test
    And the spec and feature guides point a visual unit's states to it

  @GVGDG-B20 @unit-level
  Scenario: The test guide recommends a contract test against the compiled OpenAPI
    When the test guide is printed
    Then it recommends a contract test named by {CODE}-CT that loads the OpenAPI document

  @GVGDG-B21 @unit-level
  Scenario: The guides tie validations to states and errors to messages
    When the spec and test guides are printed
    Then validations are triggers of State Flow transitions, errors cite their messages, and every message is captured

  @GVGDG-B22 @unit-level
  Scenario: The spec guide asks the environment variables to be declared
    When the spec guide is printed
    Then it asks every unit that reads environment variables to declare them, confronted by env-declared


  @GVGDG-B23 @unit-level
  Scenario: The spec guide asks a unit that loads data for its four states and the failure of its load
    Given the spec guide
    When it is read
    Then it names the load error as its own state, the failure naming its source, the per-call handling, and the screen preset

  @GVGDG-B24 @unit-level
  Scenario: The header guide names the flags beside the code, and the navigation guide shows the screen's In and Out and the flag on every call
    Given the header and navigation guides
    When they are printed
    Then the header guide names the dependency, used-by and navigation flags with their gates, and the navigation guide the tables, the flag on every call, the four gates and the entry routes

  @GVGDG-B25 @unit-level
  Scenario: The spec guide says a spec declares no dependency
    Given the spec guide
    When it is printed
    Then it says the spec names no file of the code, the imports are flagged in the code and the tests, a shared rule lives in the product, and the rule uses cite no DEPn

  @GVGDG-B26 @unit-level
  Scenario: The guides teach the freeze
    Given the header and product guides
    When they are printed
    Then the header guide names both marks, the commands and the order from a person, and the product guide shows the Freezes section with an entry of the letter F

  @GVGDG-B27 @unit-level
  Scenario: A rejection registers each item as a finding
    Given the review guide
    When it is printed
    Then it asks each item of a rejection to be a finding registered under the card before the verdict, and an approval to close what the PR answered

  @GVGDG-B28 @unit-level
  Scenario: The guidance guide says what the working agreement must say
    Given the guidance guide
    When it is printed
    Then it says what each of the four files is for, the five things the agreement says, what contradicts it, and the two gates

  @GVGDG-B29 @unit-level
  Scenario: The plan guide says how to record unplanned work
    Given the plan guide
    When it is printed
    Then it says to record work the plan does not list with --unplanned, without rewriting the plan

  @GVGDG-B50 @unit-level
  Scenario: The gates guide says how a CI gate publishes its status
    Given the gates guide
    When it is printed
    Then it says a CI gate leaves developers' machines, publishes its status and is read back

  @GVGDG-B49 @unit-level
  Scenario: The workflow guide explains the state, the moves and the events
    Given the workflow guide
    When it is printed
    Then it says where the board's state lives, how a card moves and answers, and where the events go

  @GVGDG-B48 @unit-level
  Scenario: The workflow guide explains the board's flow
    Given the workflow guide
    When it is printed
    Then it says where flows live, ids and names, every column role, a move's requirements and branches, and what refuses the file

  @GVGDG-B47 @unit-level
  Scenario: The plan guide says how a plan writes its dates
    Given the plan guide
    When it is printed
    Then it shows the date and release marks, the precisions, the baseline and slip, and the roadmap block

  @GVGDG-B46 @unit-level
  Scenario: The Anchors guides are handed to the gates by name
    Given the Anchors guides
    When they are handed to the gates
    Then each one is under the name its subcommand prints it

  @GVGDG-B45 @unit-level
  Scenario: The guide guide says a changed guide asks its targets again
    Given the guide guide
    When it is printed
    Then it says a judgment records its ruler and that changing the guide, or an Anchors guide the question names, asks every target again

  @GVGDG-B44 @unit-level
  Scenario: The spec guide asks budgets in Limits and cites the risk records
    Given the spec guide
    When it is printed
    Then it asks any unit with a budget for Limits with what happens past each one, and a unit carrying a control or a classified datum to cite its record, naming threat-controlled, data-class-honoured and the plan's concern lines

  @GVGDG-B43 @unit-level
  Scenario: The plan guide says how a plan answers the declared concerns
    Given the plan guide
    When it is printed
    Then it shows the concern answer line, the carrier and the "does not apply" forms, the plan-concerns gate, and that a closed plan is revised by a new plan

  @GVGDG-B30 @unit-level
  Scenario: The gates guide explains the project's gates
    Given a project declaring a blocking gate and an informative one
    When the gates guide lists them, with --all, explains the blocking one, one of the catalog it does not declare, a judgment gate, and a name nowhere
    Then each is listed with bars or informs, the catalog's others appear with --all, each explanation says what it measures, whether it bars here, the ways out with the waiver in its name and its page, the judgment's question, and the unknown name is refused pointing to --all

  @GVGDG-B33 @unit-level
  Scenario: The gates guide says a gate runs undeclared, or is switched off
    Given a project declaring no gate, then one switching the implicit gate off
    When the gates guide explains the implicit gate
    Then it says the gate runs without being declared and how to make it bar or switch it off, and then that it is switched off
    And the list of gates says the implicit gates run undeclared and enabled false switches any off

  @GVGDG-B34 @unit-level
  Scenario: The spec guide teaches how codes are written and what each side of an interaction says
    Given the spec guide
    When it is printed
    Then it teaches the generator's code, @code-chosen, the rule grammar up to CODE-B999, a scenario's #NN, a revision's R0001 and anchors code fix
    And the border: each import's failure answered, combinations decided by a journey, a cache's present and gone, a surviving mutant no rule decided

  @GVGDG-B35 @unit-level
  Scenario: The header guide teaches the generator's code, @code-chosen and code fix
    Given the header guide
    When it is printed
    Then it says code-conforms bars any code but the generator's, how @code-chosen keeps one chosen by hand, and anchors code fix --dry

  @GVGDG-B36 @unit-level
  Scenario: The test guide teaches what a surviving mutant takes, and how to audit the past
    Given the test guide
    When it is printed
    Then it teaches the three answers — a test citing the rule, @equivalent, @spec-gap after anchors escalate — and the audit of survivors killed before the gate

  @GVGDG-B37 @unit-level
  Scenario: The journey guide teaches how a journey is written and what its gates ask
    Given the journey, product and spec guides
    When they are printed
    Then the journey guide teaches the section, the dimensions, the critical mark, the J rows, the impossible row, both gates and anchors journey plan
    And the product and spec guides point at it

  @GVGDG-B38 @unit-level
  Scenario: The header and product guides teach the copy and the shared data
    Given the header and product guides
    When they are printed
    Then the header guide teaches caches with cache-gone-decided, and the product guide @data with shared-write-decided

  @GVGDG-B39 @unit-level
  Scenario: The measure guide teaches targets, a limit's headroom, triggers and values
    Given the measure guide
    When it is printed
    Then it teaches @measure, warn_at and fail_at with a budget on the deployed artifact, the triggers and @param, with their gates

  @GVGDG-B31 @unit-level
  Scenario: The spec guide explains the sections a layer calls for
    Given the spec guide
    When it is read
    Then it names requires_sections and section-required, and says a unit with none of the section writes it saying so

  @GVGDG-B32 @unit-level
  Scenario: The review guide teaches the review the push carries
    Given the review guide
    When it is read
    Then it says to run the judgment gates and commit the map, review with the guide, record with push-review ok or fail saying what and how, and that a failed review stops the push

  @GVGDG-B40 @unit-level
  Scenario: The spec guide teaches how a failure that happened is concluded
    Given the spec guide
    When it is printed
    Then it teaches @cause naming the rule with failure-cause-closed, @resilient and @observing

  @GVGDG-B41 @unit-level
  Scenario: The work guide teaches what to do when propagation refuses
    Given the work guide
    When it is printed
    Then it says to bring the source into the destination first, never --no-verify, and anchors branch propagation

  @GVGDG-B42 @unit-level
  Scenario: The gates guide teaches how a costly gate runs only where it is needed
    Given a project declaring a costly tool gate charged in the CI with no cache, and one keeping its verdict on its inputs alone
    When the gates guide is read, and each gate is explained
    Then the guide teaches the phases, the cost, the cache and its fields, and the tool that declares no cache; the first gate says its phase and points to the cache, the second what keeps its verdict

  @GVGDG-B51 @unit-level
  Scenario: The operation guides answer what agents rediscovered on every branch
    Given the guides waivers, evidence, codes, merge, units and plugin
    When each is printed
    Then each names the commands and forms of its subject
