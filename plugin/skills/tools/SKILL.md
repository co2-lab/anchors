---
name: tools
description: Which Anchors tool to reach for instead of grep, Read or a chain of commands. Use when about to search the code, read a unit's files, run tests after an edit, change a unit, track progress or commit.
allowed-tools: Bash(anchors where:*), Bash(anchors refs:*), Bash(anchors unit:*), Bash(anchors test:*), Bash(anchors check:*), Bash(anchors rule:*), Bash(anchors progress:*), Bash(anchors close:*)
---

The plugin's MCP server (`anchors mcp`) offers each tool below. Each one answers from the project's map in one call. Where the host offers no MCP tools, use the command beside the tool.

| When you are about to | Use instead | Command |
| --- | --- | --- |
| grep or Read for a unit code (LOGIN) or a rule code (LOGIN-B01) | `where` | `anchors where <code>` |
| grep for a function, type or name the code defines | `refs` | `anchors refs <name>` |
| read a unit's spec, feature, test and code to find your way | `unit_show` | `anchors unit show <file>` |
| run impact, then the runner, then `anchors ingest` after an edit | `test_changed` | `anchors test --changed` |
| run `anchors check` with a file list, or read `.anchors/check-changed.txt` | `check` | `anchors check --changed` |
| pick the next rule code and edit the spec, the feature and the test | `rule_add` | `anchors rule add <unit> "<rule>"` |
| `git mv` a unit's files one by one | `unit_move`, `unit_rename` | `anchors unit move\|rename` |
| read or edit `anchors.progress.md` | `progress` | `anchors progress summary\|show\|start\|done` |
| check the message, run the tests, the check and `git commit` one by one | `close` | `anchors close -m "<message>"` |

The order after an edit: `test_changed`, then `check`, then `git add` what you changed (only that), then `close`.

The tools leave two things to you. Read a file when the answer points at the lines to change. grep stays right for loose text (a message, a phrase).
