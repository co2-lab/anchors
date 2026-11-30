// @anchors
//   code: RRCRM
//   ref: RMRNR

// Package remote runs a project's heavy runs on another machine the user keeps, and brings
// their reports back. A project sent its mutation runs and suites to other machines by hand —
// a git bundle of HEAD, the run there, the reports copied back with the auxiliary's paths
// rewritten by hand, which went wrong more than once. The machines are the user's
// (`~/.anchors/machines.yaml`), never the project's: they are reached over SSH, prepared by the
// user once, and Anchors provisions nothing.
package remote

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Machine is one machine the user keeps for runs.
type Machine struct {
	Name string `yaml:"name"`
	// SSH is the destination `ssh` reaches it by — `user@host`, or an alias of ~/.ssh/config.
	SSH string `yaml:"ssh"`
	// Path is the auxiliary workspace, `{project}` standing for the project's folder name.
	Path string `yaml:"path"`
	// Role is what the machine is for — agent, tests, mutation —, said in the listing.
	Role string `yaml:"role,omitempty"`
	// Session is the ANCHORS_SESSION the machine's runs take.
	Session string `yaml:"session,omitempty"`
}

// File is where the user's machines are declared: $ANCHORS_MACHINES, else
// ~/.anchors/machines.yaml.
func File() string {
	if f := os.Getenv("ANCHORS_MACHINES"); f != "" {
		return f
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".anchors", "machines.yaml")
	}
	return filepath.Join(home, ".anchors", "machines.yaml")
}

// Load reads the user's machines; none when the file does not exist.
func Load(path string) ([]Machine, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Machines []Machine `yaml:"machines"`
	}
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, m := range f.Machines {
		if m.Name == "" || m.SSH == "" || m.Path == "" {
			return nil, fmt.Errorf("%s: a machine needs its name, its ssh destination and its path", path)
		}
		if seen[m.Name] {
			return nil, fmt.Errorf("%s: %s is declared twice", path, m.Name)
		}
		seen[m.Name] = true
	}
	return f.Machines, nil
}

// Find is the machine of that name.
func Find(machines []Machine, name string) (Machine, error) {
	var names []string
	for _, m := range machines {
		if m.Name == name {
			return m, nil
		}
		names = append(names, m.Name)
	}
	return Machine{}, fmt.Errorf("no machine %q in %s (it has: %s)", name, File(), strings.Join(names, ", "))
}

// Workspace is the machine's auxiliary workspace for a project.
func (m Machine) Workspace(project string) string {
	return strings.ReplaceAll(m.Path, "{project}", project)
}

// Transport reaches a machine: it runs a shell script there, and copies a file to and from it.
type Transport interface {
	Run(script string) (string, error)
	Put(local, remote string) error
	Get(remote, local string) error
}

// SSH is the Transport of a machine, by the system's ssh and scp.
type SSH struct{ Dest string }

