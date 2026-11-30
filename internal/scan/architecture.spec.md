<!-- @anchors
  code: ARSPR
  updated_at: 2026-11-30
  layer: scan
-->
# Architecture spec — the C4 level a spec draws, and the tables a diagram is drawn from

> **Code**: `ARSPR`

## Overview

An architecture spec fills what a C4 diagram leaves out: why, rules with codes, which contract
operation a relationship carries, who owns which data. It is a spec like the others. Its header
says the C4 level it draws (`c4-level`: 1 to 4, a range such as `1-3`, or `landscape`,
`deployment`, `dynamic`), the element it details in C4's own words (`c4-element`:
`software-system`, `container`, `component`, `code`), and the row of its parent's tables it
details (`details`, with the existing `parent:`). Its sections hold the tables:

| Section | Columns |
| --- | --- |
| Containers | the container, its technology, the layers it holds, the data it owns |
| Components | the container, the component, the spec that is it |
| Relationships | from, to, protocol, the contract operations it carries |

Titles and columns are read in English and Portuguese, and the project may add its own titles
(`section_titles`). A project with one spec keeps the levels in it; one that needs more splits
them, each child saying what it details.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the header | `c4-level`, `c4-element`, `details` in the `@anchors` block | none of them | this unit: the spec is no architecture spec |
| a list cell | items separated by commas; `—` or `-` for none | — | this unit |

## Effects

| Effect | Description |
| --- | --- |
| `ARSPR-B01` | An architecture spec's header gives its C4 level, element and details, and its tables give its containers with their technology, layers and data, its components with their container and spec, and its relationships with their protocol and operations, read under titles and columns in English or Portuguese. (`extractArchitecture`, `tableUnder`) |
| `ARSPR-B02` | A spec whose header declares no `c4-level` is no architecture spec, whatever its sections. (`extractArchitecture`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
