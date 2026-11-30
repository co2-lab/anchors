<!-- @anchors
  code: NTFYO
  updated_at: 2026-11-30
  layer: infra
-->
# Notify — the events Anchors produces, said where the project listens

> **Code**: `NTFYO`

## Overview

Anchors already produces the events a team wants to hear of: a run that stalled or died
(`anchors monitor`), a stage of the pipeline that passed or failed, a release written, gates that
bar a protected branch in CI. `notify:` routes them to a chat through an incoming webhook —
Mattermost's, whose format Slack's also fits —, each route naming the events it takes (by name, or
by family: `monitor.*`), the channel, and the environment variable that holds the webhook's URL:

```yaml
notify:
  - { events: [monitor.stalled, monitor.died, stage.failed, gates.blocked], channel: ops, webhook_env: OPS_WEBHOOK }
  - { events: [release], channel: releases, webhook_env: OPS_WEBHOOK }
```

Nothing is read back: the repository stays the source, the chat only hears. The URL is a secret,
never in the file.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| a route | its events, a channel, the variable's name | no event, an unknown one, a URL for the name | the configuration (CNFGO-E19) |
| the webhook | an URL in the variable, answering 2xx | an unset variable, another answer | this unit: says it, and the others go on (`NTFYO-E01`) |

## Effects

| Effect | Description |
| --- | --- |
| `NTFYO-B01` | An event goes, as an incoming webhook's message — its text, the route's channel, `anchors` as the sender —, to every route that takes it by name or by family, and to none other. (`Send`) |

## Errors

| Code | Condition | Result | Why |
| --- | --- | --- | --- |
| `NTFYO-E01` | A route's variable is unset, the webhook cannot be reached, or it answers other than 2xx. | The problem is returned for the caller to print on stderr, and the other routes are still sent. | A chat that did not hear must be said; a command must not fail because a chat is down. |
