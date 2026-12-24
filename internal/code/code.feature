# language: en
# @anchors
#   code: CDFTA
#   ref: CDGNC
#   updated_at: 2026-12-24
#   layer: feature

@CDGNC
Feature: CodeGenerator — the short, stable identity code suggested for a unit's name

  @CDGNC-B01 @unit-level
  Scenario: Generic suffixes are dropped unless they are the whole name
    Given the names "LoginScreen", "AlertSheet", "ScrollableLayout", "Button" and "Screen"
    When the generic suffix is stripped
    Then they become "Login", "Alert", "Scrollable", "Button" and "Screen"

  @CDGNC-B02 @unit-level
  Scenario: Words are split at separators, camel case and acronyms
    Given the names "user_profile-edit" and "ABCParser" with a code length of 5
    When their codes are generated
    Then "user_profile-edit" gives "UPESR" and "ABCParser" gives "ABPRB"

  @CDGNC-B03 @unit-level
  Scenario: A long name takes the initials
    Given the five-word name "UserProfileEditFormDraft" and a code length of 5
    When its code is generated
    Then the code is "UPEFD"

  @CDGNC-B04 @unit-level
  Scenario: A two-word name takes letters from each word
    Given the name "TransactionDetail" and a code length of 5
    When its code is generated
    Then the code is "TRDTT", starting with T and holding the D of the second word

  @CDGNC-B05 @unit-level
  Scenario: A single word takes consonants before vowels
    Given the names "Spacer", "Login" and "AlertsScreen" with a code length of 5
    When their codes are generated
    Then they are "SPCRA", "LGNOI" and "LRTSA"

  @CDGNC-B06 @unit-level
  Scenario: Short codes are padded with X and existing codes are completed the same way
    Given the name "Ok", and the existing codes "mtvr" and "ABCDEFG", with a code length of 5
    When the name's code is generated and the existing codes are padded
    Then they are "KOXXX", "MTVRX" and "ABCDE"

  @CDGNC-B07 @unit-level
  Scenario: A module prefix starts the code
    Given the name "Login" with the prefix "au", and with the prefix "abcdefg", and a code length of 5
    When the codes are generated
    Then they are "AULGN" and "ABCDE"

  @CDGNC-B08 @unit-level
  Scenario: A collision varies the last position and keeps the prefix
    Given the code "AULGN" already taken
    When a unique code for "Login" with prefix "AU" is generated
    Then the code is "AULGA"
    And a unique code for a name whose code is free is the generated code itself

  @CDGNC-B09 @unit-level
  Scenario: The module prefix is the initial and the first consonant
    Given the module names "auth", "family" and "i"
    When their module prefixes are derived
    Then they are "AT", "FM" and "IX"

  @CDGNC-B10 @unit-level
  Scenario: The generated length follows the smallest declared length
    Given a project configuration declaring the code lengths 5 and 4
    When it is loaded
    Then the code of "Login" is generated with 4 characters, "LGNO"
    And declaring only lengths below 2, or none, leaves the length unchanged

  @CDGNC-I01 @unit-level
  Scenario: Generation is deterministic and a resolved code is free
    Given the name "Spacer" whose generated code is taken
    When the unique code is generated twice with the same taken codes
    Then both answers are equal, differ from the generated code, and are not taken

  @CDGNC-X01 @unit-level
  Scenario: A saturated namespace returns the generated code
    Given the code of "Spacer" and every single-position variation of it already taken
    When a unique code for "Spacer" is generated
    Then the answer is the generated code, taken as it is

  @CDGNC-B11 @unit-level
  Scenario: An accented name gives a code of letters
    Given the names "Resposta à proposta", "Ação de cobrança" and "Straße"
    When their codes are generated
    Then each is the code of its letters without accents, of letters and digits only

  @CDGNC-B12 @unit-level
  Scenario: A code is generated at a given length without changing the generated one
    Given the generator emitting five letters
    When a code is generated for a name at four and at six slots
    Then each has that length, and the generator still emits five

  @CDGNC-B13 @unit-level
  Scenario: A code is derivable from names when the generator gives it, or a collision's variation of it
    Given a name, the code generated for it, the same with its last letter changed, a prefixed code and a code made by hand
    When each is confronted with the name at the declared lengths
    Then the generated code, its variation and the prefixed one are derivable
    And the one made by hand is not, returning the generated code, and a code of an undeclared length is derivable from nothing

  @CDGNC-B14 @unit-level
  Scenario: A name's ordinal prefix is dropped before compressing
    Given the names "02-identidade", "001_init", "2fa" and "07"
    When their codes are generated
    Then "02-identidade" gives the code of "identidade" and "001_init" the code of "init", "2fa" and "07" are compressed whole
    And the code "02-identidade" gave with its digits is still derivable from it

  @CDGNC-B15 @unit-level
  Scenario: A numbered word enters the code whole
    Given the names "V10 feature", "V12 video", "V10.script" and "Login"
    When their codes are generated
    Then "V10 feature" gives "V10FT", "V12 video" gives "V12VD", "V10.script" gives "V10SC", and "Login" is compressed as before
    And the code "V10 feature" gave with its number cut, "V1FTV", is still derivable from it

  @CDGNC-B16 @unit-level
  Scenario: A code holds only letters and digits
    Given the files "selo/[slug]/page.tsx", "app/(group)/page.tsx", "app/@slot/page.tsx" and "app/[...all]/page.tsx"
    When their codes are filled from the folders and generated for the folders' names
    Then "selo/[slug]/page.tsx" gives "PGAES"
    And no code holds a character outside A–Z and 0–9

  @CDGNC-B17 @unit-level
  Scenario: A unit's stems and a type's letters
    Given the names "useAdminCommand", "useFeed" and the types "admin-hook", "feature" and "test" with the suffix "vr.test.tsx"
    When their stems and letters are listed
    Then "useAdminCommand" begins with "UAC" then "UCM", "useFeed" with "UFD", "admin-hook" gives "HK", "feature" "FT", and "test" with its suffix gives "TS" then "VR"
    And "UCMFT" is in stem form for useAdminCommand's feature, "SIDFT" is not
