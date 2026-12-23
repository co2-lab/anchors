<!-- @anchors
  code: MCSPM
  updated_at: 2026-12-23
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
| `MCSPM-B01` | `initialize` answers the protocol version the client asked for (else `2025-06-18`), the tools capability, the server's name and version, and the instructions. A notification gets no answer, and a blank line is skipped. (`serve`, `handle`) |
| `MCSPM-B02` | `tools/list` names each tool with its description and an object schema of its parameters, the required ones listed. A list parameter names its items as strings, and a parameter of few values lists them (`enum`). The tools are `where`, `refs`, `unit_show`, `check`, `test_changed`, `rule_add`, `unit_move`, `unit_rename`, `progress` and `close`. (`mcpTools`) |
| `MCSPM-B03` | `tools/call` runs the tool's command line: `where <code> --json`, `refs <symbol> --json [--context N]`, `unit show <target> --json`, `check --changed [files] [--gate G]` (the short listing, as text), `test --changed [files] --json`, `rule add <unit> <rule>`, `unit move <unit> <folder>`, `unit rename <unit> <name>`, `close -m <message> [--dry-run]`, `progress summary`, `progress groups|show [id] --json`, `progress start|done <id>` (`start`/`done` with no id is an error that runs nothing); a list argument, or a single string, gives its non-blank items. It answers the command's output as text. When the command fails, its output and error are marked as an error. (`runSelf`) |
| `MCSPM-B04` | `--list` prints each tool and what it answers, and exits. |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `MCSPM-E01` | A line is not JSON, a method is unknown, or a tool is unknown. | A JSON-RPC error answers it, and the server keeps serving. | One bad message must not end the session. |
| `MCSPM-E02` | A tool's required argument is missing. | The call answers a tool error naming the argument, and runs nothing. | The agent reads what to fix. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
