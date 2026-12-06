# language: en
# @anchors
#   code: BJFBA
#   ref: BRJSS
#   updated_at: 2026-12-06
#   layer: feature

@BRJSS
Feature: BranchJSON — the branch flow and a pair's verdict, as versioned contracts

  @BRJSS-B01 @unit-level
  Scenario: The flow's report holds the flow as declared
    Given a flow with two merges entries, a protected branch and two transitions
    When the flow's report is made
    Then it names anchors.branchflow/v1, the entries by base with each pattern's kind, protected, and the transitions in order

  @BRJSS-B02 @unit-level
  Scenario: Each known branch is placed in the flow
    Given a local hotfix branch, a production branch local and on origin, and the default branch
    When the flow's report is made
    Then the hotfix merges into production, production is protected and ruled by its entry, and with no flow nothing is placed

  @BRJSS-B03 @unit-level
  Scenario: A pair's verdict names the rule and the label
    Given a flow whose develop takes production as a back-merge
    When the verdicts on several pairs are made
    Then an allowed pair names its entry and label, a refused one the heads its base takes, and the protected and unguarded bases say so

  @BRJSS-B04 @unit-level
  Scenario: branch check --json answers a refused pair with exit 0
    Given a project whose flow refuses a pair
    When branch check --json runs on it, and with --push
    Then the verdict is written and the command succeeds, and --push is refused

  @BRJSS-B05 @unit-level
  Scenario: The flow's contract carries what each propagation still lacks
    Given a flow propagating production to review, production holding a commit review lacks
    When the flow is reported as JSON
    Then propagation names the pair, with one commit missing
