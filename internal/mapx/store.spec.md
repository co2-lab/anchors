<!-- @anchors
  code: GRPRG
  updated_at: 2026-12-25
  layer: mapa
-->
# GraphPersistence — saving and loading the map file without churn and without partial reads

> **Code**: `GRPRG`

## Overview

The map is a versioned file at the root of the project, written by the binary and committed by the team.
This unit writes the graph to that file and reads it back.

Two decisions shape it. First, the format belongs to whoever WRITES: a save always stamps the current
format and the release of the binary that wrote it, whatever the in-memory graph carried, so a freshly
assembled graph can never be born asking for a migration. Second, a save that would change nothing but
the name of the binary that wrote it is not a change: a local build writes "dev" and continuous
integration writes the published release, and rewriting the line each time would make the map flip
between the two on every run — the very oscillation the line exists to reveal.

On load, the format is checked BEFORE the graph is handed to anyone. A file this binary cannot read is
refused whole, because interpreting part of it and saving later would silently drop what was not
understood.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the graph to save | any graph, whatever format number it carries | — | this unit: the format number is overwritten on save |
| the path | a writable file path | a path whose directory does not exist | this unit: the write error is returned |
| the file to load | a map in a readable format | a missing file, text that is not the map's structure, a format outside the readable range | this unit: each is returned as an error and no graph is given back |

## Effects

