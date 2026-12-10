# language: en
# @anchors
#   code: LMFTL
#   ref: LMTSI
#   updated_at: 2026-12-10
#   layer: feature

@LMTSI
Feature: Limit — a threshold that depends on the machine it runs on

  @LMTSI-B01 @unit-level
  Scenario: A limit reads as one value or as tiers, and writes back as written
    Given a limit written as one value and one written as tiers
    When each is read and written back
    Then it comes back as it was written

  @LMTSI-B02 @unit-level
  Scenario: The first tier that holds for the machine is the one
    Given tiers for up to 2 CPUs, more than 6, and a default
    When the limit is read on machines of 2, 4 and 8 CPUs
    Then they get 1, the default and 4, each saying its tier

  @LMTSI-B03 @unit-level
  Scenario: A value reads as a count or as bytes, plainly or as a share
    Given the values 2, 50%, 4GB and 25%
    When they are read on a machine of 8 CPUs and 16 GB
    Then they are 2, 4 CPUs, 4 GB and 4 GB

  @LMTSI-E01 @unit-level
  Scenario: A limit that does not read refuses the configuration
    Given a tier with no value, a share that is no number, an empty when and a condition with no number
    When each is loaded
    Then each is refused naming the field
