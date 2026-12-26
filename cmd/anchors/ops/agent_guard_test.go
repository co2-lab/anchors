// @anchors
//   code: AGGRT
//   ref: AGGRG

package ops

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/snapshot"
)

func guardProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	cfg := "version: 8\nlayers:\n  code:\n    kind: code\n    pattern: \"src/*.go\"\ngates:\n  - name: flagged\n    on: [code]\n    run: \"true\"\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func guardCall(event, cwd, command string) guardInput {
	in := guardInput{Event: event, Cwd: cwd}
	in.Input.Command = command
	return in
}

func noBrief(string) string { return "BRIEF" }

func TestAgentGuard(t *testing.T) {
	root := guardProject(t)
	t.Run("AGGRG-B01: Outside a project the guard gives no answer", func(t *testing.T) {
		if out := guard(guardCall("PreToolUse", t.TempDir(), `git commit -m "bad subject"`), noBrief); out != nil {
			t.Errorf("outside a project: %+v", out)
		}
	})
	t.Run("AGGRG-B02: The session starts with the brief and where the answers are", func(t *testing.T) {
		out := guard(guardCall("SessionStart", root, ""), noBrief)
		if out == nil || !strings.Contains(out.Specific.Context, "BRIEF") || !strings.Contains(out.Specific.Context, "anchors ready") ||
			!strings.Contains(out.Specific.Context, "where, query, refs, unit_show, test_changed, check, close (the groups") || !strings.Contains(out.Specific.Context, "anchors://guide/<topic>") {
			t.Errorf("session start: %+v", out)
		}
	})
	t.Run("AGGRG-B03: A commit whose message the commit-msg hook would refuse is denied before the gates", func(t *testing.T) {
		out := guard(guardCall("PreToolUse", root, `git add a && git commit -m "bad subject"`), noBrief)
		if out == nil || out.Specific.Decision != "deny" || !strings.Contains(out.Specific.Reason, "subject") {
			t.Errorf("a malformed subject is denied: %+v", out)
		}
		out = guard(guardCall("PreToolUse", root, "git commit -q -F - <<'EOF'\nfix(x): the parser [skip-nothere: why]\n\nbody\nEOF"), noBrief)
		if out == nil || out.Specific.Decision != "deny" || !strings.Contains(out.Specific.Reason, "nothere") {
			t.Errorf("an undeclared gate's waiver is denied: %+v", out)
		}
		if out := guard(guardCall("PreToolUse", root, `git commit -m "fix(x): the parser" -m "[skip-flagged: known]"`), noBrief); out != nil {
			t.Errorf("a good message passes: %+v", out)
		}
		if out := guard(guardCall("PreToolUse", root, `git commit -m "$(cat msg)"`), noBrief); out != nil {
			t.Errorf("a message built by the shell is not read: %+v", out)
		}
		msg := filepath.Join(root, "msg.txt")
		_ = os.WriteFile(msg, []byte("nope\n"), 0o644)
		if out := guard(guardCall("PreToolUse", root, "git commit -F msg.txt"), noBrief); out == nil || out.Specific.Decision != "deny" {
			t.Errorf("a -F file is read: %+v", out)
		}
	})
	t.Run("AGGRG-B04: A push that would time out is refused, and a stash is told of the tree it leaves", func(t *testing.T) {
		if out := guard(guardCall("PreToolUse", root, "git push origin main"), noBrief); out == nil || out.Specific.Decision != "deny" || !strings.Contains(out.Specific.Reason, "600000") {
			t.Errorf("push with the default timeout: %+v", out)
		}
		long := guardCall("PreToolUse", root, "git push origin main")
		long.Input.Timeout = 600000
		bg := guardCall("PreToolUse", root, "git push origin main")
		bg.Input.Background = true
		if out := guard(long, noBrief); out != nil {
			t.Errorf("push with a long timeout: %+v", out)
		}
		if out := guard(bg, noBrief); out != nil {
			t.Errorf("push in the background: %+v", out)
		}
		if out := guard(guardCall("PreToolUse", root, "git stash"), noBrief); out == nil || !strings.Contains(out.Specific.Context, "The stash ran") {
			t.Errorf("stash: %+v", out)
		}
		if out := guard(guardCall("PreToolUse", root, "git stash pop"), noBrief); out != nil {
			t.Errorf("stash pop says nothing: %+v", out)
		}
	})
	t.Run("AGGRG-B05: After a merge the map build is recalled", func(t *testing.T) {
		if out := guard(guardCall("PostToolUse", root, "git merge --no-ff feat/x"), noBrief); out == nil || !strings.Contains(out.Specific.Context, "anchors map build") {
			t.Errorf("merge: %+v", out)
		}
		if out := guard(guardCall("PostToolUse", root, "git status"), noBrief); out != nil {
			t.Errorf("status says nothing: %+v", out)
		}
	})
	t.Run("AGGRG-B06: The shell line is read loosely, and text in quotes is not a command", func(t *testing.T) {
		got := gitCommands(`PATH=/b:$PATH git -C /r -c a=b commit -q -m "a b; c" ; echo git push | cat`, "/s")
		if len(got) != 1 || got[0].sub != "commit" || got[0].args[2] != "a b; c" || got[0].dir != within("/s", "/r") {
			t.Errorf("read: %+v", got)
		}
		if got := gitCommands("ls -la", "/s"); len(got) != 0 {
			t.Errorf("not git: %+v", got)
		}
		if got := gitCommands(`echo 'a && git commit -m bad' > x; printf "%s" "x | git push"`, "/s"); len(got) != 0 {
			t.Errorf("a git command inside quotes is text: %+v", got)
		}
		got = gitCommands("cd wt && git add . && git commit -F - <<'EOF'\nfix(x): y; z && w\nEOF", "/s")
		if len(got) != 2 || got[1].sub != "commit" || got[1].dir != filepath.Join("/s", "wt") || got[1].args[len(got[1].args)-2] != "\x00heredoc" {
			t.Errorf("cd and a heredoc: %+v", got)
		}
	})
	t.Run("AGGRG-B08: A command is judged in the project of the folder it runs in", func(t *testing.T) {
		wt := guardProject(t)
		_ = os.WriteFile(filepath.Join(wt, "anchors.graph.yaml"), []byte("version: 9\nnodes:\n    - id: src/b.go\n      kind: code\n      code: NEWCD\n      file_code: NEWCD\nedges: []\n"), 0o644)
		_ = os.WriteFile(filepath.Join(root, "anchors.graph.yaml"), []byte("version: 9\nnodes: []\nedges: []\n"), 0o644)
		defer os.Remove(filepath.Join(root, "anchors.graph.yaml"))
		msg := ` commit -m "fix(x): y [skip-flagged@NEWCD: why]"`
		if out := guard(guardCall("PreToolUse", root, "git"+msg), noBrief); out == nil || !strings.Contains(out.Specific.Reason, "NEWCD") {
			t.Errorf("in the session's folder the code is unknown: %+v", out)
		}
		for _, line := range []string{"cd " + wt + " && git" + msg, "git -C " + wt + msg} {
			if out := guard(guardCall("PreToolUse", root, line), noBrief); out != nil {
				t.Errorf("judged in the worktree, the code is known: %s → %+v", line, out)
			}
		}
		if out := guard(guardCall("PreToolUse", t.TempDir(), "cd "+wt+` && git commit -m "bad"`), noBrief); out == nil || out.Specific.Decision != "deny" {
			t.Errorf("a session outside any project, a commit inside one: %+v", out)
		}
	})
	t.Run("AGGRG-E01: Input that is not the hook's JSON gets no answer", func(t *testing.T) {
		cmd := newAgentGuardCmd()
		var out bytes.Buffer
		cmd.SetIn(strings.NewReader("not json"))
		cmd.SetOut(&out)
		cmd.SetArgs(nil)
		if err := cmd.Execute(); err != nil || out.Len() != 0 {
			t.Errorf("not json: %v %q", err, out.String())
		}
	})
	t.Run("AGGRG-B07: A session with no Anchors identity gets one of its own", func(t *testing.T) {
		env := filepath.Join(t.TempDir(), "env")
		t.Setenv("CLAUDE_ENV_FILE", env)
		t.Setenv("ANCHORS_SESSION", "")
		in := guardCall("SessionStart", root, "")
		in.SessionID = "ab12-cd34-ef56"
		guard(in, noBrief)
		if b, _ := os.ReadFile(env); string(b) != "export ANCHORS_SESSION=claude-ab12cd34\n" {
			t.Errorf("env file: %q", b)
		}
		t.Setenv("ANCHORS_SESSION", "mine")
		_ = os.Remove(env)
		guard(in, noBrief)
		if _, err := os.Stat(env); err == nil {
			t.Error("a named session was renamed")
		}
	})
}

