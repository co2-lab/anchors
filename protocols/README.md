# Anchors protocols

The JSON documents Anchors writes, as JSON Schema (draft 2020-12).

Each **resource** has a contract of its own, versioned on its own: `anchors.plan`, `anchors.phase`,
`anchors.task`, `anchors.ticket`, `anchors.dependency`, `anchors.release`, `anchors.milestone`,
`anchors.calendar`, `anchors.forecast`, `anchors.date`, `anchors.workflow`. A **perspective** only composes resources:

| Perspective | Command | Schema |
| --- | --- | --- |
| `anchors.board/v1` | `anchors board --json` | `anchors.board.v1.schema.json` |
| `anchors.roadmap/v1` | `anchors roadmap --json` | `anchors.roadmap.v1.schema.json` |
| `anchors.workflow/v1` | `anchors workflow --json` (and the board's `workflows`) | `anchors.workflow.v1.schema.json` |
| `anchors.process/v1` | `anchors process show --json`, `anchors process next <step> --json` | `anchors.process.v1.schema.json` |
| `anchors.journal/v1` | `anchors journal --json --since <cursor>` | `anchors.journal.v1.schema.json` |
| `anchors.position/v1` | `anchors position [file...] --json` | `anchors.position.v1.schema.json` |
| `anchors.marks/v1` | `anchors process marks [card] --json`, each `anchors.mark/v1` | `anchors.mark.v1.schema.json` |

Each change to a card is an event, `anchors.event/v1` (`anchors.event.v1.schema.json`): a line of
`anchors.events.jsonl`, or what a hook receives (`workflow.events`). The board's current state is
kept in `anchors.board.yaml`.

The process a project follows — the flows Anchors carries in the binary, with the project's own —
is `anchors.process/v1`: a reader draws it without parsing the markdown, and its `fingerprint` says when
the definition under a kept position changed.

Each Anchors command run in a project is an event, `anchors.run/v1` (`anchors.run.v1.schema.json`),
kept in the project's journal outside the tree; `anchors journal` lists them after a cursor.

Every document names, in `contracts`, each resource it carries and its version — what a reader
gates on. A resource grows by optional fields; only a change that breaks a reader gives it a new
version.
