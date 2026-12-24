<!-- @anchors
  code: FLPSS
  updated_at: 2026-12-24
  layer: infra
-->
# FileOps — read and write a project's files with a hash in between

> **Code**: `FLPSS`

## Overview

When several sessions share a tree, an edit made against content someone else changed since
lays over their change. Here a read gives back a hash, and a write or an edit names it. When the
content changed since, the call is rebased if that is safe, and refused otherwise. It is never
laid over the change. The hash is a token that carries what it covers, the whole file or a range
of lines, so nothing is kept between a read and an edit, and an edit with no token from a read
has none to give.

The tools `read`, `write` and `edit` (CLI and MCP) run this unit. The caller decides which files
are never written (Anchors' own, the `managed:` ones), the cap per call, and what runs on a
content before it is written (the header's `updated_at`).

## Rules

| Code | Rule |
| --- | --- |
| `FLPSS-B01` | A path is taken relative to the root, or absolute inside it. A path that leaves the root is refused, whether through `..`, by being absolute elsewhere, or through a link. The resolved path, relative to the root, is the one written and the one answered. (`Resolve`) |
| `FLPSS-B02` | A read gives the file's lines numbered and the whole file's hash. With an offset or a limit, it gives only those lines, plus the range's hash `L<from>-<to>:<hex>`. An image comes whole, with its MIME type. A notebook comes as its cells, each with its source and text outputs. (`Read`, `RangeHash`, `notebookText`) |
| `FLPSS-B03` | A write with no hash creates the file, and refuses one that exists. A write with the whole file's hash overwrites the file, refuses a range's hash, and is a conflict when the file changed since. (`Write`) |
| `FLPSS-B04` | An edit replaces each old text by its new one, in order. Each old text must be found once, or everywhere with `replace_all`. With the whole file's hash, the file must be as read, or it is a conflict. With a range's hash, the lines read are found by their hash wherever they are now: lines added or removed above move them, and the edit is rebased. The changes are made inside those lines only, and a text outside them is refused as not read. Lines read that changed are a conflict, answered with what the file holds around them now. An edit with no hash is refused, pointing to a read. (`Edit`, `decide`, `findWindow`) |
| `FLPSS-B05` | An edit of several files writes all of them or none. When one file is refused or in conflict, the others are refused with that reason, and nothing is written. (`Edit`) |
| `FLPSS-B06` | A file the caller forbids is refused with the caller's reason. So is a call whose content, or whose summed new texts, exceed the cap (1 MB by default). (`Policy`, `DefaultMaxWrite`) |
| `FLPSS-B07` | The writes and edits of a project run one at a time, under a lock. The check of a hash and the write it lets through are one step: two calls with the same hash never both pass. Each file is written whole and atomically, keeping its mode. (`lock`, `writeAtomic`) |
| `FLPSS-B08` | Each applied write or edit answers the lines it added and removed, its unified diff, and the touched lines numbered with their context. (`Diff`, `countDiff`, `touched`) |
| `FLPSS-B09` | Each call leaves one JSON line per file in `.anchors/edits.jsonl`, refused ones too: the time, the session (`ANCHORS_SESSION`, or null when unset), the tool, the path, the outcome, the reason, both hashes, and the lines added and removed. (`Log`) |

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the path | relative to the root, or absolute inside it | outside the root | this unit: refused (`FLPSS-B01`) |
| the hash | a token a read gave | any other text | this unit: refused as not a hash a read gave |
| the content | text or bytes up to the cap | over the cap | this unit: refused (`FLPSS-B06`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `FLPSS-E01` | The file to read or edit does not exist | refused, saying so; for an edit, pointing to write | an edit has nothing to replace in, and a write creates |
| `FLPSS-E02` | The lock cannot be taken | the call is refused with the lock's error | writing without it would let two calls with one hash both pass |

## Open Decisions

none
