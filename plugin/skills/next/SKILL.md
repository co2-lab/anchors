---
name: next
description: Say where the project stands and what the next step is. Use when resuming work or when unsure what to do next.
allowed-tools: Bash(anchors status:*), Bash(anchors brief:*), Bash(anchors progress:*), Bash(anchors queue:*), Bash(anchors where:*), Bash(anchors refs:*)
---

1. `anchors brief`: the branch, its gates, where it merges, the versions.
2. `anchors status`: the phase the project is in and its next step.
3. If the project keeps `anchors.progress.md`, `anchors progress` shows the open tasks.

Answer in a few lines: where things stand, and the next concrete step. To find the code to change, `anchors where <code>` and `anchors refs <name>` (the MCP tools `where` and `refs`) answer from the map: no grep needed.
