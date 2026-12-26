---
name: find
description: Find where an Anchors code lives, who uses a name, or what a unit holds, from the project's map. Use INSTEAD of grep or Read when looking for a unit code (LOGIN), a rule code (LOGIN-B01), a function or type the project defines, or your way around a unit.
argument-hint: "<code|symbol|file>"
allowed-tools: Bash(anchors where:*), Bash(anchors refs:*), Bash(anchors unit:*), Bash(anchors query:*)
---

The plugin's MCP tools `where`, `refs` and `unit_show` answer the same in JSON. Use them when the host offers them, and the commands below when it does not.

- A unit or rule code: `anchors where $ARGUMENTS` gives the unit's pieces and rules, or the rule's spec line, its scenarios, its tests, its last proof and who cites it. One call replaces the grep and the reads.
- A name the code defines: `anchors refs $ARGUMENTS` gives the definition and each use, with the lines around each, the unit and the tests to run after changing it.
- A question that joins or counts — the rules no test proves, the TODOs by unit, the open work by demand: `anchors query "<SELECT …>"`, or a named query (`anchors query --list`). `anchors query --schema` names the tables; `grep(pattern, glob)` reads the files' text. The MCP tool is `query`.
- A unit: `anchors unit show <file>` gives the pieces, each rule with its places and proof, the citers and the last check's open findings.

Read a file only when the answer points at the lines to change. grep stays right for loose text (a message, a phrase).
