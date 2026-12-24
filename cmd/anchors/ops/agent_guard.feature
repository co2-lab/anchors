# language: en
# @anchors
#   code: AGGRX
#   ref: AGGRG
#   updated_at: 2026-12-24
#   layer: feature

@AGGRG
Feature: AgentGuard — an agent harness's hook answered before the gates spend minutes

  @AGGRG-B01 @unit-level
  Scenario: Outside a project the guard gives no answer
    Given a folder with no anchors.yaml above it
    When a commit with a bad message is announced there
    Then the guard gives no answer

  @AGGRG-B02 @unit-level
  Scenario: The session starts with the brief and where the answers are
    Given a project
    When the session starts
    Then the answer's context holds the brief and the ready command

  @AGGRG-B03 @unit-level
  Scenario: A commit whose message the commit-msg hook would refuse is denied before the gates
    Given a project with a declared gate
    When a commit is announced with a malformed subject, then with a waiver of an undeclared gate, then with a good message, then with a message built by the shell
    Then the first two are denied naming the problem, and the others are not

  @AGGRG-B04 @unit-level
  Scenario: A push that would time out is refused, and a stash is told of the tree it leaves
    Given a project
    When a push with the default timeout, a push with a long timeout, a push in the background and a stash are announced
    Then the first push is denied saying the timeout, the others pass, and the stash's context says it ran

  @AGGRG-B05 @unit-level
  Scenario: After a merge the map build is recalled
    Given a project
    When a merge has run
    Then the answer's context says anchors map build

  @AGGRG-B06 @unit-level
  Scenario: The shell line is read loosely, and text in quotes is not a command
    Given lines with assignments, -C, quotes, chained commands, a git command inside a string and a heredoc
    When the git commands are read
    Then each git subcommand is found with its words and folder, the one inside a string is not, and the heredoc feeds the commit

  @AGGRG-B08 @unit-level
  Scenario: A command is judged in the project of the folder it runs in
    Given a session in a tree whose map lacks a code, and a worktree whose map has it
    When a commit waiving that code is announced plainly, after cd into the worktree, and with git -C
    Then only the plain one is denied, and a session outside any project is answered for a commit inside one

  @AGGRG-E01 @unit-level
  Scenario: Input that is not the hook's JSON gets no answer
    Given stdin that is not JSON
    When the command runs
    Then it prints nothing and succeeds

  @AGGRG-B07 @unit-level
  Scenario: A session with no Anchors identity gets one of its own
    Given the harness's environment file, and no ANCHORS_SESSION
    When the session starts
    Then the file exports ANCHORS_SESSION as claude and the session id's first letters, and a session already named is left alone

  @AGGRG-B09 @unit-level
  Scenario: An edit keeps its header's date
    Given a project and a stand-in for touch
    When files are edited inside the project, by a relative path, outside it, and by a tool that does not write
    Then the touched file is answered with the date and that it changed on disk, the untouched and outside ones get no answer

  @AGGRG-B10 @unit-level
  Scenario: A read of a file Anchors writes is pointed to the command
    Given a project
    When the agent reads anchors.progress.md, anchors.board.yaml, anchors.graph.yaml or a file under .anchors/, and then src/a.go
    Then each of the first is told the read went through and the command that answers instead, and src/a.go gets no answer

  @AGGRG-B11 @unit-level
  Scenario: A read of a file another tool keeps is pointed to its command
    Given a project whose managed: declares pnpm-lock.yaml, kept by pnpm, asked with `pnpm why <package>`
    When the agent reads pnpm-lock.yaml, and then yarn.lock
    Then the first is told pnpm keeps it and `pnpm why <package>` answers, and the second gets no answer

  @AGGRG-B12 @unit-level
  Scenario: A command that discards uncommitted work runs after a copy of it is kept
    Given a repository with a.txt changed
    When the agent runs git checkout -- a.txt, then the same with ANCHORS_NO_SNAPSHOT=1, then git log
    Then the first runs and is told the snapshot and how to restore it, a.txt is kept, and the other two get no answer

  @AGGRG-B13 @unit-level
  Scenario: A discard whose copy cannot be kept is refused, with the ways out
    Given a repository whose snapshots folder cannot be written
    When the agent runs git reset --hard
    Then it is refused, pointing to anchors snapshot prune and ANCHORS_NO_SNAPSHOT=1 git reset --hard
