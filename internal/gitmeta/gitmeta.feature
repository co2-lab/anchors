# language: en
# @anchors
#   code: GTFTA
#   ref: GTMTG
#   updated_at: 2026-12-27
#   layer: feature

@GTMTG
Feature: GitMeta — what git knows about the files: last commit dates, pending changes, HEAD, dirty count

  @GTMTG-B01 @unit-level
  Scenario: Today is the system date
    Given the system clock
    When today is asked
    Then it is the system date formatted year-month-day

  @GTMTG-B02 @unit-level
  Scenario: The last commit date is the day of the most recent commit of the file
    Given a repository where "a.txt" was committed on 2026-01-10 and again on 2026-03-05
    When the last commit date of "a.txt" and of the never-committed "nao-existe.txt" is asked
    Then "a.txt" gives "2026-03-05" and "nao-existe.txt" gives no date

  @GTMTG-B03 @unit-level
  Scenario: The bulk reader gives each file its most recent commit day
    Given a repository where "a.txt" and "pkg/b.txt" were committed on 2026-01-10 and "a.txt" again on 2026-03-05
    When every commit date is read at once
    Then "a.txt" is "2026-03-05", "pkg/b.txt" is "2026-01-10", and a folder outside any repository gives an empty map

  @GTMTG-B04 @unit-level
  Scenario: A new file in a repository has pending changes, and the question was asked
    Given a new repository holding the uncommitted file "a.go"
    When its pending changes are asked
    Then the answer is changed and known

  @GTMTG-B05 @unit-level
  Scenario: The shortcut says yes after an edit and no after a commit
    Given a repository where "a.txt" was just committed
    When the shortcut is asked before and after editing "a.txt"
    Then it answers no and then yes

  @GTMTG-B06 @unit-level
  Scenario: HEAD is the short hash and subject, and unknown without a commit
    Given a repository with no commit, a folder outside any repository, and a repository whose last commit is "feat: the subject line"
    When HEAD is asked of each
    Then the first two are not known and the third gives its short hash and "feat: the subject line"

  @GTMTG-B07 @unit-level
  Scenario: The dirty count counts the modified files of a real repository
    Given a new empty repository
    When the dirty count is asked before and after writing "novo.txt"
    Then it is 0 and then 1

  @GTMTG-X01 @unit-level
  Scenario: A tree that could not be counted is not reported clean
    Given a folder outside any repository
    When the dirty count is asked
    Then it is negative, never 0

  @GTMTG-X02 @unit-level
  Scenario: Outside a repository the pending-change question is not known
    Given a folder outside any repository
    When the pending changes of "qualquer.go" are asked
    Then the answer is not known and not changed

  @GTMTG-B08 @unit-level
  Scenario: A file's content at the last commit
    Given a repository with a committed file edited since, a new file, and a directory with no repository
    When the content at HEAD is asked for each
    Then the committed version comes back for the first, and nothing for the other two

  @GTMTG-B09 @unit-level
  Scenario: The commit's own changes, from the index
    Given a committed file edited and not staged, one staged, and a new one added
    When each is asked whether the commit changes it
    Then the unstaged one does not, the other two do, and outside a repository it cannot be told

  @GTMTG-B20 @unit-level
  Scenario: A merge-back that keeps the branch's tree brings in no date
    Given a file changed on the branch on the 7th, another branch squashing it and a second file on the 8th, merged back with the branch's tree
    When the bulk reader reads the dates
    Then the first file has the 7th and the second its base day

  @GTMTG-B21 @unit-level
  Scenario: The files with uncommitted changes are read in one status, relative to the root
    Given a repository whose project root is a subdirectory, with a clean file, an edited one, a new one, and an edit outside the root
    When the dirty files of the root are read
    Then the edited and the new file are listed by their path from the root, and nothing else; outside git the answer is unknown

  @GTMTG-B22 @unit-level
  Scenario: The bulk date reader under a folder gives paths relative to it
    Given a repository with a file at its root and one under pkg, each committed on its own day
    When the dates are read under pkg, and then at the root
    Then pkg gives b.txt its day and leaves the root's file out, and the root gives both

  @GTMTG-B23 @unit-level
  Scenario: The worktrees of a repository are listed
    Given a repository with a subfolder and a second worktree, and a folder outside any repository
    When the worktrees of the subfolder are listed, and of the folder outside
    Then both trees are listed at that subfolder, and the folder outside lists itself

  @GTMTG-B13 @unit-level
  Scenario: The worktrees share one git folder
    Given a repository with a second worktree, and a folder outside any repository
    When the shared git folder is asked from each
    Then both trees give the same absolute folder, and the folder outside gives none

  @GTMTG-B14 @unit-level
  Scenario: The hooks folder is found
    Given a repository with a second worktree, and a folder outside any repository
    When the hooks folder is asked from each
    Then both give the repository's hooks folder, absolute, and the folder outside gives none

  @GTMTG-B15 @unit-level
  Scenario: A run's moment names the commit it measured, and a file as that commit has it
    Given two commits a day apart, the file changed in the second
    When the commit of a moment between them, of a moment before both, and the file at the first are asked
    Then the first commit, none, and the file's first content come back, and its time is the first commit's

  @GTMTG-B16 @unit-level
  Scenario: The project's files are tracked and new, never ignored
    Given a repository with a committed file, a new file, and an ignored one
    When its files are listed, and those of a folder that is no repository
    Then the committed and the new are listed and the ignored is not, and the folder has none

  @GTMTG-B17 @unit-level
  Scenario: The moves since HEAD are read
    Given a file committed, then moved with git mv
    When the moves are read before the first commit and after the move
    Then none, then the move by its old and new paths

  @GTMTG-B18 @unit-level
  Scenario: A merge dates the files it changed, not the ones it brought unchanged
    Given a branch adding two files on the 11th, merged on the 12th with one of them edited in the merge
    When the bulk reader reads the dates
    Then the edited file has the 12th and the other the 11th

  @GTMTG-B10 @unit-level
  Scenario: A run's staged changes are listed by one git call and answered from the list, in a folder inside the repository too
    Given a.md changed and not staged, sub/b.md changed and staged, sub/c.md new and staged
    When a run asks about each, from the root and from sub, and then a.md is staged
    Then a.md is not staged, b.md and c.md are, sub names its own files, and a.md stays as the run first listed it

  @GTMTG-B11 @unit-level
  Scenario: The commit dates are read once per HEAD and kept in the common git folder; a new commit reads them again
    Given a commit of a.txt on 2026-01-10, its kept answer edited by hand, then a new commit
    When the dates are read each time
    Then the first read keeps its answer, the same HEAD reads the edited one, and the new HEAD reads 2026-03-05

  @GTMTG-B12 @unit-level
  Scenario: A run's changes outside the index are listed by one git call: a file staged and changed again is in it, one fully staged is not
    Given a.md staged at v2, and b.md staged at v2 and then changed to v3 in the tree
    When a run asks about each
    Then b.md has changes outside the index and a.md does not, and outside a repository it cannot be told

  @GTMTG-B19 @unit-level
  Scenario: The paths a file had before are read from the history and the moves since HEAD
    Given a file committed, renamed in a commit, renamed again in another, then moved and not committed
    When the past paths are read
    Then the file's path now lists the three it had, newest first, and nothing is read before a first commit

  @GTMTG-B24 @unit-level
  Scenario: Many files are read as a commit has them through one process
    Given a repository whose first commit has a file and lacks another
    When a commit reader of the first commit reads both, the first twice
    Then the file comes as the commit has it each time, and the one it lacks has none

  @GTMTG-B25 @unit-level
  Scenario: A file a merge kept from one parent follows that parent alone
    Given a file dated on the 25th on develop and only re-dated on the 26th on production, merged with develop's copy kept and production's other file brought in
    When the bulk reader reads the dates
    Then the kept file has develop's 25th, the other file production's 26th, as the one-file reader says
