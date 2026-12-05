// @anchors
//   code: RMTSA
//   ref: RMRNR

package remote

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// local reaches a "machine" that is a folder of this one: its home, and a PATH holding a fake
// anchors.
type local struct{ home, bin string }

func (l local) Exec(script string, stdin io.Reader) ([]byte, error) {
	c := exec.Command("sh", "-c", script)
	c.Dir = l.home
	c.Env = append(os.Environ(), "HOME="+l.home, "PATH="+l.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	c.Stdin = stdin
	return c.Output()
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t", "GIT_CONFIG_GLOBAL=/dev/null")
	if out, err := c.CombinedOutput(); err != nil {
		t.Skipf("git %v: %v %s", args, err, out)
	}
}

// machine is a leader repository and a machine whose anchors writes a junit report naming the
// folder it ran in.
func machine(t *testing.T, version string) (string, local) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the auxiliary machines are Unix hosts (L4a)")
	}
	leader := t.TempDir()
	if err := os.WriteFile(filepath.Join(leader, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, leader, "init", "-q")
	git(t, leader, "add", ".")
	git(t, leader, "commit", "-q", "-m", "base")
	l := local{home: t.TempDir(), bin: t.TempDir()}
	fake := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo \"anchors version " + version + " (commit x)\"; exit 0; fi\n" +
		"echo \"ran $* as $ANCHORS_SESSION\"\nmkdir -p reports\necho \"<testsuite file=\\\"$PWD/a.test.ts\\\"/>\" > reports/junit.xml\nexit 3\n"
	if err := os.WriteFile(filepath.Join(l.bin, "anchors"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	return leader, l
}

func TestRun_sendsRunsAndBringsBack(t *testing.T) {
	t.Run("RMRNR-B01: A run sends HEAD to the machine's workspace, runs the command there detached with the machine's session, follows its output, and brings back the reports it changed with the machine's paths rewritten", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v9.9.9")
	m := Machine{Name: "ec2", SSH: "x", Path: "~/work/{project}", Session: "ec2-1"}
	var out bytes.Buffer
	exit, brought, _, err := Run(m, l, Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9",
		Args: []string{"mutation", "unit"}, Reports: []string{"reports/junit.xml", "reports/lcov.info"}, Out: &out})
	if err != nil {
		t.Fatal(err)
	}
	if exit != 3 || !strings.Contains(out.String(), "ran mutation unit as ec2-1") {
		t.Errorf("the command's exit and output, with the session: %d %q", exit, out.String())
	}
	if len(brought) != 1 || brought[0].Report != "reports/junit.xml" || len(brought[0].SHA) != 40 {
		t.Fatalf("the report the run changed, and the commit sent: %+v", brought)
	}
	b, _ := os.ReadFile(brought[0].Local)
	if !strings.Contains(string(b), filepath.ToSlash(leader)+"/a.test.ts") || strings.Contains(string(b), l.home) {
		t.Errorf("the machine's paths rewritten to the leader's: %s", b)
	}
	if _, err := os.Stat(filepath.Join(l.home, "work", "proj", "a.txt")); err != nil {
		t.Errorf("HEAD checked out in the workspace: %v", err)
	}
}

func TestRun_refusals(t *testing.T) {
	t.Run("RMRNR-E01: A machine with another Anchors version, or a workspace with changes of its own, is refused before anything runs", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v1.0.0")
	m := Machine{Name: "ec2", SSH: "x", Path: "~/work/{project}"}
	req := Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9", Args: []string{"test"}, Out: &bytes.Buffer{}}
	if _, _, _, err := Run(m, l, req); err == nil || !strings.Contains(err.Error(), "is not v9.9.9") {
		t.Errorf("another version: %v", err)
	}
	req.Version = "v1.0.0"
	if _, _, _, err := Run(m, l, req); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(l.home, "work", "proj", "a.txt"), []byte("changed there\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := Run(m, l, req); err == nil || !strings.Contains(err.Error(), "has changes of its own") || !strings.Contains(err.Error(), "a.txt") {
		t.Errorf("a dirty workspace: %v", err)
	}
}

func TestLoad(t *testing.T) {
	t.Run("RMRNR-B02: The user's machines are read from their file, none when it does not exist, and each workspace names the project", func(t *testing.T) {})
	dir := t.TempDir()
	if ms, err := Load(filepath.Join(dir, "none.yaml")); err != nil || ms != nil {
		t.Errorf("no file, no machine: %v %v", ms, err)
	}
	p := filepath.Join(dir, "machines.yaml")
	if err := os.WriteFile(p, []byte("machines:\n  - { name: ec2, ssh: u@h, path: \"~/w/{project}\", role: mutation }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ms, err := Load(p)
	if err != nil || len(ms) != 1 || ms[0].Workspace("proj") != "~/w/proj" {
		t.Errorf("%v %+v", err, ms)
	}
	if _, err := Find(ms, "gone"); err == nil || !strings.Contains(err.Error(), "it has: ec2") {
		t.Errorf("%v", err)
	}
	t.Run("RMRNR-E02: A machine with no name, ssh or path, one declared twice, or an unknown field refuses the file", func(t *testing.T) {
		for body, says := range map[string]string{
			"machines:\n  - { name: a, ssh: u@h }\n":                                              "needs its name",
			"machines:\n  - { name: a, ssh: u@h, path: p }\n  - { name: a, ssh: v@h, path: p }\n": "declared twice",
			"machines:\n  - { name: a, ssh: u@h, path: p, host: x }\n":                            "host",
		} {
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(p); err == nil || !strings.Contains(err.Error(), says) {
				t.Errorf("%q: %v", body, err)
			}
		}
	})
}

// late reads nothing the first time the run's output is asked for, and only once the run has
// ended: what it printed before its end comes after the exit is seen.
type late struct {
	local
	asked bool
}

func (l *late) Exec(script string, stdin io.Reader) ([]byte, error) {
	if strings.Contains(script, "tail -c +1 ") && !l.asked {
		l.asked = true
		for i := 0; i < 200; i++ {
			if out, _ := l.local.Exec("ls work/proj/.anchors/remote/*/exit 2>/dev/null", nil); strings.TrimSpace(string(out)) != "" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		return nil, nil
	}
	return l.local.Exec(script, stdin)
}

func TestRun_outputBeforeTheEndIsKept(t *testing.T) {
	t.Run("RMRNR-B03: What the run printed between the last read and its end is still printed", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v9.9.9")
	m := Machine{Name: "ec2", SSH: "x", Path: "~/work/{project}", Session: "ec2-1"}
	var out bytes.Buffer
	if _, _, _, err := Run(m, &late{local: l}, Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9", Args: []string{"test"}, Out: &out}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ran test as ec2-1") {
		t.Errorf("the output printed before the end: %q", out.String())
	}
}

func TestRun_arrivalInGitMode(t *testing.T) {
	t.Run("RMRNR-B04: In git mode the run's commits and what it left uncommitted are said, and with Bring its commits are fetched back under refs/remotes/<machine>/<id>", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v9.9.9")
	committer := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo \"anchors version v9.9.9\"; exit 0; fi\n" +
		"echo fixed > fix.txt && git add fix.txt && git -c user.name=t -c user.email=t@t commit -q -m 'fix: from there' && echo left > left.txt\n"
	if err := os.WriteFile(filepath.Join(l.bin, "anchors"), []byte(committer), 0o755); err != nil {
		t.Fatal(err)
	}
	m := Machine{Name: "ec2", SSH: "x", Path: "~/work/{project}"}
	_, _, a, err := Run(m, l, Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9", Args: []string{"work"}, Out: &bytes.Buffer{}, Bring: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Commits) != 1 || !strings.Contains(a.Commits[0], "fix: from there") || len(a.Uncommitted) != 1 || !strings.Contains(a.Uncommitted[0], "left.txt") {
		t.Errorf("the commits and what was left: %+v", a)
	}
	if out, err := exec.Command("git", "-C", leader, "log", "-1", "--format=%s", a.FetchedRef).Output(); err != nil || strings.TrimSpace(string(out)) != "fix: from there" {
		t.Errorf("fetched under %s: %v %s", a.FetchedRef, err, out)
	}
}

func TestRun_filesMode(t *testing.T) {
	t.Run("RMRNR-B05: In files mode a workspace that differs refuses the run, Sync sends this tree's version of each file, and the files the run changed are said and, those Bring names, copied back", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v9.9.9")
	writer := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo \"anchors version v9.9.9\"; exit 0; fi\necho changed > a.txt\n"
	if err := os.WriteFile(filepath.Join(l.bin, "anchors"), []byte(writer), 0o755); err != nil {
		t.Fatal(err)
	}
	m := Machine{Name: "box", SSH: "x", Path: "~/plain/{project}", Mode: "files"}
	req := Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9", Args: []string{"test"}, Out: &bytes.Buffer{}}
	if _, _, _, err := Run(m, l, req); err == nil || !strings.Contains(err.Error(), "differs from this one in 1 file(s)") || !strings.Contains(err.Error(), "a.txt") {
		t.Fatalf("a workspace that differs: %v", err)
	}
	req.Sync, req.Bring, req.BringOut = true, true, []string{"*.txt"}
	_, _, a, err := Run(m, l, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Changed) != 1 || a.Changed[0] != "a.txt" || a.FilesDir == "" {
		t.Fatalf("the changed file, brought: %+v", a)
	}
	if b, _ := os.ReadFile(filepath.Join(a.FilesDir, "a.txt")); string(b) != "changed\n" {
		t.Errorf("copied back: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(leader, "a.txt")); string(b) != "a\n" {
		t.Errorf("this tree is left as it was: %q", b)
	}
}

// flaky drops the connection on its first calls after the run started.
type flaky struct {
	local
	drops int
}

func (f *flaky) Exec(script string, stdin io.Reader) ([]byte, error) {
	if strings.Contains(script, "tail -c +") && f.drops > 0 {
		f.drops--
		return nil, errors.New("connection reset")
	}
	return f.local.Exec(script, stdin)
}

func TestRun_droppedConnection(t *testing.T) {
	t.Run("RMRNR-B06: A connection dropped while the run goes on is said and tried again, and the run is followed to its end once reached", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v9.9.9")
	var out bytes.Buffer
	exit, _, _, err := Run(Machine{Name: "ec2", SSH: "x", Path: "~/work/{project}"}, &flaky{local: l, drops: 2}, Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9", Args: []string{"test"}, Out: &out})
	if err != nil || exit != 3 || !strings.Contains(out.String(), "the connection dropped") || !strings.Contains(out.String(), "reached again") {
		t.Errorf("%v %d %q", err, exit, out.String())
	}
}

type loaded struct {
	local
	json string
	down bool
}

func (l loaded) Exec(script string, stdin io.Reader) ([]byte, error) {
	if l.down {
		return nil, errors.New("unreachable")
	}
	if script == "anchors load --json" {
		return []byte(l.json), nil
	}
	return l.local.Exec(script, stdin)
}

func TestChoose(t *testing.T) {
	t.Run("RMRNR-B07: Of the machines of a role, the one its load queue says has the most CPUs free is chosen; an unreachable one is left out, said; none of the role is refused", func(t *testing.T) {})
	machines := []Machine{{Name: "a", Role: "mutation"}, {Name: "b", Role: "mutation"}, {Name: "c", Role: "mutation"}, {Name: "d", Role: "agent"}}
	reach := func(m Machine) Transport {
		switch m.Name {
		case "a":
			return loaded{json: `{"cpu": 8, "used_cpu": 6}`}
		case "b":
			return loaded{json: `{"cpu": 4, "used_cpu": 0}`}
		}
		return loaded{down: true}
	}
	var out bytes.Buffer
	m, err := Choose(machines, "mutation", reach, &out)
	if err != nil || m.Name != "b" || !strings.Contains(out.String(), "c: unreachable") {
		t.Errorf("%v %+v %s", err, m, out.String())
	}
	if _, err := Choose(machines, "tests", reach, &out); err == nil {
		t.Error("no machine of the role")
	}
}

func TestRemoteCommand(t *testing.T) {
	t.Run("RMRNR-B08: The script travels as base64 run by sh, through WSL on a wsl machine, so no shell between reads it", func(t *testing.T) {})
	script := `cd "$HOME"/w && echo 'x'`
	b64 := base64.StdEncoding.EncodeToString([]byte(script))
	if got := remoteCommand("", script); got != "echo "+b64+" | base64 -d | sh" {
		t.Errorf("%s", got)
	}
	if got := remoteCommand("wsl", script); got != `wsl -e sh -c "echo `+b64+` | base64 -d | sh"` {
		t.Errorf("%s", got)
	}
}
