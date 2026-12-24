<!-- @anchors
  code: AGGRG
  updated_at: 2026-12-24
  layer: comando
-->
# AgentGuard — an agent harness's hook answered before the gates spend minutes

> **Code**: `AGGRG`

## Overview

An agent learned what the project already knew only after paying for it: a commit message the
commit-msg hook refused after minutes of gates, a push that timed out the shell call while the
pre-push still ran, a check run with the work stashed, a merge that left the map behind. An agent
harness (Claude Code's plugin) calls `anchors agent-guard` from its hooks with the hook's JSON on
stdin, and the guard answers in the hook's JSON: context the agent reads, or the refusal of a
commit whose message would be refused anyway.

The guard never stands in the way by mistake: outside a project, for input it cannot read and for
any command it does not speak of, it prints nothing and exits 0. It refuses only a message on the
command line that the commit-msg hook would refuse.

## Domain

| Input | Accepts | Outside the domain | Who guarantees |
| --- | --- | --- | --- |
| stdin | the hook's JSON: `hook_event_name`, `cwd`, `tool_input.command` | anything else — no answer | this unit |
| the shell line | `cd <dir>`, `git [-C dir] [-c k=v] <sub> …` chained by `&&`, `\|\|`, `;`, `\|`, a heredoc's body | a message built by the shell (`$(…)`), an editor | this unit: no message read, no refusal |

## Effects

| Effect | Description |
| --- | --- |
| `AGGRG-B01` | Outside a project (no `anchors.yaml` from the folder up — the session's at its start, the command's folder for a command, AGGRG-B08) the guard gives no answer. (`guard`, `guardRoot`) |
| `AGGRG-B02` | At `SessionStart` the answer is context: the brief of the project, a line naming the MCP tools the project's groups offer (`mcp.toolsets`, MCSPM-B05), to use instead of grep, Read or a chain of commands, the guides as resources and the `tools` skill, and the commands that answer the usual questions (`ready`, `commit-msg -m`, the guides). (`sessionContext`) |
| `AGGRG-B07` | At `SessionStart`, with the harness's environment file named (`CLAUDE_ENV_FILE`) and no `ANCHORS_SESSION`, the guard appends `export ANCHORS_SESSION=claude-<first 8 letters and digits of the session id>` to it, and the brief it shows already sees that name; a session already named keeps its name. (`nameSession`) |
| `AGGRG-B03` | Before a `git commit` whose message is on the line (`-m` parts joined by a blank line, `-F` file, a heredoc's body), the guard denies it when the commit-msg hook would refuse the message — its subject, its Bug footer, its waivers (CMMSC-B17) — naming each problem; a message it cannot read is never denied. (`commitMessage`, `messageProblems`) |
| `AGGRG-B04` | Before a `git push` run neither in the background nor with a timeout of at least 600000 ms, the guard denies it, the reason saying to run the same push again with that timeout or in the background: the pre-push runs the gates, and a context would reach the agent only with the result, after the call timed out. Before a `git stash` that stashes, context saying the stash ran and that a check then judges the tree without the stashed changes. (`guard`) |
| `AGGRG-B05` | After a `git merge` or `git pull` the answer is context, saying the command ran: `anchors map build`, and the map committed if it changed, never edited by hand. (`guard`) |
| `AGGRG-B06` | The shell line is read loosely: environment assignments before the command, `-C` and `-c` before the subcommand, quotes, chained commands; it is cut at `&&`, `\|\|`, `;`, `\|` and new lines only outside quotes, so a git command written inside a string is text; a heredoc's opening ends the cut, its body kept for the command it feeds; a command that is not git is not spoken of. (`shellCommands`, `gitCommands`, `shellWords`) |
| `AGGRG-B08` | A git command is judged in the project of the folder it runs in: the session's, the one an earlier `cd` of the line moved to, or its own `-C`; a `-F` file is read from there. A session outside any project is answered for a command that runs inside one. (`gitCommands`, `within`, `guard`) |
| `AGGRG-B09` | After an Edit, Write, MultiEdit or NotebookEdit of a file inside a project (a relative path read from the session's folder), the file's `updated_at` is set as `anchors touch <file>` decides. When it was written, the answer says the edit went through, the date, that the file changed on disk, and not to edit the date by hand; when nothing was written, or the file is outside a project, there is no answer. (`editTools`, `touchFile`) |
| `AGGRG-B10` | After a Read of a file Anchors writes while the agent works — the progress, the board, the map and its signals, the renames, the marks, anything under `.anchors/` —, the agent is told the read went through and which commands answer the same without the notices of a file changed on disk: `anchors progress`, `anchors position`, `anchors board`, `anchors queue list`, the MCP tools. A read of any other file, or outside a project, gets no answer. (`readHint`, `relInProject`) |
| `AGGRG-B11` | After a Read of a file `managed:` declares, the agent is told the read went through, which tool keeps the file and the command that answers about it, and never to edit it by hand. A file `managed:` does not declare gets no answer. (`managedHint`) |
| `AGGRG-B12` | Before a command that discards uncommitted work (the ones `SNPSH-B01` names), the files and stashes it would discard are kept in a snapshot. The command runs, and the agent is told the snapshot's id and that `anchors snapshot restore <id>` brings the work back. After the command, the snapshot records what it left. A command preceded by `ANCHORS_NO_SNAPSHOT=1`, or one with nothing uncommitted to discard, keeps nothing and gets no answer. (`snapshotBefore`, `discardCommands`, `newSnapshotCmd`) |
| `AGGRG-B13` | A discard whose snapshot cannot be kept, because it is too large for the cap or because writing failed, is refused with the reason and the ways out: `anchors snapshot prune`, committing or copying the files, or `ANCHORS_NO_SNAPSHOT=1 <command>` to discard with no copy. Letting it run with no copy would defeat the point. (`snapshotBefore`) |

## Errors

| Code | Condition | Behaviour |
| --- | --- | --- |
| `AGGRG-E01` | stdin is not the hook's JSON | no answer, exit 0; the reason on stderr, which the harness keeps in its log |
