// @anchors
//   code: RMTSR
//   ref: RMTEO

package ops

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/cmd/anchors/common"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/remote"
)

type folderMachine struct{ home, bin string }

func (f folderMachine) Exec(script string, stdin io.Reader) ([]byte, error) {
	c := exec.Command("sh", "-c", script)
	c.Dir = f.home
	c.Env = append(os.Environ(), "HOME="+f.home, "PATH="+f.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	c.Stdin = stdin
	return c.Output()
}

func TestRemoteCmd(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the auxiliary machines are Unix hosts (L4a)")
	}
	root := t.TempDir()
	yaml := "version: 8\ntests:\n  - layer: unit\n    run: \"true\"\n    junit: reports/junit.xml\n    lcov: reports/lcov.info\n"
	if err := os.WriteFile(filepath.Join(root, "anchors.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "init", "-q")
	gitIn(t, root, "add", ".")
	gitIn(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "base")
	f := folderMachine{home: t.TempDir(), bin: t.TempDir()}
	fake := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo \"anchors version " + common.Version + " (commit x)\"; exit 0; fi\nmkdir -p reports\necho \"<testsuite file=\\\"$PWD/a.test.ts\\\"/>\" > reports/junit.xml\n"
	if err := os.WriteFile(filepath.Join(f.bin, "anchors"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	machines := filepath.Join(t.TempDir(), "machines.yaml")
	if err := os.WriteFile(machines, []byte("machines:\n  - { name: ec2, ssh: u@h, path: \"~/w/{project}\", role: tests }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANCHORS_MACHINES", machines)
	old := transportFor
	transportFor = func(remote.Machine) remote.Transport { return f }
	t.Cleanup(func() { transportFor = old })
	run := func(args ...string) (string, error) {
		cmd := newRemoteCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), err
	}
	t.Run("RMTEO-B01: remote list says each machine, its role, and its Anchors version", func(t *testing.T) {
		if out, err := run("list"); err != nil || !strings.Contains(out, "ec2") || !strings.Contains(out, "tests") || !strings.Contains(out, common.Version) {
			t.Errorf("%v\n%s", err, out)
		}
	})
	t.Run("RMTEO-B02: remote run brings back the declared reports the run changed, each with the command that ingests it at the commit sent", func(t *testing.T) {
		out, err := run("run", "ec2", "--root", root, "--", "test", "unit")
		if err != nil || !strings.Contains(out, "reports/junit.xml → .anchors/remote/") || !strings.Contains(out, "anchors ingest --junit .anchors/remote/") || !strings.Contains(out, "--ran-at ") || strings.Contains(out, "lcov.info →") {
			t.Errorf("%v\n%s", err, out)
		}
		cfg := &config.Config{Tests: []config.Suite{{Layer: "unit", JUnit: "reports/junit.xml", Lcov: "reports/lcov.info"}}}
		both := strings.Join(ingestLines(cfg, "/r", []remote.Brought{{Report: "reports/junit.xml", Local: "/r/j.xml", SHA: "abc"}, {Report: "reports/lcov.info", Local: "/r/l.info", SHA: "abc"}}), "\n")
		if !strings.Contains(both, "anchors ingest --junit j.xml --lcov l.info --ran-at abc") || !strings.Contains(both, "ingested with its suite's --junit") {
			t.Errorf("a suite's lcov goes in with its JUnit:\n%s", both)
		}
		alone := strings.Join(ingestLines(cfg, "/r", []remote.Brought{{Report: "reports/lcov.info", Local: "/r/l.info", SHA: "abc"}}), "\n")
		if !strings.Contains(alone, "anchors ingest --lcov l.info --ran-at abc --partial") || !strings.Contains(alone, "--whole") {
			t.Errorf("a suite's lcov alone goes in as partial, --whole named:\n%s", alone)
		}
	})
	t.Run("RMTEO-E01: A machine not declared is refused naming the declared ones", func(t *testing.T) {
		if _, err := run("run", "gone", "--root", root, "--", "test"); err == nil || !strings.Contains(err.Error(), "it has: ec2") {
			t.Errorf("%v", err)
		}
	})
}

func TestPrintArrival(t *testing.T) {
	t.Run("RMTEO-B03: remote run says what the run left there — its commits and where they were fetched, what it left uncommitted, the files it changed and where they were copied", func(t *testing.T) {})
	var b bytes.Buffer
	printArrival(&b, remote.Machine{Name: "ec2"}, "/p", remote.Arrival{Commits: []string{"abc fix"}, Uncommitted: []string{"?? left.txt"}})
	if !strings.Contains(b.String(), "the run committed there:\n    abc fix") || !strings.Contains(b.String(), "bring them back with --bring") || !strings.Contains(b.String(), "?? left.txt") {
		t.Errorf("%s", b.String())
	}
	b.Reset()
	printArrival(&b, remote.Machine{Name: "box"}, "/p", remote.Arrival{Changed: []string{"a.txt"}, FilesDir: "/p/.anchors/remote/x/files"})
	if !strings.Contains(b.String(), "a.txt") || !strings.Contains(b.String(), "copied back under .anchors/remote/x/files") {
		t.Errorf("%s", b.String())
	}
}
