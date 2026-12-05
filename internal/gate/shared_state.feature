# language: en
# @anchors
#   code: SSFSH
#   ref: SHSTS
#   layer: feature

@SHSTS
Feature: SharedState — data written together, and a copy of what may be gone

  @SHSTS-B01 @unit-level
  Scenario: Data written by two units with no product rule fails
    Given a seats file and a billing file both writing OrgSeat, and no doctrine rule naming it
    When shared-write-decided confronts the seats file
    Then it fails naming OrgSeat and the billing unit

  @SHSTS-B02 @unit-level
  Scenario: A ruled data the unit does not realize fails
    Given a doctrine rule naming OrgSeat with @data, realized by the billing spec and not by the seats spec
    When shared-write-decided confronts the seats file, then the billing file
    Then the first fails naming the rule, and the second passes

  @SHSTS-B03 @unit-level
  Scenario: What only one unit writes passes, and what is out of scope has no verdict
    Given a file writing a data no other unit writes, a file writing nothing, a spec node, and no map
    When shared-write-decided confronts each
    Then the first passes, the next two leave without a verdict, and the last is pending

  @SHSTS-B04 @unit-level
  Scenario: A copy with no rule for the item already gone fails
    Given a spec whose code caches Invoice, and no rule naming Invoice with a gone variant
    When cache-gone-decided confronts the spec
    Then it fails naming Invoice

  @SHSTS-B05 @unit-level
  Scenario: A copy decided passes, and what is out of scope has no verdict
    Given the spec with a rule naming Invoice with "@variants: present, gone", a spec whose code caches nothing, a code node, and no map
    When cache-gone-decided confronts each
    Then the first passes, the next two leave without a verdict, and the last is pending

  @SHSTS-B06 @unit-level
  Scenario: The catalog holds both gates, informative
    Given the catalog
    When it is read
    Then shared-write-decided confronts code and cache-gone-decided specs, informative
