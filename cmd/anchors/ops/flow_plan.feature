# language: en
# @anchors
#   code: FPFFL
#   ref: FLPLF
#   layer: feature

@FLPLF
Feature: FlowPlan — `anchors flow plan`: a product flow drafted from the app's navigation

  @FLPLF-B01 @unit-level
  Scenario: The plan prints the section to write, numbered after the last leg
    Given a doctrine of code CHKOT whose last leg is CHKOT-L04, and a plan of a move with its action and rule and an end
    When its text is written
    Then the section names the flow and its entry, numbers the legs CHKOT-L05 and CHKOT-L06, and lists the rules a step realizes

  @FLPLF-B02 @unit-level
  Scenario: A flow with nothing to add says so
    Given a plan with no leg
    When its text is written
    Then it says every navigation is already a leg

  @FLPLF-B03 @unit-level
  Scenario: The entry defaults to the first entry route
    Given a project whose navigation.entry starts at Cart, and a map with the Cart screen
    When the command runs with no --entry
    Then the flow starts at Cart

  @FLPLF-E01 @unit-level
  Scenario: No entry, or an unreadable doctrine, fails
    Given a project with no navigation.entry
    When the command runs with no --entry, and then on a doctrine that does not exist
    Then both fail

  @FLPLF-B04 @unit-level
  Scenario: The tree command draws a doctrine's flows
    Given a project with the checkout doctrine and its one leg
    When the tree command runs on it
    Then it prints the flow and its end