func (s SSH) Run(script string) (string, error) {
	out, err := exec.Command("ssh", "-o", "BatchMode=yes", s.Dest, script).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("ssh %s: %v: %s", s.Dest, err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func (s SSH) Put(local, remote string) error {
	if out, err := exec.Command("scp", "-q", "-o", "BatchMode=yes", local, s.Dest+":"+remote).CombinedOutput(); err != nil {
		return fmt.Errorf("scp to %s: %v: %s", s.Dest, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (s SSH) Get(remote, local string) error {
	if out, err := exec.Command("scp", "-q", "-o", "BatchMode=yes", s.Dest+":"+remote, local).CombinedOutput(); err != nil {
		return fmt.Errorf("scp from %s: %v: %s", s.Dest, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Request is a run to send: the project, its commit, the command, and the reports to bring back.
type Request struct {
	Root, Project, Branch, Version string
	Args                           []string
	Reports                        []string
	Out                            io.Writer
}

// Brought is a report a run changed, copied back: where it is on the leader, and the commit the
// run measured.
type Brought struct {
	Report, Local, SHA string
}

// pollEvery is how often a run is asked whether it ended.
var pollEvery = 5 * time.Second

// Run sends HEAD to the machine, runs the command there detached, follows its output until it
// ends, and brings back the reports it changed, the auxiliary's paths rewritten to the leader's.
func Run(m Machine, t Transport, r Request) (exit int, brought []Brought, err error) {
	ws := m.Workspace(r.Project)
	q := shellQuote
	if out, err := t.Run("anchors --version"); err != nil || !hasWord(out, r.Version) {
		return 0, nil, fmt.Errorf("%s: its Anchors is not %s — install the same version there (%s)", m.Name, r.Version, strings.TrimSpace(firstLine(out)))
	}
	if _, err := t.Run("mkdir -p " + wsExpr(ws) + " && cd " + wsExpr(ws) + " && (git rev-parse --git-dir >/dev/null 2>&1 || git init -q) && mkdir -p .anchors/remote"); err != nil {
		return 0, nil, err
	}
	if dirty, err := t.Run("cd " + wsExpr(ws) + " && git status --porcelain --untracked-files=no"); err != nil {
		return 0, nil, err
	} else if strings.TrimSpace(dirty) != "" {
		return 0, nil, fmt.Errorf("%s: the workspace %s has changes of its own — a run would measure them too:\n%s", m.Name, ws, dirty)
	}
	sha, err := gitOut(r.Root, "rev-parse", "HEAD")
	if err != nil {
		return 0, nil, err
	}
	bundle := filepath.Join(os.TempDir(), "anchors-"+sha[:12]+".bundle")
	defer os.Remove(bundle)
	if _, err := gitOut(r.Root, "bundle", "create", bundle, "HEAD"); err != nil {
		return 0, nil, err
	}
	if err := t.Put(bundle, scpPath(ws)+"/.anchors/remote/in.bundle"); err != nil {
		return 0, nil, err
	}
	ref := "refs/leader/" + r.Branch
	if _, err := t.Run("cd " + wsExpr(ws) + " && git fetch -q .anchors/remote/in.bundle +HEAD:" + ref + " && git checkout -q --detach " + ref); err != nil {
		return 0, nil, err
	}
	before := hashes(t, ws, r.Reports)
	id := time.Now().UTC().Format("20060102T150405") + "-" + strconv.Itoa(os.Getpid())
	dir := ".anchors/remote/" + id
	command := "anchors"
	for _, a := range r.Args {
		command += " " + q(a)
	}
	if m.Session != "" {
		command = "ANCHORS_SESSION=" + q(m.Session) + " " + command
	}
	inner := command + " > " + dir + "/out 2>&1; echo $? > " + dir + "/exit"
	launch := "cd " + wsExpr(ws) + " && mkdir -p " + dir + " && (command -v setsid >/dev/null && setsid nohup sh -c " + q(inner) + " || nohup sh -c " + q(inner) + ") >/dev/null 2>&1 &"
	if _, err := t.Run(launch); err != nil {
		return 0, nil, err
	}
	fmt.Fprintf(r.Out, "%s: running %s at %s (%s)\n", m.Name, strings.Join(r.Args, " "), short(sha), dir)
	offset := 0
	for {
		out, _ := t.Run("cd " + wsExpr(ws) + " && tail -c +" + strconv.Itoa(offset+1) + " " + dir + "/out 2>/dev/null")
		offset += len(out)
		io.WriteString(r.Out, out)
		code, err := t.Run("cd " + wsExpr(ws) + " && cat " + dir + "/exit 2>/dev/null")
		if err == nil && strings.TrimSpace(code) != "" {
			exit, _ = strconv.Atoi(strings.TrimSpace(code))
			// What it printed between the last read and its end.
			rest, _ := t.Run("cd " + wsExpr(ws) + " && tail -c +" + strconv.Itoa(offset+1) + " " + dir + "/out 2>/dev/null")
			io.WriteString(r.Out, rest)
			break
		}
		time.Sleep(pollEvery)
	}
	remoteRoot, err := t.Run("cd " + wsExpr(ws) + " && pwd")
	if err != nil {
		return exit, nil, err
	}
	remoteRoot = strings.TrimSpace(remoteRoot)
	after := hashes(t, ws, r.Reports)
	for _, rep := range r.Reports {
		if after[rep] == "" || after[rep] == before[rep] {
			continue
		}
		local := filepath.Join(r.Root, ".anchors", "remote", id, filepath.FromSlash(rep))
		if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
			return exit, brought, err
		}
		if err := t.Get(scpPath(ws)+"/"+rep, local); err != nil {
			return exit, brought, err
		}
		if b, err := os.ReadFile(local); err == nil {
			rewritten := strings.ReplaceAll(string(b), remoteRoot, filepath.ToSlash(r.Root))
			if err := os.WriteFile(local, []byte(rewritten), 0o644); err != nil {
				return exit, brought, err
			}
		}
		brought = append(brought, Brought{Report: rep, Local: local, SHA: sha})
	}
	sort.Slice(brought, func(i, j int) bool { return brought[i].Report < brought[j].Report })
	return exit, brought, nil
}

// hashes are the reports' contents' hashes on the machine; empty for one that does not exist.
func hashes(t Transport, ws string, reports []string) map[string]string {
	out := map[string]string{}
	for _, rep := range reports {
		b, err := t.Run("cd " + wsExpr(ws) + " && cat " + shellQuote(rep) + " 2>/dev/null")
		if err != nil || b == "" {
			continue
		}
		sum := sha256.Sum256([]byte(b))
		out[rep] = hex.EncodeToString(sum[:])
	}
	return out
}

func gitOut(root string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// wsExpr is the workspace as a shell expression: a leading `~/` stays the user's home.
func wsExpr(ws string) string {
	if rest, ok := strings.CutPrefix(ws, "~/"); ok {
		return `"$HOME"/` + shellQuote(rest)
	}
	return shellQuote(ws)
}

// scpPath is the workspace as scp reads a remote path: one under `~/` is relative to the home.
func scpPath(ws string) string {
	if rest, ok := strings.CutPrefix(ws, "~/"); ok {
		return rest
	}
	return ws
}

// hasWord says whether s holds w as a whole word.
func hasWord(s, w string) bool {
	for _, f := range strings.Fields(s) {
		if strings.Trim(f, "(),") == w {
			return true
		}
	}
	return false
}

// shellQuote is s as one word of a POSIX shell.
func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./=:@") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}

func short(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}
