---
name: unit
description: Create a new unit (spec, feature, test, code) with codes that do not collide. Use when adding a new module, screen or component.
argument-hint: "<Name> <folder>"
allowed-tools: Bash(anchors code:*), Bash(anchors new:*), Bash(anchors guide:*), Bash(anchors map build:*), Bash(anchors unit:*), Bash(anchors rule:*)
---

Read `anchors guide units` and `anchors guide codes` first.

1. The spec, beside the code it describes: `anchors new spec <Name> --out <folder>/<Name>.spec.md` — it gives the unit's code.
2. The feature and the test: `anchors new feature <Name> --out … --code <unit code>`, the same for `test`.
3. The code file, with its own code in its header (`code-conforms` names the ones the generator gives) and `ref:` to the unit's code.
4. `anchors map build`, then `anchors unit show <spec>`: the four pieces must appear under the unit's code, each rule with its scenario and test.

To compare candidate names, ask with `anchors code <Name> --dry-run`: it reserves nothing. A code reserved and not used is dropped with `anchors code release <CODE>`.

Spec first, then feature, test and code. To find your way in an EXISTING unit, `anchors unit show <file>` (or the MCP tool `unit_show`) answers what reading its four files would.

To change an existing unit:

- To add a rule, run `anchors rule add <file|code> "<rule>"` (MCP `rule_add`). It allocates the next code and writes the spec row, the scenario and, with `dialect.tests.case_template` declared, the test case. Then write what it left as TODO.
- To move or rename a unit, run `anchors unit move <file|code> <folder>` or `anchors unit rename <file|code> <Name>` (MCP `unit_move`, `unit_rename`). All the pieces go together with `git mv`, and the codes stay. Then fix the lines it lists as still naming an old path.
- To remove a unit, run `anchors unit remove <file|code>`. It is refused while another file cites the unit.
