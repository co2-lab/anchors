---
title: Claude Code plugin
description: "The branch's brief at a session's start, a bad commit message refused before the gates run, MCP tools that answer from the map in one call, and skills for the usual questions."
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
| Before a command that discards uncommitted work | Keeps a copy of what it would discard, then lets it run: `git checkout --`, `restore`, `reset --hard`, `switch --discard-changes`, `stash`, `stash drop`/`clear`, `clean`, `apply -R`, `git rm`, and `rm`/`mv`/`cp` over a changed tracked file. The copies live in the git dir, so `git clean -fdx` cannot remove them; `anchors snapshot restore <id>` brings one back. When the copy cannot be kept, the command is refused; `ANCHORS_NO_SNAPSHOT=1 <command>` runs it with no copy. |
| After an Edit or a Write | Sets the file's `updated_at` (`anchors touch`), at most once a day per file, and says the file changed on disk. |

The hooks call `anchors agent-guard`. Outside a project with an `anchors.yaml`, it says nothing.

## MCP tools

The plugin starts `anchors mcp`, a server whose tools answer from the project's map in one
call — what grep, Read or a chain of commands would take several for. At a session's start the
plugin names them; `anchors mcp --list` lists them with their arguments.

| Tool | Instead of |
| --- | --- |
| `where` | grep and Read for a unit code (LOGIN) or a rule code (LOGIN-B01) |
| `refs` | grep for a function, type or name the code defines |
| `unit_show` | reading a unit's spec, feature, test and code to find your way; `view: rules` for a large unit that must fit inline, `view: judge` for each rule's spec line with its tests' lines and bodies |
| `test_changed` | impact, the runner and `anchors ingest` after an edit |
| `check` | `anchors check` with a list of files, and reading its saved output |
| `rule_add` | picking the next rule code and editing the spec, the feature and the test |
| `unit_move`, `unit_rename` | moving or renaming a unit's files one by one |
| `progress` | reading or editing `anchors.progress.md` |
| `close` | checking the message, running the tests, the check and `git commit` one by one |
| `ready` | `anchors ready`, its progress shown while it runs |
| `judge_pending`, `judge` | `anchors judge` with a multi-line report quoted for the shell |
| `read`, `write`, `edit` | the host's Read, Write and Edit when sessions share a tree: the hash `read` gives makes an edit over a change made since rebased or refused (group `files`, opt-in) |

The project chooses which groups are offered (`mcp.toolsets` in `anchors.yaml`; `find` and
`work` by default), since each description weighs on every session. Each description is one
sentence; when to use each tool is said once, in the server's instructions. The long tools
(`test_changed`, `check`, `close`, `ready`) report progress while they run and stop when the
call is cancelled. The guides are resources, `anchors://guide/<topic>`, read when wanted.

Another agent that reads `.mcp.json` gets the same tools with
`"anchors": {"command": "anchors", "args": ["mcp"]}` in its `mcpServers`; `anchors doctor` notes
an `.mcp.json` without it.

## Skills

| Skill | For |
| --- | --- |
| `/anchors:ready` | Would this branch pass its merge? `anchors ready`, then each blocking gate in full. |
| `/anchors:why` | Why a gate failed, and the ways out. |
| `/anchors:msg` | A commit message the commit-msg hook accepts, waivers included. |
| `/anchors:retest` | The tests a change can break, run again and ingested. |
| `/anchors:evidence` | Stale evidence brought up to date, in order. |
| `/anchors:next` | Where the project stands and the next step. |
| `/anchors:unit` | A new unit with codes that do not collide; a rule added, a unit moved, renamed or removed. |
| `/anchors:find` | Where a code lives, who uses a name, what a unit holds — from the map. |
| `/anchors:tools` | Which tool to reach for instead of grep, Read or a chain of commands. |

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

### Only the MCP tools write

When sessions share a tree, the project can leave the agent no way to write a file but the MCP
`read`, `write` and `edit` tools, whose hash refuses or rebases a change made over someone
else's. Turn on the `files` group in `mcp.toolsets` of `anchors.yaml`, then:

```sh
anchors install-hooks --plugin --deny-native edit   # deny Edit, Write, MultiEdit, NotebookEdit
anchors install-hooks --plugin --deny-native read   # and Read, so every read carries its hash
anchors install-hooks --plugin --deny-native off    # take the entries back
```

The denies go into `permissions.deny` of `.claude/settings.json`; commit it. The shell is not
covered: a `sed -i` or a `cat >` still writes. `anchors doctor` warns when the native tools are
denied and the `files` group is not offered.
