# language: en
# @anchors
#   code: HLDFH
#   ref: HDLYD
#   updated_at: 2026-11-30
#   layer: feature

@HDLYD
Feature: HeaderLayerDeclared — the layer a header declares is one the Estrutura has

  @HDLYD-B01 @unit-level
  Scenario: A layer the Estrutura does not have fails
    Given headers declaring site-feature, site-component, and a body line declaring another layer
    When each is confronted with an Estrutura that has site-feature and api
    Then the first passes, the second fails naming it and the declared layers, and the body line is not read

  @HDLYD-B02 @unit-level
  Scenario: A layer that differs only in case fails naming both
    Given a header declaring Site-Feature
    When it is confronted
    Then it fails naming Site-Feature and site-feature

  @HDLYD-B03 @unit-level
  Scenario: Nothing to confront is skipped
    Given a header with no layer, a TODO layer, and a project with no layers
    When each is confronted
    Then each is skipped
