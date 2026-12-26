<!-- @anchors
  code: MCSPM
  updated_at: 2026-12-26
  layer: comando
-->
# MCPServer — `anchors mcp`, Anchors as MCP tools over stdio

> **Code**: `MCSPM`

## Overview

`anchors mcp` speaks the Model Context Protocol over stdin and stdout, one JSON-RPC message per
line. Each tool runs an anchors command that answers JSON. Its description says when to call it
instead of a search, a read or a chain of commands, and the server's instructions repeat that
once per session. The plugin starts it. A host gives each tool one permission, with no command
line to allow.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a message | a JSON-RPC 2.0 request or notification on one line | a line that is not JSON | this unit: a parse error answer, and the server goes on |
| a method | `initialize`, `ping`, `tools/list`, `tools/call` | any other | this unit: method not found |
| a tool's arguments | the ones its schema names | a required one missing | this unit: a tool result marked as an error |

## Effects

| Code | Effect |
| --- | --- |
| `MCSPM-B01` | `initialize` answers the protocol version the client asked for (else `2025-06-18`), the tools capability (and resources, with guides), the server's name and version, and the instructions: one line per tool offered saying when to call it instead of a search, a read or a chain of commands, and where the guides are. A notification gets no answer, and a blank line is skipped. (`serve`, `handle`, `instructions`) |
| `MCSPM-B02` | `tools/list` names each tool offered with a description of one sentence and an object schema of its parameters, the required ones listed. A list parameter names its items as strings, and a parameter of few values lists them (`enum`). The tools are `where`, `query`, `refs`, `unit_show` (find); `test_changed`, `check`, `close` (work); `rule_add`, `unit_move`, `unit_rename` (units); `progress` (progress); `ready`, `judge_pending`, `judge` (review). (`mcpTools`) |
| `MCSPM-B03` | `tools/call` runs the tool's command line: `where <code> --json`, `refs <symbol> --json [--context N]`, `unit show <target> --json`, `check --changed [files] [--gate G]` (the short listing, as text), `test --changed [files] --json`, `close -m <message> [--dry-run]`, `rule add <unit> <rule>`, `unit move <unit> <folder>`, `unit rename <unit> <name>`, `progress summary`, `progress --json` (tree), `progress missing --json`, `progress groups\|show [id] --json`, `progress start\|done <id> [--spent N]`, `ready [target] [--only-blocking]`, `judge --pending`, `judge <target> --gate G --verdict V [--reason R]` (the reason as given, many lines and quotes kept); a list argument, or a single string, gives its non-blank items. A tool missing what it needs (`start`/`done` with no id, `judge` with no verdict) is an error that runs nothing. It answers the command's output as text; when the command fails, its output and error are marked as an error. Calls run apart, each answered when it ends. (`call`, `runSelf`) |
| `MCSPM-B04` | `--list` prints every tool with its group, marking the ones offered here, and the groups offered, and exits. |
| `MCSPM-B05` | The tools offered are those of the groups `--toolsets` names, else those `mcp.toolsets` of the root's `anchors.yaml` names (MCPXX), else `find` and `work`. An unknown group in `--toolsets` is refused, naming the groups. An `anchors.yaml` that does not load gives the default, said on stderr. (`offeredToolsets`, `toolsFor`) |
| `MCSPM-B06` | The guides are resources: `resources/list` gives `anchors://guide` (the playbook) and `anchors://guide/<topic>` for each `anchors guide` subcommand, with its short description; `resources/read` of one runs `anchors guide [topic]` and answers it as markdown. Any other URI is an error (-32002) that runs nothing. (`guidesOf`) |
| `MCSPM-B07` | A long tool (`test_changed`, `check`, `close`, `ready`) called with a `progressToken` sends `notifications/progress` with the token, a count and a line its command wrote to stderr, no closer than a second apart. `notifications/cancelled` naming a call under way stops its command, and the call answers an error saying it was stopped. A short tool sends no progress. |
| `MCSPM-B08` | The `judge` tool takes `verdicts`, a list of {target, gate, verdict, reason}, in place of the single verdict's arguments: each item is written as one JSON line of a temporary file, the call runs `judge --from-file <file>` — validated whole, all or none — and the file is removed after; an empty list, or a single verdict's argument beside the list, is an error that runs nothing. (`Input`, `call`) |
| `MCSPM-B09` | The `files` group offers `read`, `write` and `edit`, which run `anchors read`, `anchors write` and `anchors edit` with `--json`. The command prints the tool's result itself (`content`, `structuredContent`, `isError`), and it is passed on as it is, refused or not. `edit` takes `file` with `hash`, or `files` with `hashes`, plus its `edits`. Each path goes on the command line as `--file`, and the hashes and texts go in a request file. `file` and `files` together are an error that runs nothing. `write` passes its `content` through a file. (`Raw`, `mcpTools`) |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `MCSPM-E01` | A line is not JSON, a method is unknown, or a tool is unknown. | A JSON-RPC error answers it, and the server keeps serving. | One bad message must not end the session. |
| `MCSPM-E02` | A tool's required argument is missing. | The call answers a tool error naming the argument, and runs nothing. | The agent reads what to fix. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
