# language: en
# @anchors
#   code: CNFTC
#   ref: CNFGO
#   updated_at: 2026-12-26
#   layer: feature

@CNFGO
Feature: Config — loads the project's anchors.yaml, refuses what it cannot honour, and answers every setting with its default

  @CNFGO-B01 @unit-level
  Scenario: An unknown key in the file is a load error naming the key
    Given an anchors.yaml with the top-level key "governz", and another whose governs item uses "guide" and "tags"
    When each file is loaded
    Then each load fails, and the error names the unknown key

  @CNFGO-B02 @unit-level
  Scenario: An unknown key gets the misspelling and old-binary hypotheses
    Given an anchors.yaml in format 1 with the unknown key "chaveQueNaoExiste"
    When the file is loaded
    Then the error names the key, says the binary may be OLD, gives the go install command, and points at min_version

  @CNFGO-B03 @unit-level
  Scenario: A renamed key in an older-format file advises the migration
    Given a migration registry that knows "trinca_opcional" as renamed
    And an anchors.yaml in format 1, or with no version field, that declares "trinca_opcional"
    When the file is loaded
    Then the error advises "anchors migrate" and does not advise go install

  @CNFGO-B04 @unit-level
  Scenario: The migration advice needs both an older format and a renamed key
    Given an older-format file with a misspelled key, a current-format file with a renamed key, and a file loaded with no migration registry
    When each file is loaded
    Then none of the errors advises "anchors migrate", and the misspelled key gets the misspelling hypothesis

  @CNFGO-B05 @unit-level
  Scenario: An error that is not an unknown key gets no version hint
    Given an anchors.yaml with a YAML syntax error
    When the file is loaded
    Then the load fails, and the error carries neither the old-binary hint nor the migration advice

  @CNFGO-B06 @unit-level
  Scenario: Two gates sharing an ID fail the load
    Given an anchors.yaml with gate "a" and a gate "b" that declares id "a"
    When the file is loaded
    Then the load fails naming both gates, while gates with distinct IDs load

  @CNFGO-B07 @unit-level
  Scenario: An unknown scope, full scope, cost, phase or perspective value fails the load
    Given gates declaring scope "repo", cost "lento", phase "precommit", scope_full "projct" or "node", and skip_on "chnage"
    When each file is loaded
    Then each load fails naming the gate and the wrong value, and the valid values of the five lists load

  @CNFGO-B08 @unit-level
  Scenario: Local and manual modes refuse the GitHub fields
    Given an anchors.yaml with no workflow block, one in manual mode, and one in local or manual mode that declares a repo
    When each file is loaded
    Then the first two load as non-GitHub workflows, and the ones with a repo fail

  @CNFGO-B09 @unit-level
  Scenario: GitHub mode requires an owner/name repository and a label
    Given GitHub-mode workflows without a repo, with repo "exemplo", without labels, and one complete
    When each file is loaded
    Then the three incomplete ones fail naming what is missing, and the complete one loads in GitHub mode

  @CNFGO-B10 @unit-level
  Scenario: An unknown workflow mode fails with no fallback
    Given a workflow with mode "guithub"
    When the file is loaded
    Then the load fails and says there is no fallback between modes

  @CNFGO-B45 @unit-level
  Scenario: The tests source is one source with a pattern that compiles
    Given a dialect whose tests declare both a pattern and a script, and ones whose tests pattern, assertion or definition does not compile
    When each configuration is loaded
    Then the first fails naming the conflict and the others name the field that does not compile

  @CNFGO-B44 @unit-level
  Scenario: A test level's code filter accepts by allow and refuses by exclude
    Given a level with no filter, a level that allows only VR codes, and a level that allows its unit prefix but excludes VR codes
    When each is asked about a rule code and a VR code
    Then the first accepts both, the second only the VR code, the third only the rule code
    And a filter pattern that does not compile fails the load naming the gate, the level, the list and the index

  @CNFGO-B11 @unit-level
  Scenario: A declared pattern that does not compile fails the load naming the field
    Given dialect and derived patterns that do not compile, and a valid guard pattern with the parameter placeholder
    When each file is loaded
    Then each broken one fails naming its field, and the valid one loads

  @CNFGO-B12 @unit-level
  Scenario: An unsupported language fails the load
    Given an anchors.yaml declaring lang "xx", and another declaring lang "es"
    When each file is loaded
    Then the first fails listing the supported languages, and after the second the current language is "es"

  @CNFGO-B13 @unit-level
  Scenario: Code lengths outside two to eight fail, and valid ones reach the engine
    Given anchors.yaml files declaring code lengths [1], [9] and [4, 5], and a registered generator hook
    When each file is loaded
    Then the first two fail naming the length, and after the third the engine and the hook both hold [4, 5]

  @CNFGO-B42 @unit-level
  Scenario: A file with no code lengths restores the default, whatever an earlier load set
    Given an anchors.yaml declaring code lengths [4] already loaded, and a registered generator hook
    When an anchors.yaml that declares no code lengths is loaded
    Then the engine and the hook both hold [5]

  @CNFGO-B43 @unit-level
  Scenario: Every load refusal and the header Save writes are in the project's language
    Given a pt-BR file loaded first, and files with a bad cost, an incomplete GitHub workflow, an unknown mode, GitHub fields in local mode, a length of 9 and a repeated gate ID
    When each is loaded declaring lang "en", and again declaring lang "pt-BR", and configurations with no lang, "en" and "pt-BR" are saved
    Then every refusal under "en" has no Portuguese and every one under "pt-BR" is Portuguese, and each saved file starts with the header of its own language

  @CNFGO-B14 @unit-level
  Scenario: A canonical gate inherits every field the project omitted
    Given a catalog that declares "gate-canonico" with check, measures, ask, scope, cost, category, targets, phases and blocking
    And an anchors.yaml that declares that gate by name only
    When the file is loaded
    Then the loaded gate carries every one of those fields from the catalog

  @CNFGO-B15 @unit-level
  Scenario: A field the project declared wins over the canonical one
    Given a canonical gate with measures "canônico" and blocking true
    And a project gate declaring measures "do projeto", or blocking false
    When the file is loaded
    Then the gate keeps the project's measures and does not block, while the omitted ask is inherited

  @CNFGO-B16 @unit-level
  Scenario: Declaring run or check inherits neither of the pair
    Given a canonical gate with a check and a project gate with only a run, and the reverse
    When each file is loaded
    Then each gate keeps only the dispatch the project declared

  @CNFGO-B17 @unit-level
  Scenario: A gate the catalog does not know loads untouched
    Given a catalog that knows no gate, and a project gate "meu-gate" with a run
    When the file is loaded
    Then the gate has no inherited check nor ask

  @CNFGO-B18 @unit-level
  Scenario: A gate with no declared severity does not block
    Given a gate declaring no blocking value
    When its severity is read
    Then it does not block

  @CNFGO-B19 @unit-level
  Scenario: The scope defaults to one run per target, and the full scan uses scope_full only when it is batch or project
    Given gates with no scope, an unknown scope, scope batch, and scope_full project or node
    When the scope is read for an incremental and for a full scan
    Then an undeclared or unknown scope is node, and the full scan answers scope_full only for batch or project

  @CNFGO-B20 @unit-level
  Scenario: A gate with no phases runs in every phase
    Given a gate with no phases, a gate declaring only "manual", and a gate declaring "manual" and "ci"
    When each is asked about the pre-commit, manual and unnamed phases
    Then the first runs in all of them, and the second only in manual
    And the third runs in manual and in the unnamed phase

  @CNFGO-B21 @unit-level
  Scenario: A gate participates in every perspective unless skip_on excludes it
    Given a gate with no skip_on and a gate with skip_on [change]
    When each is asked about the change and all perspectives
    Then only the second skips, and only the change perspective

  @CNFGO-B22 @unit-level
  Scenario: The mutation report format comes from the mutation-score gate, normalized, defaulting to the canonical format
    Given configurations with no format, format "  GREMLINS  " on mutation-score, and format "gremlins" on another gate
    When the mutation format is read
    Then it is gremlins only for the mutation-score gate, and mutation-testing-elements otherwise

  @CNFGO-B23 @unit-level
  Scenario: Section language is checked unless the gate turns it off
    Given a gate with no section language setting, one set true and one set false
    When the section language setting is read
    Then only the gate set false does not check

  @CNFGO-B24 @unit-level
  Scenario: The integration branch defaults to main, and a non-main integration branch protects main too
    Given no workflow, a workflow with integration branch "develop", and one declaring three protected branches
    When the branches are read
    Then they are main and [main]; develop and [develop, main]; and the three declared ones

  @CNFGO-B25 @unit-level
  Scenario: One approval is required unless the project declares another number, zero included
    Given no workflow, a workflow with no approvals declared, one declaring 0 and one declaring 2
    When the required approvals are read
    Then they are 1, 1, 0 and 2

  @CNFGO-B26 @unit-level
  Scenario: A stale pipeline or a manual ingest blocks only when the project asks
    Given no workflow, an empty workflow, and one declaring both blocks true
    When the two switches are read
    Then only the last one blocks

  @CNFGO-B27 @unit-level
  Scenario: Only an explicit enabled false freezes the project
    Given configurations with no enabled value, enabled true, enabled false, and no configuration at all
    When the freeze is read
    Then only enabled false is frozen

  @CNFGO-B28 @unit-level
  Scenario: The freeze reason is shown trimmed, and a missing one asks for freeze_reason
    Given a frozen configuration with a reason surrounded by spaces, one with a blank reason, and one with none
    When the freeze reason text is read
    Then the first shows the trimmed reason, and the others show a message naming freeze_reason

  @CNFGO-B29 @unit-level
  Scenario: A section title comes from the layer, then the project, then the framework
    Given a project renaming "rules" to "Regras" and layer "screen" renaming it to "Comportamentos", with a blank rename in layer "blank"
    When the title of "rules" is asked for layers "screen", "blank" and "other", and for key "states"
    Then the answers are Comportamentos, Regras, Regras and the framework default

  @CNFGO-B30 @unit-level
  Scenario: Placeholder markers default to the templates' marker word
    Given a configuration declaring " FIXME " and a blank marker, one declaring only blanks, and one declaring none
    When the placeholder markers are read
    Then the first is [FIXME], and the other two are the templates' default marker list

  @CNFGO-B31 @unit-level
  Scenario: Rule letters come from the declared rule types, or the canonical set
    Given rule types with letters "b", "B", "XY", "s" and "", and a configuration with only an invalid letter
    When the rule letters are read
    Then the first answers "BS" and the second the canonical SRVAXBNMDEIQWGPF

  @CNFGO-B32 @unit-level
  Scenario: A scenario tag maps to every letter that declares it
    Given rule types S and V both declaring the tag "@estado-dado"
    When the tag " @Estado-Dado " and the tag "@smoke" are looked up
    Then the first maps to S and V, and the second is unknown

  @CNFGO-B33 @unit-level
  Scenario: The code length pattern matches exactly the declared lengths, contiguous or not
    Given the engine configured with lengths [5], [4, 5], [4, 6], [5, 7] and [3, 5, 8]
    When the pattern is placed after one character class and matched against codes of 2 to 9 characters
    Then exactly the declared lengths match each time: 4 and 6 for [4, 6], never 5 or 7

  @CNFGO-B41 @unit-level
  Scenario: A rule type catalogues the sections it declares, ignoring case and surrounding spaces
    Given a rule type that declares the section "Business Rules" as requiring a code
    When it is asked about " business rules ", and about "Notes"
    Then the first section requires a code and the second does not

  @CNFGO-B34 @unit-level
  Scenario: With no filter every suite is selected
    Given four suites across two workspaces, and suites with no scope
    When suites are selected with no filter, or with a filter on another axis
    Then all four come back, and the suites with no scope are not excluded

  @CNFGO-B35 @unit-level
  Scenario: The filter axes intersect
    Given suites for unit and integration in backend, unit and e2e in mobile, and mutation suites with scopes full and isolated
    When suites are selected by layer, by workspace, by scope and by their combinations
    Then each selection holds exactly the suites matching every filtered axis

  @CNFGO-B36 @unit-level
  Scenario: Selected suites keep the order of the file
    Given suites declared as b-unit, m-unit, m-e2e among others
    When the layers "e2e" and "unit" are requested in that order
    Then the selection is b-unit, m-unit, m-e2e

  @CNFGO-B37 @unit-level
  Scenario: Suite names match ignoring case and surrounding spaces
    Given suites with layer "unit" and workspace "backend"
    When layer " Unit " and workspace "BackEnd" are requested
    Then one suite is selected and nothing is reported missing

  @CNFGO-B38 @unit-level
  Scenario: A name missing from the file is reported with its axis, and an empty combination is not a missing name
    Given suites with no layer "smoke", no workspace "web", no scope "parcial", and no integration suite in mobile
    When those names, and the integration-in-mobile combination, are requested
    Then smoke, web and parcial come back labelled by axis, and the combination selects nothing with nothing missing

  @CNFGO-B39 @unit-level
  Scenario: The declared vocabulary lists each name once, in file order
    Given suites repeating the layer "unit" across workspaces, and suites with no workspace
    When the declared layers and workspaces are listed
    Then the layers are unit, integration, e2e, the workspaces backend, mobile, and no empty workspace appears

  @CNFGO-B40 @unit-level
  Scenario: Patterns replace the code template and keep the other derived files
    Given derived files declaring code, feature and two patterns, and derived files declaring only code
    When the patterns of each are resolved
    Then the first has the two patterns as code, keeps feature, and has no derived file named patterns, and the second keeps its code

  @CNFGO-I01 @unit-level
  Scenario: What Save writes, Load reads back
    Given a loaded configuration with one layer and one blocking gate
    When it is saved and the written file is loaded again
    Then the reloaded configuration has the same layer and a blocking gate

  @CNFGO-I02 @unit-level
  Scenario: A configuration with every key known keeps loading
    Given an anchors.yaml with layers, governs, gates and a touch block
    When the file is loaded
    Then it loads with one layer, one governs, one gate and the touch settings as written

  @CNFGO-I03 @unit-level
  Scenario: Every reader answers its default on a nil configuration
    Given no configuration and no workflow
    When every reader is asked
    Then each answers its default: canonical letters, the default marker list, the framework title, main, one approval, not frozen, no GitHub mode

  @CNFGO-X01 @unit-level
  Scenario: GitHub mode never infers the repository from the git remote
    Given a GitHub-mode workflow with labels and no repo, loaded inside a directory
    When the file is loaded
    Then the load fails asking for repo in owner/name form instead of reading a remote

  @CNFGO-X02 @unit-level
  Scenario: Suite names are the project's vocabulary, never a fixed list
    Given suites with workspace "cobranca" and layers "contrato" and "carga"
    When layer "carga" in workspace "cobranca" is requested
    Then the carga suite is selected and nothing is reported missing

  @CNFGO-E01 @unit-level
  Scenario: A file that cannot be read fails the load with the read error
    Given a path where no anchors.yaml exists
    When the file is loaded
    Then the load fails with a file-not-found error and no configuration

  @CNFGO-E02 @unit-level
  Scenario: Save to a path that cannot be written returns the write error
    Given a path inside a directory that does not exist
    When a configuration is saved there
    Then saving returns a file-not-found error

  @CNFGO-B46 @unit-level
  Scenario: A layer's support globs must be valid
    Given a layer whose support list holds a malformed glob, and one whose globs are valid
    When each configuration is loaded
    Then the first fails naming the layer and the index, and the second loads

  @CNFGO-B47 @unit-level
  Scenario: A gate's timeout ceiling is a share with a default
    Given a gate with no ceiling, one with 0.5, and one with 1.5
    When each is loaded and its ceiling read
    Then the first reads 0.2, the second 0.5, and the third fails the load

  @CNFGO-B48 @unit-level
  Scenario: A gate's no_signal declares targets with their reason
    Given a gate declaring no_signal globs with reasons, one with an invalid glob, and one with an empty reason
    When each is loaded and targets are looked up
    Then a matching target gets its reason, a target matching two globs gets the first sorted, and the invalid ones fail the load

  @CNFGO-B49 @unit-level
  Scenario: A suite's paths say which files it runs
    Given a suite with no paths, one limited to its workspace, and one with a malformed glob
    When files are checked against each, and each configuration is loaded
    Then the first runs any file, the second only its workspace's, and the third fails the load naming it

  @CNFGO-B50 @unit-level
  Scenario: The changelog block has defaults and refuses an unknown mode
    Given no changelog block, a per_version one, one with its own path, and one with an unknown mode
    When each is read and loaded
    Then the defaults are incremental into CHANGELOG.md and per_version into changelog/, the path wins, and the unknown mode fails the load

  @CNFGO-B51 @unit-level
  Scenario: A gate's letters are single letters
    Given a gate whose letters are "v" and "E", and one whose letters include "VV"
    When each configuration is loaded
    Then the first loads and the second fails naming the gate and the index

  @CNFGO-B52 @unit-level
  Scenario: A gate's invocations compile and name the unit through a group
    Given a gate whose invocation does not compile, one whose invocation has no capture group, and one with a group
    When each configuration is loaded
    Then the first two fail naming the gate and the index, and the third loads

  @CNFGO-B53 @unit-level
  Scenario: A gate's floor is a percentage
    Given gates with a min_percent below 0, above 100, and at 80
    When each configuration is loaded
    Then the first two fail naming the gate, and the third loads

  @CNFGO-B54 @unit-level
  Scenario: The declared format is read from a CRLF file
    Given a configuration whose version line ends in CRLF, with and without a comment
    When its declared format is read
    Then it is the number on the line

  @CNFGO-B55 @unit-level
  Scenario: Each verdict level of a gate takes a state, in order
    Given a blocking and an informative gate declaring no severity, one declaring divergence inform and pending ignore, one with pending stronger than divergence, and one with an unknown state
    When each is loaded and asked what each level does
    Then the blocking one blocks failures and informs the rest, the informative one informs all, the ordered one takes its states, and the other two fail the load naming the gate

  @CNFGO-B56 @unit-level
  Scenario: A project-wide severity is the default of its blocking gates
    Given a project declaring divergence and pending block, a blocking gate that declares nothing, one that declares pending inform, an informative gate, and a project default naming an unknown state
    When each configuration is loaded
    Then the first gate blocks all three levels, the second informs its pending items, the informative gate informs, and the unknown state fails the load

  @CNFGO-B57 @unit-level
  Scenario: Coverage floors are percentages, and each one says why
    Given gates declaring min_coverage 120, a floor of -1, and a floor with no why
    When the configuration is loaded
    Then each is refused naming the gate and the field
    And a floor of 40 with its why loads

  @CNFGO-B58 @unit-level
  Scenario: A field is declared when its path holds a value
    Given a configuration with derived.mock_detect set and derived.mock_contract empty
    When each path is asked
    Then derived.mock_detect is declared, derived.mock_contract and an unknown path are not

  @CNFGO-B59 @unit-level
  Scenario: A gate's review asks its own question, else the gate's
    Given a gate with a review asking "look again", a gate with an empty review and an ask, and a gate with no review
    When their review questions are asked
    Then the first asks "look again", the second asks its gate's ask, and the third has none
    And an entry with no review takes the canonical gate's
    And a judgment gate is described by the first sentence of its question, any other by what it measures

  @CNFGO-B60 @unit-level
  Scenario: A gate relates to the declared layers, and the catalog names what is missing
    Given a project with a spec layer and a code layer tagged backend, declaring the gate a-spec-gate
    When the catalog holds a-spec-gate, b-code-gate, c-test-gate and d-screen-gate scoped by the screen tag
    Then b-code-gate relates and is undeclared, a-spec-gate relates and is declared, and c-test-gate and d-screen-gate do not relate

  @CNFGO-B61 @unit-level
  Scenario: A gate's premises are missing or waived, and a waived one is never suggested
    Given a catalog gate presupposing derived.mock_detect and another presupposing derived.test_handle
    When the project waives mock_detect in dialect.opt_out and declares neither
    Then mock_detect is waived, test_handle is missing, and only the second gate is applicable undeclared

  @CNFGO-B62 @unit-level
  Scenario: data_states.required makes the data states requirements, and is off by default
    Given a config declaring data_states.required, one without it, and no config
    When the project's choice is read
    Then only the first makes the data states requirements

  @CNFGO-B63 @unit-level
  Scenario: A layer may be marked fallible
    Given a config with a hook layer marked fallible and a utility layer not marked
    When it is loaded
    Then only the hook layer is fallible

  @CNFGO-B64 @unit-level
  Scenario: navigation.entry declares the routes the app opens on
    Given a config declaring two entry routes
    When it is loaded
    Then its navigation has both, in order

  @CNFGO-B65 @unit-level
  Scenario: A gate confronts the repeats of what it declares unless switched off
    Given a gate with no duplicates key, one with duplicates false, and one with duplicates true
    When each is asked whether it confronts repeats
    Then the first and the third do, the second does not

  @CNFGO-B66 @unit-level
  Scenario: dependency_kinds declares the kinds of the dependencies that are no import
    Given a config declaring the kinds db and api
    When it is loaded
    Then its dependency kinds are db and api, in order

  @CNFGO-B67 @unit-level
  Scenario: evidence.no_side_effect names the flags and sections with no side effect
    Given no evidence block, then one naming its flags and sections
    When they are read
    Then the default flags and no sections, then the project's lists

  @CNFGO-E11 @unit-level
  Scenario: A configuration that is not valid YAML is fixed, not recreated
    Given an anchors.yaml whose pattern holds a quote inside a single-quoted string, and one missing
    When each is loaded
    Then the first fails naming its line, saying to fix it there and not to run anchors init, with the doubled-quote hint, and only the missing one is advised to run anchors init

  @CNFGO-B68 @unit-level
  Scenario: The canonical guidance layer
    Given a configuration declaring one layer, one that declares its own guidance layer, and one with guidance false
    When each is loaded and the first saved again
    Then the first has the guidance layer with its pattern, headless and canonical, counted apart and not written back; the second keeps its own; the third has none; and an untagged doc gate does not relate to it while a guidance-tagged one does

  @CNFGO-B69 @unit-level
  Scenario: The configuration's revision
    Given the same anchors.yaml with LF and with CRLF line endings, and one changed
    When each is loaded
    Then the first two have the same revision, the third another

  @CNFGO-B101 @unit-level
  Scenario: progress.require names what each progress command must carry
    Given a configuration requiring the group of a new task and the effort of a done one
    When each command's facts are asked, and a fact no command carries is declared
    Then only the listed facts are required, and the unknown one refuses the file naming the known ones

  @CNFGO-B70 @unit-level
  Scenario: The progress unit
    Given a configuration naming its progress unit hours, and one naming none
    When their unit is asked
    Then the first is hours and the second empty

  @CNFGO-B71 @unit-level
  Scenario: A suite's retry on load reads its threshold and its retries
    Given retry_on_load with no values, with 1.5x and max 2, and with lots
    When the threshold and the retries are read
    Then 2 and 1, then 1.5 and 2, and lots is refused naming it

  @CNFGO-B72 @unit-level
  Scenario: A file's unit name drops what the layers add to it
    Given templates naming a test {{name}}.test.{{ext}} and {{name}}_test.go
    When the unit names of Login.test.tsx, pay_test.go, Login.spec.md, app.config.ts and Makefile are taken
    Then they are Login, pay, Login, app.config and Makefile
    And with no template Login.test.tsx is Login.test

  @CNFGO-B73 @unit-level
  Scenario: The code extensions are the code layers'
    Given a code layer of *.{ts,tsx}, one of *.go, and a test layer of *.py
    When the code extensions are listed
    Then they are .go, .ts and .tsx, in the layers' name order

  @CNFGO-B74 @unit-level
  Scenario: The example runners, a unit's piece paths and a layer's extensions
    Given the example runners, and a project whose test is {{name}}.test.{{ext}} with an override for its api layer
    When they are read, and the test paths of web/Login.tsx, api/pay.go and web/Login.spec.md are asked for
    Then every example runner compiles with a kind and a quiet time
    And Login's test is web/Login.test.tsx, pay's the override's first, and the spec's takes its layer's extension

  @CNFGO-B75 @unit-level
  Scenario: A layer's required sections are checked on load
    Given requires_sections entries with no section, two triggers, an unknown exposes, a layer that does not exist, a flag without @ and a pattern that does not compile
    When each configuration loads
    Then each is refused naming its entry, and a well-formed one loads

  @CNFGO-B76 @unit-level
  Scenario: A frozen folder names its freeze
    Given two frozen_paths entries whose globs both match a file
    When the freeze of the file, and of a file no glob matches, is asked
    Then the first entry's freeze answers, and the other file has none

  @CNFGO-E12 @unit-level
  Scenario: A frozen_paths entry that freezes nothing is refused
    Given entries with no freeze, with no paths, and with a glob that does not compile
    When the configuration is loaded
    Then each is refused naming the entry

  @CNFGO-B77 @unit-level
  Scenario: A gate declares a legacy severity and a tool cache
    Given a blocking gate whose legacy informs its pending items before a date
    When the action of each level is asked for a legacy target
    Then the pending informs and the failure blocks, as the gate's own

  @CNFGO-B78 @unit-level
  Scenario: required_states maps a spec layer to the states its specs register
    Given a configuration requiring loading, error and empty of the screen layer
    When it is loaded
    Then the screen layer requires the three, in order

  @CNFGO-B79 @unit-level
  Scenario: A suite's exclude leaves out files its paths cover
    Given a unit suite of paths packages/backend/** that excludes packages/backend/__tests__/integration/**
    When it is asked whether it runs a unit test and an integration test of the backend
    Then it runs the unit test and not the integration one, and a malformed exclude glob fails the load naming tests[0].exclude[0]

  @CNFGO-E13 @unit-level
  Scenario: A legacy or a cache that cannot hold is refused
    Given a legacy with no date, with a deadline that is no date or comes before its start, with no severity, and stronger than the gate, and a cache with no inputs, keyed per file off the batch scope, or both per file and on its inputs alone
    When each configuration is loaded
    Then each is refused naming the field

  @CNFGO-B80 @unit-level
  Scenario: The awaiting level blocks on a blocking gate and informs on an informative one, unless declared
    Given a blocking gate, a blocking gate declaring awaiting inform, an informative gate, one with an unknown awaiting state, and a project default of awaiting inform
    When each is loaded and asked what the awaiting level does
    Then the blocking one blocks, the declared one informs, the informative one informs, the unknown state fails the load, and the project default reaches a blocking gate

  @CNFGO-B81 @unit-level
  Scenario: coverage_directives replace the common tools' directives, and an invalid one fails the load
    Given a configuration with no coverage_directives, one with "nocov", and one with "("
    When each is loaded
    Then the first takes the common tools' directives, the second only "nocov", and the third fails naming coverage_directives[0]

  @CNFGO-B82 @unit-level
  Scenario: A layer declares where its artifacts hold their items, and the converter that reads a format that is not YAML or JSON
    Given a data layer with a converter and an item selector of tables
    When the configuration is loaded
    Then the layer carries the converter and the selector

  @CNFGO-E14 @unit-level
  Scenario: An item with no kind or no path refuses the configuration
    Given a layer whose item has a kind and no path
    When the configuration is loaded
    Then it does not load, naming the layer and the item

  @CNFGO-B83 @unit-level
  Scenario: A contract layer says which side rules it, and the command that prints it from the code
    Given a contract layer in code mode with its generate command
    When the configuration is loaded
    Then the layer carries the mode and the command

  @CNFGO-E15 @unit-level
  Scenario: An unknown mode, or code mode with no generate command, refuses the configuration
    Given a layer with mode derived, and one in code mode with no command
    When each configuration is loaded
    Then neither loads, naming the modes or the missing command

  @CNFGO-B84 @unit-level
  Scenario: A layer declares a severity that caps its gates' verdicts on its files
    Given a contract layer whose severity says fail informs
    When the configuration is loaded
    Then a blocking failure on it informs, and an ignored one stays ignored

  @CNFGO-E16 @unit-level
  Scenario: A layer severity whose levels are out of order refuses the configuration
    Given a layer whose fail informs and whose pending blocks
    When the configuration is loaded
    Then it does not load, naming the layer's severity

  @CNFGO-B85 @unit-level
  Scenario: A record layer declares the pattern of its codes and the project's words for a status
    Given a decisions layer with code_pattern D-number and aceita meaning accepted
    When the configuration is loaded
    Then the layer carries both

  @CNFGO-E17 @unit-level
  Scenario: A code pattern that is no regular expression refuses the configuration
    Given a decisions layer whose code_pattern leaves a group open
    When the configuration is loaded
    Then it does not load, naming the layer's pattern

  @CNFGO-B86 @unit-level
  Scenario: The project says which source of its architecture rules
    Given architecture_mode spec
    When the configuration is loaded
    Then it carries the mode

  @CNFGO-B93 @unit-level
  Scenario: An implicit gate runs undeclared, and a declaration of it rules
    Given a configuration declaring no gate, then one declaring the implicit gate as informative
    When the configuration loads, and is saved
    Then the first runs the implicit gate from the catalog, and saving does not write it
    And the second runs it once, as declared, with what it left out from the catalog

  @CNFGO-B94 @unit-level
  Scenario: A gate declared enabled false does not run, no suggestion names it, and saving keeps the declaration
    Given the implicit gate and another gate, both declared with enabled false
    When the configuration loads, and is saved
    Then neither runs, the catalog suggests neither, and the file keeps both declarations

  @CNFGO-B95 @unit-level
  Scenario: A rule's number is two digits up to 99 and three from 100
    Given the rule numbers "01", "99", "100", "999", "1", "007" and "1000"
    When each is read whole by the rule number's pattern, and "B100" is read with no boundary after it
    Then the first four are numbers and the rest are not, and "B100" is read as one number

  @CNFGO-E21 @unit-level
  Scenario: Another architecture mode refuses the configuration
    Given architecture_mode diagram
    When the configuration is loaded
    Then it does not load, naming the modes

  @CNFGO-B87 @unit-level
  Scenario: notify routes events by name or family to a channel, through the webhook a variable holds
    Given a route taking monitor.* and release to ops through OPS_HOOK
    When the configuration is loaded
    Then it takes monitor.died and release, and not stage.failed

  @CNFGO-E19 @unit-level
  Scenario: A route with no event, an unknown event, or a URL where the variable's name goes refuses the configuration
    Given three routes, each with one of those defects
    When each configuration is loaded
    Then none loads, each naming its defect

  @CNFGO-B88 @unit-level
  Scenario: A design layer declares how the code uses its tokens, and finds them at every depth
    Given a tokens layer with a token_pattern and a selector of every depth on $value
    When the configuration is loaded
    Then the layer carries both

  @CNFGO-B89 @unit-level
  Scenario: The project adopts a conformance module, with its method guide and the severity that caps its gates
    Given the architecture module with a method guide and a fail that informs
    When the configuration is loaded
    Then the module carries both, and matrix-floor is one of its gates

  @CNFGO-E20 @unit-level
  Scenario: A module Anchors does not have, or a severity out of order, refuses the configuration
    Given a module cost, and the architecture module with levels out of order
    When each is loaded
    Then neither loads, naming why

  @CNFGO-B90 @unit-level
  Scenario: A module's judgment gate reads the module's method guide
    Given the architecture module with its method guide, and its matrix-honours-guide naming no guide
    When the configuration loads
    Then the gate's guide is the module's method, and a gate of no module keeps none

  @CNFGO-B91 @unit-level
  Scenario: A record layer says which codes are measured and which a scenario accepts
    Given a requirements layer whose RNF codes are measured and RF codes accepted
    When the configuration loads
    Then the layer keeps both patterns, and a measured pattern that is no expression is refused

  @CNFGO-B92 @unit-level
  Scenario: A risk layer says its columns, scale, threshold, owners, severities and deadlines
    Given a risks layer and a vulnerabilities layer written in the project's words
    When the configuration loads
    Then each keeps what it declares

  @CNFGO-E18 @unit-level
  Scenario: A severity or a deadline nobody can count is refused
    Given a severity mapped to "severe", then a deadline of "a month"
    When the configuration loads
    Then neither loads, naming the layer's field

  @CNFGO-B97 @unit-level
  Scenario: judgment_batch sizes the re-asked judgments a check queues
    Given configurations with no judgment_batch, with 5, with 0 and with a negative value
    When the batch size is read
    Then it is 20, 5, and no limit for the last two

  @CNFGO-B98 @unit-level
  Scenario: process.before_plan lists the project's flows before the plan
    Given a configuration with no process block and one with before_plan PROTO and VALID
    When the flows before the plan are read
    Then the first has none and the second has PROTO then VALID

  @CNFGO-B99 @unit-level
  Scenario: journal: is kept by default, off only when enabled is false, and its age and keep are checked
    Given configurations with no journal block, with enabled false, and with a good, a bad max_age and a negative keep
    When they are loaded
    Then only enabled false keeps none, and the bad max_age and negative keep are refused

  @CNFGO-B96 @unit-level
  Scenario: verify.fail_fast turns fail-fast on for the automatic phases
    Given a configuration with no verify block, one with an empty one, and one declaring fail_fast
    When fail-fast is asked of each
    Then only the declared one has it on

  @CNFGO-B100 @unit-level
  Scenario: A double over a member of an imported binding is resolved through the file's imports
    Given a test importing Settings and Platform from react-native and api by default from ./api
    When its spies on Settings, Date, Platform and api are read
    Then react-native and ./api come with their members, and Date does not

  @CNFGO-B102 @unit-level
  Scenario: A path matches the managed entry whose globs cover it
    Given managed: declares **/pnpm-lock.yaml kept by pnpm
    When apps/web/pnpm-lock.yaml and src/a.ts are looked up
    Then the first is pnpm's, and the second is no one's

  @CNFGO-B103 @unit-level
  Scenario: files.max_write caps one write or edit
    Given an anchors.yaml with files.max_write 2048, and one with no files
    When MaxWrite is asked
    Then it is 2048, and 0 (the default) with no files

  @CNFGO-B104 @unit-level
  Scenario: Only a judgment gate judges per edge
    Given an anchors.yaml with a deterministic gate that declares judges
    When it is loaded
    Then it does not load, naming the gate

  @CNFGO-B105 @unit-level
  Scenario: The progress weighs what it counts by kind
    Given anchors.yaml files declaring a judgment weight, an unknown kind, and a negative weight
    When each is loaded
    Then the first weighs each judgment, the other two do not load

  @CNFGO-B106 @unit-level
  Scenario: query.dir names the folder of the named queries
    Given a configuration with query.dir and one without
    When the folder of the queries is read
    Then the first gives its folder and the second queries
