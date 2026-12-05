# language: en
# @anchors
#   code: TBFTS
#   ref: TSBYT
#   updated_at: 2026-12-05
#   layer: feature

@TSBYT
Feature: TestBypass — how the code skips an effect while a test runs, and the suites that run it

  @TSBYT-B01 @unit-level
  Scenario: The project declares its bypasses and the layers that run the skipped path
    Given a configuration declaring a bypass pattern and a layer
    When the configuration is loaded
    Then the pattern is compiled and the layer kept

  @TSBYT-E01 @unit-level
  Scenario: A bypass declaration that cannot hold refuses the configuration
    Given declarations with no pattern, an invalid pattern, and no layer
    When each configuration is loaded
    Then each is refused naming the field
