<!-- @anchors
  code: CMSTC
  updated_at: 2026-12-25
  layer: infra
-->
# CommitStatus — each gate's outcome as a commit status, on GitHub, Gitea and Forgejo

> **Code**: `CMSTC`

## Overview

Posts each gate's outcome as a commit status of its own — `anchors/<gate>` by default — so a
branch protection, a required check or a flow's requirement points at a gate by name, and reads
them back, so a reader sees the CI's result of a commit without running the gates on its own
machine. GitHub, Gitea and Forgejo speak the same statuses API; the token and the endpoint come
from `publish:` in anchors.yaml, else from the CI's environment.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| the target | a forge, API, repository and token, declared or from the runner | none of them | this unit: refused saying what is missing (`CMSTC-E01`) |
| the forge's answer | 2xx | anything else | this unit: refused naming the status and the answer |

## Effects

| Effect | Description |
| --- | --- |
| `CMSTC-B01` | The target is what `publish:` declares, else the runner's: a Gitea or Forgejo runner is gitea and any other github; the API, the repository, the token (GITHUB_TOKEN, else GITEA_TOKEN on gitea, or `publish.token_env`) and the run's address come from its environment. (`Resolve`, `Env`) |
| `CMSTC-B02` | A gate's status is failure when a blocking gate failed, pending while a target awaits judgment, warning on gitea when it found something it only informs of, else success; its description carries the counts, which read back into them. (`FromCounts`, `Describe`, `Parse`) |
| `CMSTC-B03` | Each status is POSTed on the commit with the forge's authorization — a bearer token on GitHub, `token` on gitea. (`Publish`) |
| `CMSTC-B04` | A commit's statuses are read — through `gh api` on GitHub with no token —, keeping the latest of each context starting with the prefix. (`Read`, `GH`) |
| `CMSTC-B05` | The check's result is kept as the note of its commit under `refs/notes/anchors`, replacing the one it had, by a neutral author; pushing it, a push refused because another job pushed notes fetches theirs, merges keeping ours for a commit both noted, and tries again, three times in all; a reader fetches the remote's notes over its own and reads the note of a commit, none when it has none. (`WriteNote`, `PushNote`, `FetchNotes`, `ReadNote`) |
| `CMSTC-B06` | The notes go to and come from the ledger the project declares, else origin; with a token over https, the header for the ledger's host is replaced by one carrying it, passed by the environment — the runner's own token reaches its repository alone, and no process's arguments show the token —, and an error never shows it. (`Remote`, `LedgerRemote`, `redact`) |
| `CMSTC-B07` | With a keep, once the notes' history holds 50 writes, the notes of commits older than the keep — or that the repository no longer has — are dropped, the notes' history rewritten as one commit holding the rest, and pushed with a lease on what the remote held, so a note another job pushed meanwhile is never lost. (`PruneNotes`, `commitTimes`) |
| `CMSTC-B08` | A read of the forge (`gh api`) or of the remote (a `git fetch` of the notes) waits `NetworkTimeout` — 20 s — for an answer, then fails saying so: a panel that asks the CI must not hang on a network that does not answer. A push, the CI's own write, waits as long as it takes. (`GH`, `remoteGit`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `CMSTC-E01` | No repository, API, commit or token to publish with, or a forge that does not answer 2xx. | Publishing fails saying what is missing, or which status the forge refused and its answer. | A status believed posted and never posted leaves a required check waiting forever. |
