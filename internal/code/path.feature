# language: en
# @anchors
#   code: PTFTP
#   ref: CFPCD
#   updated_at: 2026-12-23
#   layer: feature

@CFPCD
Feature: CodeFromPath — the most meaningful unique code for a unit, given its file path

  @CFPCD-B01 @unit-level
  Scenario: Whether a name is generic is the caller's to say
    Given the path "functions/manage-metadata/handler.ts" with the name "handler"
    When its code is generated saying the name is not generic
    Then the code is made from "handler", not from the folder

  @CFPCD-B02 @unit-level
  Scenario: A generic file name takes its code from the parent folder
    Given the path "packages/backend/functions/manage-metadata/handler.ts" and the root file "handler.ts"
    When their codes are generated with nothing taken
    Then the first gets the code of "manage-metadata" and not the code of "handler"
    And the root file gets the code of "handler"

  @CFPCD-B03 @unit-level
  Scenario: The code comes from the unit's name the caller gives
    Given the paths "a/Login.spec.md", "a/Login.feature", "a/Login.test.tsx" and "a/Login.tsx", each with the unit's name Login
    When their codes are generated with nothing taken
    Then all four get the same code

  @CFPCD-B04 @unit-level
  Scenario: A normal file name gets the generated code when free
    Given the path "packages/backend/models/metadata.spec.md" with nothing taken
    When its code is generated
    Then it is the generated code of "metadata"

  @CFPCD-I01 @unit-level
  Scenario: Same-named units get distinct, deterministic codes
    Given the code of "packages/backend/models/metadata.spec.md" already taken
    When the code of "packages/backend/repositories/metadata.spec.md" is generated twice
    Then both answers are equal, differ from the first unit's code, and are not taken

  @CFPCD-B05 @unit-level
  Scenario: A generic file name climbs the folders while the codes are taken
    Given a handler file whose parent folder's code is taken
    When a code is generated for it, and again with the first climbed code taken too
    Then it takes the grandparent's first letter and the parent's letters, then two of the grandparent's

  @CFPCD-B06 @unit-level
  Scenario: The module prefix leads every code of the climb
    Given a layer with a module prefix and a handler file whose parent folder's code is taken
    When a code is generated for it
    Then the code starts with the prefix and the folders fill the rest

  @CFPCD-B07 @unit-level
  Scenario: A name too short for the code takes the letters of its folders
    Given files named V0 and V10 in a folder of their own under videos, an index in src, and a widget
    When their codes are generated, and the filled and padded codes are checked
    Then V0 gives V0VDS, V10 gives V10VD, the index SRCVD, the widget stays as before, and the filled code derives while a taken one varies
