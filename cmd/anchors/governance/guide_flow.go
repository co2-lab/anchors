// @anchors
//   code: GFCGB
//   ref: GVGDG

package governance

// flowGuide é a régua do TRABALHO DIRIGIDO POR FLUXO — ações como peças, fluxos como
// montagem. Este guia embutido casa com a versão do binário.
const flowGuide = `# Process guide (work driven by shape, not by memory)

This guide is about PROCESS FLOWS: how the WORK goes, from adoption to a release. A
product flow — how a product's doctrine runs end to end through its screens and services
— is another thing, written in the doctrine ('anchors guide product').

A document that says "what to do in case X" is INPUT: it requires whoever works to
REMEMBER to consult it, CHOOSE right among the options, and NOT SKIP a step. Three
chances to err per round, forever.

The problem was measured in a real project: a 232-line guide cataloguing eight
approaches for getting unstuck, with the two-attempts rule written on line 11 — and a
dossier that opens by warning "five passes, each one re-aimed the previous one's
target... two already sent a round to the wrong site".

A PROCESS FLOW inverts the burden. Instead of "here are eight approaches, choose", it answers
"from here, the valid exits are these three". The rule stops depending on memory and
becomes the only way out.

It is the same inversion the gates already perform on the artifact ("remember to write
the test" became 'unit-complete'), applied to the PROCESS.

## Two artifacts, and the difference is the whole idea

  process/actions/<name>.action.md    an ACTION — the puzzle piece
  process/<name>.process.md           a PROCESS FLOW — the assembly

An ACTION declares WHAT IT DOES and WHICH RESULTS it offers. It deliberately does not
know who comes next, and that is what makes it reusable: 'map build' is a step of the
worker cycle AND of adoption, written once.

A FLOW does not redraw the work — it FITS actions together and says where each result
goes. What it adds is the LINK, and that is where rules stop depending on memory.

## Writing an ACTION

    <!-- @anchors
      code: ACHCK
      updated_at: 2026-01-15
    -->
    # Action: ` + "`anchors check`" + ` — confront what was written

    > **Code**: ` + "`ACHCK`" + `

    ## Command

        anchors check --changed <file>

    ## Results

    ### ACHCK-O01 — PROMOTABLE: no blocking gate failed

    ### ACHCK-O02 — BARRED: a blocking gate failed

Each result gets a code (` + "`-O01`" + `, ` + "`-O02`" + `…) and a SHORT NAME in caps
before the colon — that name is what the arrow carries in the diagram, so it has to be
readable on its own.

**RUN THE COMMAND before writing the results.** Measured while writing the first action:
'check' answers "is not governed by the Structure — nothing to confront", a fourth
outcome that neither passes nor fails, and that nobody would have written from memory.
An action whose results were imagined describes a command that does not exist.

## Writing a FLOW

    ### WORKR-T04 — confront

    Fits: ` + "`ACHCK`" + `

    Results:
    - ` + "`ACHCK-O01`" + ` PROMOTABLE → ` + "`WORKR-T06`" + `
    - ` + "`ACHCK-O02`" + ` BARRED → ` + "`WORKR-T03`" + ` (back to writing)

The ` + "`Fits:`" + ` line names the piece. Each result line routes one outcome to the next step.
The association is POSITIONAL: what comes below a step belongs to it.

A step with no exit declares ` + "`> @terminal`" + `. It is DECLARED and never deduced
from "has no exit": a step with no exit may be the end of the work or an oversight, and
only the author knows which.

## What the shape guarantees

A rule that used to be prose becomes topology:

  "NEVER close the task with a blocking gate red"
      → the BARRED result has no link to 'done'. What has no door is not skipped.

  "approve the scope BEFORE writing the plan file"
      → the draft step has no exit to the file. The only path passes through approval.

  "do NOT judge by the whole prose by eye"
      → reading the guide is the only path to the verdict.

## The process: Anchors' flows, in the binary

Anchors carries its own flows and actions in the binary: the process every project
follows, from an empty folder to a release.

  PROCS  the process: each step fits a whole flow, in order
  ADOCA  adoption — configure, discover what the project is, build the map
  PLANO  the plan — the scope agreed, then the file
  WORKR  the worker — pull a task, write, test, ingest, confront, close
  JUDGE  judgment — what no script computes
  ISSUE  what a failed gate leaves behind
  TRAVA  work that stops — the question, the person, the unblock
  REVIS  review — what was delivered, seen by someone else
  ENTRG  delivery — commit, fix what the gate said, open the PR
  PIPEL  the pipeline — CI, merge, release

A step can fit a FLOW as it fits an action: its results are the fitted flow's end steps
(the ones that declare ` + "`> @terminal`" + `), and the step must lead each of them on —
'process build' names an end left without a way on.

A project REPLACES one of Anchors' flows or actions by writing its own file with the same
code in the header under 'process/', and ADDS flows of its own beside them. A new version of
Anchors improves the flows it carries in every project at once; a project's own file
stays its own.

## Steps of the project's own, before the plan

Between adoption and the plan, each project has steps Anchors does not know: a prototype,
a validation with the people who will use it. Write each as a flow of the project, and
name them in 'anchors.yaml', in order:

    process:
      before_plan: [PROTO, VALID]    # the codes in the flows' headers

The process step that waits for them (` + "`@slot: before_plan`" + `) leads to the first
one's entry, each one's end steps to the next, and the last one's ends to the plan.
With no 'process:' block the process goes straight from adoption to the plan. A code no
flow declares is skipped, and 'anchors doctor' warns of it (process-flow-unknown).

## Where the work stands

    anchors position [file...]            the step the latest run on these files was at,
                                          its ways out, and per unit what bars, what was
                                          waived, what waits, what is stale

A check ends naming where its result takes the work:

    ▸ process: BARRED: a blocking gate failed at WORKR-T07 (confront) → WORKR-T08 …

and ` + "`anchors brief`" + ` — what a session reads as it starts — says where the work in this
worktree last was. Both read the step from the journal: the same command serves several
flows, and the flow the work was last in picks the one.

It is computed on each call from the map, the last check, git and the journal
(` + "`anchors guide journal`" + `), and stores nothing. With no file, the branch's files.
` + "`--json`" + ` prints anchors.position/v1 for whoever shows the work.

## What the agent declares

What nothing can deduce is declared, and nothing else:

    [spec-follows-code@<CODE>: why]   in the commit message: a rule changed to match the code
    [fix-turn: what the check said]   in the commit message: fixing, not new work
    anchors process mark <card> <step> --done|--approved|--blocked|--reopen --by <who> [--evidence <link>]
                                      a step with no machine evidence: a prototype approved

A mark is one file under anchors.marks.d/, committed with the work, so two branches never
conflict on it; the newest of a card's step is its state (` + "`anchors process marks`" + `), and
` + "`anchors position --card`" + ` carries it. A pause waiting for a person or another machine is
the stalled flow's (TRAVA): escalate, decided, unblock.

## The commands

    anchors process build                    check Anchors' flows and the project's, and write the graph into the map
    anchors process show <flow>              draw it (--mermaid for boxes and arrows)
    anchors process next <step>              the VALID exits from here — the one that drives

'process build' reports the RESULTS no flow handles. It is the finding the puzzle shape
makes possible and a linear drawing hides: an action declares everything it can answer,
and a result nobody routes is a hole — whoever gets it improvises, which is the whole
problem.

It is a FINDING and not a failure: a project may legitimately not cover every branch.
What it must not do is not know.

## Where the flow lives

'process show' and 'process next' read the flows at the moment — Anchors' own and the
project's — so a project that never ran 'process build' follows the process all the same.
'process build' also writes the graph into the map ('anchors.graph.yaml'), under its own
'flow:' key — one graph, two contents that do not mix. The map links ARTIFACTS and is what 'impact' walks; a process state is
nobody's artifact, and crossing it would have 'impact' answer that changing a file
affects a decision.

The DIAGRAM is derived at runtime, never stored: a versioned diagram ages against the
flow it describes, and this repository already measured what that costs.
`
