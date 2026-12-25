# language: en
# @anchors
#   code: CHFTA
#   ref: CGPCH
#   updated_at: 2026-12-25
#   layer: feature

@CGPCH
Feature: CheckGatePipeline — confronts the map's nodes against the declared gates, records the verdicts and reports the profile

  @CGPCH-B01 @unit-level
  Scenario: The full sweep confronts every node of the map
    Given a map with two code files and one spec, and four declared gates
    When the check runs over everything without recording
    Then the header reads "check --all — 3 nodes, 4 gates"

  @CGPCH-B02 @unit-level
  Scenario: The incremental check confronts only the impact path of the change
    Given a map where the spec a.spec.md specifies a.go, and b.go is unrelated
    When the check runs over the changed spec
    Then it confronts 2 nodes, and b.go is not confronted

  @CGPCH-B03 @unit-level
  Scenario: The tests that stamp a changed module enter its impact path
    Given a module, a test whose contract stamp points at it and a test with no stamp
    When the impact path of the module is resolved
    Then the stamping test is in it and the other test is not

  @CGPCH-B70 @unit-level
  Scenario: The pieces of the changed file's unit enter its impact path, for a Go unit as for a TypeScript one
    Given a map with pkg/foo.go, pkg/foo_test.go, pkg/foo.spec.md, pkg/foo.feature, pkg/bar.go, web/x.ts, web/x.test.ts, web/x.spec.md, py/baz.py and py/baz_test.py, and no edge
    When the impact path of each of pkg/foo_test.go, pkg/foo.go, pkg/foo.spec.md, web/x.test.ts, py/baz_test.py and py/baz.py is computed
    Then each reaches the other pieces of its own unit, and pkg/bar.go never enters

  @CGPCH-B04 @unit-level
  Scenario: Changed paths are normalised to the map's form
    Given an absolute path under the root, a path starting with ./ and a path with ..
    When the changed paths are normalised
    Then they read src/a.go, b.go and d.go

  @CGPCH-B05 @unit-level
  Scenario: Files the project does not govern are recognised as not governed
    Given an empty map, a package.json and an issue file under issues/
    When the check selects the nodes for each of them
    Then each one is reported as not governed

  @CGPCH-B06 @unit-level
  Scenario: An ungoverned file does not taint a batch
    Given a governed file in the map, package.json and yarn.lock
    When the check selects the nodes for the governed file with package.json, and then for package.json with yarn.lock
    Then the first batch confronts one node with the scope "--changed (2 files)", and the second is not governed, naming "package.json (and 1 more)"

  @CGPCH-B67 @unit-level
  Scenario: A plan's progress companion is not governed
    Given an empty map, a plan under plans/ and its -progress.md companion, with plans a governed layer
    When the nodes are selected for each of them
    Then the progress companion is not governed and the plan is a governed file outside the map

  @CGPCH-B07 @unit-level
  Scenario: Phase and category select the gates charged
    Given a gate declared for pre-push only, and no gate of category nothing-declares-this
    When the check runs in the pre-commit phase, and then for that category
    Then the pre-push gate is not charged, and the empty slice prints "no gate to run for this slice"

  @CGPCH-B08 @unit-level
  Scenario: A gate without skip_on runs in both perspectives
    Given a gate with no skip_on declaration
    When the gates are filtered for changed files and for the full sweep
    Then the gate is kept in both

  @CGPCH-B09 @unit-level
  Scenario: A gate that skips the change perspective runs only on the full sweep
    Given a gate declaring skip_on change and a gate with no declaration
    When the gates are filtered for changed files and for the full sweep
    Then only the undeclared gate is kept for changed files, and both for the full sweep

  @CGPCH-B10 @unit-level
  Scenario: A gate that skips the full sweep runs only on changed files
    Given a gate declaring skip_on all
    When the gates are filtered for the full sweep and for changed files
    Then it is dropped from the full sweep and kept for changed files

  @CGPCH-B11 @unit-level
  Scenario: A gate that skips both perspectives is switched off
    Given a gate declaring skip_on change and all
    When the gates are filtered for each perspective
    Then it is dropped from both

  @CGPCH-B12 @unit-level
  Scenario: A commit message marker with a reason waives a gate
    Given a commit message carrying "[skip-code-flagged: the linter is broken upstream]"
    When the check runs with that commit message file
    Then the code-flagged gate does not run and the header counts 3 gates

  @CGPCH-B13 @unit-level
  Scenario: A waiver in the environment drops the gate and says why
    Given ANCHORS_SKIP_RULES set to "code-flagged=the linter is broken upstream"
    When the check runs over everything
    Then it prints "○ waived: code-flagged — the linter is broken upstream" and counts 3 gates

  @CGPCH-B14 @unit-level
  Scenario: The deterministic mode drops the judgment gates
    Given a project whose only gate is a judgment gate
    When the check runs in deterministic mode
    Then it prints "no deterministic gate to run"

  @CGPCH-B15 @unit-level
  Scenario: The issue policy follows the workflow mode
    Given the local, manual and github modes, in and out of CI, with and without the record-issues flag
    When the issue policy is decided
    Then local always writes, github writes only in CI or when asked, manual only when asked

  @CGPCH-B16 @unit-level
  Scenario: The confronted edges are stamped at the current revisions
    Given a spec at revision s1 specifying code at revision r1
    When the check runs over the changed spec
    Then the edge carries a stamp validated from s1 to r1

  @CGPCH-B17 @unit-level
  Scenario: The no-record mode leaves the map untouched
    Given a project with a map
    When the check runs over everything without recording
    Then the map file is byte for byte the same

  @CGPCH-B18 @unit-level
  Scenario: A blocking failure is filed only when issues are on
    Given a blocking failure of docs-fresh on a.spec.md
    When the check records it with issues off, and then with issues on
    Then the map is saved both times, and an issue exists only the second time

  @CGPCH-B19 @unit-level
  Scenario: Passes resolve, decisions and debts open in their folders
    Given an open violation of header-conforms on a.ts, an open decision on b.spec.md, an assumed debt and a plain pending
    When the check records the pass, the decision, the debt and the pending
    Then the violation is done, the decision is in todo owned by the user, the debt is in future and the pending opened nothing

  @CGPCH-B20 @unit-level
  Scenario: The full check closes the violations it did not reproduce
    Given an open violation that this run's results do not reproduce
    When the check records a full run, and then an incremental one
    Then the full run closes it and the incremental one leaves it in todo

  @CGPCH-B72 @unit-level
  Scenario: A record that fails is warned about and the check still reports
    Given a project whose map lives in a folder the check cannot write
    When the incremental check runs and records, once with the project's own map and once with the locked one
    Then the successful record raises no warning, and the failed one warns "failed to record" on the error output while the verdict is still printed

  @CGPCH-B75 @unit-level
  Scenario: When the check writes no issue it says why
    Given a project in manual mode, and a project in github mode run locally
    When each check records with issues off
    Then the first says no issue was written because of the manual mode, and the second says the board issues are left to CI

  @CGPCH-B76 @unit-level
  Scenario: In github mode the issues go to the board, never to the local folders
    Given a project in github mode with a label, and a board command that logs its calls
    When the full sweep runs locally, and then asked to record issues
    Then the local run leaves the board untouched, the recording run calls the board, and no issue folder is written

  @CGPCH-B77 @unit-level
  Scenario: The record summary counts what the record did
    Given records that open a blocking failure, open a decision, resolve a decision, and close a violation a full check did not reproduce
    When each record is written
    Then each summary counts the issues opened and resolved, the closing is announced only when a violation was closed, and the debt line appears only with a debt

  @CGPCH-B21 @unit-level
  Scenario: A pending judgment becomes one task in the local queue
    Given a local project with a judgment gate over a.go
    When the check runs over everything
    Then the queue holds one task judge-rule-kept-a of the judgment kind

  @CGPCH-B69 @unit-level
  Scenario: A judge task suggests the review stage, a verb the work command composes
    Given a local project with a judgment gate over a.go, and a queue holding a judge task with the legacy judge verb
    When the check runs over everything, and the queued judgments are counted
    Then the task suggests "review", which the work command accepts, its reason reads "anchors judge a.go --gate rule-kept", and the legacy task counts as a judgment while a watch review task does not

  @CGPCH-B22 @unit-level
  Scenario: A queued judgment bars the incremental check only
    Given a local project whose queue holds a judge task for a.go
    When the check runs over everything, and then over the changed a.go
    Then the full sweep exits 0 and the incremental check exits 1 saying targets await judgment

  @CGPCH-B73 @unit-level
  Scenario: The check says how many judgments it queued, and nothing when it queued none
    Given a judgment gate over one code file in local mode
    When the full sweep runs twice
    Then the first run says "1 target(s) awaiting AI judgment" and the second, which queued nothing new, does not

  @CGPCH-B23 @unit-level
  Scenario: Stale judge tasks leave the queue
    Given judge tasks for a, b (both from the check) and c (from a person), a task of the check for d of a gate no longer declared, and a run that enqueued only a
    When the stale judgments are dropped
    Then the tasks of a and c stay and the tasks of b and d are gone

  @CGPCH-B24 @unit-level
  Scenario: An incremental check keeps the judgments it did not look at
    Given a queued judge task for b and an incremental run that judged only a
    When the judgments are enqueued incrementally, and then on a full sweep
    Then b stays after the incremental run and is dropped after the full sweep

  @CGPCH-B68 @unit-level
  Scenario: A judge task is read back as the gate that queued it even when another gate's name prefixes it
    Given the judgment gates review and review-deep, and a live review-deep task over src/x.go
    When the stale judgments are dropped after a run where review-deep judged src/x.go
    Then the review-deep task stays in the queue

  @CGPCH-B25 @unit-level
  Scenario: In github mode the brief is printed without recording and nothing is queued
    Given a github-mode project with a judgment gate over a.go
    When the check runs over everything without recording, and then recording
    Then the brief names the gate, its guide, its question and a.go, and the local queue stays empty

  @CGPCH-B26 @unit-level
  Scenario: The judgment brief names every target
    Given three targets awaiting two judgment gates
    When the judgment brief is printed
    Then each of the three targets is named

  @CGPCH-B27 @unit-level
  Scenario: The judgment brief carries the question and the guide
    Given a judgment gate with the guide SPEC.md and a question
    When the judgment brief is printed
    Then the question and SPEC.md are in the brief

  @CGPCH-B28 @unit-level
  Scenario: The judgment brief groups the targets by gate
    Given two targets of the same gate and one of another
    When the judgment brief is printed
    Then the shared question appears once and both gates are named

  @CGPCH-B29 @unit-level
  Scenario: The judgment brief says who judges
    Given targets awaiting judgment
    When the judgment brief is printed
    Then it says the pipeline does NOT judge and names REV-CK5

  @CGPCH-B30 @unit-level
  Scenario: The judgment brief lists ten targets per gate and counts the rest
    Given twenty-five targets awaiting the same gate
    When the judgment brief is printed
    Then ten targets are listed and it prints "… and 15 more"

  @CGPCH-B71 @unit-level
  Scenario: With nothing awaiting judgment there is no judgment brief
    Given a project in github mode whose gates judge nothing
    When the full sweep runs without recording
    Then no judgment brief is printed

  @CGPCH-B31 @unit-level
  Scenario: Governed files missing from the map make a stale-map warning
    Given a map holding a.spec.md, older on disk than the file, and then a new b.spec.md
    When the stale-map warning is computed before and after b.spec.md exists
    Then there is no warning before, and a STALE warning that does not say changed after

  @CGPCH-B32 @unit-level
  Scenario: Nodes edited after the map build are warned about on the incremental check
    Given a map whose node a.go carries a revision older than its content
    When the check runs over the changed a.go, and then over everything
    Then the incremental run warns that the map is OLDER and names a.go, and the full sweep does not

  @CGPCH-B33 @unit-level
  Scenario: A map written by another version is warned about
    Given a map written by 0.1.9 and a running binary 0.1.8
    When the version warning is computed
    Then it names 0.1.9 and 0.1.8 and mentions map build

  @CGPCH-B34 @unit-level
  Scenario: A map with no writer version raises no warning
    Given a map with no recorded writer version
    When the version warning is computed
    Then it is empty

  @CGPCH-B35 @unit-level
  Scenario: A declared gate with nothing to measure is named
    Given a gate declared on features in a project with no feature
    When the check runs over everything
    Then the gate never-applies is listed under the gates with nothing to measure

  @CGPCH-B36 @unit-level
  Scenario: The local backlog is printed on the full local sweep only
    Given projects with an open issue in todo, in local and in github mode
    When the check runs over everything and over a changed file
    Then only the local full sweep prints "still open locally"

  @CGPCH-B37 @unit-level
  Scenario: Governance tips appear on the full sweep only
    Given a project with code and none of the canonical protection gates
    When the check runs over everything, and then over a changed file
    Then the full sweep prints the governance tips and the incremental check does not

  @CGPCH-B74 @unit-level
  Scenario: With no governance tip the full sweep prints neither a tip nor the pointer to the doctor
    Given a project of specs only, about which the tips have nothing to say
    When the full sweep runs
    Then neither a governance tip nor the pointer to the doctor is printed

  @CGPCH-B38 @unit-level
  Scenario: The report is mirrored to a file
    Given a project with a map and gates
    When the check runs over everything
    Then it prints "output mirrored to .anchors/"

  @CGPCH-B39 @unit-level
  Scenario: A blocking failure exits 1 with the mirror complete
    Given a blocking gate that fails on a.go
    When the check runs over everything
    Then it exits 1 and the mirror holds "✗ blocked — 1 blocking finding(s) in 1 gate(s)"

  @CGPCH-B40 @unit-level
  Scenario: The name column fits the longest name
    Given the names eslint, handler-ddb-inline-passivo and circular, and then only short names
    When the name width is computed
    Then it fits handler-ddb-inline-passivo, and is at least 18 for the short names

  @CGPCH-B41 @unit-level
  Scenario: Each counter column has its own width
    Given one gate with 1116 passes and another with 1 fail and 582 skips
    When the column widths are computed
    Then pass is 4 wide, fail 1 and skip 3

  @CGPCH-B42 @unit-level
  Scenario: The always-present columns are at least one wide
    Given one gate with every counter at zero
    When the column widths are computed
    Then pass, fail, skip and judgment are 1 wide and drift is 0

  @CGPCH-B43 @unit-level
  Scenario: Without drift the drift column does not exist
    Given two gates, neither with drift
    When the profile table is printed
    Then no line holds more than the two-space separator between the fail counter and the skip counter

  @CGPCH-B78 @unit-level
  Scenario: The indeterminate counter is the skipped and pending less the drift
    Given a gate with one skip and two pending results, one of them drift
    When the profile table is printed
    Then its line reads "⚠1  ~2"

  @CGPCH-B44 @unit-level
  Scenario: An empty drift cell is measured in terminal columns
    Given a drift column three digits wide
    When an empty drift cell is built
    Then it is 4 columns wide

  @CGPCH-B45 @unit-level
  Scenario: A clean gate has nothing pending of any kind
    Given gates with passes only, and with a fail, drift, a skip, a pending item or a judgment
    When cleanliness is decided
    Then only the gate with passes only is clean

  @CGPCH-B46 @unit-level
  Scenario: The default table shows the clean gates
    Given a clean gate and a gate with a failure
    When the profile table is printed without only-issues
    Then the clean gate is listed and no omission footer appears

  @CGPCH-B47 @unit-level
  Scenario: Only-issues omits the clean gates and counts them
    Given two clean gates and a gate with a failure
    When the profile table is printed with only-issues
    Then only the failing gate is listed and the footer reads "2 gate(s) with nothing to report"

  @CGPCH-B48 @unit-level
  Scenario: Show-drift lists every drift item
    Given 120 drift items of one gate
    When the profile table is printed with show-drift
    Then the first, middle and last targets are listed and nothing says "… and"

  @CGPCH-B49 @unit-level
  Scenario: Show-drift is not cut by the size of the scan
    Given a scan of more than forty results with one drift item
    When the profile table is printed with show-drift
    Then the drift block and its target AlertSheet.tsx are printed

  @CGPCH-B50 @unit-level
  Scenario: Without show-drift only the counter appears
    Given one drift item on single-target
    When the profile table is printed without show-drift
    Then single-target is not listed and the table shows ⚠1

  @CGPCH-B51 @unit-level
  Scenario: A small scan lists the reason of each skip
    Given one skip with the reason "not a screen" on n.ts
    When the profile table is printed
    Then it prints "~ 1 indeterminate — not a failure" and the reason under "~ g @ n.ts"

  @CGPCH-B52 @unit-level
  Scenario: A large scan does not list the skip reasons
    Given more than forty skips with a reason
    When the profile table is printed
    Then no indeterminate block is printed

  @CGPCH-B53 @unit-level
  Scenario: The legend explains only the symbols used
    Given a table with no drift, and a table with a judgment pending
    When the profile tables are printed
    Then the first legend has no drift line, and the second has the awaiting-judgment line

  @CGPCH-B54 @unit-level
  Scenario: A repeated drift reason is written once with its targets
    Given fifty drift items of mutation-score with the same reason
    When the drift listing is printed
    Then the reason appears once, followed by "50 target(s):" and every target on its own line

  @CGPCH-B55 @unit-level
  Scenario: Distinct drift reasons stay target by target
    Given three drift items of feature-test-match, each with its own reason
    When the drift listing is printed
    Then each reason is printed and no target count heading appears

  @CGPCH-B56 @unit-level
  Scenario: The drift heading counts items and gates
    Given four drift items across three gates
    When the drift listing is printed
    Then it reads "4 pending item(s) in 3 gate(s)"

  @CGPCH-B57 @unit-level
  Scenario: The findings heading counts every kind
    Given one blocking failure, two informative failures and one divergence
    When the profile table is printed
    Then it counts 3 finding(s) listed, 3 failure(s), 1 blocking, 2 informative and 1 divergence(s), pointing at show-drift

  @CGPCH-B57 @unit-level
  Scenario: The findings heading adds the pending items that bar to the listed count
    Given one blocking failure, one informative failure and two blocking pending items of another gate
    When the profile table is printed
    Then it counts 4 finding(s) listed, 2 failure(s) and 2 pending item(s) that bar, 3 block, 1 inform, and the verdict names both gates with their counts

  @CGPCH-B82 @unit-level
  Scenario: Each failure is listed with its detail, and no finding means no findings heading
    Given a blocking failure with the detail "broken on line 3" and an informative failure with none, and then a profile of passes only
    When the profile tables are printed
    Then the first lists both failures with their marks and the detail under the blocking one, and the second has no findings heading

  @CGPCH-B58 @unit-level
  Scenario: The verdict line says what is still open
    Given profiles with an informative failure, a divergence, a skip, only passes, and a blocking failure
    When the profile table is printed
    Then each verdict line names what is open, and the blocked one reads "✗ blocked — 1 blocking finding(s) in 1 gate(s): g 1 (+1 informative finding(s))"

  @CGPCH-B83 @unit-level
  Scenario: A clean informative gate is named as ready to become blocking
    Given an informative gate that passed three nodes and failed none, and then the same gate declared blocking
    When the maturation reminder is printed for each
    Then the first names the gate as ready to become blocking, and the second says nothing

  @CGPCH-B59 @unit-level
  Scenario: Occurrences of a detail are printed one per line
    Given the detail "line 8: hex colour; line 10: hex colour; line 12: hex colour"
    When it is indented for the report
    Then it takes three lines, each indented

  @CGPCH-B60 @unit-level
  Scenario: Two occurrences already break
    Given the detail "line 8: error; line 10: error"
    When its occurrences are broken
    Then it takes two lines

  @CGPCH-B61 @unit-level
  Scenario: A single occurrence stays whole
    Given a one-sentence detail with no separator
    When its occurrences are broken
    Then it stays one line

  @CGPCH-B62 @unit-level
  Scenario: A glued semicolon does not break
    Given a detail holding "a;b;c"
    When its occurrences are broken
    Then it stays one line

  @CGPCH-B63 @unit-level
  Scenario: A long list of items breaks one per line
    Given a detail listing thirty file paths separated by commas
    When it is indented for the report
    Then no line is much longer than the break threshold and the last path is kept

  @CGPCH-B64 @unit-level
  Scenario: A short sentence with commas stays whole
    Given the sentence "the spec exists, the code exists, and the two reference each other"
    When its occurrences are broken
    Then it stays one line

  @CGPCH-B65 @unit-level
  Scenario: Long prose with commas stays whole
    Given a long sentence whose clauses are separated by commas
    When its occurrences are broken
    Then it stays one line

  @CGPCH-B66 @unit-level
  Scenario: A list of paths still breaks
    Given twenty paths joined by commas
    When its occurrences are broken
    Then it takes more than one line

  @CGPCH-B79 @unit-level
  Scenario: The time table counts each gate's targets and aligns its columns
    Given a gate with targets of every verdict, a gate with five targets and a gate with one
    When the time table is printed
    Then the first counts 15 targets, the five are right-aligned to its width, the names are padded to the longest, and the single target reads "1 target" with no worst time

  @CGPCH-B80 @unit-level
  Scenario: The slowest targets are listed slowest first, and only when a time was recorded
    Given targets of 500ms, 300ms and 50ms whose gate names sort the other way, and then profiles with no target and with no time recorded
    When the time tables are printed
    Then the first lists the targets slowest first, and the others leave the list out

  @CGPCH-B81 @unit-level
  Scenario: Times are rounded to what a decision needs
    Given the durations 1.23456789s, 1.234567ms and 1.234µs
    When they are rounded for the table
    Then they read 1.23s, 1.2ms and 1µs

  @CGPCH-I01 @unit-level
  Scenario: Declaring a perspective does not change the cost axis
    Given a slow gate that skips the change perspective and a fast gate
    When the gates are filtered for the full sweep with and without skip-slow
    Then both run without skip-slow, and skip-slow removes the slow one

  @CGPCH-I02 @unit-level
  Scenario: The version warning compares names by equality
    Given the versions dev and dev, dev and 0.1.9, 0.1.9 and dev
    When the version warning is computed for each pair
    Then only the equal pair raises no warning

  @CGPCH-I03 @unit-level
  Scenario: The skip column does not move with or without drift
    Given a gate with drift and a gate without
    When the profile table is printed
    Then the skip symbol is in the same column on both lines

  @CGPCH-X01 @unit-level
  Scenario: The stale-map warning does not bar the check
    Given a map whose node a.go carries a revision older than its content
    When the check runs over the changed a.go without recording
    Then it warns and returns no error

  @CGPCH-E01 @unit-level
  Scenario: The check without configuration fails
    Given a directory with no anchors.yaml
    When the check runs over everything
    Then it fails naming "load config"

  @CGPCH-E02 @unit-level
  Scenario: A project with no gate has no pipeline
    Given a configuration with no gates section
    When the check runs over everything
    Then it fails saying "no gate declared"

  @CGPCH-E03 @unit-level
  Scenario: The check without a map points at the map build
    Given a project with configuration and no map
    When the check runs over everything
    Then it fails naming "anchors map build"

  @CGPCH-E04 @unit-level
  Scenario: A waiver without a reason is refused
    Given a commit message carrying "[skip-code-flagged: ]"
    When the check runs with that commit message file
    Then it fails with "invalid --skip-rule"

  @CGPCH-E05 @unit-level
  Scenario: The check with no scope is refused
    Given a map and no changed file
    When the nodes are selected without the full-sweep flag
    Then it fails with "provide --changed"

  @CGPCH-E06 @unit-level
  Scenario: A governed file outside the map bars the check
    Given an empty map and a new file under a governed layer
    When the nodes are selected for that file
    Then it fails saying the file is GOVERNED, and not as not-governed

  @CGPCH-E07 @unit-level
  Scenario: A path on neither disk nor map is an error
    Given an empty map and a path that does not exist
    When the nodes are selected for that path
    Then it fails, and not as not-governed

  @CGPCH-E08 @unit-level
  Scenario: A judgment gate's guide URL that answers nothing fails the check
    Given a judgment gate whose guide is a URL with {{branch|develop}}, served on develop, and then one the server does not have
    When the judgment guides are read
    Then the first is named by the develop URL, and the second fails naming the gate

  @CGPCH-E09 @unit-level
  Scenario: An argument that names no file is refused, naming it
    Given a project with a.go and b.go
    When the check runs with "--changed a.go b.go ghost.go"
    Then it fails naming ghost.go, before judging anything

  @CGPCH-B84 @unit-level
  Scenario: The check's stamps do not erase what another process wrote meanwhile
    Given a check that read the map, and an ingestion that wrote a signal to the map on disk after it
    When the check records its stamps
    Then the map on disk has the check's stamp and still has the ingestion's signal

  @CGPCH-B85 @unit-level
  Scenario: The index flag reads what the commit records
    Given a project outside a repository
    When the check runs with --index
    Then it fails saying the git index could not be read

  @CGPCH-B86 @unit-level
  Scenario: --index with no scope judges the staged files
    Given a project with nothing staged, then with one file staged with an old date
    When the check runs with --index and no scope
    Then it first says nothing is staged, then judges the staged file

  @CGPCH-B87 @unit-level
  Scenario: Under --index the date is judged by what the commit records, in every staging state
    Given a file edited and not staged, and later the same file partly staged with an old date, at the repository's top and below it
    When the check runs over the tree and with --index, by --changed and by --all
    Then over the tree the unstaged edit fails, with --index it does not, and the staged change with the old date fails

  @CGPCH-B88 @unit-level
  Scenario: Under --index a file the index does not have is not judged
    Given a map on disk with a node for a file that was never committed and is gone from the tree
    When the check runs over everything, over the tree and with --index
    Then over the tree the gate cannot read the file, and with --index the node is not judged

  @CGPCH-B89 @unit-level
  Scenario: A check with no phase leaves out a gate declared for manual alone
    Given a gate declared for manual alone and a gate with no phase
    When the gates are filtered for a check with no phase, then for --phase manual
    Then the first check keeps only the gate with no phase
    And the manual check keeps both

  @CGPCH-B90 @unit-level
  Scenario: The check says how many targets of its scope are to review
    Given a reviewed gate with two specs to review, one of them in the check's scope
    When the review line is printed
    Then it says one target is to review and how to list them
    And with nothing due it prints nothing

  @CGPCH-B91 @unit-level
  Scenario: A full sweep names the catalog gates missing over the declared layers
    Given a project whose layers two undeclared catalog gates cover
    When the catalog line is printed
    Then it names both and points to the doctor
    And with every applicable gate declared it prints nothing

  @CGPCH-B92 @unit-level
  Scenario: A gate this run leaves out is still declared
    Given a project whose features the catalog covers
    When check --all runs with feature-test-match declared as manual-only, and again with it undeclared
    Then the catalog line counts one gate fewer when it is declared

  @CGPCH-B93 @unit-level
  Scenario: The catalog line leaves out a gate that would only wait for its premise
    Given a catalog gate presupposing derived.test_handle over a declared layer
    When the catalog line is printed for a project that does not declare it
    Then the gate is not named

  @CGPCH-B94 @unit-level
  Scenario: The files check --fix repaired keep their evidence, the line-level signals only when no line moved
    Given a map with two proven files, one repaired on its own line, one with a line inserted
    When the repaired files' evidence is kept
    Then both proofs are at the new content with the declaration, and only the first carries its line-level signals

  @CGPCH-B95 @unit-level
  Scenario: Anchors' own files in a change have nothing to confront
    Given a project with its map and a progress file, then the progress file edited by hand, then one with a demand whose plan is gone
    When the nodes are selected for the progress file, for it with the map, and for it with a governed file outside the map
    Then the first two read as Anchors' own files, not as outside the Structure, the third fails on the governed file, and the hand edit and the gone plan are only warnings

  @CGPCH-B96 @unit-level
  Scenario: The findings point to the gate's guide
    Given a check with a blocking failure of g1, and one with no finding
    When their profiles are printed
    Then the first ends its findings with the line to anchors guide gates g1, and the second has none

  @CGPCH-B97 @unit-level
  Scenario: --show-skips lists every indeterminate by gate and reason
    Given a scan of many results, three of them indeterminate: two with the same reason and one with no message
    When the profile is printed with --show-skips
    Then the gate is listed with "2 × <reason>" before "1 × (no reason given by the gate)", each with its addresses
    And without the flag no indeterminate is listed for a scan that large

  @CGPCH-B98 @unit-level
  Scenario: A partial scan does not say a gate with targets in the map has nothing to measure
    Given a map with a spec, a gate on specs that requires a mark, and a gate on features
    When neither gate was evaluated, in a partial scan and in the full one
    Then the partial scan names the feature gate alone, and the full scan names both

  @CGPCH-B99 @unit-level
  Scenario: A spec whose header names its unit's layer brings the pieces that layer's override names
    Given a spec declaring the layer handler, whose override puts the test under tests/, and that test in the map
    When the impact path of the spec is computed
    Then the overridden test is in it

  @CGPCH-B100 @unit-level
  Scenario: Awaited decisions show in their own column and list, with who decides, apart from the divergences
    Given a spec with an open decision "ABCDE-Q01" that Product decides, under a blocking open-questions-resolved gate
    When the check runs, and again with the gate's awaiting lowered to inform
    Then it bars with the decision listed under ⏸ naming Product and no divergence counted, and lowered it passes, listing it and saying it is not counted as a divergence

  @CGPCH-B101 @unit-level
  Scenario: The files after the flags join --changed
    Given a project with a.go and b.go
    When the check runs with "--changed a.go b.go"
    Then it judges the two files

  @CGPCH-B102 @unit-level
  Scenario: The check says the waivers that spared nothing
    Given three waivers: one sparing a stale test, one naming a test that passes, one naming a code not confronted
    When the check reports
    Then the last two are said, with the test that passed, and the first is not

  @CGPCH-B103 @unit-level
  Scenario: The check takes the override of the branch it confronts and says it
    Given a cheap gate and a costly failing one, and an override of feat/* that runs the cheap one alone
    When the check runs with ANCHORS_BRANCH feat/agent-1, and in a pull request from feat/agent-1 into develop
    Then the first runs the cheap gate alone and says the override, and the second runs both and fails

  @CGPCH-B104 @unit-level
  Scenario: A changed file whose evidence held brings its dependents and climbs no further
    Given fmt.go, screen.go depending on it and top.go on the screen, committed
    When fmt.go changes only a comment, and then its code
    Then the first check confronts two nodes, and the second three

  @CGPCH-B105 @unit-level
  Scenario: A folder after the flags names the governed files it holds
    Given a map with src/a.go, src/b.go and other/c.go
    When the check is given the folder src
    Then it confronts two files

  @CGPCH-B106 @unit-level
  Scenario: --base auto takes the base the branch left
    Given develop at the first commit, production one commit ahead, and hotfix/x off production with two commits
    And a flow where review, production and develop all take hotfix/*
    When the check runs with "--base auto" on hotfix/x
    Then it takes production, says it is the one the branch left, and judges the two files the hotfix changed

  @CGPCH-B107 @unit-level
  Scenario: --base auto takes the base the pull request names
    Given the same repository, in a pull request into develop
    When the base is resolved with "--base auto", and then with "--base HEAD~1"
    Then the first brings production's file too, and the second only the last commit's

  @CGPCH-B108 @unit-level
  Scenario: A branch the flow sends nowhere is judged by its last commit
    Given the same repository
    When the base of chore/y is resolved with "--base auto"
    Then only the last commit's file is judged, and the warning names chore/y

  @CGPCH-E10 @unit-level
  Scenario: --base with another scope, or a base the clone lacks, is refused
    Given the same repository
    When the check runs with "--base auto --changed a.go", and the base nowhere is resolved
    Then both are refused, the second asking for fetch-depth: 0

  @CGPCH-B109 @unit-level
  Scenario: With fail-fast, the gates run cheapest group first and stop at the first group that blocks
    Given an own check, a tool, a slow tool and a slow own check
    When they are grouped, run with a blocking own failure, with one that informs, and without fail-fast
    Then the groups are the own check, the tool, the slow two; the blocking failure stops the run naming the three left, the informing one does not, and without the flag all run

  @CGPCH-B110 @unit-level
  Scenario: The check says the resources past a declared limit
    Given a project whose saved disk measure has an output over its limit, and one with nothing past
    When the resource lines are asked
    Then the first says the output with where to look, and the second says nothing

  @CGPCH-B114 @unit-level
  Scenario: Each gate's outcome is published as a commit status
    Given a check report with a passing gate and a failing blocking one, and a forge that takes statuses
    When the statuses are published on a commit
    Then each gate and the check as a whole are posted, the failing one and the check as failure

  @CGPCH-B115 @unit-level
  Scenario: The CI's result read back as the last check
    Given a commit whose statuses the CI published, one gate failing, and a commit with none
    When the last check is read from the CI for each
    Then the first lists the gates with their counts, not passed, source ci, and the second exits 4

  @CGPCH-B113 @unit-level
  Scenario: A changed guide's judgments are queued a batch at a time
    Given a judgment batch of 2 and a gate whose guide changed, asking four targets again, and one target that changed
    When the check queues the judgments
    Then the first two re-asked targets and the changed one are queued, and two wait for a later check

  @CGPCH-B112 @unit-level
  Scenario: The last check is kept and read without running the gates
    Given a repository where a check ran over its whole scope
    When the last check is read as JSON, as a summary, and for the changed scope no check ran
    Then the JSON holds the report with when it ran, the commit and the branch, the summary names them, and the changed scope exits 4 saying how to make one

  @CGPCH-B111 @unit-level
  Scenario: An incremental check is barred only by its own targets' judgments
    Given a queue with judgments for a confronted target and for one an earlier sweep left
    When the pending judgments of the check are counted
    Then only the confronted target's judgment counts

  @CGPCH-B116 @unit-level
  Scenario: The scope of many changed files shares one selection
    Given a map whose changed module is stamped by a test
    When the scope of the change is resolved through the shared selection
    Then the test stamping the module is among the selected nodes, as when the file is resolved alone

  @CGPCH-B117 @unit-level
  Scenario: A CI note keeps the check's whole result, its findings capped per gate and the rest counted
    Given a check with three findings of one gate and one of another, and a cap of two
    When its note is made
    Then it keeps two and one, counts the one left out, and says the commit and the time

  @CGPCH-B118 @unit-level
  Scenario: --last --ci reads the CI's note of the commit first, findings included
    Given a CI clone that published a note with a divergence, and another clone of the same commit
    When the other clone reads the CI's last check as JSON
    Then it gets the note, the divergence included

  @CGPCH-B119 @unit-level
  Scenario: With a ledger, the note goes to it and is read from it, and origin holds none
    Given a project with a ledger apart, and a CI clone that published a note
    When another clone reads the CI's last check
    Then origin holds no note and the reader gets the ledger's, its finding included

  @CGPCH-B120 @unit-level
  Scenario: --as judges with another branch's gates, and --as base with the base's
    Given a branch whose override runs one gate, and a blocking gate that fails, off production
    When the check runs on the branch, then as production
    Then the first runs one gate, the second runs the failing one and bars

  @CGPCH-E12 @unit-level
  Scenario: --as base without --base is refused
    Given the same branch
    When the check runs with --as base and no --base
    Then it fails saying --as base needs --base

  @CGPCH-B121 @unit-level
  Scenario: --gate runs only the gates named, and lists their findings
    Given the same branch checked as production
    When the check runs with --gate flagged
    Then one gate runs and its finding is listed

  @CGPCH-E11 @unit-level
  Scenario: --gate naming no gate of the run is refused
    Given the same branch
    When the check runs with --gate nope
    Then it fails saying nope is no gate of this run

  @CGPCH-B122 @unit-level
  Scenario: --summary counts the findings by gate and by file instead of listing each
    Given two blocking findings in one file and seven informative ones in seven files
    When the summary is printed
    Then the blocking gate comes first with its file and count, the other with five files and how many more, the hint to list one gate, and no detail

  @CGPCH-B123 @unit-level
  Scenario: --only-blocking lists only what bars
    Given the same findings
    When the summary and the full report are printed with only-blocking
    Then neither shows the informative gate's findings

  @CGPCH-B124 @unit-level
  Scenario: --branch-waivers reads the waivers of every commit of the branch, not only the top one's
    Given the branch's first commit waives the failing gate and its top commit does not
    When the check runs as production, without and with --branch-waivers
    Then the first bars and the second passes

  @CGPCH-B125 @unit-level
  Scenario: ready judges what the branch changed with its target's gates, counted
    Given the same branch, then with the waiver taken out of its messages
    When ready runs with no target, then naming production
    Then the first passes with the gate waived over the two files changed, the second bars and counts the finding without listing it

  @CGPCH-B126 @unit-level
  Scenario: A check names where its result takes the work
    Given a journal whose last run was a test in the worker flow
    When a check bars
    Then it ends naming BARRED at WORKR-T07 and the move to WORKR-T08

  @CGPCH-B127 @unit-level
  Scenario: Only a blocking gate's pending judgment bars the commit
    Given pending judgments of a blocking gate and of a non-blocking gate
    When the ones that bar are taken
    Then only the blocking gate's remains

  @CGPCH-B128 @unit-level
  Scenario: A check with another branch's gates reports and stamps nothing
    Given a hotfix branch whose override runs one gate, and production that runs a failing gate too
    When the check runs as production, and then as the hotfix branch itself
    Then the first bars, says it records nothing and leaves the map as it was, and the second stamps the map

  @CGPCH-B129 @unit-level
  Scenario: check --changed alone checks what the worktree changed
    Given a clean repository
    When check runs with --changed alone
    Then it takes the worktree's changes, and with none it is refused saying to name the files

  @CGPCH-B130 @unit-level
  Scenario: The check shows what bars and counts the rest
    Given a project with one finding that bars and two that inform
    When the check runs, then with --full
    Then the screen lists the one that bars and counts the two by gate, the mirror ends with every finding, and --full lists them all

  @CGPCH-B131 @unit-level
  Scenario: The map and its signals among the files are skipped, even when only the index holds them
    Given a file of the project, the map and a signal delta that exists in no folder
    When the check runs with the three after --changed
    Then it is not refused for an argument that names no file

  @CGPCH-B132 @unit-level
  Scenario: Only the judgments the change made pending bar it
    Given a map at the base where a.spec.md holds its judgment and b.spec.md was never judged, and a change that touched c.spec.md
    When the pending judgments of a, b and c are split
    Then a and c bar the change, b is counted as pending before it
    And with a base whose map cannot be read all three bar

  @CGPCH-B133 @unit-level
  Scenario: The CI's result read is kept by commit, and given offline or when the forge does not answer, with when it was read
    Given the CI results of 25 commits read one after the other
    When the kept result of each is asked
    Then the last 20 are kept with when they were read; the 5 oldest are gone

  @CGPCH-B134 @unit-level
  Scenario: A judgment per edge queues the places to read
    Given a pending judgment of a gate that judges mentions, with the places to read
    When it is queued
    Then its task names the places
