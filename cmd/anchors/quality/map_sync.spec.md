<!-- @anchors
  code: MPSYN
  updated_at: 2026-12-17
  layer: comando
-->
# MapSyncForCommit — the commit carries the map a build of the commit makes

> **Code**: `MPSYN`

## Overview

The map committed with a change was the map of the moment before: the hook had just dated the
staged files, which changed their revision, and a node's date comes from the last commit that
touched the file — the one not made yet. The CI's `map build` of the commit differed from the
committed map on nearly every commit, and the next rebuild dropped the proofs of the dated files
over a date. The pre-commit hook now writes the map as it will be once the commit exists, and
stages it.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the project | a git work tree whose map git tracks | a map git does not track, or no map | this unit: left alone, nothing compares it |
| the dated files | the files the hook just dated, with their content before and after | — | `anchors touch` |

## Effects

| Effect | Description |
| --- | --- |
| `MPSYN-B01` | After the commit, a full `map build` of the committed files makes exactly the map the hook committed. |
| `MPSYN-B02` | A file the hook only dated keeps what was measured at its revision — its proofs survive. |
| `MPSYN-B03` | The map is built from the index: an unstaged edit and an untracked file do not enter it. |
| `MPSYN-B05` | A file the commit does not change keeps, in the committed map, what HEAD's map measured of it at that revision, when the map on disk no longer holds it — another session's unstaged edit made the map on disk speak of other content. (`FillSignals`) |
| `MPSYN-B06` | When governed files of the tree differ from the index — unstaged edits, untracked files —, the commit's map goes straight into the index and the map on disk stays the tree's, with what was measured of those edits; with a tree that matches the index, the map on disk is the one staged. The signals file beside the map (`anchors.signals.jsonl`) is staged with it, both ways. (`stageMapBlob`, `mapFiles`) |
| `MPSYN-B07` | What the map on disk measured of a file after the last commit — an ingestion since HEAD, or a new file measured before it was staged — survives the commit, in the committed map and in the map on disk, at the file's revision. (`PreserveStamps`) |
| `MPSYN-B08` | A file the commit leaves as HEAD has it, and the tree edited since, takes HEAD's measurement of that content in the committed map — not one carried back from the tree's edit, which may have marked a changed rule's scenarios stale. |
| `MPSYN-B09` | A file the commit moves is the same node at its new path in the committed map — taken from the map on disk and from HEAD's —, and keeps its proof as any file does. |
| `MPSYN-B10` | With the tree ahead of the commit, what the commit's map takes from the map on disk is read from a copy: a file edited in the tree and not staged — comments alone included — keeps on disk its revision, its line revision and what was measured of it; only the dates the hook wrote move there too. |
| `MPSYN-B11` | A plan the commit moves (`git mv`, staged) takes the demand that develops it along: the progress file points it at the new path, and is staged when it has no other unstaged change; otherwise the hook says to stage it. A failure warns and does not block. (`syncProgressForCommit`) |
| `MPSYN-B04` | A map git does not track, or no map, is left alone and nothing is staged. |
| `MPSYN-B12` | The map a commit records carries what it measured as a signal delta over the index's layers — the open delta rewritten, else a new one —, and leaves the base as HEAD has it; staged apart, the map's own delta goes straight into the index. The map's files to stage are the map, the base and the deltas folder, those there are. (`stageMapBlob`, `mapFiles`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `MPSYN-E01` | The index cannot be read or the map cannot be written or staged. | The error comes back; the hook warns and does not block. | The map-freshness checks still hold the commit to the map; a sync that failed must not be what blocks it. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
