---
title: Claude Code plugin
description: "The branch's brief at a session's start, a bad commit message refused before the gates run, and skills for the usual questions."
---

An agent learns what the project already knows only after paying for it: a commit message the
commit-msg hook refuses after minutes of gates, a push whose shell call times out while the
pre-push still runs, a merge that leaves the map behind. The Anchors plugin for Claude Code
answers those before they cost anything.

It needs the `anchors` CLI on `PATH`. Without it, the plugin does nothing.

## What it does

| When | What the plugin does |
| --- | --- |
| A session starts | Shows the branch's brief (`anchors brief`): how many gates run here, where the branch merges, the versions; and gives a session with no `ANCHORS_SESSION` a name of its own, which its subagents share. |
| Before `git commit` | Refuses a message the commit-msg hook would refuse — its subject, its waivers — naming what to fix, before the gates run. |
| Before `git push` | Refuses a push with a short timeout and not in the background, asking for timeout 600000: the pre-push runs the gates. |
| After `git merge` or `git pull` | Reminds to run `anchors map build` and commit the map. |

The hooks call `anchors agent-guard`. Outside a project with an `anchors.yaml`, it says nothing.

## Skills

| Skill | For |
| --- | --- |
| `/anchors:ready` | Would this branch pass its merge? `anchors ready`, then each blocking gate in full. |
| `/anchors:why` | Why a gate failed, and the ways out. |
| `/anchors:msg` | A commit message the commit-msg hook accepts, waivers included. |
| `/anchors:retest` | The tests a change can break, run again and ingested. |
| `/anchors:evidence` | Stale evidence brought up to date, in order. |
| `/anchors:next` | Where the project stands and the next step. |
| `/anchors:unit` | A new unit with codes that do not collide. |

## Installing

For yourself:

```sh
claude plugin marketplace add co2-lab/anchors
claude plugin install anchors@anchors
```

For everyone working on a project:

```sh
anchors install-hooks --plugin
```

It writes the marketplace and `enabledPlugins` into `.claude/settings.json`. Commit it: each
collaborator is offered the plugin when trusting the folder. `anchors doctor` tells a project
that keeps a `CLAUDE.md` or `.claude/` without the plugin recommended, and `anchors guide plugin`
says the same as this page.
