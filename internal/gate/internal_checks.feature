# language: en
# @anchors
#   code: ICFNT
#   ref: INCHN
#   updated_at: 2026-12-27
#   layer: feature

@INCHN
Feature: InternalChecks — the registry that routes a declared check name to a function

  @INCHN-B01 @unit-level
  Scenario: A declared name routes to the function registered under it
    Given a gate declaring a check name that the registry knows
    When the routing resolves the name
    Then the registered function answers, and its verdict is the gate's

  @INCHN-B02 @unit-level
  Scenario: A name that does not resolve answers undetermined
    Given a gate declaring a check name no registry holds
    When the routing resolves the name
    Then it answers Pending and never Pass, because a checker that never ran has
      measured nothing

  @INCHN-B03 @unit-level
  Scenario: The routing tries the relational registry before the simpler ones
    Given a name registered among the relational checkers
    When the routing resolves it
    Then the relational function answers, so a checker that grows a dependency changes
      registry without changing name

  @INCHN-B04 @unit-level
  Scenario: The per-node path reads the target file, and a failed read is a failure
    Given a node whose file does not exist on disk
    When a per-node checker is routed to it
    Then it returns Fail, because a checker of content with no content has nothing
      to answer

  @INCHN-B05 @unit-level
  Scenario: The aggregate path reads no file at all
    Given a gate of aggregate scope whose checker is relational
    When the routing resolves it
    Then the checker receives an empty node, because trying to read a file whose scope
      is the SET would fail over a file that never existed

  @INCHN-B06 @unit-level
  Scenario: An unresolved name in the aggregate path is undetermined too
    Given a gate of aggregate scope declaring a check name no registry holds
    When the routing resolves it
    Then it answers Pending, and the report names the check that failed to route

  @INCHN-B07 @unit-level
  Scenario: An aggregate checker that needs the declaring gate receives it
    Given a parameterised gate whose checker reads its own configuration
    When the routing resolves it
    Then the checker receives that gate, because otherwise every instance would see
      the same configuration or none

  @INCHN-B08 @unit-level
  Scenario: Setting the rule letters reconfigures every dependent pattern together
    Given a project declaring a rule-type letter outside the canonical vocabulary
    When the grammar is reconfigured
    Then both the scenario-code ruler and the feature ruler recognise that letter,
      because a pattern left behind reports green over what it never looked at

  @INCHN-B09 @unit-level
  Scenario: A file that is empty or only whitespace fails the emptiness ruler
    Given a file holding nothing but blanks, and another holding text
    When each is confronted
    Then the blank one fails and the other passes

  @INCHN-B10 @unit-level
  Scenario: The identity ruler charges the presence of a scenario code
    Given a file carrying a scenario code and another carrying none
    When each is confronted
    Then the first passes and the second fails, because a piece with no code is an
      invisible orphan

  @INCHN-B11 @unit-level
  Scenario: A governed file with no identity block fails the header ruler
    Given a source file carrying no identity block at all
    When the header ruler confronts it
    Then it returns Fail

  @INCHN-B12 @unit-level
  Scenario: A governed file passes with ownership or with reference, never with layer alone
    Given three governed files: one declaring ownership, one declaring reference, and
      one declaring only its layer
    When the header ruler confronts each
    Then the first two pass and the third fails, because a governed layer demands
      ownership or reference

  @INCHN-B13 @unit-level
  Scenario: A file of a recognised layer passes with the layer alone
    Given a file whose declared layer is a recognised one, carrying no code and no reference
    When the header ruler confronts it
    Then it returns Pass, because it has neither an owning spec nor a sibling to reference

  @INCHN-B14 @unit-level
  Scenario: A binary file steps aside from the header ruler
    Given a node whose content carries the bytes of an image
    When the header ruler confronts it
    Then it returns Skip, because there is no comment syntax in an image and charging
      one would bar every visual baseline commit

  @INCHN-B15 @unit-level
  Scenario: An executable test script steps aside by a different path
    Given a runner's flow in a layer the project declares headless, the same flow in a layer that is not, and a Go test
    When header-valid confronts each
    Then the headless layer's flow steps aside, and the other flow and the Go test are charged for their missing header

  @INCHN-B16 @unit-level
  Scenario: A guide without compliance points fails
    Given a guide with no compliance-points section, and another with the section and
      no item inside it
    When each is confronted
    Then both fail, because the AI judgment gate would otherwise fall back on vague
      heuristics

  @INCHN-I01 @unit-level
  Scenario: An unresolved name never approves, on either path
    Given a check name that no registry holds
    When it is routed through the per-node path and through the aggregate one
    Then neither returns Pass, because approving would stamp green over a verification
      that never ran

  @INCHN-I02 @unit-level
  Scenario: Every registered name is reachable through exactly one routing path
    Given every name the registries hold
    When each is routed
    Then each resolves, because a name reachable from nowhere is a gate accepted in
      silence that measures nothing

  @INCHN-I03 @unit-level
  Scenario: The compliance ruler is recognised in every language of the catalogue
    Given a guide whose compliance-points heading is written in a language other than
      the engine's own
    When the guide is confronted
    Then the section is recognised, because a project seeded in another language would
      otherwise be born failing a guide its own tooling had just written

  @INCHN-X01 @unit-level
  Scenario: The registry does not decide which checks a project runs
    Given a registry holding many checkers and a project declaring one gate
    When the project is confronted
    Then only the declared check is routed, because charging the rest would bill a
      project for a ruler it never adopted

  @INCHN-X02 @unit-level
  Scenario: The registry does not invoke external tooling
    Given a check routed with no executable of any kind available to it
    When it answers
    Then it answers from the text alone, because a registry lookup must not depend on
      what is installed on the machine

  @INCHN-X03 @unit-level
  Scenario: The registry does not judge whether the text is good
    Given a file whose header is present and whose content a reviewer would call wrong
    When the header ruler confronts it
    Then it returns Pass, because the ruler here is presence and shape — judging the
      content belongs to another gate

  @INCHN-E01 @unit-level
  Scenario: A test missing from disk does not hide the codes the other tests name
    Given a map listing a test that is gone from disk and a test that names a scenario code
    When scenario-coverage checks which codes are written
    Then the code the present test names is reported as written, not as missing a test

  @INCHN-B17 @unit-level
  Scenario: With a tests source a scenario is written only when a title cites it
    Given a spec whose code appears in its test's fixture but in no title
    When scenario-coverage runs with the project's tests declared, and without
    Then with the declaration the scenario has no test, and without it the scenario is written
    And a file the source lists no test in, such as a YAML flow under a Jest pattern, is read as without a source

  @INCHN-E02 @unit-level
  Scenario: A failing tests source fails scenario-coverage naming the error
    Given a project whose tests script exits with an error
    When scenario-coverage runs
    Then it fails naming the script's error

  @INCHN-B18 @unit-level
  Scenario: A support file is neither run nor counted as naming a scenario
    Given a support file with no execution, and a support file that is the only one citing a spec's code
    When tests-pass judges the first and scenario-coverage reads the second
    Then tests-pass skips saying it is support, and the scenario has no test

  @INCHN-B19 @unit-level
  Scenario: A feature scenario is recognised in any Gherkin language
    Given features whose scenarios open with Portuguese, English, Spanish and French keywords,
      outlines, the Example synonym and unaccented spellings
    And a feature holding only an examples table, and one holding only its title
    When the emptiness ruler confronts each
    Then every feature with a scenario passes and the other two fail

  @INCHN-B20 @unit-level
  Scenario: Scenario coverage charges what the spec defines, not what it cites
    Given a spec defining two proven requirements whose prose cites other units' codes
    And a spec defining two requirements of which only one was proven
    When scenario-coverage confronts each
    Then the first passes naming none of the cited codes
    And the second fails naming the unproven requirement

  @INCHN-B21 @unit-level
  Scenario: Scenario coverage tells a missing test apart from a test never run
    Given a spec with two requirements and no ingested execution
    When scenario-coverage runs with no test naming them, and with a test naming only the first
    Then the first run fails naming both requirements
    And the second fails asking to ingest the run of the named one while still naming the other
    And once an ingested execution proves both, it passes

  @INCHN-B22 @unit-level
  Scenario: Scenario coverage honours a layer that dispenses tested-by
    Given a spec of a layer dispensing tested-by and a spec of a layer that does not, neither tested
    When scenario-coverage confronts each
    Then the first is skipped saying tested-by is dispensed, and the second fails

  @INCHN-B23 @unit-level
  Scenario: Mutation score passes at the threshold and fails below it naming the survivors
    Given fresh mutation signals scoring above the threshold, exactly at it, below it, with every mutant ignored, and with none covered
    When mutation-score confronts each
    Then the one below fails naming how many mutants survived and the threshold
    And the ones at or above pass
    And the all-ignored and the none-covered do not apply, each saying why

  @INCHN-B24 @unit-level
  Scenario: A missing or stale mutation signal is pending, unless it met the floor
    Given a file with no mutation signal, and files whose score was measured at an older revision above the floor, below it, and under load
    When mutation-score confronts each
    Then the one above the floor does not block and says how to remeasure, and the others are pending

  @INCHN-B25 @unit-level
  Scenario: A score between acceptable and desirable is divergence, not failed
    Given an acceptable threshold of 70 and a desirable one of 90
    When mutation-score confronts scores of 75 and 92
    Then 75 is divergence, naming both ranges and the 15 points left, and 92 passes clean
    And with no desirable threshold, or one below the acceptable, 75 passes

  @INCHN-B26 @unit-level
  Scenario: The mutation thresholds come from the report
    Given a score of 65
    When the report declares an acceptable threshold of 60, and when it declares none
    Then it passes against 60 and fails against the default of 70

  @INCHN-B27 @unit-level
  Scenario: The verdict follows the isolated scope and the report reads the delta
    Given a file scoring 8% isolated and 77% full, and one scoring 30% isolated and 100% full
    When mutation-score confronts each
    Then both fail, and the first report names both scores, their delta and the dependents
    And a low delta at a low score is reported as a missing assertion, never as coupling at the same time
    And an isolated score above the threshold passes, as does a total score with no scopes

  @INCHN-B28 @unit-level
  Scenario: A scope measured at an older revision decides nothing
    Given an isolated score of 30% measured at the previous revision and a full one of 95% at the current
    When mutation-score confronts the file
    Then it does not fail and the old score is not in the report
    And the same isolated score measured at the current revision, or with no revision stamp, fails

  @INCHN-B29 @unit-level
  Scenario: Without a repository updated-at skips instead of blaming the file
    Given a file with an identity date in a directory outside any git repository
    When updated-at-atual confronts it
    Then it skips naming the missing repository, not saying the file is uncommitted
    And in a fresh repository the same file dated today passes and dated 2020 fails

  @INCHN-B30 @unit-level
  Scenario: A section title in another language fails unless the gate waives it
    Given a Portuguese project and a spec whose section titles are in English
    When spec-sections confronts it
    Then it fails naming the expected Portuguese title
    And it passes with enforce_section_language false, with no configuration, or when the titles are in Portuguese
    And a section title outside the catalogue is not charged

  @INCHN-B31 @unit-level
  Scenario: The skeletons anchors new emits are born conforming
    Given the spec, feature and test that anchors new emits for a unit
    When the header ruler confronts each and spec-sections confronts the spec
    Then every one of them passes

  @INCHN-B32 @unit-level
  Scenario: A mutation score measured under load is not trusted
    Given a file whose score passes with most of its killed mutants timed out, and one below the floor with few timeouts
    When mutation-score judges them, with the default ceiling and with a declared one
    Then the first is pending as measured under load and says to measure first with no time limit, and the second fails saying how many timed out

  @INCHN-B33 @unit-level
  Scenario: A header below the top fails the header ruler
    Given a file whose header follows a directive, and the same file declaring why with @fixed-header
    When each is confronted with the header ruler
    Then the first fails saying the block is not the header, and the second passes

  @INCHN-B34 @unit-level
  Scenario: Each variant of a rule must be proven
    Given a spec whose feature declares two variants of a rule, a test naming the rule, and a proof of the first variant only
    When scenario coverage confronts the spec, then with both variants proven, then with a proof of the rule alone
    Then the first fails naming the second variant, the second passes, and the third fails

  @INCHN-B35 @unit-level
  Scenario: The header's layer is read as the project declares it
    Given test files whose header names only a layer, one the project declares declarative under its own name and one it declares with another regime
    When header-valid confronts each
    Then the first passes on its layer, and the second asks for a code or a ref

  @INCHN-B36 @unit-level
  Scenario: A file with nothing to cover is not pending
    Given a file listed by the coverage report with no line, a file a whole run of its suite left out, and a file never measured
    When line coverage confronts each
    Then the first is skipped, the second is a divergence, and the third is pending

  @INCHN-B37 @unit-level
  Scenario: A file the mutation tool measured with no mutant has nothing to mutate
    Given a file listed by the mutation report at its revision with no mutant, one listed so at an older revision, and one never listed
    When mutation-score confronts each
    Then the first is skipped, and the others are pending

  @INCHN-B38 @unit-level
  Scenario: Line coverage is held to the gate's floor, or a glob's floor with its reason
    Given a code file with 60% line coverage
    When line-coverage confronts it with no floor declared, then with min_coverage 50
    Then it fails against 70%, then passes
    And with coverage_floors "cmd/**" at 80 because "the entry point is proven by the boot test", a file under cmd/ at 60% fails naming the glob and the reason

  @INCHN-B39 @unit-level
  Scenario: A header in a double-dash comment has its identity
    Given an SQL migration whose header is written with "--" comments, carrying ref and layer
    When header-valid confronts it
    Then it passes, as the same header written with "//" does

  @INCHN-B41 @unit-level
  Scenario: A header without a code of its own fails, and a code another file owns fails naming it
    Given a code file whose header only refs its unit, and one whose code another file of the map carries
    When header-valid runs
    Then the first fails asking for its own code, the second fails naming the other file, and a code no other file carries passes

  @INCHN-B45 @unit-level
  Scenario: A code or ref that is no identity code fails naming the value and the shape of a code
    Given headers whose code or ref is "foo-1", "ABCDEFG", a lower-case ref and a list holding "PAY1"
    When header-valid confronts them
    Then each fails naming the field and its value, the shape of a code and the declared lengths
    And well-formed codes pass, a ref list and a block closer included

  @INCHN-B40 @unit-level
  Scenario: The header is the block at the top, and a file of no unit is identified by its layer
    Given a Go file with no header whose code holds a header in a string
    When header-valid confronts it
    Then it fails as having no header
    And a guide, a document and a test support file with only `layer:` in their header pass

  @INCHN-B42 @unit-level
  Scenario: Scenario coverage reads the scenarios of a changed rule as stale, and the rest as proven
    Given a spec with two rules, both proven, the second's scenario stale
    When scenario coverage confronts it, and then with the first unproven
    Then it is pending naming the second alone, and then fails naming both

  @INCHN-B50 @unit-level
  Scenario: Scenario coverage names the suite behind a stale scenario
    Given a spec with two rules, the first proven by a unit suite at the current revision, the second only by a visual suite at an earlier one
    When scenario coverage confronts it
    Then it is pending, naming the second rule and the visual suite, and not the first

  @INCHN-B43 @unit-level
  Scenario: A first measure skips, an earlier 0% is a baseline
    Given a file never measured, a file measured once, and a file measured at 0% and then at 40%
    When coverage-delta confronts them
    Then the first is pending, the second skips and the third passes

  @INCHN-B44 @unit-level
  Scenario: Static survivors are out of the score and named in the detail
    Given a file with 6 killed mutants and 3 static survivors, and another whose only survivors are 2 static ones
    When mutation-score confronts them
    Then the first passes naming the 3 static ones, and the second does not apply, naming the 2

  @INCHN-B46 @unit-level
  Scenario: The mutation verdict does not depend on the order of the runs
    Given a file with a current isolated scope below the floor and totals from a later run with no scope above it
    When mutation-score confronts it, and again with only a full scope current
    Then it fails by the isolated score, and then reads the full scope's

  @INCHN-B47 @unit-level
  Scenario: A check of the file's own text charges only what the change wrote
    Given a committed spec missing a section, in the impact radius of a change, and the same spec edited
    When spec-sections confronts it unedited, edited with a word, edited missing another section, and with no base
    Then it is skipped as not edited, skipped as inherited, failed, and failed

  @INCHN-B48 @unit-level
  Scenario: Only a check of the file's own text is listed as one
    Given the checks listed as reading only the file's own text
    When each one's function is read
    Then each ignores the root and the map and reads no signal

  @INCHN-B49 @unit-level
  Scenario: A failure ingested in another layer names the layer
    Given a test failing in the backend layer and green in the unit layer, and a test failing in its only layer
    When tests-pass judges each
    Then the first names the backend layer, the unit layer's count and --layer backend, and the second keeps the plain count

  @INCHN-B51 @unit-level
  Scenario: A file whose only change from HEAD is its updated_at is sent back to HEAD's date
    Given a file committed dated the 25th whose header alone now says the 26th
    When `updated-at-atual` judges it
    Then it fails naming the 25th and `git checkout HEAD --`, passes with today's date, and an edit of its body still asks for today
