# language: en
# @anchors
#   code: VBFVA
#   ref: VRBSN
#   updated_at: 2026-12-10
#   layer: feature

@VRBSN
Feature: VRBaseline — the name of a visual baseline beside its unit

  @VRBSN-B01 @unit-level
  Scenario: With no name declared, the baseline keeps the dotted form
    Given a configuration with no baseline name
    When the name of a state's baseline is asked
    Then it is the unit, a dot, the code, "-VR-" and the state, beside the unit

  @VRBSN-B02 @unit-level
  Scenario: A declared name is the one the baselines take
    Given a configuration naming baselines "{unit}-{code}-VR-{state}"
    When the name of a state's baseline and the prefix of all states are asked
    Then they follow the declared form, beside the unit

  @VRBSN-E01 @unit-level
  Scenario: A baseline name the gates cannot read refuses the configuration
    Given names missing a placeholder, not ending with the state, and holding a folder
    When each configuration is loaded
    Then each is refused naming the key
