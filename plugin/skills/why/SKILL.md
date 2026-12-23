---
name: why
description: Explain why an Anchors gate failed and the ways out. Use when a check, a commit or a push was refused by a gate.
argument-hint: "<gate> [file]"
allowed-tools: Bash(anchors guide:*), Bash(anchors check:*), Bash(anchors audit:*)
---

The gate is the first word of `$ARGUMENTS`; a file may follow.

1. `anchors guide gates <gate>`: what it measures, whether it bars on this branch, the ways out.
2. `anchors check --gate <gate> --no-record` (add `--changed <file>` for one file) for the findings as they stand — or the plugin's MCP tool `check` with `gate`. A plain `anchors check` shows only what bars and counts the rest; `--full` lists everything, and the saved output in `.anchors/check-*.txt` ends with the full listing.
3. For one file with many pending items, `anchors audit <file>`.

Answer with what the gate found, the cause in the project's files, and the fix. A waiver only with a reason the user agrees with (`anchors guide waivers`).
