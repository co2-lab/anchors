// @anchors
//   code: RRTRM
//   ref: RMRNR

package remote

import (
	"bytes"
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

func (l local) Run(script string) (string, error) {
	c := exec.Command("sh", "-c", script)
	c.Dir = l.home
	c.Env = append(os.Environ(), "HOME="+l.home, "PATH="+l.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := c.CombinedOutput()
	return string(out), err
}

func (l local) path(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(l.home, p)
}

func (l local) Put(from, to string) error { return copyFile(from, l.path(to)) }
func (l local) Get(from, to string) error { return copyFile(l.path(from), to) }

func copyFile(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o644)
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
	exit, brought, err := Run(m, l, Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9",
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
	if _, _, err := Run(m, l, req); err == nil || !strings.Contains(err.Error(), "is not v9.9.9") {
		t.Errorf("another version: %v", err)
	}
	req.Version = "v1.0.0"
	if _, _, err := Run(m, l, req); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(l.home, "work", "proj", "a.txt"), []byte("changed there\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Run(m, l, req); err == nil || !strings.Contains(err.Error(), "has changes of its own") || !strings.Contains(err.Error(), "a.txt") {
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

func (l *late) Run(script string) (string, error) {
	if strings.Contains(script, "tail -c +1 ") && !l.asked {
		l.asked = true
		for i := 0; i < 200; i++ {
			if out, _ := l.local.Run("ls work/proj/.anchors/remote/*/exit 2>/dev/null"); strings.TrimSpace(out) != "" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		return "", nil
	}
	return l.local.Run(script)
}

func TestRun_outputBeforeTheEndIsKept(t *testing.T) {
	t.Run("RMRNR-B03: What the run printed between the last read and its end is still printed", func(t *testing.T) {})
	pollEvery = 0
	leader, l := machine(t, "v9.9.9")
	m := Machine{Name: "ec2", SSH: "x", Path: "~/work/{project}", Session: "ec2-1"}
	var out bytes.Buffer
	if _, _, err := Run(m, &late{local: l}, Request{Root: leader, Project: "proj", Branch: "main", Version: "v9.9.9", Args: []string{"test"}, Out: &out}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ran test as ec2-1") {
		t.Errorf("the output printed before the end: %q", out.String())
	}
}
