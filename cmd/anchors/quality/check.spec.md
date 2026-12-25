<!-- @anchors
  code: CGPCH
  updated_at: 2026-12-25
  layer: comando
-->
# CheckGatePipeline — confronts the map's nodes against the declared gates, records the verdicts and reports the profile

> **Code**: `CGPCH`

## Overview

The check is the quality pipeline. It loads the configuration and the map, decides which nodes to confront
and which gates to charge, runs the gates, prints the verdict profile, records what it found, and exits 1 when
a blocking gate failed. Everything else in the project that says "passing" — the commit hooks through the
verify facade, the CI pipelines — goes through it.

The scope is either the full sweep or the impact path of the changed files: each file, what propagates from
it, what validates it, and the tests whose contract stamps point at it. A changed file the project does not
govern (it matches no layer, it is the Anchors record, it is a plan's progress companion) is answered with a
distinct not-governed code, so a hook can let a configuration-only commit through; a governed file that is not
yet in the map is an error, because outside the map no gate confronts it.

The gates charged are those of the requested phase and category, minus the slow ones when asked, minus those
that declared they skip the current perspective, minus those waived for this run with a written reason. The
deterministic mode drops the judgment gates, which a commit cannot wait for.

Recording is the loop from reporting to remembering: the confronted edges are stamped in the map, and —
depending on the workflow mode — blocking failures open violation issues, passes resolve them, open
decisions and assumed debts open in their own folders, and a full sweep closes the violations it no longer
reproduces. Judgments left pending become tasks in the local queue, and bar the incremental check of whoever
touched the file; in github mode the queue is the board, and the check instead prints a brief for the
reviewer.

The profile table is read by eye over dozens of gates, so its format is part of the behaviour: columns that
align, a drift column only when there is drift, the clean gates omitted on request but counted, the drift
listed in full on request and grouped by reason, a legend of the symbols used, and a last line that says what
is still open even when the check passes. Whether the time measurement per gate is printed is governed by the
timing-metrics flag's own spec; what the measurement shows is stated here.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the configuration | the project's configuration with at least one gate | no configuration, or no gate | this unit: it refuses (`CGPCH-E01`, `CGPCH-E02`) |
| the map | the project's map at its default path or the one given | no map | this unit: it refuses and points at the map build (`CGPCH-E03`) |
| the scope | the full sweep, or one or more changed paths, relative or absolute | neither; a path on neither disk nor map | this unit: it refuses (`CGPCH-E05`, `CGPCH-E07`) |
| the waivers | rule id and reason, from the flag, the environment or the commit message file | a waiver without a reason | this unit: it refuses (`CGPCH-E04`) |
| the phase and category | any declared phase or category, or none | a phase or category no gate declares | this unit: it says the slice is empty and runs nothing (`CGPCH-B07`) |

## Effects

### Scope — which nodes are confronted

| Effect | Description |
| --- | --- |
| `CGPCH-B01` | With the full-sweep flag, every node of the map is confronted, and the header names the scope, the number of nodes and of gates. |
| `CGPCH-B02` | With changed files, the check confronts the union of their impact paths — each file, what propagates from it and what validates it — and no node off those paths. |
| `CGPCH-B03` | The tests whose contract stamps point at a changed file enter that file's impact path; tests with no stamp on it do not. |
| `CGPCH-B70` | The other pieces of a changed file's unit enter its impact path by name, whether or not the map links them: spec, feature, code and test, the test named with the Go suffix or the TypeScript one, and the code with the changed file's own extension. |
| `CGPCH-B04` | Changed paths are compared in the map's form: relative to the root, cleaned, with forward slashes, whether the caller passed them absolute or relative. |
| `CGPCH-B05` | A changed file is not governed when it matches no layer, or when it lies under a directory the scan ignores, such as the issues folder that holds the Anchors record. |
| `CGPCH-B06` | In a batch of changed files, the not-governed ones are dropped and the rest confronted; when every file is not governed, the answer is not-governed, naming the first file and counting the others. |
| `CGPCH-B67` | A plan's progress companion is not governed, while the plan beside it stays governed. |
| `CGPCH-B106` | With `--base auto`, the files are those the branch changed since it left its base: the bases the `branch_flow` sends the branch to (BFSBR-B04), taken from origin, else as is; of several, the one it left — the fewest commits since the merge base —, said with the others. The branch is `--head`, else `$GITHUB_HEAD_REF`, `$GITHUB_REF_NAME`, the branch checked out. The files are the merge base's diff to HEAD, deletions left out; a change is measured from the merge base, and the waivers are those the branch's commits wrote, unless `--commit-msg` names a message. (`scopeFromBase`) |
| `CGPCH-B107` | `--base auto` in a pull request takes the base it names (`$GITHUB_BASE_REF`); a ref given to `--base` is taken as is, else from origin. Nothing changed since the base is said, and nothing is judged. |
| `CGPCH-B108` | A branch the flow sends nowhere is judged by its last commit, with a warning that names the branch and asks for `--base <branch>`. |
| `CGPCH-B109` | With `--fail-fast`, the gates run in groups, cheapest first — Anchors' own checks, then the tools of no declared cost, then those declared `cost: slow` —, and the first group with a result that blocks ends the run, saying how many gates it left unrun; a failure that only informs does not stop it, and without the flag every gate runs at once. (`gateGroups`, `runGates`) |
| `CGPCH-B110` | Outside the commit hook, the check says each limit the project declared that its disk — from the saved measure and the free space read now — or its watched processes, past their age, are past, a line each with where to look; it measures nothing. (`resourceLines`) |
| `CGPCH-B111` | An incremental check is barred only by the judgments awaiting a verdict for the targets it confronted; the ones earlier runs or a full sweep queued stay in the queue, listed by `judge --pending`, and bar no commit that did not touch them. (`queuedJudgmentsOf`) |
| `CGPCH-B112` | Every check that runs its gates keeps its result as the last of its scope — the `anchors.check/v1` report plus `checked_at`, the full `commit` and the `branch` —, and `--last` (`all` by default, or `=changed`) prints it without running a gate: the JSON as kept with `--json`, a summary line without; with none kept it says how to make one and exits 4. (`keepLastCheck`, `printLastCheck`) |
| `CGPCH-B113` | Judgments asked again only because their ruler changed are queued at most `judgment_batch` per gate per check, the first by target; the rest wait for a later check, and the check says how many wait and how to change the batch. Judgments asked because the target changed are always queued. (`heldRejudgments`, `enqueueJudgmentsBatched`) |
| `CGPCH-B114` | `--publish` posts each gate's outcome, and the check's as a whole (`check`), as commit statuses on `--sha` or HEAD, where `publish:` or the CI's environment says (CMSTC); a failure to post is said and changes no verdict. (`publishStatuses`, `gitHead`) |
| `CGPCH-B115` | `--last --ci` reads the statuses the CI published for this commit — the latest of each gate, its counts read back, passed while none failed and the check's own passed — and prints them as the last check, `source: ci`; with none published it says so and exits 4. (`printCICheck`, `repoFromRemote`) |
| `CGPCH-B116` | The scope of many changed files is resolved over one index of the map's edges, one index of the tests' stamps and one reader of the base, built once for all of them, and selects the same nodes as each file resolved alone. Built per file, the selection grew with the change times the map: 18 minutes over 4,600 files of a large project, before any gate ran. (`selection`, `newSelection`) |

### Gate selection — which gates are charged

| Effect | Description |
| --- | --- |
| `CGPCH-B07` | Only the gates of the requested phase and category are charged; when none is left, the check says so and runs nothing. |
| `CGPCH-B89` | A check with no phase leaves out a gate declared for `manual` alone (CNFGO-B20): it runs, and a judgment gate queues its questions, only under `--phase manual`. |
| `CGPCH-B90` | After the table, the check says how many targets of its scope are to review (RVDUR-B01), as a line of its own that informs and never blocks, and says nothing when none is due. |
| `CGPCH-B91` | A full sweep names, in one line, the catalog gates that cover the declared layers and are not declared, at most six by name, and points to the doctor; with none it says nothing. |
| `CGPCH-B93` | The catalog line leaves out a gate whose premise the project has not declared: declared, it would only wait. |
| `CGPCH-B94` | `check --fix` carries, in the map, the evidence of each file its repairs changed to the file's new content — the repairs write comments, and prove nothing new —, with the declaration on the node; the line-level signals (coverage, mutation) go only when the repair moved no line. (`keepFixedEvidence`) |
| `CGPCH-B95` | Anchors' own files — the map, its signals file and `anchors.progress.md` — in a change are not confronted and not said to be outside the Structure: a change of only them reads as Anchors' own files with nothing to confront (still exit 3, so the hook passes it); the progress file is read, and one edited by hand, or a demand whose plan is gone or developed by another, is a warning that does not fail. |
| `CGPCH-B96` | After the findings, one line points to `anchors guide gates <gate>`, named after the first finding, for what a gate measures and the ways out of its failure; with no finding there is no such line. |
| `CGPCH-B97` | With `--show-skips`, every indeterminate (`~`) of the scan is listed, whatever its size: by gate, then by reason — the first line of the gate's message, the commonest first, with its count —, then the address of each target; a Skip with no message is listed under a reason of its own. Without the flag, the reasons are shown only for a small scan, as before. (`printSkips`) |
| `CGPCH-B98` | In a scan that is not the full one, the warning names only a gate no node of the MAP reaches by its kinds and tags: a gate with no target in the cut — one whose `requires` asks a mark no changed file carries — reaches nodes of the map, and is not said to have nothing to measure. (`warnGatesWithoutTarget`, `gate.MatchesShape`) |
| `CGPCH-B99` | The pieces of a changed file's unit are named by its unit's layer — the one a spec's header declares —, so a `derived.overrides` of that layer brings the pieces it puts elsewhere; `deliver` and `watch` look for a unit's pieces by the same layer. |
| `CGPCH-B100` | Awaited decisions show apart from the divergences: a ⏸ column in the table of gates, a line in the legend, a list after the findings — each with what it does, the gate, the target and its detail, where who decides is named —, and a line under the verdict counting them. (`printAwaiting`) |
| `CGPCH-B101` | The arguments after the flags are files, and join `--changed` as the comma would: `--changed a b c` judges the three. (`positionalFiles`) |
| `CGPCH-B102` | After the report, the check says each waiver restricted to a target that spared nothing: the targets that passed without it, or that it names no target this check confronts. It informs and blocks nothing. (`printIdleWaivers`) |
| `CGPCH-B103` | The check takes the override of the branch it confronts (BROVB) — `$ANCHORS_BRANCH`, else a pull request's base (`$GITHUB_BASE_REF`), else the branch pushed (`$GITHUB_REF_NAME`), else the branch checked out — before the phase's filter, and says, under its header, the branch, the pattern and how many of the declared gates run; the gates it leaves out are still declared for the catalog's tips. A pull request is confronted by its base's gates, never its head's. (`RunBranch`) |
| `CGPCH-B104` | `--changed` measures each changed file from HEAD — the pre-push hook, from the remote's tip —: one whose evidence, read as the gates read it and at the base, is the same brings its direct dependents into the scope and climbs no further (IMANM-B11); one new to the base, unreadable, or whose evidence changed brings every dependent, as before. (`evidenceHeld`) |
| `CGPCH-B105` | A folder after the flags names the governed files it holds — the map's files inside it (CMCLC-B11) —, and the check confronts them as if each were named. (`positionalFiles`) |
| `CGPCH-B92` | A gate the project declares counts as declared in the catalog line and the governance tips even when this run leaves it out — `when: [manual]`, `skip_on`, another phase. |
| `CGPCH-B08` | A gate that declares no perspective to skip runs both on the full sweep and on changed files. |
| `CGPCH-B09` | A gate that declares it skips the change perspective is not charged on changed files and is charged on the full sweep. |
| `CGPCH-B10` | A gate that declares it skips the full-sweep perspective is charged on changed files and not on the full sweep. |
| `CGPCH-B11` | A gate that declares both perspectives to skip is charged in neither. |
| `CGPCH-B12` | A skip marker with a reason in the commit message file waives that gate for this run. |
| `CGPCH-B13` | A waiver given through the environment, as the git hook passes it, drops that gate and prints it with its reason. |
| `CGPCH-B14` | With the deterministic flag the judgment gates are dropped; when only judgment gates are declared, the check says there is no deterministic gate and runs nothing. |

### Recording — stamps and issues

| Effect | Description |
| --- | --- |
| `CGPCH-B15` | Whether the check writes issues depends on the mode: always in local mode; in github mode only in CI or when asked to record issues; in manual mode only when asked. |
| `CGPCH-B16` | The edges the check confronted are stamped in the map at the current revisions of their ends. |
| `CGPCH-B17` | With the no-record flag the check neither stamps the map nor writes issues: it only reports. |
| `CGPCH-B18` | A blocking failure opens a violation issue only when issues are on; the map is stamped either way. |
| `CGPCH-B19` | A pass resolves the open issue of the same gate and target; a pending open decision opens a user-owned decision in todo and is resolved by its own kind when the gate passes; an assumed debt opens in the future folder; a plain pending opens nothing. |
| `CGPCH-B20` | A full check closes the open violations it did not reproduce; an incremental check leaves them alone. |
| `CGPCH-B72` | When the stamps or the issues cannot be written, the check warns on the error output and still prints the verdict; a record that succeeds raises no warning. |
| `CGPCH-B75` | When issues are off, the record says why no issue was written: the manual mode, or a local run that leaves the board issues to CI. |
| `CGPCH-B76` | In github mode the recorded issues go to the board, never to the local issue folders. |
| `CGPCH-B77` | The record summary counts the edges stamped, the issues opened, open decisions included, and the issues resolved, closed decisions and reconciled violations included; the reconciled violations and the assumed debts get a line of their own only when there are any. |

### Judgment — the queue and the brief

| Effect | Description |
| --- | --- |
| `CGPCH-B21` | In the local modes, each target a judgment gate left pending becomes one judge task in the queue, named after the gate and the target. |
| `CGPCH-B69` | A judge task is of the judgment kind and suggests the review stage, a verb the work command composes; its reason names the command that records the verdict with the task's own gate, and the guide and question when the gate declares them. A queued task with the legacy judge verb still counts as a judgment. |
| `CGPCH-B22` | Judgments of blocking gates waiting in the queue bar an incremental check with exit 1, and never the full sweep. |
| `CGPCH-B73` | After recording, the check says how many judge tasks this run queued, and says nothing when it queued none. |
| `CGPCH-B23` | On a full sweep, a judge task that came from the check, for a gate that ran, whose target this run did not enqueue, is dropped from the queue, and so is one of the check for a gate the configuration no longer declares — read before the run's gate filters, so a gate `--gate` left out is still declared —; tasks of another origin stay. |
| `CGPCH-B68` | A judge task is read back as the gate whose name and the task's target rebuild its exact name, so a gate whose name prefixes another's never takes the other's tasks. |
| `CGPCH-B24` | The drop of stale judge tasks happens only on the full sweep; an incremental check keeps the judge tasks of the targets it did not look at. |
| `CGPCH-B25` | In github mode the check prints the judgment brief even without recording, and queues no judgment locally: the queue there is the board. |
| `CGPCH-B26` | The judgment brief names every target awaiting judgment. |
| `CGPCH-B27` | The judgment brief carries each gate's question and the guide where its ruler is — a guide read from a URL named by the URL that answered, its `{{branch}}` resolved (PTRFS). |
| `CGPCH-B28` | The judgment brief groups the targets by gate, so each question is asked once. |
| `CGPCH-B29` | The judgment brief says the pipeline does not judge and points at the review checklist item. |
| `CGPCH-B30` | The judgment brief lists at most ten targets per gate and counts the rest. |
| `CGPCH-B71` | The judgment brief is printed only when some target awaits judgment. |

### Warnings that do not bar

| Effect | Description |
| --- | --- |
| `CGPCH-B31` | Governed files the map does not hold are warned about as a stale map, measured by content, never by file times. |
| `CGPCH-B32` | On an incremental check, the map nodes whose content moved since the map build are warned about on the error output, the first three named; the full sweep does not warn. |
| `CGPCH-B33` | When the map was written by another version than the running binary, a warning names both versions and says to rebuild the map. |
| `CGPCH-B34` | A map that does not record which version wrote it raises no version warning. |
| `CGPCH-B35` | A declared gate that no node reached is named in a warning instead of vanishing from the table, with the kinds it confronts and the tags a node must carry — its own, or those it inherits from the catalog. |
| `CGPCH-B36` | The local backlog is printed on the full sweep of a mode other than github, and never on an incremental check. |
| `CGPCH-B37` | The governance tips are printed on the full sweep only, with the pointer to the doctor. |
| `CGPCH-B74` | When there is no governance tip to give, the full sweep prints neither a tip nor the pointer to the doctor. |

### The mirror and the exit

| Effect | Description |
| --- | --- |
| `CGPCH-B38` | The report is mirrored to a file under the project's work folder, and the check says where. |
| `CGPCH-B39` | A blocking failure ends the check with exit 1, after the mirror has received the end of the report. |

### The profile table

| Effect | Description |
| --- | --- |
| `CGPCH-B40` | The gate-name column is as wide as the longest name, with a floor of 18. |
| `CGPCH-B41` | Each counter column has its own width, that of its largest number. |
| `CGPCH-B42` | The pass, fail, skip and judgment columns are at least 1 wide; the drift column is 0 wide when no gate has drift. |
| `CGPCH-B43` | When no gate has drift, the drift column and its separator are absent from every line. |
| `CGPCH-B78` | A gate's indeterminate counter (`~`) is its skipped results and its pending items with no reason; its divergences (`⚠`) and its pending items with a reason (`?`) each have a column of their own. |
| `CGPCH-B44` | An empty drift cell is as many terminal columns wide as a filled one: the symbol plus the digits. |
| `CGPCH-B45` | A gate is clean when it has no failure, no drift, nothing skipped or pending and nothing awaiting judgment. |
| `CGPCH-B46` | By default every gate appears in the table, clean or not. |
| `CGPCH-B47` | With only-issues the clean gates are omitted from the table and counted in a footer line. |
| `CGPCH-B48` | With show-drift every drift item is listed with its address, with no cap. |
| `CGPCH-B49` | The drift listing is not suppressed on a large scan, unlike the skip reasons. |
| `CGPCH-B50` | Without show-drift the drift is only counted in the table, never listed. |
| `CGPCH-B51` | On a scan of at most forty results, the reason of each skip that has one is listed under the table. |
| `CGPCH-B52` | Above forty results the skip reasons are not listed; the counter is enough. |
| `CGPCH-B53` | The legend explains only the symbols the table used. |
| `CGPCH-B54` | In the drift listing, a reason shared by several targets is written once, followed by the count and one target per line. |
| `CGPCH-B55` | In the drift listing, targets with distinct reasons are listed one by one, each with its reason. |
| `CGPCH-B56` | The drift listing's heading counts the items and the gates they are in. |
| `CGPCH-B57` | The findings heading counts the findings it lists, split into failures and the divergences or pending items that bar, and into blocking and informative (the two splits add up to the listed count), then the divergences and pending items of the whole run, lists every finding that bars the promotion whatever its level, and says how to list the others. |
| `CGPCH-B82` | Under the findings heading each failure is listed with its blocking or informative mark, its gate and its target, and its detail indented below when it has one; with neither failure nor divergence there is no findings heading. |
| `CGPCH-B58` | The last line says what is still open even when the check passes: informative findings, pending items, confrontations that did not happen, or nothing; a failed check says how many blocking findings it has, from how many gates, each gate with its count (most first, five at most), and how many informative findings came with them. |
| `CGPCH-B83` | An informative gate that passed and failed nothing is named as ready to become blocking; when no gate is, nothing is said. |
| `CGPCH-B59` | A detail with occurrences joined by a semicolon and a space is printed one occurrence per line, every line indented. |
| `CGPCH-B60` | One separator is enough to break a detail. |
| `CGPCH-B61` | A detail with a single occurrence stays on one line. |
| `CGPCH-B62` | A semicolon with no space after it does not break a detail. |
| `CGPCH-B63` | A line longer than 110 characters that lists at least four comma-separated items, most of them without inner spaces, is broken one item per line. |
| `CGPCH-B64` | A short sentence with commas stays on one line. |
| `CGPCH-B65` | Long prose with commas is not broken, since its items carry spaces. |
| `CGPCH-B66` | A long list of paths joined by commas is broken. |

### The time measurement

| Effect | Description |
| --- | --- |
| `CGPCH-B79` | The time table counts each gate's targets over every verdict, as one target or as N targets with the numbers right-aligned to the widest, pads the gate names to the longest, and shows the worst target's time only for a gate with more than one target. |
| `CGPCH-B80` | The slowest targets are listed slowest first, and the list is left out when no target recorded any time. |
| `CGPCH-B84` | The check stamps the copy of the map it confronted, and carries only the stamps it changed to the map as it is on disk when it records, under the map's lock: what another process wrote meanwhile — an ingestion's signals, another stamp — is kept. |
| `CGPCH-B85` | With `--index` the gates read the project's files as the git index has them — what the commit records —, and a file counts as changed only by its staged changes; outside a repository it fails saying the index could not be read. |
| `CGPCH-B86` | `--index` with neither `--changed` nor `--all` judges the staged files — the same set `verify --staged` hands over —, and with nothing staged says so and succeeds. |
| `CGPCH-B87` | Under `--index` a file's date is judged by what the commit records, in every state: an edit left unstaged does not make it changed, a staged change with an old date fails whatever the tree holds, with `--changed` or `--all`, and in a project below the repository's top. |
| `CGPCH-B88` | Under `--index` the commit is judged with the commit's map — the one staged, when the index has one — and a node whose file the index does not have (untracked, or removed from the index) leaves the map with its edges, so no gate is asked about it and no impact reaches it. (`stagedMap`, `dropAbsentFromIndex`) |
| `CGPCH-B81` | Times are rounded to what a decision needs: to ten milliseconds from one second up, to a tenth of a millisecond from one millisecond up, and to the microsecond below. |
| `CGPCH-B117` | With `--publish` and `publish.notes` on, the check's whole result — the last check's shape, `source: ci`, the commit, every gate's counts and at most `note_findings` findings per gate, the rest counted in `findingsOmitted` — is kept as the commit's git note and pushed; a note that cannot be kept or pushed is said, with the permission the job needs, and changes no verdict. (`noteOf`, `publishNote`) |
| `CGPCH-B118` | `--last --ci` reads the CI's note of the commit first, fetched from origin, findings included; with none, or one it cannot read, it reads the statuses. (`ciNote`, `printCIResult`) |
| `CGPCH-B119` | With `ledger:`, the note goes to the ledger and `--last --ci` reads it from there; origin holds none. After the push the old notes are pruned as the ledger keeps them, and a prune that fails is said and changes nothing. (`publishNote`, `ciNote`) |
| `CGPCH-B120` | `--as <branch>` judges with that branch's gates — its `branch_overrides` entry, or none — instead of the branch the run would take (CGPCH-B103); with `--base`, `--as base` takes the base's name, without its remote. A feature branch whose override runs few gates is checked as the branch it merges into. |
| `CGPCH-B121` | `--gate <name>` (repeatable, by name or id) runs only those gates of the run's, and the report lists their findings in full. (`keepGates`) |
| `CGPCH-B122` | `--summary` counts the listed findings by gate — the ones that bar first, then by how many — and under each gate by file, the five with most and how many more, then says how to list one gate's findings in full and gives the verdict; no finding's detail is printed, and the notes past the verdict (gates to promote, gates with nothing to measure, reviews due) are left out. (`printSummary`, `printVerdict`) |
| `CGPCH-B123` | `--only-blocking` lists only the findings that bar, and in the table only the gates that have one; with `--summary` it counts only those. (`listedFindings`, `gateBlocks`) |
| `CGPCH-B124` | `--branch-waivers`, with no `--commit-msg` and no `--base`, reads the waivers of every commit the branch made since its base — the pull request's, else the branch_flow's —, not only the top one's: a merge on top of a pull request keeps what its commits waived. A base not found is said, and only the waivers given otherwise apply. The seeded CI workflow passes it. |
| `CGPCH-B125` | `anchors ready [target]` is the check of the merge, asked before it: what the branch changed since the target (the branch_flow's when none is named), with the target's gates, counted (`--summary`), deterministic, recording nothing. (`newReadyCmd`) |
| `CGPCH-B126` | In text, a check ends naming where its result takes the work in the process: the check action's result — 01 promotable, 02 barred, 03 judgment pending — from the steps the check is the work of, in the flow the work was last in, to the next step, and the command that gives its exits; with no flows or no move, nothing. (`printProcessAdvance`) |
| `CGPCH-B127` | An incremental check is barred only by the pending judgments of BLOCKING gates; a non-blocking gate's pending judgment waits in the queue and is counted, and bars nothing, as its failure would not. (`blockingJudged`) |
| `CGPCH-B132` | An incremental check is barred only by the pending judgments the change made pending: the target is a file it changed, or the judgment held in the map at the base (`HEAD`, or the `--base`) — its ruler not asked there — and holds no more. A judgment already pending at the base, on what the change reaches, bars nothing and is counted apart, `judge --pending` listing it; a base whose map cannot be read leaves every one barring. (`madePending`) |
| `CGPCH-B128` | A check run with `--as` another branch than the one checked out (`anchors ready` included) reports only, as `--no-record` does, and says so: the map keeps the stamps of the branch's own gates, and no issue or judgment task is written; `--as` the current branch records as a plain check. |
| `CGPCH-B129` | `check --changed` with no file checks the files the worktree changed against HEAD (CMCLC-B13); `--changed <files>` and the files after the flags read as before. |
| `CGPCH-B130` | By default the check is short: each finding that bars with its detail and the way to its gate's guide, the decisions awaited, one line counting the informative findings by gate (most first, four named), and the verdict. The mirror file ends with the full listing. `--full`, `--summary`, `--only-issues`, `--only-blocking`, `--show-drift`, `--show-skips`, `--gate` and `--json` print as they did. (`printShort`, `printInformativeCount`) |
| `CGPCH-B131` | Among the files after the flags, the map and its signals (`anchors.graph.yaml`, its signals file, a delta of its signals folder) are skipped, never refused and never judged: the pre-commit stages them apart, a delta then living in the index alone, and hands the staged list to the check. (`positionalFiles`) |
| `CGPCH-B133` | Each CI result `check --last --ci` reads is kept on this machine by commit (`.anchors/cache/check-ci.json`, the 20 latest commits read), with `readAt`, when it was read. `--offline` gives the kept one and asks the forge nothing — none kept exits 4, saying how to read it —; a forge that does not answer gives the kept one too, saying so on stderr; with none kept, the error. (`printCICheck`, `keepCIResult`, `keptCIResult`) |
| `CGPCH-B134` | A judgment task of a gate that judges per edge (`judges:`) carries the places to read again, so the judge reads what moved and not the whole file; the brief for the reviewer names them beside the target. (`enqueueJudgmentsBatched`, `printJudgmentBrief`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `CGPCH-I01` | The filtering axes are independent: declaring a perspective to skip does not change what phase, category or cost do. | filters a slow gate that skips the change perspective with and without skip-slow |
| `CGPCH-I02` | The version warning compares by equality, never by order: two different names always warn and two equal names never do. | computes the warning for equal and different version names |
| `CGPCH-I03` | The skip column sits in the same terminal column on every line of the table, with or without drift on that line. | prints a table with a drift line and a line without drift and measures the skip column in runes |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `CGPCH-X01` | The stale-map warnings never bar the check: they go to the output and the verdict is the gates'. | A stale map does not invalidate the work, only the picture the gates confront; barring there would stop someone from saving work in progress, which is exactly when the map goes stale. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CGPCH-E01` | The project has no configuration. | Error naming the configuration load. | Every gate, layer and mode comes from the configuration. |
| `CGPCH-E02` | The configuration declares no gate. | Error saying no gate is declared. | A check with no gate would pass having confronted nothing. |
| `CGPCH-E03` | The map does not exist or cannot be read. | Error pointing at `anchors map build`. | The gates confront the map's nodes; without it there is nothing to confront. |
| `CGPCH-E04` | A waiver, from the flag, the environment or the commit message, has no reason. | Error "invalid --skip-rule" explaining the reason is mandatory. | A waiver without a written reason cannot be told from someone dodging a gate that found a defect. |
| `CGPCH-E05` | Neither changed files nor the full sweep is asked for. | Error asking for one of the two. | There is no default scope: guessing one would confront either too little or everything. |
| `CGPCH-E06` | A changed file is governed by a layer but is not in the map. | Error saying the file is GOVERNED and to run the map build first. | Outside the map no gate confronts it: a new governed file would pass with no spec, feature or test. |
| `CGPCH-E07` | A changed path exists neither on disk nor in the map. | Error asking to check the path. | A typo must not become "not governed" and let the hook continue in silence. |
| `CGPCH-E08` | A judgment gate's guide is a URL that answers nothing (PTRFS-E01). | Error naming the gate and the URLs tried, before any gate runs. | A judgment pointed at no ruler would be answered from nothing. |
| `CGPCH-E09` | An argument after the flags names no file of the project — from the root or from where the command runs. | Error before anything runs, naming the arguments. | A file asked for and dropped would be judged by nobody, and the check would read green over files it never read (measured on a project: 1 of 1728). |
| `CGPCH-E10` | `--base` beside `--changed`, `--all`, `--index` or files after the flags; or a base the clone has neither as given nor under origin, or with no commit in common with HEAD. | Error before any gate runs; the second names the ref and asks for the history (`fetch-depth: 0`). | Two scopes would judge neither, and a shallow clone measured from nothing would read green. |
| `CGPCH-E11` | `--gate` names no gate of the run. | Error before any gate runs, naming it and pointing to `anchors guide gates`. | A filter that matched nothing would run nothing and read green. |
| `CGPCH-E12` | `--as base` without `--base`. | Error before any gate runs, saying to pass `--base` or name the branch. | With no base there is no base's branch to judge as. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
