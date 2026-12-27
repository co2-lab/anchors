# language: en
# @anchors
#   code: NCFNV
#   ref: NCGNV
#   layer: feature

@NCGNV
Feature: NavigationChain — every navigation flagged with the screen it leads to, and the screens' tables confronted with it

  @NCGNV-B01 @unit-level
  Scenario: nav-annotated names each navigation call with no flag, and each flag naming another screen than its route
    Given an app whose home navigates unflagged, whose detail flags its call right and waives a back navigation, and whose edit flags its call with another screen
    When nav-annotated runs on each
    Then the home's call and the edit's wrong flag are named, and the detail passes

  @NCGNV-B02 @unit-level
  Scenario: nav-matches-spec names each Out row no flag answers, and each flag the Out table does not declare
    Given the same app, whose edit's Out leads to the detail while its code is flagged to the home
    When nav-matches-spec runs on the detail and the edit
    Then the detail passes, and the edit names both the unanswered row and the undeclared flag

  @NCGNV-B03 @unit-level
  Scenario: nav-symmetric names each Out with no matching In, and each In with no matching Out
    Given the same app, whose detail's In forgets the edit that leads to it
    When nav-symmetric runs on the edit and the home
    Then the edit names the detail, and the home passes

  @NCGNV-B04 @unit-level
  Scenario: nav-reachable fails a screen no entry route reaches, and is pending with no entry declared
    Given the same app with Home as its entry, and a lonely screen nothing leads to
    When nav-reachable runs on the edit and the lonely screen, then with no entry declared
    Then the edit passes, the lonely screen fails, and with no entry it is pending

  @NCGNV-B05 @unit-level
  Scenario: The fixer flags a navigation call whose route names one screen, and leaves a back navigation to the author
    Given the same app
    When check --fix runs the navigation fixer
    Then the home's call is flagged with the detail's code, and the detail's waived back navigation stays as it is

  @NCGNV-B06 @unit-level
  Scenario: On a line ending in a JSX tag the fixer writes the flag where it renders nothing
    Given two JSX lines whose onPress navigates, one with nested parentheses in its arguments
    When check --fix runs the navigation fixer
    Then each flag is a block comment right after its call, nothing follows the tags, and nav-annotated reads them

  @NCGNV-B07 @unit-level
  Scenario: A component's navigation counts for every screen that renders it
    Given Home rendering a section that renders a card navigating to Lonely, and GoalDetail's code importing Home's file
    When nav-reachable and nav-matches-spec run
    Then Lonely is reached through Home, Home's Out table is asked for it, and GoalDetail is not charged with Home's flags

  @NCGNV-B08 @unit-level
  Scenario: A dormant navigation is no edge
    Given a card Home renders, whose navigation to Lonely is marked dormant with a reason
    When nav-matches-spec and nav-annotated run
    Then Home's Out table is not asked for Lonely, and the call counts as annotated

  @NCGNV-B09 @unit-level
  Scenario: A name two apps share names the screen nearest the file that cites it
    Given two apps of one repository, each with a Home leading to its own Profile, the same name and route in both
    When the navigation gates confront each app's Home, its code and its Profile
    Then each Out row, flag and In resolves to the screen of its own app, a screen's code names it from anywhere, and each Profile is reached from its app's Home

  @NCGNV-B10 @unit-level
  Scenario: In a file reached by an import that names its symbols, only the navigation inside those symbols' declarations counts
    Given a screen that imports a hook of the menu file, whose menu navigates and whose side nav uses a badge that navigates, and a card that navigates
    When the screen's navigation is read, then again with the menu file imported by a default it does not declare
    Then it leads where its own code and the card do, not where the menu or the badge do; and then the menu file counts whole

  @NCGNV-B11 @unit-level
  Scenario: A screen of an entry layer is entered by its address, and what it leads to is reached from it
    Given the app whose entry route is Home, and a page Lonely of the layer site-page that nothing navigates to
    When the site-page layer is declared an entry layer, then the entry routes are dropped
    Then Lonely passes; GoalEdit still passes from Home; with only the entry layer, Lonely still passes and GoalEdit is reached by nothing

  @NCGNV-B12 @unit-level
  Scenario: A flag that names its rule counts for that rule's screen
    Given a route file no screen specifies, with a flag from Lonely to Home naming LNLYS-B01, and one naming no rule
    When the app's navigation is read
    Then Lonely leads to Home, and the flag without its rule adds nothing
