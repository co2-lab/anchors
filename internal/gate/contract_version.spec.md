<!-- @anchors
  code: CNVRC
  updated_at: 2026-12-07
  layer: gate
-->
# Contract version — every change of the contract carries its jump, and every client its version

> **Code**: `CNVRC`

## Overview

The contract versions each operation and each schema on its own (`x-anchors-version`), with a
rule stricter than semver and simpler:

- **patch**: the handler changed and the payload did not — the handler's own region of its file,
  from its `@operationId` marker to the next, plus what comes before the file's first marker;
- **minor**: any change of the payload — a field added or removed, a name, a type, a format;
- **major**: the payload reformulated; always allowed, as the author judges.

An operation's payload changes with the schemas it carries (`$ref`). `contract-version-bumped`
confronts the contract with itself at the base — HEAD for a commit, the merge base of the pull
request's base in CI — and asks each change its jump. `client-version-current` confronts each call
that declares the version it accepts (`@operationId: id@1.1.0`) with the operation's: compatibility
is equality, and a version the contract lists among those it still serves (`x-anchors-serves`)
passes, said.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a version | `major.minor.patch`, `v` optional | another form | this unit: a change to or from it counts as a major |
| the base | the contract at HEAD, or at the merge base with `origin/$GITHUB_BASE_REF` | a contract new since the base | this unit: skipped |
| an item with no version | — | a payload change with no version to jump | this unit: a divergence naming it |

## Effects

| Effect | Description |
| --- | --- |
| `CNVRC-B01` | A payload change — the item's own, or a schema it carries — that jumps a minor or a major passes, and so does a jump with no change. (`checkContractVersionBumped`, `versionJump`) |
| `CNVRC-B02` | An operation whose handler's evidence changed since the base, its payload the same, needs at least a patch; a handler whose change is a comment does not. The handler answers for an operation with its region of the file — what comes before the first operation marker, and the lines from its marker to the next —, so a change to another handler of the same file asks it nothing; a marker not found measures the file whole. (`handlerMoved`, `handlerRegion`) |
| `CNVRC-B03` | A call at the operation's version, or at one the contract still serves, passes; the served one is said beside the current. (`checkClientVersionCurrent`) |
| `CNVRC-B04` | A call at a version the contract neither has nor serves diverges, naming it and the contract's: the client is behind. (`checkClientVersionCurrent`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CNVRC-E01` | A payload change with no jump or a patch — the item's own, or of a schema an operation carries —, or a version that goes down. | The gate fails, naming each item, its versions before and after; on a contract with no code, it says how to give it one so a waiver can name it. | A payload change under a patch reaches the clients as no change at all; it is the drift the gate exists for. |
