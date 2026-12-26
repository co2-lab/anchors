---
name: tools
description: Which Anchors tool to reach for instead of grep, Read or a chain of commands. Use when about to search the code, read a unit's files, run tests after an edit, change a unit, track progress or commit.
allowed-tools: Bash(anchors where:*), Bash(anchors refs:*), Bash(anchors unit:*), Bash(anchors test:*), Bash(anchors check:*), Bash(anchors rule:*), Bash(anchors progress:*), Bash(anchors close:*), Bash(anchors ready:*), Bash(anchors judge:*), Bash(anchors guide:*), Bash(anchors mcp:*)
---

The plugin's MCP server (`anchors mcp`) offers each tool below. Each one answers from the project's map in one call. Where the host offers no MCP tools, use the command beside the tool.

| When you are about to | Use instead | Command |
| --- | --- | --- |
| grep or Read for a unit code (LOGIN) or a rule code (LOGIN-B01) | `where` | `anchors where <code>` |
| grep for a function, type or name the code defines | `refs` | `anchors refs <name>` |
| read a unit's spec, feature, test and code to find your way | `unit_show` | `anchors unit show <file>` |
| chain greps and a script to join or count what they found | `query` | `anchors query <name> \| "<SELECT …>"` (`--schema`, `--list`) |
| run impact, then the runner, then `anchors ingest` after an edit | `test_changed` | `anchors test --changed` |
| run `anchors check` with a file list, or read `.anchors/check-changed.txt` | `check` | `anchors check --changed` |
| pick the next rule code and edit the spec, the feature and the test | `rule_add` | `anchors rule add <unit> "<rule>"` |
| `git mv` a unit's files one by one | `unit_move`, `unit_rename` | `anchors unit move\|rename` |
| read or edit `anchors.progress.md` | `progress` | `anchors progress summary\|show\|start\|done [--spent n]`; `progress --json` (the tree), `progress missing` (what progress.require lacks) |
| check the message, run the tests, the check and `git commit` one by one | `close` | `anchors close -m "<message>"` |
| ask whether the branch would pass its merge | `ready` | `anchors ready` |
| answer a pending judgment with a multi-line report | `judge_pending`, `judge` | `anchors judge --pending`, `anchors judge <target> …` |
| answer many judgments at once, all or none | `judge` with `verdicts` | `anchors judge --from-file verdicts.jsonl` |
| read a guide (`anchors guide <topic>`) | the resource `anchors://guide/<topic>` | `anchors guide <topic>` |

A tool missing from the host belongs to a group the project does not offer (`mcp.toolsets` in anchors.yaml, `anchors mcp --list`). Use its command.

The order after an edit: `test_changed`, then `check`, then `git add` what you changed (only that), then `close`.

The tools leave two things to you. Read a file when the answer points at the lines to change. grep stays right for loose text (a message, a phrase).
