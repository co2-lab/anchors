<!-- @anchors
  code: CNMRC
  updated_at: 2026-11-30
  layer: scan
-->
# Contract marks — the annotations by which the code says which part of the contract it is

> **Code**: `CNMRC`

## Overview

The code says which part of the contract it is with annotations in its comments, named after
the contract's own fields; Anchors reads no syntax of the language. An object opens with
`@schema: <Name> properties=<N>`, each property it binds is marked `@property: <name>`, and
`@schema-end: <Name>` closes it: the count and the close bound the object twice, since without a
parser Anchors cannot tell where it ends. An object binding a subset says `partial`; other
attributes ride along (`x-anchors-store=dynamodb:Credits`). A loose use of one property anywhere
is `@property: <Schema>.<name>`. A handler is `@operationId: <id>`; a client call is
`@operationId: <id>@<version>`, with the version it accepts.

```ts
// @schema: OrgCredits properties=2
export interface OrgCredits {
  orgId: string        // @property: orgId
  balance: number      // @property: balance
  note?: string                              // no mark: not the contract's
}
// @schema-end: OrgCredits
```

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a file's comments | the comment syntax its dialect declares | a file whose comments nobody declared | this unit: no marks |

## Effects

| Effect | Description |
| --- | --- |
| `CNMRC-B01` | The contract annotations are read, in order and with their lines, from the file's comments alone — a mark inside a string is text —: a schema with its count, `partial` and other attributes, its close, each property, a handler's operation and a client call's with its version. The gates read a file's marks the same way. The items they bind are the file's contract uses — `schema:<Name>` for an object or a qualified property, `operation:<id>` for a handler, `client:<id>@<version>` for a call —, sorted and once each. (`extractContractMarks`, `ExtractContractMarks`, `contractUses`) |
| `CNMRC-B02` | A file whose comments nobody declared has no marks, and a schema's count that is not a number is read as none, which `schema-bound` reports: a mark read from text outside a comment, or a count guessed, would confront what nobody wrote. (`extractContractMarks`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