func TestGuard_editTouchesTheHeader(t *testing.T) {
	t.Run("AGGRG-B09: An edit keeps its header's date", func(t *testing.T) {})
	root := guardProject(t)
	var asked []string
	orig := touchFile
	defer func() { touchFile = orig }()
	touchFile = func(r, rel string) (string, bool) {
		asked = append(asked, rel)
		return "2026-12-23", rel == "src/a.go"
	}
	edit := func(tool, cwd, file string) *guardOutput {
		in := guardCall("PostToolUse", cwd, "")
		in.Tool = tool
		in.Input.FilePath = file
		return guard(in, noBrief)
	}
	out := edit("Edit", root, filepath.Join(root, "src", "a.go"))
	if out == nil || !strings.Contains(out.Specific.Context, "The edit went through") || !strings.Contains(out.Specific.Context, "2026-12-23 in src/a.go") ||
		!strings.Contains(out.Specific.Context, "changed on disk") || !strings.Contains(out.Specific.Context, "by hand") {
		t.Errorf("the touched file is said: %+v", out)
	}
	if out := edit("Write", root, "src/b.go"); out != nil {
		t.Errorf("nothing written, no answer: %+v", out)
	}
	if out := edit("Edit", t.TempDir(), filepath.Join(t.TempDir(), "x.go")); out != nil {
		t.Errorf("outside a project, no answer: %+v", out)
	}
	if out := edit("Read", root, "src/a.go"); out != nil {
		t.Errorf("a tool that does not write: %+v", out)
	}
	if strings.Join(asked, ",") != "src/a.go,src/b.go" {
		t.Errorf("touch asked for: %v", asked)
	}
}

