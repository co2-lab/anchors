# language: en
# @anchors
#   code: PFFPR
#   ref: PRFLA
#   layer: feature

@PRFLA
Feature: Product flow — the doctrine end to end, every branch decided by a rule

  @PRFLA-B01 @unit-level
  Scenario: A flow's section is read into its entry, the screens aside and its legs
    Given a doctrine with a flow of an entry, a screen out of flow and three legs, one ending
    When its flows are parsed
    Then the entry, the screen aside and each leg's step, next and rules are read, and the last leg ends with its outcome

  @PRFLA-B02 @unit-level
  Scenario: A step that is no unit and a leg with no navigation fail flow-linked
    Given an app where Home leads to GoalDetail and GoalDetail to GoalEdit, and flows naming a missing screen and a leg from Home straight to GoalEdit
    When flow-linked confronts them
    Then the linked flow passes, and the missing step and the leg with no navigation are named

  @PRFLA-B03 @unit-level
  Scenario: Undecided legs and missing rules fail, a rule passed through and not named diverges
    Given a flow with a leg decided by nothing and one naming a rule no spec defines, and a flow whose step realizes a doctrine rule no leg names
    When flow-decided confronts them
    Then the first fails naming both, and the second diverges naming the rule

  @PRFLA-B04 @unit-level
  Scenario: No end, a dead end, an unreached leg and an untaken navigation fail flow-complete
    Given flows with no end, with a leg to a step with no leg, with a leg the entry does not reach, and leaving a navigation of a screen unsaid
    When flow-complete confronts them
    Then each is named, and the navigation said to be out of flow is not

  @PRFLA-B05 @unit-level
  Scenario: A leg with no tagged scenario fails flow-proven
    Given a flow of three legs and a feature tagging one
    When flow-proven confronts it
    Then the two others are named

  @PRFLA-B06 @unit-level
  Scenario: No flow, no verdict; no map, pending
    Given a document with no flow, and a flow with no map
    When the four gates confront them
    Then the first is skipped by all and the second is pending

  @PRFLA-B07 @unit-level
  Scenario: A leg realizes no doctrine
    Given the code of a leg, of a journey's combination and of a rule
    When it is asked whether each is a combination
    Then the leg and the combination are, the rule is not

  @PRFLA-B08 @unit-level
  Scenario: The catalog holds the five flow gates
    Given the catalog of gates
    When its product gates are read
    Then flow-linked, flow-decided, flow-complete, flow-exceptions and flow-proven are there, informative

  @PRFLA-B09 @unit-level
  Scenario: The plan walks the navigation from the entry and proposes the legs
    Given navProject's app and the goals doctrine, whose flow already has the leg from Home
    When the plan walks from Home, once with GoalEdit as a stop
    Then it proposes GoalDetail → GoalEdit with its rule and GoalEdit's ways out, not Home's leg again, the stop as an end, and a missing entry fails

  @PRFLA-B10 @unit-level
  Scenario: A doctrine's own rule decides a leg
    Given the goals flow with a leg decided also by the doctrine's own rule GOALS-B01
    When flow-decided confronts it
    Then it passes

  @PRFLA-B11 @unit-level
  Scenario: A leg goes on in another flow
    Given a flow whose last leg goes on in the flow `recover`, then in `nowhere`, then in a name two other doctrines share
    When it is parsed and confronted
    Then the leg holds the splice, the flow is complete and linked, the missing flow and the ambiguous name fail flow-linked

  @PRFLA-B12 @unit-level
  Scenario: Every error of a step's spec is a leg out of it
    Given the goals flow, and GoalEdit's spec declaring GLETG-E01 and GLETG-E02 in its Errors table
    When flow-exceptions confronts the flow, then the flow with a leg for GLETG-E01
    Then it passes with no error, fails naming both, then only GLETG-E02

  @PRFLA-B13 @unit-level
  Scenario: The plan proposes a leg for each error left open
    Given GoalEdit's spec declaring GLETG-E01, and a flow that has no leg for it, then one that has
    When the plan walks from Home
    Then it proposes GLETG-E01 out of GoalEdit with its condition, then not again

  @PRFLA-B14 @unit-level
  Scenario: The tree draws every way, the exceptions, the splices and the cycles
    Given the goals flow with an exception that tries again, its saving leg going on in the flow recover
    When the tree is drawn
    Then it shows the legs nested, the exception, the cycles back, the recover flow opened, and asking an absent flow fails

  @PRFLA-B15 @unit-level
  Scenario: A leg back to its own step needs no navigation
    Given the goals flow with a leg from GoalEdit back to GoalEdit, an app with no navigation from that screen to itself
    When flow-linked confronts it
    Then it passes

  @PRFLA-B16 @unit-level
  Scenario: A tagged leg needs a run that proved it
    Given the goals flow with every leg tagged, then the doctrine's signal proving four of the five legs, then all five
    When flow-proven confronts it
    Then it is pending with no run, fails naming the leg no run proves, then passes
