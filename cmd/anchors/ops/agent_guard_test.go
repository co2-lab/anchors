// @anchors
//   code: AGGRT
//   ref: AGGRG

package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
		if out == nil || !strings.Contains(out.Specific.Context, "BRIEF") || !strings.Contains(out.Specific.Context, "anchors ready") {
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
	t.Run("AGGRG-B06: The shell line is read loosely", func(t *testing.T) {
		got := gitCommands(`cd x && PATH=/b:$PATH git -C /r -c a=b commit -q -m "a b; c" ; echo git push | cat`)
		if len(got) != 1 || got[0].sub != "commit" || got[0].args[2] != "a b" {
			t.Errorf("read: %+v", got)
		}
		if got := gitCommands("ls -la"); len(got) != 0 {
			t.Errorf("not git: %+v", got)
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
