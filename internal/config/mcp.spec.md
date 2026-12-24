<!-- @anchors
  code: MCPXX
  updated_at: 2026-12-24
  layer: config
-->
# MCP — the groups of tools `anchors mcp` offers

> **Code**: `MCPXX`

## Overview

`mcp:` says which groups of tools `anchors mcp` offers the project's agents. A host that lists the tools up front loads every description into every session, so the project offers the groups its agents use. The server's tools are its own; the project chooses only from the group names.

```yaml
mcp:
  toolsets: [find, work, units, progress, review, files]
```

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `toolsets` | names of `MCPToolsets`, each once | another name, or one twice | this unit, refusing the file on load |

## Effects

| Code | Effect |
| --- | --- |
| `MCPXX-B01` | The groups are `find` (where a code lives, who uses a name, what a unit holds), `work` (the tests a change can break, the gates, the commit), `units` (a rule added; a unit moved or renamed), `progress` (the progress file), `review` (whether the branch passes its merge; the judgments awaited, and a verdict) and `files` (a file read with its hash, and written or edited against it). With no `mcp:` or no `toolsets`, `find` and `work` are offered. (`MCPToolsets`, `MCPToolsetsOn`) |

## Errors

| Code | Condition | Behavior | Why |
| --- | --- | --- | --- |
| `MCPXX-E01` | A group the server does not know, or a group named twice. | The file is refused on load, naming the key, the group and the known groups. | A misspelled group would leave the agents without tools that nobody notices missing. |

## Open Decisions

| Code | Question | Who decides | Becomes |
| --- | --- | --- | --- |
