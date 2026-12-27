// @anchors
//   code: GDJRG
//   ref: GVGDG

package governance

// journalGuide says what the journal of command runs keeps, where, and how a reader that
// shows the work reads it.
const journalGuide = `# Journal guide (one event for each command run)

Each Anchors command run in a project leaves one event in its journal: which command,
at which step of the process, on which files, with what result, in which session. It
is what a board, or a canvas of the sessions running, needs to show where the work is
without asking anyone — the agents do the work through Anchors, and Anchors writes
down each step it was asked for.

## What an event holds

    command     anchors check
    worktree    the root it ran in — the worktrees of a repository share one journal
    steps       the process steps this command is the work of (anchors process show --json)
    files       the arguments and flag values that name a file of the project
    flags       the flags given, by NAME — never their values
    ref/commit  the branch and the commit
    exit/result the exit code; ok or failed
    findings    per gate: failures, divergences, pending items, and how many block
    waivers     the gates a commit message waived, <gate>@<CODE> — never the reason
    parent      the run that started this one: a hook's verify, for its check
    startedAt, durationMs
    session     ANCHORS_SESSION, the hosting session's id, the machine

Summaries only: no file content, no commit message, no free text. A reader that needs
more asks the command that knows (check --json, board --json, process show --json).

## Where it lives

In git's common folder (` + "`anchors journal --where`" + `): every worktree of the repository
writes to the same journal, and none of it is in the tree, so a commit never carries
it and a dirty ` + "`git status`" + ` never comes from it. One file per run: two commands
ending at once never write the same file. Outside git, in the user's cache.

It keeps the newest 2000 runs of the last 30 days. The journal is not the history —
whoever shows the work keeps its own, reading with a cursor:

    anchors journal --json --since <cursor>

The answer (anchors.journal/v1) lists the runs after the cursor, oldest first, and the
cursor to ask from next time. A cursor older than the oldest run kept answers
"gap": true — some runs were trimmed before the reader came back.

## In anchors.yaml

    journal:
      session_env: HOST_SESSION_ID   # the variable holding the hosting session's id
      keep: 2000                     # the newest runs kept
      max_age: 720h                  # a run older than this goes
      enabled: false                 # keeps no journal

With no session_env, or when its variable is empty, the hosting session's id is read
from ANCHORS_EXTERNAL_SESSION: a host that opens an agent's session sets it there, and
no repository needs to change.

Not journaled: help, version, the journal itself, and the hidden commands a machine
calls on every tool call or tick — the agent's hook, the watcher's loop.
`
