<!-- @anchors
  code: BRJSB
  updated_at: 2026-12-25
  layer: comando
-->
# BoardJSON — `anchors board --json`, the board in the protocol anchors.board/v1

> **Code**: `BRJSB`

## Overview

`anchors board --json` writes the project's board in the protocol `anchors.board/v1` (BRDPS), the
same document in every `workflow.mode`. The tickets come from the mode's backend: the GitHub
repository's cards in github mode, read as `anchors board serve` reads them, else the local queue
and issue folders. The plans and the phases they catalog come from the map, and the progress from
the progress file. Without `--json` the command shows its help.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project | a root with an `anchors.yaml` | none | this unit: refuses (`BRJSB-E01`) |
| the map | `anchors.graph.yaml` | no map | this unit: no plans and no phases |
| the progress file | `anchors.progress.md` | none, or one with no demand | this unit: no progress |

## Effects

| Effect | Description |
| --- | --- |
| `BRJSB-B01` | In local or manual mode — or with no mode — the board holds the local queue's tasks and the issue folders' findings, each plan of the map with its title and `needs:`, the phases each plan catalogs with their titles and dependencies, and the weighted progress of the demands the progress file counts, with each demand's own. (`buildBoard`, `plansAndPhases`, `boardProgress`) |
| `BRJSB-B02` | In github mode the board names the repository and holds its cards, as the GitHub collection reads them, in place of the local queue. (`collectGitHub`) |
| `BRJSB-B03` | With `--from <board.json>`, github mode reads the cards of a board the collection already wrote — the pipeline's — and collects nothing. (`buildBoardFrom`, `buildBoardWith`) |
| `BRJSB-B04` | `anchors board serve` serves the same live read in the protocol at `/board.v1.json`, with the project's plans, phases and progress; a read that fails is the error, given to the client. (`boardV1Handler`) |
| `BRJSB-B05` | With progress groups, each phase carries the groups of the stage that develops it, each demand the groups it falls in, and each card that works a phase (`anchors:phase`) that phase's groups as `anchors:groups`, inherited ones counted, in tree order: a board filters its cards by the groups the progress tree (`anchors.progress/v1`) shows. What falls in no group carries none. (`boardGroups`) |
| `BRJSB-B06` | In local or manual mode the board holds the progress file's tasks too, each a ticket of kind `progress` that carries the task as the roadmap lists it (`anchors.task/v1`): one schema for the task wherever it is read; the board's filters (`--open`, `--resolved-since`, `--limit`) choose among them as among the others. (`buildBoardWith`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `BRJSB-E01` | The configuration does not load, the GitHub collection fails, or its answer is not the board it builds. | An error naming what could not be read. | A board missing its backend's tickets would read as a project with no work. |
