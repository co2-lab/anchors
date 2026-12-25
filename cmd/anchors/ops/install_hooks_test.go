// @anchors
//   code: IHTNS
//   ref: INHKN

package ops

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/testkit"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/shell"
)

// O HOOK PRECISA FUNCIONAR EM WORKTREE, e `$ROOT/.git` não serve.
//
// Num worktree, `.git` é um ARQUIVO que aponta para `…/.git/worktrees/<nome>` — escrever
// dentro dele falha com `Not a directory`.
//
// MEDIDO: um agente trabalhando em worktree levou
//
//	.git/hooks/pre-commit: line 48: …/be-rev1/.git/anchors-freeze-cache: Not a directory
//
// e commitou com `--no-verify`. O hook INTEIRO deixou de rodar por causa do cache — e um
// hook que falha assim é pior que hook nenhum: ele treina quem o usa a contorná-lo.
//
// `git rev-parse --git-dir` devolve o caminho certo nos dois casos.
func TestHookAchaOGitDirEmWorktree(t *testing.T) {
	if strings.Contains(preCommitScript, `"$ROOT/.git/`) {
		t.Error("o hook monta um caminho dentro de `$ROOT/.git` — num worktree isso é um " +
			"ARQUIVO, e a escrita falha com `Not a directory`, derrubando o hook inteiro")
	}
	if !strings.Contains(preCommitScript, "rev-parse --git-dir") {
		t.Error("o hook não usa `git rev-parse --git-dir` — é o único jeito de achar o " +
			"diretório do git que funciona em clone comum E em worktree")
	}
}

// installHooks runs `anchors install-hooks` over root and returns the error and output.
func installHooks(t *testing.T, root string, flags ...string) (error, string) {
	t.Helper()
	cmd := newInstallHooksCmd()
	cmd.SetArgs(append([]string{"--root", root}, flags...))
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	var err error
	out := captureStdout(t, func() { err = cmd.Execute() })
	return err, out
}

func hookProject(t *testing.T) string {
	t.Helper()
	root := newGitRepo(t)
	writeFile(t, root, config.DefaultFile, "version: 1\n")
	return root
}

// Without anchors.yaml there is nothing to govern: the command refuses and says why.
func TestInstallHooksRequiresAnAnchorsProject(t *testing.T) {
	t.Run("INHKN-E01: A directory without anchors.yaml gets no hook", func(t *testing.T) {})
	root := newGitRepo(t)
	err, _ := installHooks(t, root)
	if err == nil || !strings.Contains(err.Error(), "anchors init") {
		t.Fatalf("want a refusal pointing at `anchors init`, got %v", err)
	}
	if _, serr := os.Stat(filepath.Join(root, ".git", "hooks", "pre-commit")); serr == nil {
		t.Error("a hook was installed in a project without anchors.yaml")
	}
}

// Outside a repository the hook has nowhere to live, and the error says that — not a raw
// git message about rev-parse.
func TestInstallHooksOutsideGitExplainsWhy(t *testing.T) {
	t.Run("INHKN-E02: Outside a repository the error explains what needs git", func(t *testing.T) {})
	isolateGit(t)
	root := t.TempDir()
	writeFile(t, root, config.DefaultFile, "version: 1\n")
	err, _ := installHooks(t, root)
	if err == nil || !strings.Contains(err.Error(), "install the pre-commit") {
		t.Fatalf("want an explanation naming what needs git, got %v", err)
	}
}

