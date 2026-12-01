# language: en
# @anchors
#   code: RKFTS
#   ref: RSKGT
#   updated_at: 2026-12-01
#   layer: feature

@RSKGT
Feature: Risk gates

  @RSKGT-B01 @unit-level
  Scenario: A risk's exposure is its probability times its impact
    Given R01 at 2 × 3 = 6, and R02 written in words of the scale, baixa × alta = 3
    When risk-exposure-computed confronts the risks
    Then it passes

  @RSKGT-E01 @unit-level
  Scenario: An exposure that is not the product, or a number that does not read, fails
    Given R01 at 2 × 2 = 5, and R02 whose probability is "often"
    When risk-exposure-computed confronts the risks
    Then it fails naming R01 with the product 4, and R02 as unreadable

  @RSKGT-B02 @unit-level
  Scenario: Each risk is owned by a declared role
    Given R01 owned by SRE, a role the layer declares, then the same with no roles declared
    When risk-owned confronts the risks
    Then it passes, and with no roles it is pending

  @RSKGT-E02 @unit-level
  Scenario: A risk with no owner, or an undeclared one, fails
    Given R01 with no owner and R02 owned by Nobody
    When risk-owned confronts the risks
    Then it fails naming both

  @RSKGT-B03 @unit-level
  Scenario: An open risk at the threshold names its response
    Given respond_at 6, R01 at 6 whose response cites D-03, R02 at 6 linking to a runbook that exists, R03 at 4 with prose
    When risk-responded confronts the risks
    Then it passes

  @RSKGT-E03 @unit-level
  Scenario: An open risk at the threshold whose response is prose alone fails
    Given respond_at 6 and R01 at 9 whose response cites nothing
    When risk-responded confronts the risks
    Then it fails naming R01

  @RSKGT-B04 @unit-level
  Scenario: An accepted risk cites the accepted decision that accepts it
    Given V-17 accepted, citing the accepted D-03
    When risk-accepted-decided confronts the vulnerabilities
    Then it passes

  @RSKGT-E04 @unit-level
  Scenario: An accepted risk with no accepted decision fails
    Given V-17 accepted citing nothing, and V-18 citing the proposed D-04
    When risk-accepted-decided confronts the vulnerabilities
    Then it fails naming both

  @RSKGT-B05 @unit-level
  Scenario: A threat whose control is implemented is cited by the code
    Given T-1 implemented and cited by a file of code
    When threat-controlled confronts the threats
    Then it passes

  @RSKGT-E05 @unit-level
  Scenario: A threat said implemented that no code cites diverges
    Given T-2 tested, cited by a document only
    When threat-controlled confronts the threats
    Then it diverges naming T-2

  @RSKGT-B06 @unit-level
  Scenario: An open vulnerability inside its deadline passes
    Given V-07 high, found ten days ago, with high due in 30 days, and V-08 low with no deadline
    When vulnerability-deadline confronts the vulnerabilities
    Then it passes

  @RSKGT-E06 @unit-level
  Scenario: A vulnerability past its deadline fails when severe, and is pending otherwise
    Given V-07 high found 40 days ago, then only V-09 medium found 100 days ago
    When vulnerability-deadline confronts the vulnerabilities
    Then the first fails naming V-07 and its due date, the second is pending

  @RSKGT-B07 @unit-level
  Scenario: data-class-honoured asks whether classified data leaks
    Given the catalog of gates
    When data-class-honoured is read
    Then it is a judgment on data-class layers that does not block, asking about logs and events