func TestGuard_readOfWhatAnchorsWrites(t *testing.T) {
	t.Run("AGGRG-B10: A read of a file Anchors writes is pointed to the command", func(t *testing.T) {})
	root := guardProject(t)
	read := func(file string) *guardOutput {
		in := guardCall("PostToolUse", root, "")
		in.Tool = "Read"
		in.Input.FilePath = file
		return guard(in, noBrief)
	}
	for _, f := range []string{"anchors.progress.md", "anchors.board.yaml", "anchors.graph.yaml", ".anchors/check-all.txt"} {
		out := read(filepath.Join(root, f))
		if out == nil || !strings.Contains(out.Specific.Context, "The read went through") || !strings.Contains(out.Specific.Context, f) ||
			!strings.Contains(out.Specific.Context, "anchors progress") || out.Specific.Decision != "" {
			t.Errorf("%s: the read passes and the command is named: %+v", f, out)
		}
	}
	if out := read(filepath.Join(root, "src", "a.go")); out != nil {
		t.Errorf("a project file, no answer: %+v", out)
	}
}

func TestGuard_readOfAManagedFile(t *testing.T) {
	t.Run("AGGRG-B11: A read of a file another tool keeps is pointed to its command", func(t *testing.T) {})
	root := guardProject(t)
	b, _ := os.ReadFile(filepath.Join(root, "anchors.yaml"))
	os.WriteFile(filepath.Join(root, "anchors.yaml"), append(b, []byte("managed:\n  - files: [pnpm-lock.yaml]\n    by: pnpm\n    ask: \"pnpm why <package>\"\n")...), 0o644)
	in := guardCall("PostToolUse", root, "")
	in.Tool = "Read"
	in.Input.FilePath = filepath.Join(root, "pnpm-lock.yaml")
	out := guard(in, noBrief)
	if out == nil || !strings.Contains(out.Specific.Context, "The read went through") || !strings.Contains(out.Specific.Context, "pnpm why <package>") || !strings.Contains(out.Specific.Context, "by hand") {
		t.Errorf("the tool and its command are named: %+v", out)
	}
	in.Input.FilePath = filepath.Join(root, "yarn.lock")
	if out := guard(in, noBrief); out != nil {
		t.Errorf("an undeclared file, no answer: %+v", out)
	}
}

func TestGuard_snapshotBeforeADiscard(t *testing.T) {
	root := guardProject(t)
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	git("commit", "-qm", "init")
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Run("AGGRG-B12: A command that discards uncommitted work runs after a copy of it is kept", func(t *testing.T) {
		out := guard(guardCall("PreToolUse", root, "git checkout -- a.txt"), noBrief)
		if out == nil || out.Specific.Decision != "" || !strings.Contains(out.Specific.Context, "The command runs") || !strings.Contains(out.Specific.Context, "anchors snapshot restore") {
			t.Fatalf("a copy, and it runs: %+v", out)
		}
		if ms, _ := snapshot.List(root); len(ms) != 1 || ms[0].Files[0].Path != "a.txt" {
			t.Errorf("a.txt kept: %+v", ms)
		}
		if out := guard(guardCall("PreToolUse", root, "ANCHORS_NO_SNAPSHOT=1 git checkout -- a.txt"), noBrief); out != nil {
			t.Errorf("asked for no copy, none: %+v", out)
		}
		if out := guard(guardCall("PreToolUse", root, "git log --oneline"), noBrief); out != nil {
			t.Errorf("a command that discards nothing: %+v", out)
		}
	})
	t.Run("AGGRG-B13: A discard whose copy cannot be kept is refused, with the ways out", func(t *testing.T) {
		dir, _ := snapshot.Dir(root)
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dir, []byte("not a folder"), 0o644); err != nil {
			t.Fatal(err)
		}
		out := guard(guardCall("PreToolUse", root, "git reset --hard"), noBrief)
		if out == nil || out.Specific.Decision != "deny" || !strings.Contains(out.Specific.Reason, "ANCHORS_NO_SNAPSHOT=1 git reset --hard") || !strings.Contains(out.Specific.Reason, "anchors snapshot prune") {
			t.Errorf("refused, with the ways out: %+v", out)
		}
	})
}
