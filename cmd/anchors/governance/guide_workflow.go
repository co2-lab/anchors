// @anchors
//   code: GWCGA
//   ref: GVGDG

package governance

// workflowGuide says how a project declares its board's flow: the columns, their roles, the
// moves and what each requires.
const workflowGuide = "# Workflow guide (the board's columns and the moves between them)\n" + `
## The problem

A board without a declared flow is a list of columns anyone moves anything between. Nothing
says where a card is born, which column means "someone is working on it now", which one ends
it, who may send a card to review, or that it may only reach "done" once the visual gates are
clean and the branch is a release branch. Each rule lives in someone's head, and each agent
moves cards its own way.

## Where it lives

In anchors.yaml, under ` + "`workflow.flows`" + ` — one or more flows. With none declared, Anchors works by
its own; ` + "`anchors workflow`" + ` prints the flows in effect, and ` + "`anchors workflow --yaml`" + ` writes them
as the block to paste under ` + "`workflow:`" + `, the start of the project's own.

## Ids and names

Every flow, column and move has an ` + "`id`" + ` and a ` + "`name`" + `. The id is what Anchors writes and reads
behind the scenes — the label ` + "`anchors:<id>`" + `, the protocol, the commands —: lower case, words
joined by hyphens, and stable. The name is what a person reads, in the project's own words.
Renaming a name changes nothing; changing an id moves every card that carries it, so it is a
migration, not an edit. Anchors' own flow names its columns in the project's language
(` + "`lang:`" + `); the names a project wants are written in anchors.yaml — ` + "`anchors workflow --yaml`" + ` gives
the block to start from, already in that language.

## A column's roles

Each role is something Anchors acts on:

- ` + "`category`" + `: todo, doing, waiting or done — the summary a board and a progress read. A waiting
  column is a queue between steps: still by definition, never stalled.
- ` + "`initial: true`" + `: a card is born here. ` + "`initial_for: [judgment]`" + ` narrows it to kinds of work.
- ` + "`final: true`" + ` with its ` + "`resolution`" + ` (done, cancelled, discarded): the card is resolved here.
- ` + "`active`" + `: someone works the card now — it counts toward the WIP limit and can be stalled.
- ` + "`claims`" + `: entering it claims the card for whoever moved it; leaving it releases the claim.
- ` + "`needs_person`" + `: the card waits for a person; no agent is handed it.
- ` + "`review`" + `: whoever acts here may not be whoever implemented the card.
- ` + "`backlog`" + `: the card exists and stays out of the queue.
- ` + "`wip: <n>`" + `: the most cards the column holds.
- ` + "`branch: \"feat/{card}-*\"`" + `: the pattern the branch must match to work a card here —
  ` + "`{card}`" + `, ` + "`{kind}`" + ` and ` + "`{code}`" + ` stand for the card's id, kind and unit code.

## A move

` + "```yaml" + `
- id: ship
  name: Ship
  from: ready-to-release        # a column, a list, or "*" for any column not final
  to: done
  who: [human]                  # agent, human, reviewer
  requires:
    - pr-merged                 # a check Anchors knows
    - gate: "vr-*"              # a gate's name or a pattern of names
      clean: diverge            # fail | diverge | pending — the most severe level that must be clean
      scope: card               # card | branch | project
    - branch: "release/*"       # the branch the move is made from
  then: [release-claim]         # release-claim, enqueue-judgment
` + "```" + `

The checks are pr-open, pr-approved, pr-merged, ci-green, blocking-gates-pass, comment and
judged. A gate requirement reads the result of the current commit: the commit statuses the CI
published for it (` + "`anchors check --publish`" + `, when ` + "`publish:`" + ` or the CI names the repository) —
which count each gate as a whole, so a card's scope reads all of it —, else the last check kept
here. A result of another commit never authorizes a move. A move that leaves a final column says ` + "`reopen: true`" + `.

## Several flows, and branches

A flow says which cards it takes — ` + "`applies_to: { kinds: [...], labels: [...] }`" + `, or
` + "`default: true`" + ` for the rest — and where they may be worked:
` + "`branches: { only: [\"hotfix/*\"], never: [main] }`" + `.

## Where the board's state lives, and how a card moves

Outside github mode the board's current state is ` + "`anchors.board.yaml`" + `, versioned at the root and
kept by Anchors: each card's flow and column, since when, the columns it passed through, who
claimed it, what holds it, the question it asks and the answer. Read it — or ` + "`anchors board --json`" + `,
built from it — before moving a card. A reader that shows the work in hand asks for it alone:
` + "`anchors board --json --open --resolved-since 7d --limit 500`" + ` keeps the tickets not resolved
and those resolved in the window, at most 500, and counts the rest in ` + "`anchors:omitted`" + `.
The board's tickets are the queue's tasks (` + "`task:<id>`" + `), the issue folders' findings
(` + "`issue:<path>`" + `) and the progress file's tasks (` + "`progress:<id>`" + `, kind ` + "`progress`" + `): to do, in
progress, done on its day, discarded. A progress ticket carries the task as the roadmap lists it
(` + "`anchors:task`" + `, ` + "`anchors.task/v1`" + ` — demand, plan, phase, weight, start and end): the task
has one schema wherever it is read. Its state is the progress file's: ` + "`anchors progress`" + ` moves it.
A demand's judgments are one such ticket, its counts in the task's ` + "`tally`" + ` (open, answered, the
weight of each): ` + "`anchors judge`" + ` answers them, and the ticket is done when none is open.
Two branches merge it card by card (` + "`anchors install-hooks`" + `
registers the driver).

  anchors move <card> <column|transition> [--as agent|human] [--comment "…"] [--json]

moves a card when its flow allows it, and says every requirement that does not hold, exiting 5.
` + "`anchors next`" + ` and ` + "`anchors done`" + ` follow the flow too: a claim enters the first claiming column, a
close the column that resolves the card as done.

A question for a person — ` + "`anchors escalate --for-user`" + ` / ` + "`--unsure`" + `, with ` + "`--option`" + ` for the choices —
flags the card needs-user: it stays in its column, marked as waiting for a person — how the
mark is drawn is each reader's —, and moves only once answered.

  anchors answer <card> --text "…" [--json]

records the answer; whoever works the card next writes the rule it decides and closes it with
` + "`anchors decided`" + `.

## In github mode

The forge holds the board: a card is an issue, its column the ` + "`anchors:<id>`" + ` label of a column
of its flow, and a card resolved as done a closed issue. ` + "`anchors move`" + ` checks a move against the
flow as anywhere, and makes it by the issue's labels. ` + "`anchors doctor --fix`" + ` creates a label for
every column. With flows declared, the seeded anchors-guard pipeline runs
` + "`anchors workflow-guard`" + ` on every column label a person adds: a move the flow has no transition
for is undone, the column the card left goes back, and the issue is told which moves leave from
there.

## Events

Every change to a card — created, moved, claimed, released, flagged, asked, answered — is an
event (` + "`anchors.event/v1`" + `), recorded where ` + "`workflow.events`" + ` says:

` + "```yaml" + `
workflow:
  events:
    store: [files, hook]          # files: anchors.events.jsonl; hook: handed over
    hook: { url: https://… }      # or { command: "…" }, the event on its standard input
    trail: 20                     # the stays the state keeps per card
` + "```" + `

The state is the board as it is; the events are its history — the cycle times the board's ` + "`sle`" + `
reads. A hook that does not answer loses nothing: the event waits in .anchors/outbox and is
handed again, and the doctor says how many wait.

## What is refused

The file does not load when a flow has no initial or no final column, a column no card can
reach or none can leave toward a final one, a final column left without ` + "`reopen`" + `, a word out
of a vocabulary, a move citing a column that does not exist, or a gate pattern that matches no
declared gate — a typo would make the move always pass.
`
