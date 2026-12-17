<!-- @anchors
  code: PBCNP
  updated_at: 2026-12-17
  layer: config
-->
# PublishConfig — where each gate's commit status goes

> **Code**: `PBCNP`

## Overview

`publish:` says where `anchors check --publish` posts each gate's outcome as a commit status
(CMSTC), and where `anchors check --last --ci` reads them back. Every field is optional: in a CI
run the forge, its API, the repository and the token are read from the runner's environment.

```yaml
publish:
  forge: gitea                    # github | gitea (Forgejo speaks gitea's API)
  api: https://forge.example/api/v1
  repo: acme/app
  token_env: FORGE_TOKEN
  context: "anchors/{gate}"
```

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| `forge` | github, gitea | anything else | this unit, refusing the file |
| `context` | a name holding `{gate}` | one without it | this unit, refusing the file |
| `repo` | owner/name | anything else | this unit, refusing the file |

## Effects

| Effect | Description |
| --- | --- |
| `PBCNP-B01` | A gate's status is named by `context` with `{gate}` for the gate — `anchors/{gate}` when undeclared. (`StatusContext`) |
| `PBCNP-B02` | A forge Anchors does not speak, a context with no `{gate}` or a repository that is not owner/name refuses the file. (`validatePublish`) |
| `PBCNP-B03` | `notes` says whether the check's whole result also goes to a git note of the commit — on unless `false` —, and `note_findings` how many findings per gate it keeps, 200 when absent; a negative count is refused. (`NotesOn`, `NoteFindingsCap`) |
| `PBCNP-B04` | `ledger:` names the repository apart where the CI's notes live — `remote`, a git URL or a path, required —, the environment variable of a token to reach it over https, and how many days a note is kept (`90d`; absent, forever); a keep that is no count of days is refused. (`Ledger`, `KeepDays`, `validateLedger`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `PBCNP-E01` | REF[PBCNP-B02]: a `publish:` no forge could take refuses the file before any status is posted | — | — |