| Effect | Description |
| --- | --- |
| `GRPRG-B01` | Saving (`Save`) always writes the current format and the release of the running binary, even when the graph carried another format number. |
| `GRPRG-B02` | The saved file starts with a fixed comment header that names the file and how it is generated. |
| `GRPRG-B03` | When the only difference between the new content and the file on disk is the line naming the binary that wrote it, the file is left untouched. |
| `GRPRG-B04` | When anything else changed, the file is rewritten, carrying the release of the binary that is running. |
| `GRPRG-B08` | A release LATER than the one the file names rewrites it even when nothing else changed, so the stale-binary warning can be cleared with `anchors map build`; an earlier release, or one that is not a release (`dev`), does not. |
| `GRPRG-B09` | The map is written a node and an edge at a time, each one marshalled in its place under its list's key, and the bytes are those the whole graph marshals to. The file on disk is read once and compared as bytes. A project's 30 MB map, marshalled whole, allocated 3.5 GB: yaml.v3's emitter keeps every event of a document until it ends. (`marshalGraph`, `sameIgnoringGeneratedBy`) |
| `GRPRG-B05` | Loading a map whose format this binary cannot read returns the format refusal and no graph. |
| `GRPRG-B06` | A map read from its bytes — the one git keeps at a commit — is read like one from disk, with the same format check, and a refusal names where it came from; its signals file is read from its bytes too when given (`LoadBytesWithSignals`), and `LoadBytes` reads the map alone. (`LoadBytes`) |
| `GRPRG-B07` | A node's signal that holds nothing is loaded as no signal: a signal means something was measured. |
| `GRPRG-B10` | The evidence measured on the nodes — the signal and the proofs set aside — is written to the signals file beside the map (`anchors.signals.jsonl`), one compact JSON line per measured node in the map's order, and the map holds none; with nothing measured and no file, none is written; a file already holding the same bytes is left untouched. Neither file is compressed: git deltas and diffs text. (`storedForm`, `saveSignals`, `SignalsFileFor`) |
| `GRPRG-B11` | Inside both files a node is named by its key — the first twelve hex digits of the sha256 of its path, computed and never stored —: the edges' ends and the files a signal's closure read carry the key when the map has the node, and the path when it has not; loading turns each key back into its path. (`NodeKey`, `resolveKeys`, `attachSignals`) |
| `GRPRG-B12` | Saving refuses two paths that share a key, and an edge's end that is no node yet is a node's key, naming both. |
| `GRPRG-B13` | The signals file's merge driver keeps, for a node one side measured, that side's line, and for a node both measured, the side that ingested last (`ingested_at`), ours on a tie, with the proofs either side set aside; our lines keep their order and theirs follow; an unreadable side is refused naming it. (`MergeSignals`) |
| `GRPRG-B14` | A map that still holds its evidence inline and its edges by path — written before format 9 — is read whole, and the next save moves the evidence to the signals file. |
| `GRPRG-B15` | The map alone is read and written with no signals file (`LoadGraphOnly`, `SaveGraphOnly`): the merge driver's sides are temporary files, and the signals file is merged by its own driver. |
| `GRPRG-B16` | The map a rebuild starts from is read as it is; none, or one that does not read, gives none and the rebuild starts afresh; one in a format this binary does not read is refused with the format error, which names `anchors migrate`: rebuilt over, it was a migration that left the evidence behind in silence. (`LoadPrevious`) |
| `GRPRG-B17` | The signals are a base file and the deltas under `anchors.signals.d/` beside it: a load lays the deltas over the base in the order of their names, a delta's line replacing its node's and a `{"n": <key>, "gone": true}` removing it; nodes only the deltas have come after the base's. (`ReadSignalLayers`, `OverlaySignals`, `SortSignalLayers`) |
| `GRPRG-B18` | A save writes nothing when the layers already hold its signals, in any order; the base whole for a project with neither base nor delta; otherwise only the lines that changed, and a `gone` for each node whose evidence went, into the newest delta while git's HEAD does not have it, or into a new delta named by its UTC time and a random tail. Two branches never write the same file: the base every branch reads stays as it was. (`PlanSignals`, `DeltaOpen`, `SignalsOf`) |
| `GRPRG-B19` | Compacting folds the deltas into the base, removes them and the emptied folder, and says how many it folded; with none it folds nothing. (`CompactSignals`) |
| `GRPRG-B20` | The base and every file under the deltas folder are the map's signals; the folder of a map elsewhere sits beside it. (`IsSignalsPath`, `SignalsDirFor`) |
| `GRPRG-B21` | A save keeps only what the evidence changed: a node whose line differs from what the layers hold only in when it was ingested keeps the held line, and a suite's time that moved less than twice or half keeps the held time; any other change keeps the new line and its time — so `ingested_at` reads as when the node's evidence last changed. A capture test keeps its new time of ingestion, read as when it last ran. A save that only ingested again writes nothing. (`SettleSignals`, `FreshSignals`) |
| `GRPRG-B22` | A map read is kept in the machine state (`.anchors/cache/map.gob` beside the map) — the map as parsed and its signals laid —, under a key of its sources: the map, the signals file and each delta by name, size and modification time, with the release, the format and the binary itself by size and time. A read whose key is the kept one reads from there; any change of a source, a new delta, another release reads afresh and keeps it again. A cache that does not read or cannot be written is no failure; `ANCHORS_MAP_CACHE=off` turns it off. (`Load`, `sourceKey`, `CacheFileFor`) |

## Invariants

| Rule | Always holds | How it is proven |
| --- | --- | --- |
| `GRPRG-I01` | A graph saved and loaded back has the same nodes, edges, stamps, judgments and signals it was saved with. | closed cycle: save a populated graph, load it, compare |

## Constraints

| Rule | Boundary | Why |
| --- | --- | --- |
| `GRPRG-X01` | Loading never hands back a partially read graph: an unreadable format yields no graph at all. | A partial graph saved later would drop what was not understood, with nothing reported. |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `GRPRG-E01` | The file to load does not exist or cannot be read. | The read error is returned, with no graph. | There is no map to reason about; a caller that wants an empty graph decides that itself. |
| `GRPRG-E02` | The file's text is not the map's structure. | The parse error is returned, with no graph. | A half-parsed map would be the partial read the unit exists to prevent. |
| `GRPRG-E03` | REF[GRPRG-B05]: a format outside the readable range is the failure B05 answers with the format refusal | — | — |
| `GRPRG-E04` | The file cannot be written (its directory does not exist). | The write error is returned. | Swallowing it would let the caller believe the map was saved. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |

none
