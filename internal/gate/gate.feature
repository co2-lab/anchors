# language: en
# @anchors
#   code: GTFTG
#   ref: GTENG
#   updated_at: 2026-12-25
#   layer: feature

@GTENG
Feature: GateEngine — which gates reach which node, and what the run concludes

  @GTENG-B01 @unit-level
  Scenario: A gate reaches only the kinds it declares
    Given a gate declaring two kinds of node
    When a node of a declared kind and one of another kind are routed
    Then the first is reached and the second is not

  @GTENG-B02 @unit-level
  Scenario: A gate that names labels reaches only the nodes carrying one
    Given a gate naming a label
    When a node carrying that label and one carrying another are routed
    Then only the one carrying the named label is reached

  @GTENG-B03 @unit-level
  Scenario: One excluded label is enough to keep a node out
    Given a gate excluding two labels
    When nodes carrying each of them, and one carrying neither, are routed
    Then the two carrying an excluded label stay out and the third is still charged

  @GTENG-B04 @unit-level
  Scenario: Exclusion wins over the positive label filter
    Given a gate that both names a label and excludes another
    When a node carrying both is routed
    Then it stays out, because layers carry transversal labels and declaring the
      exception must have effect exactly where it matters

  @GTENG-B05 @unit-level
  Scenario: A gate demanding a mark reaches only the targets that carry it
    Given a gate demanding a mark in the target's text
    When a target carrying the mark and one without it are routed
    Then only the first is reached, because otherwise the pending counter would measure
      the size of the project instead of the work

  @GTENG-B06 @unit-level
  Scenario: An unreadable target does not apply
    Given a gate demanding a mark in the target's text
    And a target whose file cannot be read
    When it is routed
    Then it is not reached, because charging blind against unknown content is worse
      than not charging

  @GTENG-B07 @unit-level
  Scenario: A gate with no applicable target does not run at all
    Given a whole-project gate and a slice holding no node it declares
    When the run confronts the slice
    Then the gate produces no verdict, so a commit touching one document does not fire
      a whole-project check

  @GTENG-B08 @unit-level
  Scenario: A gate whose required binary is absent steps aside
    Given a gate requiring a binary that is not installed
    When the run confronts an applicable node
    Then it returns Skip naming the missing binary, because the gate did not measure
      and what is missing is the tool

  @GTENG-B09 @unit-level
  Scenario: A waiver by target spares one node and confronts the rest
    Given a waiver naming one artifact code with a written reason
    And two applicable nodes, one of them that code
    When the run confronts both
    Then the named one returns Skip carrying the reason and the other is still confronted
    And a waiver naming a file's own code spares it as one naming its unit's code does

  @GTENG-B10 @unit-level
  Scenario: An aggregate gate runs once and reports against the scope
    Given a gate of whole-project scope and several applicable nodes
    When the run confronts them
    Then exactly one verdict comes back, and its target names the scope rather than
      one of the files

  @GTENG-B11 @unit-level
  Scenario: A judgment gate asks for judgment when nothing has answered it
    Given a gate declared as judged by an intelligence, and no stamp in the map
    When the run confronts an applicable node
    Then it emits a request for judgment rather than computing a verdict

  @GTENG-B12 @unit-level
  Scenario: A judgment gate reads the stamp an earlier judgement left
    Given a map carrying a recorded judgement for this gate and this node
    When the run confronts it
    Then the recorded answer becomes the verdict, so work already done stops being
      invisible and the pending counter can come down

  @GTENG-B13 @unit-level
  Scenario: A judgement recorded as waived becomes Skip and never Pass
    Given a map carrying a judgement recorded as waived for this node
    When the run confronts it
    Then it returns Skip, because the gate did not measure and Pass would assert an
      approval nobody gave

  @GTENG-B14 @unit-level
  Scenario: A gate declaring neither a command nor a check is undetermined
    Given a gate that declares no way of answering
    When the run confronts an applicable node
    Then it returns Pending naming the omission, rather than passing in silence

  @GTENG-B15 @unit-level
  Scenario: Each verdict level does what the gate's severity says
    Given an open decision, a pending item, and a divergence the project declared, from a blocking gate
    When the gate declares no severity, then divergence and pending block, then pending ignore
    Then first none bars, then the open decision and the pending item bar and the declared one never does, then the pending item is ignored

  @GTENG-B16 @unit-level
  Scenario: Only the obligations gate produces assumed debt
    Given a pending verdict from the obligations gate and one from another gate
    When each is produced
    Then only the first is marked as debt and carries its deadline into the record

  @GTENG-B17 @unit-level
  Scenario: The engine reconfigures the code grammar before running anything
    Given a project declaring a rule-type letter outside the canonical vocabulary
    When the run starts
    Then the grammar already recognises that letter, because a gate reading the old
      vocabulary reports green over what it never looked at

  @GTENG-B18 @unit-level
  Scenario: The plain entry point runs with the map and no Structure
    Given gates, nodes and a map, and no Structure at all
    When the plain entry point is called
    Then the gates run, and the absence of a Structure is read as no mapping declared

  @GTENG-B19 @unit-level
  Scenario: The entry point that carries the Structure hands it to the checkers
    Given gates, nodes, a map and a loaded Structure
    When the entry point carrying the Structure is called
    Then the relational checkers receive it, because the regimes and the surfaces of
      the unit are declared there

  @GTENG-B20 @unit-level
  Scenario: The entry point that knows the sweep kind honours the full-sweep scope
    Given a gate declaring one scope for a cut and another for the whole project
    When the entry point is called once for a cut and once for a full sweep
    Then the scope reported differs between the two, because a gate able to sweep on
      its own should run once instead of receiving thousands of targets in batches

  @GTENG-B21 @unit-level
  Scenario: The entry point that honours a waiver by target keeps the gate running
    Given a waiver restricted to one artifact code
    When the entry point that honours it is called over several nodes
    Then the gate produces a verdict for every node, one of them spared

  @GTENG-B22 @unit-level
  Scenario: A vendored file is out of every internal ruler and still reached by an external command
    Given a pipeline Anchors seeded, still carrying its template marker
    When an internal ruler and an external command are routed
    Then the internal ruler does not reach it
    And the external command does

  @GTENG-B23 @unit-level
  Scenario: A gate declared with run executes the custom runner even when canonical specifies check
    Given a canonical gate declaring check
    When a project gate declares run
    Then the custom runner executes rather than the canonical check


  @GTENG-I01 @unit-level
  Scenario: A waiver by target never removes the gate from the list
    Given a waiver naming one of two applicable nodes
    When the run confronts both
    Then the unnamed one still receives a real verdict, because removing the gate would
      erase the ruler for the whole repository and let a defect elsewhere pass along

  @GTENG-I02 @unit-level
  Scenario: Stepping aside, not measuring and failing are three different answers
    Given a gate whose tool is missing and a gate that measured and found a defect
    When both run
    Then their verdicts differ, because each says something the others do not: the gate
      does not apply, the gate could not measure, the target failed

  @GTENG-I03 @unit-level
  Scenario: A waived target leaves the failure tally without leaving the report
    Given a waiver naming a target with a written reason
    When the run confronts it
    Then the verdict carries that reason in its detail, because silence is the
      difference between waiving and hiding

  @GTENG-I04 @unit-level
  Scenario: The reported target of an aggregate gate is the scope
    Given an aggregate gate and several applicable files
    When the run confronts them
    Then the verdict names the scope, because blaming one of many files for an answer
      about the set would be a statement the engine cannot support

  @GTENG-X01 @unit-level
  Scenario: The engine does not decide whether a target is correct
    Given a gate whose checker always approves and a target a reviewer would fail
    When the run confronts it
    Then the verdict is the checker's, because an engine that judged would give the
      same defect two owners

  @GTENG-X02 @unit-level
  Scenario: The engine does not compute the verdict of a judgment gate
    Given a judgment gate and a node whose content plainly answers the question
    When the run confronts it with no stamp recorded
    Then it still asks for judgment, because all the engine knows is whether somebody
      already answered

  @GTENG-X03 @unit-level
  Scenario: The engine invents neither a map nor a Structure nor a waiver
    Given gates and nodes, and no map, no Structure and no waiver
    When the run confronts the nodes
    Then it runs on what it received, because fabricating any of them would answer
      about a project state that does not exist

  @GTENG-B24 @unit-level
  Scenario: A target declared with nothing to measure is skipped with its reason
    Given a gate whose no_signal declares a file with a reason
    When the gate runs on that file and on another
    Then the declared file is skipped naming the reason, and the other is checked

  @GTENG-B25 @unit-level
  Scenario: The gate's reach is offered to the runs that choose what to measure
    Given a gate on code excluding the label resource, and nodes of each case
    When each node is asked about through Applies
    Then code without the label is reached, and a spec or a code node with the label is not

  @GTENG-B26 @unit-level
  Scenario: The gates read files from the source set
    Given a source that answers another text than the tree
    When a gate reads a file with the source set, and after restoring it
    Then it reads the source's text, then the tree's

  @GTENG-B27 @unit-level
  Scenario: The gates ask whether a file changed through the source set
    Given a file dated at its last commit and edited in the tree
    When updated-at-current confronts it asking the tree, and asking a source that sees no change
    Then the first fails for an edit not dated today, and the second passes

  @GTENG-B28 @unit-level
  Scenario: A gate that breaks fails its target and the check goes on
    Given a gate whose check breaks on one target, next to a gate that measures
    When the gates run
    Then the broken one fails that target saying it broke, and the other one is measured

  @GTENG-I05 @unit-level
  Scenario: Under an index source no gate reads the tree
    Given a project whose index holds one content, and every registered internal checker
    When each runs with the tree full of other text, and again with the tree equal to the index
    Then no verdict moves between the two runs

  @GTENG-B29 @unit-level
  Scenario: A gate presupposing an undeclared field asks nothing
    Given a judgment gate that presupposes derived.mock_detect
    When it is run over a test with no mock_detect declared
    Then it is Pending naming derived.mock_detect, and no judgment is asked
    And with mock_detect in dialect.opt_out it is Skip
    And with mock_detect declared it awaits its judgment

  @GTENG-B30 @unit-level
  Scenario: Git is read once per run, and forgotten when the run writes files
    Given a committed spec whose header date is its commit day
    When updated-at confronts it, the spec is then edited with today's date, and the run forgets what it read
    Then it passes, keeps the first answer until the run forgets, and then passes on today's date

  @GTENG-B31 @unit-level
  Scenario: A run reads each file once, and again after a tool
    Given a run that has read a project file, changed since on disk
    When it is read again, again after a tool ran, and after the run ended
    Then the first read answers twice with a copy each time, and the later reads see the change

  @GTENG-B32 @unit-level
  Scenario: The gates run side by side, and one after another when asked
    Given two tools that pass only while the other runs, an exclusive tool that passes only after both ended, and a gate Anchors answers itself
    When the run confronts them, and again with the run made sequential
    Then all pass in parallel with the results in the order of the gates, and sequentially the two tools fail

  @GTENG-B33 @unit-level
  Scenario: A gate's shape is answered without reading the node
    Given a gate on specs that requires a mark, a spec without the mark, and a feature
    When its shape and its application are asked of each
    Then the spec matches the shape and the gate does not apply to it, and the feature matches neither

  @GTENG-B34 @unit-level
  Scenario: A target older than the legacy cutoff answers with the legacy severity
    Given a blocking gate whose legacy informs failures before a date, a file last committed before it, and one committed after
    When the gate fails on both, and again with the old file edited and uncommitted
    Then the old file's failure informs and the new one's blocks, and the edited old file's blocks

  @GTENG-B44 @unit-level
  Scenario: A tool that exits 77 measured nothing: a skip, kept in no cache
    Given a project-scope gate keeping its verdict, whose tool says it is not installed and exits 77
    When it runs twice, and tools exiting 0 and 1 run
    Then it is a skip saying why both times, its tool running each time; exit 0 is a pass and 1 a failure

  @GTENG-B45 @unit-level
  Scenario: A project run is keyed on every node the gate applies to, not on the change's slice
    Given a project-scope gate keeping its verdict, and a map of two code files
    When it runs over one, then over both, then over one again after the other changed
    Then the second run replays the first, and the third runs the tool again

  @GTENG-B47 @unit-level
  Scenario: A judgment given against another ruler is asked again
    Given a target judged by a judgment gate against a ruler, with the target unchanged
    When the gate runs with the ruler of that judgment, and with the guide changed
    Then the first returns the judgment, and the second awaits judgment saying the ruler changed

  @GTENG-B46 @unit-level
  Scenario: A batch tool runs only over the files it has not passed as they are
    Given a batch gate keeping its pass per file over a config file, and two files
    When it runs over both, then with one edited, then unchanged, then with a failing file, then after the config changes
    Then the tool gets both, then only the edited one, then none, then the failing one again each time, then both

  @GTENG-B43 @unit-level
  Scenario: A tool that reads only its inputs is keyed on them
    Given a project-scope gate keeping its tool's verdict over a lockfile, with inputs_only, in a repository
    When the run is made, then with a target edited, then with other targets, then with the lockfile changed, and a node-scope gate declares inputs_only
    Then the tool runs once for the first three, again after the lockfile changes, and the node-scope gate is refused

  @GTENG-B35 @unit-level
  Scenario: A tool is not run again over the same inputs
    Given a gate keeping its tool's verdict over a config file, in a repository
    When the run is made twice, after the config changes, with a failure, in a CI, and with the cache off
    Then the tool runs once for the first two, again after the change, every time for a failure, in a CI and with the cache off, and the kept verdict says so

  @GTENG-B36 @unit-level
  Scenario: An external file — a guide read from a URL — is out of every gate
    Given a guide read from a URL and a guide of the project
    When an internal ruler and an external command ask whether they apply
    Then neither applies to the external guide, and the local one is still confronted

  @GTENG-B37 @unit-level
  Scenario: Past the legacy deadline, every target answers with the gate's own severity
    Given a blocking gate whose legacy informs failures before a date, until a deadline, and a file last committed before the date
    When the gate fails on it the day before the deadline and on the deadline
    Then the day before it informs, saying until when, and on the deadline it blocks

  @GTENG-B38 @unit-level
  Scenario: An awaited decision has its own level, bars where the gate bars, and counts apart
    Given a blocking gate whose open decision and declared rule both await a decision
    When the gate runs, and again with awaiting lowered to inform
    Then the open decision bars, the declared rule informs, both count as awaiting and not divergence, and lowered both are listed without barring

  @GTENG-B39 @unit-level
  Scenario: A tool over the whole project or a batch holds a lease of the load queue while it runs, at the gate task's level, and none with no load:
    Given a typecheck over the whole project that prints the leases file, and the gate task declared heavy
    When the gate runs with load: and without it
    Then the tool sees its own lease, released after, and without load: there is none

  @GTENG-B40 @unit-level
  Scenario: A waived target is still confronted, and the report says what the waiver spared
    Given a waiver naming one empty spec and one complete spec
    When the gate runs over both
    Then the empty one is skipped with the reason and what was spared, and the complete one passes

  @GTENG-B41 @unit-level
  Scenario: A waiver restricted to a target that spared nothing is listed
    Given waivers naming a spec that passes and a code no node carries
    When the results are read
    Then both waivers are listed, the first with the spec that passed and the second with none

  @GTENG-B42 @unit-level
  Scenario: A layer's severity lowers what each level of a gate's verdict does on its files, and never raises it
    Given a blocking gate failing on a spec of a layer
    When the layer declares no severity, a fail that informs, and a fail that blocks on an informative gate
    Then the first bars, the second informs, and the third does not bar

  @GTENG-B48 @unit-level
  Scenario: A judgment per edge asks only what moved
    Given a judgment gate that judges mentions, a document citing a rule and a spec that cites nothing
    When the gate runs on both, then after the document is judged
    Then the spec is not its target, the document awaits judgment naming the rule and its line, and passes once judged
