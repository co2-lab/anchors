# language: en
# @anchors
#   code: HLFTH
#   ref: DCTRO
#   updated_at: 2026-12-27
#   layer: feature

@DCTRO
Feature: Doctor — the global health check that hunts the systemic loose ends of a project

  @DCTRO-B01 @unit-level
  Scenario: The report is sorted by check then subject, and counts the map
    Given a toy project with several findings
    When the doctor diagnoses it
    Then each finding is in order of check then subject, and the report counts the map's nodes, edges and declared layers

  @DCTRO-B02 @unit-level
  Scenario: Warnings keeps only the warnings
    Given a report with two warnings and one information
    When its warnings are asked
    Then the two warnings come back, in order

  @DCTRO-B03 @unit-level
  Scenario: A node whose file is gone is a ghost
    Given a spec node Sumido.spec.md with no file on disk
    When the doctor diagnoses the project
    Then there is a no-fantasma finding on Sumido.spec.md

  @DCTRO-B04 @unit-level
  Scenario: An edge to an unknown node is dead
    Given an edge from Login.spec.md to Nowhere.tsx, which is not a node
    When the doctor diagnoses the project
    Then there is an aresta-morta finding on "Login.spec.md → Nowhere.tsx", and none on edges between known nodes

  @DCTRO-B05 @unit-level
  Scenario: A spec that points at nothing has no realization
    Given a spec that is the source of no edge, and one that specifies its code
    When the doctor diagnoses the project
    Then only the first gets a spec-sem-realizacao finding

  @DCTRO-B06 @unit-level
  Scenario: A spec without a code has no identity
    Given a spec node without an identity code
    When the doctor diagnoses the project
    Then there is an identidade-ausente finding on it

  @DCTRO-B07 @unit-level
  Scenario: A code owned by units of different domains is a duplicate identity
    Given code CROSS owned by features/auth/screens/S.tsx and features/dash/screens/H.tsx
    When the doctor diagnoses the project
    Then there is a warning identidade-duplicada on CROSS naming exactly the two owning units

  @DCTRO-B08 @unit-level
  Scenario: Units of the same domain may share a code
    Given code INTR owned by a lib file and a screen of the same feature
    When the doctor diagnoses the project
    Then there is no identidade-duplicada finding on INTR

  @DCTRO-B09 @unit-level
  Scenario: Only specs, features, tests and code own a code
    Given a document in another folder that references a code owned by a single unit
    When the doctor diagnoses the project
    Then the code is not a duplicate identity

  @DCTRO-B10 @unit-level
  Scenario: The files of one unit count as one owner
    Given the spec, feature, test and code of Login at the project root, all with code LOGIN, in a project naming a test {{name}}.test.{{ext}}
    When the duplicate identities are checked
    Then there is no finding
    And with no template naming a test, Login.test is a unit of its own and collides

  @DCTRO-B11 @unit-level
  Scenario: A file that declares a shared code is not an owner
    Given a code file and a test in another domain with the same code, the test declaring the code as shared
    When the duplicate identities are checked
    Then there is no finding, and without the declaration there is one

  @DCTRO-B12 @unit-level
  Scenario: A declared layer with no node of its kind is empty
    Given a declared feature layer and no feature node
    When the doctor diagnoses the project
    Then there is a camada-vazia finding on feature

  @DCTRO-B13 @unit-level
  Scenario: A guide that governs nothing is reported
    Given a guide node that is the source of no governs edge
    When the doctor diagnoses the project
    Then there is a guide-sem-governo finding on it

  @DCTRO-B14 @unit-level
  Scenario: A spec, feature or test kind that no gate confronts is reported
    Given spec, feature, test, code and document nodes, and one gate on feature
    When the gate coverage is checked
    Then there are kind-sem-gate warnings on spec and test only

  @DCTRO-B15 @unit-level
  Scenario: An unknown perspective in skip_on names the gate and the value
    Given a gate with skip_on chnage, one with skip_on all and one without
    When the skip_on values are checked
    Then there is one finding, on the gate with the typo, quoting chnage

  @DCTRO-B16 @unit-level
  Scenario: A gate whose tool is not on the PATH is reported with its install hint
    Given a gate needing a tool that does not exist with the hint brew install foo, and a gate needing sh
    When the tools are checked
    Then there is one warning ferramenta-ausente on the first gate carrying brew install foo

  @DCTRO-B17 @unit-level
  Scenario: A missing git binary is told to install, not to initialize
    Given no git binary
    When the git presence is checked
    Then the finding is on git and does not mention git init

  @DCTRO-B18 @unit-level
  Scenario: A project under no repository is told to initialize one
    Given git installed and a root under no .git
    When the git presence is checked
    Then there is one warning git-ausente saying git init and not mentioning the PATH

  @DCTRO-B19 @unit-level
  Scenario: A .git in the root or an ancestor, as a folder or a file, is a repository
    Given a root with a .git folder, a subfolder of it, and a root with a .git pointer file
    When the git presence is checked for each
    Then there is no finding

  @DCTRO-B20 @unit-level
  Scenario: In GitHub mode a missing repository names the work queue
    Given a GitHub mode configuration and a root under no .git
    When the git presence is checked
    Then the finding says the work queue has nowhere to come from

  @DCTRO-B21 @unit-level
  Scenario: A needs to a plan that does not exist is broken
    Given a plan whose needs names plans/0099-nao-existe.md, which does not exist
    When the plan needs are checked
    Then there is one needs-quebrado finding naming 0099-nao-existe

  @DCTRO-B22 @unit-level
  Scenario: A cycle of needs gives one finding naming only the cycle, the same on every run
    Given plans c ⇄ d, a ⇄ b, and "plans/0.md" (first in path order) needing a, declared in a shuffled order
    When the plan needs are checked fifty times
    Then every run gives the same single needs-ciclo finding, on "plans/b.md", whose path is "plans/a.md → plans/b.md → plans/a.md"

  @DCTRO-B23 @unit-level
  Scenario: A chain in order, or no plan at all, gives nothing
    Given three plans each needing the previous one
    When the plan needs are checked
    Then there is no finding, and a map without plans gives none either

  @DCTRO-B24 @unit-level
  Scenario: Tests without results and code without coverage are warnings
    Given a test and a code node with no signal
    When the signals are checked
    Then there are warnings for the missing execution and coverage, and none once one node has each signal

  @DCTRO-B25 @unit-level
  Scenario: Missing or partial mutation is informational
    Given two code files, none with mutation, then one of two with mutation
    When the signals are checked
    Then there is an informational missing mutation, then an informational partial mutation saying 1 of 2, and nothing when both have it

  @DCTRO-I01 @unit-level
  Scenario: A healthy project has no warnings
    Given a project with its files on disk, a realized spec, a governing guide, gated kinds, a repository and every signal
    When the doctor diagnoses it
    Then the report has no warnings

  @DCTRO-X01 @unit-level
  Scenario: Code without a spec is not reported
    Given a code file with no spec
    When the doctor diagnoses the project
    Then no finding names that file

  @DCTRO-B26 @unit-level
  Scenario: An ingested report that reached no test is told apart from no report
    Given tests with no result and a spec holding scenarios a suite proved
    When the signals are checked
    Then the warning says the ingested report reached no test file and names the `file` attribute
    And with no spec proven the warning is the one to run the ingest

  @DCTRO-B27 @unit-level
  Scenario: A gate declared over a field the project neither declares nor waives is named
    Given mock-stamped presupposing derived.mock_detect, mock-typed presupposing derived.mock_contract waived, and a gate presupposing nothing
    When the configuration is diagnosed
    Then there is one warning, on mock-stamped, naming derived.mock_detect

  @DCTRO-B28 @unit-level
  Scenario: A pre-commit with no commit-msg beside it is reported
    Given a repository whose pre-commit Anchors installed, with no commit-msg
    When the doctor runs, then after a commit-msg of Anchors is installed, and in a folder with no git
    Then the missing commit-msg is reported, then nothing, and nothing outside git

  @DCTRO-B29 @unit-level
  Scenario: A core.hooksPath pointing away from the hooks Anchors installed is reported, naming where it points
    Given a repository with the Anchors pre-commit in .git/hooks, then core.hooksPath set to elsewhere, then Anchors' hooks installed there, then no Anchors hook anywhere
    When the doctor checks the hooks
    Then nothing, then a warning hooks-desviados naming elsewhere and core.hooksPath, then nothing, then nothing

  @DCTRO-B30 @unit-level
  Scenario: A family a dialect declares is noted as having no effect
    Given a dialect with family go, and dialects ts with family ts and py with none
    When the doctor runs
    Then it notes dialect.family and dialects.ts.family, and nothing for py

  @DCTRO-B31 @unit-level
  Scenario: A demand whose plan does not hold is reported
    Given a progress file with a demand on a plan on disk, one on a plan that is gone, and one on the plan on disk again
    When the doctor runs, then in a project with no progress file, and with one edited by hand
    Then the gone plan and the shared one are warned on their demands, then nothing, and nothing

  @DCTRO-B34 @unit-level
  Scenario: A map git tracks with its signals file untracked is a warning with the command
    Given a repository with a map and no signals file, then a signals file, then the map tracked, then both
    When the doctor runs at each step
    Then only the map tracked with its signals file untracked is a warning, naming `git add anchors.signals.jsonl`

  @DCTRO-B35 @unit-level
  Scenario: A source that has not come back is warned on every diagnosis
    Given a flow whose confrontation lists one pair not come back, then none, then no confrontation set
    When the doctor runs
    Then the pair is a warning propagation-pending naming anchors branch propagation, then nothing, and nothing

  @DCTRO-B33 @unit-level
  Scenario: A configuration with no version floor is noted, with the way to declare it
    Given a configuration with no min_version, one declaring 0.2.71, and none
    When the doctor runs
    Then only the first is noted, naming the key to declare

  @DCTRO-B32 @unit-level
  Scenario: A slow gate charged at every commit is noted, with the ways out
    Given a slow gate with no phase, a slow one charged at the pre-commit and in CI, a slow one kept for the push and CI, and an own check
    When the doctor runs, and with no configuration
    Then the first two are noted with the ways out, and nothing else; and nothing with no configuration

  @DCTRO-B36 @unit-level
  Scenario: A signal delta git does not track is a warning, and deltas past the limit ask to be compacted
    Given a tracked map and an untracked delta, then more deltas than the limit, tracked
    When the doctor reads the signals
    Then the untracked delta is a warning with the command, and past the limit compaction is suggested

  @DCTRO-B37 @unit-level
  Scenario: A typos gate that reads the files Anchors writes is a warning with the line to run
    Given a spellcheck gate running bare typos
    When the doctor reads it, then with the seeded line, then with a typos configuration naming the deltas
    Then the first is a warning with the line, the others nothing

  @DCTRO-B38 @unit-level
  Scenario: Notes in the project's own repository suggest a ledger, and a ledger with no keep a keep
    Given a repository with no notes, then with a CI note
    When the doctor reads it with no ledger, a ledger keeping forever and one keeping 90 days
    Then it notes nothing, then suggests a ledger, then a keep, then nothing

  @DCTRO-B39 @unit-level
  Scenario: A comments entry with markers and no strings is warned of
    Given a dialect whose comments declare line and block markers and no strings, a named dialect that declares strings, and one with no markers
    When the doctor reads the configuration
    Then only the first is a comments-without-strings warning, naming the entry and how to declare strings

  @DCTRO-B49 @unit-level
  Scenario: Items older than progress.require that lack what it asks are reported
    Given a project requiring the effort spent on done tasks, with one done task that recorded it and one that did not
    When the doctor runs, then without the requirement
    Then the task without its effort is warned under progress.require.done.spent, and without the requirement nothing is

  @DCTRO-B48 @unit-level
  Scenario: An agents' setup with MCP servers and not Anchors' is noted
    Given an .mcp.json with another server, then with anchors mcp, then the plugin recommended
    When the doctor diagnoses each
    Then only the first is a mcp-not-offered note, naming the entry to add

  @DCTRO-B47 @unit-level
  Scenario: A dialect with tests and no case template is noted
    Given a dialect with a tests pattern and no case template, a named one with both, and one with no tests
    When the doctor reads the configuration
    Then only the first is a case-template-missing note, naming the placeholders

  @DCTRO-B40 @unit-level
  Scenario: A project with Claude Code and no Anchors plugin recommended is informed
    Given a project with no sign of Claude Code, then one with a CLAUDE.md, then its settings with the plugin turned off
    When the doctor diagnoses each
    Then only the project with a CLAUDE.md and no plugin entry is informed, naming install-hooks --plugin

  @DCTRO-B41 @unit-level
  Scenario: A process flow no flow declares is warned
    Given a project with no process block, then one whose before_plan names its flow PROTO and NOPEX
    When the doctor diagnoses each
    Then only NOPEX is warned, as process-flow-unknown

  @DCTRO-B42 @unit-level
  Scenario: A journal session variable the environment lacks is informed
    Given a project whose journal.session_env names a variable, unset and then set
    When the doctor diagnoses each
    Then only the unset one is informed, as journal-session-unset

  @DCTRO-B43 @unit-level
  Scenario: A member double pattern with no imports to resolve it is warned
    Given derived.mock_member_detect declared and a dialect with no import_names
    When the doctor runs
    Then mock-member-unresolvable is warned, and not once the dialect declares both

  @DCTRO-B44 @unit-level
  Scenario: A spec whose ref takes its rules out of their unit is warned
    Given a spec whose ref names its feature and whose rules are numbered from its own code, a spec whose rules are numbered from its ref, and a spec with no ref
    When the doctor reads them
    Then only the first is warned, naming both codes

  @DCTRO-B45 @unit-level
  Scenario: A header key Anchors does not read is warned
    Given headers with an unknown key in two files, a trigger key, a flag, a project's obligation key, and prose after a blank comment line
    When the doctor reads them
    Then the unknown keys are warned once each with their file counts, and the rest is not

  @DCTRO-B46 @unit-level
  Scenario: A progress file of format v1 is warned
    Given a project whose progress file is of format v1
    When the doctor runs
    Then it warns progress-format-v1 with the way out

  @DCTRO-B50 @unit-level
  Scenario: A .gitignore without Anchors' working area is warned
    Given a project with no git, then with git and no .gitignore, then with both lines ignored
    When the doctor reads it
    Then it says nothing, then warns working-area-not-ignored naming .anchors/, then says nothing

  @DCTRO-B51 @unit-level
  Scenario: A formatter over Anchors' files is a warning
    Given a project with a biome.json that excludes nothing
    When doctor runs
    Then it warns formatter-over-anchors for biome

  @DCTRO-B52 @unit-level
  Scenario: A lockfile managed: does not declare is said
    Given a project holding yarn.lock
    When doctor runs with no managed:, and then with yarn.lock declared
    Then it says managed-undeclared the first time and nothing the second

  @DCTRO-B53 @unit-level
  Scenario: The snapshots of discarded work are said, with their room
    Given a folder with no git, then a repository with no snapshot, then one snapshot
    When doctor runs each time
    Then it says snapshots-held only the last time, as information

  @DCTRO-B54 @unit-level
  Scenario: Native tools denied with no files tools are warned
    Given Claude Code settings that deny Edit and Write
    When the doctor runs on a project that offers no files tools, then on one that does, then on settings that deny nothing
    Then the first warns naming Edit and Write, and the others say nothing

  @DCTRO-B55 @unit-level
  Scenario: A screen layer whose dialect reads imports but not their names is told of, when a navigation gate is declared
    Given a layer tagged screen whose dialect reads imports, and a navigation gate
    When the doctor reads the config, then with import_names declared, then with no navigation gate
    Then it tells of the layer, and then of nothing

  @DCTRO-B56 @unit-level
  Scenario: The map's cache turned off is told of
    Given the variable set to off, then unset
    When the doctor looks
    Then it tells the cache is off; unset, nothing

  @DCTRO-B57 @unit-level
  Scenario: Several screen layers measured from the same entry routes are told of
    Given nav-reachable declared, entry routes, and two screen layers
    When the doctor looks, then one layer is declared an entry layer
    Then it names both layers; declared, nothing

  @DCTRO-B58 @unit-level
  Scenario: A mention of nothing is told
    Given a map whose document cites two codes that resolve to nothing
    When the doctor diagnoses it
    Then it warns of the document with both codes

  @DCTRO-B59 @unit-level
  Scenario: The doctor says the judgments are counted but weigh nothing
    Given a project with a judgment gate and a progress file
    When the doctor runs with no weight, with 0.5 and with 0 declared
    Then only the first says judgments-unweighed

  @DCTRO-B60 @unit-level
  Scenario: The doctor warns of a machine queue that does not read
    Given a machine with no queue file, one that reads, and one with an unknown key
    When the doctor runs on each
    Then only the last warns machine-queue-invalid, naming the file

  @DCTRO-B61 @unit-level
  Scenario: The doctor says the findings are counted but weigh nothing
    Given a project with a progress file and an issue to do, and no weight of findings
    When the doctor runs
    Then it says once that the findings weigh nothing, and says nothing once a weight is declared or with no issue

  @DCTRO-B62 @unit-level
  Scenario: The doctor warns of a query.dir that is not a folder
    Given a configuration whose query.dir names a folder that is not there
    When the doctor runs
    Then it warns of the folder, and says nothing once the folder exists or with no query.dir

  @DCTRO-B63 @unit-level
  Scenario: Process flows at the old place are warned
    Given a project with flows/work.flow.md and flows/login.yaml
    When the doctor checks the process flows
    Then it warns of one file at the old place, naming process/work.process.md and anchors migrate

  @DCTRO-B64 @unit-level
  Scenario: A doctrine with screens and no product flow is offered the draft
    Given a project with a doctrine and a screen with an Out table, then the same with a flow, then with rule_types lacking L
    When the doctor checks the product flows
    Then the first is offered anchors flow plan with the entry, the second says nothing, the third warns of the letter