// A fresh install writes the three hooks (executable, with the marker) and registers both
// merge drivers: the attribute line and the git config that says how to call them.
func TestInstallHooksWritesTheHooksAndTheMergeDrivers(t *testing.T) {
	t.Run("INHKN-B02: A fresh install writes the four managed hooks, executable", func(t *testing.T) {})
	t.Run("INHKN-B11: The merge drivers are registered in git config and .gitattributes", func(t *testing.T) {})
	root := hookProject(t)
	err, out := installHooks(t, root)
	if err != nil {
		t.Fatalf("install-hooks: %v\n%s", err, out)
	}
	hooks := filepath.Join(root, ".git", "hooks")
	for name, want := range map[string]string{
		"pre-commit": preCommitScript, "commit-msg": commitMsgScript, "pre-push": prePushScript,
		"pre-merge-commit": preMergeCommitScript,
	} {
		p := filepath.Join(hooks, name)
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			t.Errorf("%s not written: %v", name, rerr)
			continue
		}
		if string(b) != want {
			t.Errorf("%s does not hold the managed script", name)
		}
		// Windows has no executable bit; Git for Windows runs a hook without one.
		if fi, _ := os.Stat(p); runtime.GOOS != "windows" && fi.Mode()&0o111 == 0 {
			t.Errorf("%s is not executable (%v)", name, fi.Mode())
		}
	}
	attrs, _ := os.ReadFile(filepath.Join(root, ".gitattributes"))
	for _, line := range []string{"anchors.graph.yaml merge=anchors-map", "anchors.signals.jsonl merge=anchors-signals", "anchors.progress.md merge=anchors-progress", "anchors.board.yaml merge=anchors-board-state", "anchors.events.jsonl merge=union"} {
		if strings.Count(string(attrs), line) != 1 {
			t.Errorf(".gitattributes should hold %q once:\n%s", line, attrs)
		}
	}
	for key, want := range map[string]string{
		"merge.anchors-map.driver":         "anchors map merge %O %A %B",
		"merge.anchors-signals.driver":     "anchors map merge-signals %O %A %B",
		"merge.anchors-progress.driver":    "anchors merge-progress %O %A %B",
		"merge.anchors-board-state.driver": "anchors merge-board-state %O %A %B",
	} {
		if got, _ := runGit(root, "config", "--get", key); got != want {
			t.Errorf("git config %s = %q, want %q", key, got, want)
		}
	}
	if !strings.Contains(out, "map merge driver installed") {
		t.Errorf("the output does not report the driver:\n%s", out)
	}
}

// Reinstalling is safe: the managed hooks are replaced, and the attribute lines are not
// appended a second time.
func TestInstallHooksIsIdempotent(t *testing.T) {
	t.Run("INHKN-I01: Reinstalling never duplicates an attribute line nor damages the user's lines", func(t *testing.T) {})
	root := hookProject(t)
	writeFile(t, root, ".gitattributes", "*.png binary") // no trailing newline
	if err, out := installHooks(t, root); err != nil {
		t.Fatalf("first install: %v\n%s", err, out)
	}
	err, out := installHooks(t, root)
	if err != nil {
		t.Fatalf("second install: %v\n%s", err, out)
	}
	attrs, _ := os.ReadFile(filepath.Join(root, ".gitattributes"))
	if !strings.HasPrefix(string(attrs), "*.png binary\n") {
		t.Errorf("the user's line was damaged:\n%s", attrs)
	}
	if n := strings.Count(string(attrs), "merge=anchors-map"); n != 1 {
		t.Errorf("the map driver line appears %d times after reinstalling:\n%s", n, attrs)
	}
	if !strings.Contains(out, "already configured") {
		t.Errorf("the second run should say the drivers were already there:\n%s", out)
	}
}

// A hook the user wrote is theirs. A foreign pre-commit refuses the whole install without
// --force; a foreign commit-msg or pre-push is left alone with a warning. --force replaces
// them.
func TestInstallHooksRespectsForeignHooksUnlessForced(t *testing.T) {
	t.Run("INHKN-B03: Foreign hooks are respected unless forced", func(t *testing.T) {})
	t.Run("INHKN-X01: A hook the user wrote is never replaced without --force", func(t *testing.T) {})
	root := hookProject(t)
	hooks := filepath.Join(root, ".git", "hooks")
	const mine = "#!/bin/sh\necho mine\n"
	for _, h := range []string{"pre-commit", "commit-msg", "pre-push"} {
		writeFile(t, hooks, h, mine)
	}

	err, _ := installHooks(t, root)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("a foreign pre-commit must be refused with a pointer to --force, got %v", err)
	}
	for _, h := range []string{"pre-commit", "commit-msg", "pre-push"} {
		if b, _ := os.ReadFile(filepath.Join(hooks, h)); string(b) != mine {
			t.Errorf("the refused install still overwrote the user's %s", h)
		}
	}

	// Without the foreign pre-commit the install proceeds, around the other two.
	if err := os.Remove(filepath.Join(hooks, "pre-commit")); err != nil {
		t.Fatal(err)
	}
	err, out := installHooks(t, root)
	if err != nil {
		t.Fatalf("install-hooks: %v\n%s", err, out)
	}
	for _, h := range []string{"commit-msg", "pre-push"} {
		if b, _ := os.ReadFile(filepath.Join(hooks, h)); string(b) != mine {
			t.Errorf("the user's %s was overwritten without --force", h)
		}
		if !strings.Contains(out, h+" exists and was not written by anchors") {
			t.Errorf("no warning about the foreign %s:\n%s", h, out)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(hooks, "pre-commit")); string(b) != preCommitScript {
		t.Error("the pre-commit was not installed next to the foreign hooks")
	}

	if err, out := installHooks(t, root, "--force"); err != nil {
		t.Fatalf("--force: %v\n%s", err, out)
	}
	for h, want := range map[string]string{"commit-msg": commitMsgScript, "pre-push": prePushScript} {
		if b, _ := os.ReadFile(filepath.Join(hooks, h)); string(b) != want {
			t.Errorf("--force did not replace %s", h)
		}
	}
}

