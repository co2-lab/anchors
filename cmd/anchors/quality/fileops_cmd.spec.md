<!-- @anchors
  code: FLPCS
  updated_at: 2026-12-24
  layer: comando
-->
# FileOpsCommands — `anchors read`, `write` and `edit`: a project's files read and written with a hash in between

> **Code**: `FLPCS`

## Overview

The commands an agent runs instead of the host's Read, Write and Edit, so that an edit made against
content someone changed since is rebased or refused, never laid over the change (`FLPSS`). The MCP
group `files` runs the same commands with `--json`, so the CLI and the tools answer the same way.
The project says what is never written: Anchors' own files and the files `managed:` declares. It
also sets the cap per call (`files.max_write`). The header's `updated_at` is set in the same write.

## Rules

| Code | Rule |
| --- | --- |
| `FLPCS-B01` | `anchors read <file>` prints the file's hash, and the range's hash with `--offset`/`--limit`, then the lines numbered. `--hash-only` prints the hashes alone. An image comes as an image block under `--json`. (`newReadCmd`) |
| `FLPCS-B02` | `anchors write <file>` takes its content from `--content-file` or `--content`, and refuses a call that gives neither. It creates the file with no `--hash`, and overwrites it with the whole file's `--hash`. (`newWriteCmd`) |
| `FLPCS-B03` | `anchors edit <file> --hash H --old X --new Y` applies the `--old`/`--new` pairs in order, and refuses unpaired ones. Several files at once take `--file` for each, plus `--hashes-file` and `--edits-file`, or a `--request-file` holding both. A change whose file no `--file` names refuses the whole call, so the command line names every file the call may write. One file as the argument together with `--file` is refused. (`newEditCmd`) |
| `FLPCS-B04` | Anchors' own files (the map, its signals, the progress, the renames, anything under `.anchors/`) are refused, pointing to their commands. A file `managed:` declares is refused, naming its tool and the command that answers about it. A call is capped at `files.max_write` bytes, 1 MB when unsaid. The header's `updated_at` is set to today in the same write, as `anchors touch` would. (`fileopsPolicy`) |
| `FLPCS-B05` | `--json` prints the result as the MCP tool gives it: `content`, with the summary, the touched lines and the diff; `structuredContent` (`anchors.read/v1`, or `anchors.edit/v1` with one result per file); and `isError`, true when a file was refused or in conflict. A refused or conflicting call ends with exit 1. Each write and edit is logged, refused ones too. (`printAnswer`, `answerOf`) |

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the files read (`--content-file`, `--hashes-file`, `--edits-file`, `--request-file`) | a readable file, best inside the project | unreadable | this unit: an error naming the file |
| the edits file | a JSON list of `{file, old_text, new_text, replace_all}` | other JSON | this unit: an error naming the expected shape |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `FLPCS-E01` | `anchors write` with neither `--content-file` nor `--content` | an error saying to give one | writing an empty file by omission would erase it |

## Open Decisions

none