// core.hooksPath wins over .git/hooks — relative to the root, or absolute.
func TestGitHooksDirHonorsCoreHooksPath(t *testing.T) {
	t.Run("INHKN-B01: The hooks go where git looks for them", func(t *testing.T) {})
	root := newGitRepo(t)
	def, err := gitHooksDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(def) != "hooks" || filepath.Base(filepath.Dir(def)) != ".git" {
		t.Errorf("default hooks dir = %s, want <root>/.git/hooks", def)
	}
	if out, err := runGit(root, "config", "core.hooksPath", ".githooks"); err != nil {
		t.Fatal(out)
	}
	if got, _ := gitHooksDir(root); got != filepath.Join(root, ".githooks") {
		t.Errorf("relative core.hooksPath: got %s", got)
	}
	abs := t.TempDir()
	if out, err := runGit(root, "config", "core.hooksPath", abs); err != nil {
		t.Fatal(out)
	}
	if got, _ := gitHooksDir(root); got != abs {
		t.Errorf("absolute core.hooksPath: got %s, want %s", got, abs)
	}
}

// Every script anchors writes carries the marker it checks on reinstall. The commit-msg
// did not (its header was `# anchors:hook — instalado por…`), so a reinstall without
// --force took the hook anchors itself wrote for the user's, and never updated it. A
// commit-msg with that old header is anchors' own too, and is replaced.
func TestInstallHooksUpdatesItsOwnCommitMsg(t *testing.T) {
	t.Run("INHKN-B04: The hooks anchors wrote, old or new, are updated on reinstall", func(t *testing.T) {})
	for name, script := range map[string]string{
		"pre-commit": preCommitScript, "commit-msg": commitMsgScript, "pre-push": prePushScript,
	} {
		if !strings.Contains(script, hookMarker) {
			t.Errorf("the %s script does not carry %q: a reinstall would take it for the user's", name, hookMarker)
		}
	}

	root := hookProject(t)
	hooks := filepath.Join(root, ".git", "hooks")
	const oldCommitMsg = "#!/usr/bin/env bash\n# anchors:hook — instalado por 'anchors install-hooks'\n" +
		"set -euo pipefail\nanchors commit-msg \"$1\"\n"
	writeFile(t, hooks, "commit-msg", oldCommitMsg)

	err, out := installHooks(t, root)
	if err != nil {
		t.Fatalf("install-hooks: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(hooks, "commit-msg")); string(b) != commitMsgScript {
		t.Errorf("the commit-msg an older anchors wrote was not updated:\n%s", b)
	}
	if strings.Contains(out, "commit-msg exists and was not written by anchors") {
		t.Errorf("anchors' own commit-msg was reported as foreign:\n%s", out)
	}

	// And the next reinstall, over the hook just written, updates it again.
	writeFile(t, hooks, "commit-msg", strings.Replace(commitMsgScript, "set -euo pipefail", "set -eu", 1))
	if err, out := installHooks(t, root); err != nil {
		t.Fatalf("second install: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(hooks, "commit-msg")); string(b) != commitMsgScript {
		t.Errorf("the commit-msg anchors wrote was not updated on reinstall:\n%s", b)
	}
}

// --- the installed scripts, run by a real git against a fake `anchors` ---

// fakeAnchors puts a fake `anchors` first on the PATH. `commit-msg` exits with
// $FAKE_MSG_STATUS, `verify` with $FAKE_VERIFY_STATUS, `--version` prints $FAKE_VERSION.
func fakeAnchors(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/bash
case "$1" in
commit-msg) exit "${FAKE_MSG_STATUS:-0}" ;;
verify) exit "${FAKE_VERIFY_STATUS:-0}" ;;
push-review) cat > "${FAKE_PUSH_REFS:-/dev/null}"; exit "${FAKE_PUSH_REVIEW_STATUS:-0}" ;;
--version) echo "anchors version ${FAKE_VERSION:-1.0.0}" ;;
esac
exit 0
`
	testkit.FakeBin(t, dir, "anchors", script)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// hookedRepo is a repository pushed to a bare remote whose main holds `remoteCfg`, with
// the hooks installed and a fake `anchors` on the PATH.
func hookedRepo(t *testing.T, remoteCfg string) (root string) {
	t.Helper()
	root, _ = frozenRepo(t, remoteCfg)
	fakeAnchors(t)
	if err, out := installHooks(t, root); err != nil {
		t.Fatalf("install-hooks: %v\n%s", err, out)
	}
	return root
}

// commitFile stages a new file and commits it through the hooks.
func commitFile(t *testing.T, root, name, subject string) (string, error) {
	t.Helper()
	writeFile(t, root, name, "x\n")
	if out, err := runGit(root, "add", name); err != nil {
		t.Fatal(out)
	}
	return runGit(root, "commit", "-q", "-m", subject)
}

// A frozen remote stops the commit and the push, and says why.
func TestInstalledHooksRefuseWorkOnAFrozenRemote(t *testing.T) {
	t.Run("INHKN-B05: The pre-commit refuses a commit while the remote is frozen", func(t *testing.T) {})
	t.Run("INHKN-B08: The pre-push refuses a push while the remote is frozen", func(t *testing.T) {})
	root := hookedRepo(t, "enabled: false\nfreeze_reason: \"rotate the key\"\nversion: 1\n")

	out, err := commitFile(t, root, "a.txt", "feat: a")
	if err == nil || !strings.Contains(out, "COMMIT REFUSED — the project is FROZEN") ||
		!strings.Contains(out, "rotate the key") {
		t.Fatalf("the pre-commit let a commit through on a frozen remote (%v):\n%s", err, out)
	}

	// Committed past the hooks, the push is still stopped.
	if out, err := runGit(root, "commit", "-q", "--no-verify", "-m", "feat: a"); err != nil {
		t.Fatal(out)
	}
	out, err = runGit(root, "push", "-q", "origin", "main")
	if err == nil || !strings.Contains(out, "PUSH REFUSED — the project is FROZEN") {
		t.Fatalf("the pre-push let a push through on a frozen remote (%v):\n%s", err, out)
	}
}

// The push's evidence is confronted by `push-review verify`, which reads the refs git hands
// the hook: its refusal stops the push.
func TestInstalledPrePushConfrontsThePushReview(t *testing.T) {
	t.Run("INHKN-B18: The pre-push hands the pushed refs to push-review verify, and its refusal stops the push", func(t *testing.T) {})
	root := hookedRepo(t, "version: 1\n")
	if out, err := commitFile(t, root, "a.txt", "feat: a"); err != nil {
		t.Fatal(out)
	}
	refs := filepath.Join(t.TempDir(), "refs")
	t.Setenv("FAKE_PUSH_REFS", refs)
	t.Setenv("FAKE_PUSH_REVIEW_STATUS", "1")
	if out, err := runGit(root, "push", "-q", "origin", "main"); err == nil {
		t.Fatalf("a refused review let the push through:\n%s", out)
	}
	if b, _ := os.ReadFile(refs); !strings.Contains(string(b), "refs/heads/main") {
		t.Errorf("push-review verify did not get the pushed refs: %q", b)
	}
	t.Setenv("FAKE_PUSH_REVIEW_STATUS", "0")
	if out, err := runGit(root, "push", "-q", "origin", "main"); err != nil {
		t.Fatalf("an accepted review stopped the push (%v):\n%s", err, out)
	}
}

// In a worktree the git dir has no hooks/: the pre-commit finds the commit-msg where git runs
// it from, and defers to it as in the main tree.
func TestInstalledPreCommitDefersInAWorktree(t *testing.T) {
	t.Run("INHKN-B19: In a worktree the pre-commit finds the commit-msg where git runs hooks from, and defers to it", func(t *testing.T) {})
	root := hookedRepo(t, "version: 1\n")
	wt := filepath.Join(t.TempDir(), "wt")
	if out, err := runGit(root, "worktree", "add", "-q", wt, "-b", "feat/x"); err != nil {
		t.Fatal(out)
	}
	t.Setenv("FAKE_VERIFY_STATUS", "1")
	writeFile(t, wt, "b.txt", "x\n")
	if out, err := runGit(wt, "add", "b.txt"); err != nil {
		t.Fatal(out)
	}
	out, _ := runGit(wt, "commit", "-q", "-m", "feat: b")
	if strings.Contains(out, "commit BLOCKED by the anchors gates. Fix the above") || !strings.Contains(out, "Without that, the commit-msg blocks it.") {
		t.Errorf("in a worktree the pre-commit must defer to the commit-msg:\n%s", out)
	}
}

// The gates' verdict: "not governed" (exit 3) passes; a failure is deferred by the
// pre-commit to the commit-msg, which has the message in hand and blocks.
func TestInstalledHooksDeferTheVerdictToTheCommitMsg(t *testing.T) {
	t.Run("INHKN-B06: A staged set with nothing governed passes the pre-commit", func(t *testing.T) {})
	t.Run("INHKN-B07: A gate failure is deferred to the commit-msg, which blocks it", func(t *testing.T) {})
	t.Run("INHKN-B09: The commit-msg refuses a subject the message check refuses", func(t *testing.T) {})
	root := hookedRepo(t, "version: 1\n")

	t.Setenv("FAKE_VERIFY_STATUS", "3")
	out, err := commitFile(t, root, "package.json", "chore: deps")
	if err != nil {
		t.Fatalf("a commit with nothing governed was refused (%v):\n%s", err, out)
	}
	if !strings.Contains(out, "no staged file is governed by the Structure") || strings.Contains(out, "gates failed") {
		t.Errorf("exit 3 must read as \"nothing to confront\", not as a failure:\n%s", out)
	}

	t.Setenv("FAKE_VERIFY_STATUS", "1")
	out, err = commitFile(t, root, "b.txt", "feat: b")
	if err == nil {
		t.Fatalf("a failing gate let the commit through:\n%s", out)
	}
	if !strings.Contains(out, "gates failed. If it is deliberate") ||
		!strings.Contains(out, "commit BLOCKED by the anchors gates.\n  If the failure is deliberate") {
		t.Errorf("the pre-commit must defer and the commit-msg must block:\n%s", out)
	}

	t.Setenv("FAKE_VERIFY_STATUS", "0")
	t.Setenv("FAKE_MSG_STATUS", "1")
	if out, err := commitFile(t, root, "c.txt", "whatever"); err == nil {
		t.Fatalf("the commit-msg let a refused subject through:\n%s", out)
	}
}

// A remote that requires a newer binary stops the push.
func TestInstalledPrePushRefusesAnOlderBinary(t *testing.T) {
	t.Run("INHKN-B10: The pre-push refuses a binary older than the remote's minimum version", func(t *testing.T) {})
	root := hookedRepo(t, "version: 1\nmin_version: 2.0.0\n")
	t.Setenv("FAKE_VERSION", "1.9.0")
	if out, err := runGit(root, "commit", "-q", "--allow-empty", "-m", "feat: x"); err != nil {
		t.Fatal(out)
	}
	out, err := runGit(root, "push", "-q", "origin", "main")
	if err == nil || !strings.Contains(out, "requires 'anchors' 2.0.0 or newer") {
		t.Fatalf("an older binary pushed (%v):\n%s", err, out)
	}
	t.Setenv("FAKE_VERSION", "2.0.0")
	if out, err := runGit(root, "push", "-q", "origin", "main"); err != nil {
		t.Fatalf("the minimum version itself was refused (%v):\n%s", err, out)
	}
}

// The map's writer is `generated_by:` since the format moved to English; the pre-push
// grepped the old `gerado_por:` and the warning never fired. It reads both: a remote
// still on the old format has to be understood too.
func TestInstalledPrePushWarnsWhenTheMapWriterDiffers(t *testing.T) {
	t.Run("INHKN-B12: The pre-push warns when the remote map was written by another version", func(t *testing.T) {})
	for _, key := range []string{"generated_by", "gerado_por"} {
		t.Run(key, func(t *testing.T) {
			root := hookedRepo(t, "version: 1\n")
			t.Setenv("FAKE_VERSION", "1.0.0")
			writeFile(t, root, "anchors.graph.yaml", key+": 0.9.0\nnodes: {}\n")
			for _, args := range [][]string{
				{"add", "anchors.graph.yaml"},
				{"commit", "-q", "--no-verify", "-m", "chore: map"},
				{"push", "-q", "--no-verify", "origin", "main"},
				{"commit", "-q", "--no-verify", "--allow-empty", "-m", "feat: x"},
			} {
				if out, err := runGit(root, args...); err != nil {
					t.Fatalf("git %v: %s", args, out)
				}
			}
			out, err := runGit(root, "push", "-q", "origin", "main")
			if err != nil {
				t.Fatalf("a version divergence must warn, not refuse (%v):\n%s", err, out)
			}
			if !strings.Contains(out, "was written by 'anchors 0.9.0'") {
				t.Errorf("no warning for a map written by 0.9.0 (key %s):\n%s", key, out)
			}
			// The same version is silent.
			t.Setenv("FAKE_VERSION", "0.9.0")
			if out, _ := runGit(root, "commit", "-q", "--no-verify", "--allow-empty", "-m", "feat: y"); out != "" {
				t.Fatal(out)
			}
			if out, _ := runGit(root, "push", "-q", "origin", "main"); strings.Contains(out, "was written by") {
				t.Errorf("the same version warned:\n%s", out)
			}
		})
	}
}

// The hooks are bash, and on Windows they run through Git for Windows' own: nothing but a
// real commit shows they do, with the gates' `sh` behind them.
func TestHooksRunOnARealCommit(t *testing.T) {
	t.Run("INHKN-B13: The installed hooks run on a real commit, on every system", func(t *testing.T) {})
	if testing.Short() {
		t.Skip("builds the anchors binary")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	bin := t.TempDir()
	exe := filepath.Join(bin, "anchors")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", exe, "github.com/co2-lab/anchors/cmd/anchors").CombinedOutput(); err != nil {
		t.Fatalf("build anchors: %v %s", err, out)
	}
	testkit.OnPath(t, bin)
	root := t.TempDir()
	run := func(name string, args ...string) (string, error) {
		c := exec.Command(name, args...)
		c.Dir = root
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := c.CombinedOutput()
		return string(out), err
	}
	must := func(name string, args ...string) {
		t.Helper()
		if out, err := run(name, args...); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	gates := func(runLine string) string {
		return "version: 6\nlayers:\n  notes:\n    pattern: \"*.txt\"\n    kind: code\n" +
			"gates:\n  - name: must-pass\n    on: [code]\n    blocking: true\n    run: \"" + runLine + "\"\n"
	}
	must("git", "init", "-q")
	writeFile(t, root, "anchors.yaml", gates("exit 0"))
	writeFile(t, root, "a.txt", "one\n")
	must(exe, "map", "build")
	must("git", "add", ".")
	must("git", "commit", "-qm", "chore: base", "--no-verify")
	if err := runInstallHooks(root, false); err != nil {
		t.Fatal(err)
	}

	writeFile(t, root, "anchors.yaml", gates("echo refused-by-the-gate; exit 1"))
	writeFile(t, root, "a.txt", "two\n")
	must("git", "add", "anchors.yaml", "a.txt")
	if out, err := run("git", "commit", "-qm", "chore: refused"); err == nil || !strings.Contains(out, "must-pass") {
		t.Fatalf("a failing blocking gate refuses the commit through the hook, got %v:\n%s", err, out)
	}

	writeFile(t, root, "anchors.yaml", gates("exit 0"))
	must("git", "add", "anchors.yaml")
	if out, err := run("git", "commit", "-qm", "chore: lands"); err != nil {
		t.Fatalf("a passing gate lets the commit through, got %v:\n%s", err, out)
	}
	if out, _ := run("git", "log", "--oneline"); !strings.Contains(out, "chore: lands") {
		t.Errorf("the commit landed, log:\n%s", out)
	}
}

func TestInstallHooks_agent(t *testing.T) {
	t.Run("INHKN-B14: The agent's hook goes into the project's Claude Code settings", func(t *testing.T) {})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.DefaultFile), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(dir, ".claude", "settings.json")
	_ = os.MkdirAll(filepath.Dir(settings), 0o755)
	_ = os.WriteFile(settings, []byte(`{"permissions":{"allow":["Bash(ls:*)"]},"hooks":{"PreToolUse":[{"matcher":"Edit","hooks":[{"type":"command","command":"echo x"}]}]}}`), 0o644)
	for i := 0; i < 2; i++ {
		c := newInstallHooksCmd()
		c.SetOut(io.Discard)
		c.SetArgs([]string{"--root", dir, "--agent"})
		if err := c.Execute(); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(settings)
	got := string(b)
	if strings.Count(got, agentHookCommand) != 4 || !strings.Contains(got, "SubagentStart") || !strings.Contains(got, "SubagentStop") || !strings.Contains(got, "Bash(ls:*)") || !strings.Contains(got, "echo x") ||
		!strings.Contains(got, "PostToolUse") || strings.Count(got, freezeHookCommand) != 1 || !strings.Contains(got, "Edit|Write|MultiEdit|NotebookEdit") {
		t.Errorf("theirs kept, the hook once before and once after:\n%s", got)
	}
	_ = os.WriteFile(settings, []byte("{broken"), 0o644)
	c := newInstallHooksCmd()
	c.SetOut(io.Discard)
	c.SetArgs([]string{"--root", dir, "--agent"})
	if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "settings.json") {
		t.Errorf("invalid settings are refused naming the file: %v", err)
	}
	c = newInstallHooksCmd()
	c.SetOut(io.Discard)
	c.SetArgs([]string{"--root", t.TempDir(), "--agent"})
	if err := c.Execute(); err == nil || !strings.Contains(err.Error(), config.DefaultFile) {
		t.Errorf("no anchors.yaml is refused: %v", err)
	}
}

func TestInstallHooks_agentUser(t *testing.T) {
	t.Run("INHKN-B15: The agent's hook goes into the user's own settings", func(t *testing.T) {})
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	c := newInstallHooksCmd()
	c.SetOut(io.Discard)
	c.SetArgs([]string{"--root", dir, "--agent", "--user"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil || strings.Count(string(b), agentHookCommand) != 4 {
		t.Errorf("the user's settings gain the hook: %v\n%s", err, b)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude")); err == nil {
		t.Error("the folder's settings are left untouched")
	}
	c = newInstallHooksCmd()
	c.SetOut(io.Discard)
	c.SetArgs([]string{"--root", dir, "--user"})
	if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "--agent") {
		t.Errorf("--user alone is refused: %v", err)
	}
}

func TestInstallHooks_speakTheProjectsLanguage(t *testing.T) {
	t.Run("INHKN-B16: The hooks speak the project's language", func(t *testing.T) {})
	t.Cleanup(func() { _ = i18n.Set("") })
	root := newGitRepo(t)
	writeFile(t, root, config.DefaultFile, "version: 8\nlang: pt-BR\nlayers: {}\n")
	if err := runInstallHooks(root, true); err != nil {
		t.Fatal(err)
	}
	hooks, _ := gitHooksDir(root)
	for name, script := range map[string]string{"pre-commit": preCommitScript, "commit-msg": commitMsgScript, "pre-push": prePushScript} {
		b, err := os.ReadFile(filepath.Join(hooks, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range hookEchoRE.FindAllStringSubmatch(script, -1) {
			key := hookMessageKey(m[2])
			if i18n.T(key) == key {
				continue // a message with no catalog entry stays as written
			}
			if strings.Contains(string(b), `echo "`+m[2]+`"`) {
				t.Errorf("%s: left in English: %s", name, m[2])
			}
		}
	}
	push, _ := os.ReadFile(filepath.Join(hooks, "pre-push"))
	if !strings.Contains(string(push), `echo "🛑 PUSH RECUSADO — este projeto exige 'anchors' $min_ver ou mais novo."`) || !strings.Contains(string(push), `echo "   Seu binário é o $local_ver."`) {
		t.Errorf("translated with its variables and indentation:\n%s", push)
	}
	plain := newGitRepo(t)
	writeFile(t, plain, config.DefaultFile, "version: 8\nlayers: {}\n")
	if err := runInstallHooks(plain, true); err != nil {
		t.Fatal(err)
	}
	ph, _ := gitHooksDir(plain)
	if b, _ := os.ReadFile(filepath.Join(ph, "pre-push")); string(b) != prePushScript {
		t.Error("with no lang the hook is the English script")
	}
}

func TestHooksRefuseACommitOnAProtectedBranch(t *testing.T) {
	t.Run("INHKN-B17: The installed hooks refuse a commit, and a merge commit, on a branch the flow protects", func(t *testing.T) {})
	if testing.Short() {
		t.Skip("builds the anchors binary")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	bin := t.TempDir()
	exe := filepath.Join(bin, "anchors")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", exe, "github.com/co2-lab/anchors/cmd/anchors").CombinedOutput(); err != nil {
		t.Fatalf("build anchors: %v %s", err, out)
	}
	testkit.OnPath(t, bin)
	root := t.TempDir()
	run := func(name string, args ...string) (string, error) {
		c := exec.Command(name, args...)
		c.Dir = root
		c.Env = append(shell.WithoutRepoEnv(os.Environ()), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := c.CombinedOutput()
		return string(out), err
	}
	must := func(name string, args ...string) {
		t.Helper()
		if out, err := run(name, args...); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	must("git", "init", "-q", "-b", "production")
	writeFile(t, root, "anchors.yaml", "version: 6\nlayers:\n  notes:\n    pattern: \"*.txt\"\n    kind: code\n"+
		"gates:\n  - name: must-pass\n    on: [code]\n    blocking: true\n    run: \"exit 0\"\n"+
		"branch_flow:\n  protected: [production]\n  merges:\n    production: [\"hotfix/*\"]\n")
	writeFile(t, root, "a.txt", "one\n")
	must(exe, "map", "build")
	must("git", "add", ".")
	must("git", "commit", "-qm", "chore: base", "--no-verify")
	if err := runInstallHooks(root, false); err != nil {
		t.Fatal(err)
	}

	writeFile(t, root, "a.txt", "two\n")
	must("git", "add", "a.txt")
	if out, err := run("git", "commit", "-qm", "chore: direct"); err == nil || !strings.Contains(out, "production is protected") {
		t.Fatalf("a commit on a protected branch is refused, got %v:\n%s", err, out)
	}
	must("git", "checkout", "-q", "-b", "hotfix/a")
	if out, err := run("git", "commit", "-qm", "chore: on the hotfix"); err != nil {
		t.Fatalf("a branch the flow does not protect takes a commit, got %v:\n%s", err, out)
	}
	must("git", "checkout", "-q", "production")
	if out, err := run("git", "merge", "--no-ff", "-m", "merge", "hotfix/a"); err == nil || !strings.Contains(out, "production is protected") {
		t.Fatalf("a merge commit on a protected branch is refused, got %v:\n%s", err, out)
	}
}

func TestInstallHooks_plugin(t *testing.T) {
	t.Run("INHKN-B20: The Anchors plugin is recommended in the project's settings", func(t *testing.T) {})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.DefaultFile), []byte("version: 8\nlayers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(dir, ".claude", "settings.json")
	_ = os.MkdirAll(filepath.Dir(settings), 0o755)
	_ = os.WriteFile(settings, []byte(`{"permissions":{"allow":["Bash(ls:*)"]}}`), 0o644)
	var outs []string
	for i := 0; i < 2; i++ {
		var out strings.Builder
		c := newInstallHooksCmd()
		c.SetOut(&out)
		c.SetArgs([]string{"--root", dir, "--plugin"})
		if err := c.Execute(); err != nil {
			t.Fatal(err)
		}
		outs = append(outs, out.String())
	}
	b, _ := os.ReadFile(settings)
	got := string(b)
	if !strings.Contains(got, `"anchors@anchors": true`) || !strings.Contains(got, `"repo": "co2-lab/anchors"`) || !strings.Contains(got, "Bash(ls:*)") {
		t.Errorf("the marketplace and the plugin, theirs kept:\n%s", got)
	}
	if !strings.Contains(outs[1], "already") {
		t.Errorf("the second run writes nothing: %q", outs[1])
	}
	_ = os.WriteFile(settings, []byte(`{"enabledPlugins":{"anchors@anchors":false}}`), 0o644)
	c := newInstallHooksCmd()
	c.SetOut(io.Discard)
	c.SetArgs([]string{"--root", dir, "--plugin"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(settings); !strings.Contains(string(b), `"anchors@anchors": false`) {
		t.Errorf("a plugin the team turned off stays off:\n%s", b)
	}
}

func TestInstallHooks_denyNative(t *testing.T) {
	t.Run("INHKN-B21: The native tools that write are denied for the MCP files tools", func(t *testing.T) {})
	dir := t.TempDir()
	yaml := filepath.Join(dir, config.DefaultFile)
	_ = os.WriteFile(yaml, []byte("version: 8\nlayers: {}\n"), 0o644)
	settings := filepath.Join(dir, ".claude", "settings.json")
	_ = os.MkdirAll(filepath.Dir(settings), 0o755)
	_ = os.WriteFile(settings, []byte(`{"permissions":{"deny":["Bash(rm:*)"]}}`), 0o644)
	run := func(args ...string) (string, error) {
		var out strings.Builder
		c := newInstallHooksCmd()
		c.SetOut(&out)
		c.SetErr(io.Discard)
		c.SetArgs(append([]string{"--root", dir}, args...))
		err := c.Execute()
		return out.String(), err
	}
	if _, err := run("--plugin", "--deny-native", "edit"); err == nil || !strings.Contains(err.Error(), "mcp.toolsets") {
		t.Fatalf("no files tools: refused naming mcp.toolsets: %v", err)
	}
	_ = os.WriteFile(yaml, []byte("version: 8\nlayers: {}\nmcp:\n  toolsets: [find, files]\n"), 0o644)
	deny := func() []string {
		var s struct {
			Permissions struct{ Deny []string } `json:"permissions"`
		}
		b, _ := os.ReadFile(settings)
		_ = json.Unmarshal(b, &s)
		return s.Permissions.Deny
	}
	out, err := run("--plugin", "--deny-native", "edit")
	if err != nil || !strings.Contains(out, "the shell is not covered") || strings.Join(deny(), ",") != "Bash(rm:*),Edit,Write,MultiEdit,NotebookEdit" {
		t.Fatalf("edit: %v %q %v", err, out, deny())
	}
	if _, err := run("--plugin", "--deny-native", "read"); err != nil || !slices.Contains(deny(), "Read") || len(deny()) != 6 {
		t.Errorf("read adds Read: %v %v", err, deny())
	}
	if out, _ := run("--plugin", "--deny-native", "read"); !strings.Contains(out, "already denied") {
		t.Errorf("the second run writes nothing: %q", out)
	}
	if out, err := run("--plugin", "--deny-native", "off"); err != nil || !strings.Contains(out, "allowed again") || strings.Join(deny(), ",") != "Bash(rm:*)" {
		t.Errorf("off takes ours back, theirs kept: %v %q %v", err, out, deny())
	}
	if _, err := run("--plugin", "--deny-native", "all"); err == nil {
		t.Error("an unknown mode")
	}
	if _, err := run("--deny-native", "edit"); err == nil || !strings.Contains(err.Error(), "--plugin") {
		t.Errorf("without --plugin: %v", err)
	}
}
