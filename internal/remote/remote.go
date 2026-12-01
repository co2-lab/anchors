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
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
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
	// Role is what the machine is for — agent, tests, mutation —: said in the listing, and what
	// `remote run --role` chooses among.
	Role string `yaml:"role,omitempty"`
	// Session is the ANCHORS_SESSION the machine's runs take.
	Session string `yaml:"session,omitempty"`
	// Shell is how the machine runs a POSIX script: empty for a Unix host, `wsl` for a Windows
	// host whose ssh lands in Windows and whose runs go through WSL.
	Shell string `yaml:"shell,omitempty"`
	// Mode is how the workspace is kept in step: `git` (the default) — a clone with no remote,
	// HEAD sent as a bundle —, or `files` — a plain copy, confronted file by file.
	Mode string `yaml:"mode,omitempty"`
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
		if m.Shell != "" && m.Shell != "wsl" {
			return nil, fmt.Errorf("%s: %s: shell %q — leave it out for a Unix host, or write wsl", path, m.Name, m.Shell)
		}
		if m.Mode != "" && m.Mode != "git" && m.Mode != "files" {
			return nil, fmt.Errorf("%s: %s: mode %q — write git or files", path, m.Name, m.Mode)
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

// Transport reaches a machine: it runs a POSIX shell script there, its input the reader given,
// and returns what the script printed on its standard output.
type Transport interface {
	Exec(script string, stdin io.Reader) ([]byte, error)
}

// SSH is the Transport of a machine, by the system's ssh. The script travels as base64, so no
// shell between — a login shell, Windows' — reads it; on a `wsl` machine it runs through WSL.
// Files travel through the same connection, so a WSL workspace is reached as any other.
type SSH struct{ Dest, Shell string }

func (s SSH) Exec(script string, stdin io.Reader) ([]byte, error) {
	c := exec.Command("ssh", "-o", "BatchMode=yes", s.Dest, remoteCommand(s.Shell, script))
	c.Stdin = stdin
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return out, fmt.Errorf("ssh %s: %v: %s", s.Dest, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// remoteCommand is the line ssh runs for a script: the script as base64, decoded and run by sh —
// through WSL on a `wsl` machine.
func remoteCommand(shell, script string) string {
	b64 := base64.StdEncoding.EncodeToString([]byte(script))
	if shell == "wsl" {
		return `wsl -e sh -c "echo ` + b64 + ` | base64 -d | sh"`
	}
	return "echo " + b64 + " | base64 -d | sh"
}

// For is the Transport of a machine.
func For(m Machine) Transport { return SSH{Dest: m.SSH, Shell: m.Shell} }

func run(t Transport, script string) (string, error) {
	out, err := t.Exec(script, nil)
	return string(out), err
}

// put copies a local file to a path of the machine, given as a shell expression.
func put(t Transport, local, remote string) error {
	f, err := os.Open(local)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = t.Exec("mkdir -p \"$(dirname "+remote+")\" && cat > "+remote, f)
	return err
}

// get copies a file of the machine, given as a shell expression, to a local path.
func get(t Transport, remote, local string) error {
	out, err := t.Exec("cat "+remote, nil)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return err
	}
	return os.WriteFile(local, out, 0o644)
}

// Request is a run to send: the project, its commit, the command, the reports to bring back,
// and what to do with what differs and what the run changed.
type Request struct {
	Root, Project, Branch, Version string
	Args                           []string
	Reports                        []string
	Out                            io.Writer
	// Sync sends, in files mode, the leader's version of each file the workspace differs in;
	// without it a difference refuses the run.
	Sync bool
	// Bring brings back what the run changed: in git mode the commits it made, as a bundle
	// fetched under refs/remotes/<machine>/<id>; in files mode the changed files whose paths
	// match one of these globs (empty brings none), under .anchors/remote/<id>/files/.
	Bring    bool
	BringOut []string
}

// Brought is a report a run changed, copied back: where it is on the leader, and the commit the
// run measured.
type Brought struct {
	Report, Local, SHA string
}

// Arrival is what the run left on the machine beyond the reports: the commits it made and what
// it left uncommitted (git mode), or the tracked files it changed (files mode), and where what
// was brought back is.
type Arrival struct {
	Commits     []string
	Uncommitted []string
	Changed     []string
	FetchedRef  string
	FilesDir    string
}

// pollEvery is how often a run is asked whether it ended; dropLimit how long a lost connection
// is tried again before the run is left to go on alone.
var (
	pollEvery = 5 * time.Second
	dropLimit = 30 * time.Minute
)

// Run sends HEAD to the machine, runs the command there detached, follows its output until it
// ends, and brings back the reports it changed, the auxiliary's paths rewritten to the leader's,
// and says what else the run left there.
func Run(m Machine, t Transport, r Request) (exit int, brought []Brought, arrival Arrival, err error) {
	ws := m.Workspace(r.Project)
	w := wsExpr(ws)
	q := shellQuote
	if out, err := run(t, "anchors --version"); err != nil || !hasWord(out, r.Version) {
		return 0, nil, arrival, fmt.Errorf("%s: its Anchors is not %s — install the same version there (%s)", m.Name, r.Version, strings.TrimSpace(firstLine(out)))
	}
	sha, err := gitOut(r.Root, "rev-parse", "HEAD")
	if err != nil {
		return 0, nil, arrival, err
	}
	ref := "refs/leader/" + r.Branch
	var tracked []string
	var local map[string]string
	if m.Mode == "files" {
		if tracked, local, err = trackedFiles(r.Root); err != nil {
			return 0, nil, arrival, err
		}
		if err := departFiles(m, t, w, r, tracked, local); err != nil {
			return 0, nil, arrival, err
		}
	} else if err := departGit(m, t, w, ws, r, sha, ref); err != nil {
		return 0, nil, arrival, err
	}
	before := hashes(t, w, r.Reports)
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
	launch := "cd " + w + " && mkdir -p " + dir + " && (command -v setsid >/dev/null && setsid nohup sh -c " + q(inner) + " || nohup sh -c " + q(inner) + ") >/dev/null 2>&1 &"
	if _, err := run(t, launch); err != nil {
		return 0, nil, arrival, err
	}
	fmt.Fprintf(r.Out, "%s: running %s at %s (%s)\n", m.Name, strings.Join(r.Args, " "), short(sha), dir)
	if exit, err = follow(m, t, w, dir, r.Out); err != nil {
		return exit, nil, arrival, err
	}
	remoteRoot, err := run(t, "cd "+w+" && pwd")
	if err != nil {
		return exit, nil, arrival, err
	}
	remoteRoot = strings.TrimSpace(remoteRoot)
	after := hashes(t, w, r.Reports)
	for _, rep := range r.Reports {
		if after[rep] == "" || after[rep] == before[rep] {
			continue
		}
		localPath := filepath.Join(r.Root, ".anchors", "remote", id, filepath.FromSlash(rep))
		if err := get(t, w+"/"+q(rep), localPath); err != nil {
			return exit, brought, arrival, err
		}
		if b, err := os.ReadFile(localPath); err == nil {
			rewritten := strings.ReplaceAll(string(b), remoteRoot, filepath.ToSlash(r.Root))
			if err := os.WriteFile(localPath, []byte(rewritten), 0o644); err != nil {
				return exit, brought, arrival, err
			}
		}
		brought = append(brought, Brought{Report: rep, Local: localPath, SHA: sha})
	}
	sort.Slice(brought, func(i, j int) bool { return brought[i].Report < brought[j].Report })
	if m.Mode == "files" {
		arrival, err = arriveFiles(t, w, r, id, tracked, local)
	} else {
		arrival, err = arriveGit(m, t, w, r, id, ref)
	}
	return exit, brought, arrival, err
}

// departGit refuses a workspace with changes of its own, and checks HEAD out there from a
// bundle, under refs/leader/<branch>.
func departGit(m Machine, t Transport, w, ws string, r Request, sha, ref string) error {
	if _, err := run(t, "mkdir -p "+w+" && cd "+w+" && (git rev-parse --git-dir >/dev/null 2>&1 || git init -q) && mkdir -p .anchors/remote"); err != nil {
		return err
	}
	if dirty, err := run(t, "cd "+w+" && git status --porcelain --untracked-files=no"); err != nil {
		return err
	} else if strings.TrimSpace(dirty) != "" {
		return fmt.Errorf("%s: the workspace %s has changes of its own — a run would measure them too:\n%s", m.Name, ws, dirty)
	}
	bundle := filepath.Join(os.TempDir(), "anchors-"+sha[:12]+".bundle")
	defer os.Remove(bundle)
	if _, err := gitOut(r.Root, "bundle", "create", bundle, "HEAD"); err != nil {
		return err
	}
	if err := put(t, bundle, w+"/.anchors/remote/in.bundle"); err != nil {
		return err
	}
	_, err := run(t, "cd "+w+" && git fetch -q .anchors/remote/in.bundle +HEAD:"+ref+" && git checkout -q --detach "+ref)
	return err
}

// departFiles confronts a plain workspace with the leader's tracked files: each file that
// differs, or is missing there, is said, and sent when Sync asks; a `.git` there is warned of.
func departFiles(m Machine, t Transport, w string, r Request, tracked []string, local map[string]string) error {
	if _, err := run(t, "mkdir -p "+w+"/.anchors/remote"); err != nil {
		return err
	}
	if out, _ := run(t, "test -d "+w+"/.git && echo yes"); strings.TrimSpace(out) == "yes" {
		fmt.Fprintf(r.Out, "⚠ %s: the workspace holds a .git, in files mode — it is not read, and a run may write to it\n", m.Name)
	}
	there := remoteHashes(t, w, tracked)
	var differ []string
	for _, f := range tracked {
		if there[f] != local[f] {
			differ = append(differ, f)
		}
	}
	if len(differ) == 0 {
		return nil
	}
	if !r.Sync {
		shown := differ
		if len(shown) > 20 {
			shown = shown[:20]
		}
		return fmt.Errorf("%s: the workspace differs from this one in %d file(s) — send them with --sync, or bring them in step:\n  %s", m.Name, len(differ), strings.Join(shown, "\n  "))
	}
	archive, err := tarOf(r.Root, differ)
	if err != nil {
		return err
	}
	if _, err := t.Exec("cd "+w+" && tar -xf -", bytes.NewReader(archive)); err != nil {
		return err
	}
	fmt.Fprintf(r.Out, "%s: %d file(s) sent to bring the workspace in step\n", m.Name, len(differ))
	return nil
}

// follow prints the run's output until it ends, and returns its exit code. A connection lost
// on the way is said and tried again: the run goes on there; past dropLimit it is left to.
func follow(m Machine, t Transport, w, dir string, out io.Writer) (int, error) {
	offset := 0
	var lost time.Time
	tail := func() (string, error) {
		return run(t, "cd "+w+" && tail -c +"+strconv.Itoa(offset+1)+" "+dir+"/out 2>/dev/null; true")
	}
	dropped := func() error {
		if lost.IsZero() {
			lost = time.Now()
			fmt.Fprintf(out, "⚠ %s: the connection dropped at %s — the run goes on there; trying again\n", m.Name, lost.Format("15:04:05"))
		}
		if time.Since(lost) > dropLimit {
			return fmt.Errorf("%s: unreachable since %s — the run goes on there, its output in %s", m.Name, lost.Format("15:04:05"), dir)
		}
		time.Sleep(pollEvery)
		return nil
	}
	for {
		chunk, err := tail()
		if err == nil {
			var code string
			if code, err = run(t, "cd "+w+" && cat "+dir+"/exit 2>/dev/null; true"); err == nil {
				if !lost.IsZero() {
					fmt.Fprintf(out, "✓ %s: reached again after %s\n", m.Name, time.Since(lost).Round(time.Second))
					lost = time.Time{}
				}
				offset += len(chunk)
				io.WriteString(out, chunk)
				if c := strings.TrimSpace(code); c != "" {
					// What it printed between the last read and its end.
					rest, _ := tail()
					io.WriteString(out, rest)
					n, _ := strconv.Atoi(c)
					return n, nil
				}
				time.Sleep(pollEvery)
				continue
			}
		}
		if err := dropped(); err != nil {
			return 0, err
		}
	}
}

// arriveGit says the commits the run made beyond what was sent and what it left uncommitted,
// and fetches the commits back when Bring asks.
func arriveGit(m Machine, t Transport, w string, r Request, id, ref string) (Arrival, error) {
	var a Arrival
	if out, err := run(t, "cd "+w+" && git log --format='%h %s' "+ref+"..HEAD"); err == nil {
		a.Commits = lines(out)
	}
	if out, err := run(t, "cd "+w+" && git status --porcelain"); err == nil {
		for _, l := range lines(out) {
			if !strings.Contains(l, ".anchors/") {
				a.Uncommitted = append(a.Uncommitted, strings.TrimSpace(l))
			}
		}
	}
	if !r.Bring || len(a.Commits) == 0 {
		return a, nil
	}
	remoteBundle := ".anchors/remote/" + id + "/out.bundle"
	if _, err := run(t, "cd "+w+" && git bundle create -q "+remoteBundle+" "+ref+"..HEAD"); err != nil {
		return a, err
	}
	local := filepath.Join(r.Root, ".anchors", "remote", id, "out.bundle")
	if err := get(t, w+"/"+remoteBundle, local); err != nil {
		return a, err
	}
	a.FetchedRef = "refs/remotes/" + m.Name + "/" + id
	if _, err := gitOut(r.Root, "fetch", "-q", local, "+HEAD:"+a.FetchedRef); err != nil {
		return a, err
	}
	return a, nil
}

// arriveFiles says the tracked files the run changed, and copies back those Bring names.
func arriveFiles(t Transport, w string, r Request, id string, tracked []string, local map[string]string) (Arrival, error) {
	var a Arrival
	there := remoteHashes(t, w, tracked)
	for _, f := range tracked {
		if there[f] != "" && there[f] != local[f] {
			a.Changed = append(a.Changed, f)
		}
	}
	if !r.Bring {
		return a, nil
	}
	for _, f := range a.Changed {
		if !matchesAny(f, r.BringOut) {
			continue
		}
		dest := filepath.Join(r.Root, ".anchors", "remote", id, "files", filepath.FromSlash(f))
		if err := get(t, w+"/"+shellQuote(f), dest); err != nil {
			return a, err
		}
		a.FilesDir = filepath.Join(r.Root, ".anchors", "remote", id, "files")
	}
	return a, nil
}

// trackedFiles are the leader's tracked files — `git ls-files`, so .gitignore applies — and the
// hash of each.
func trackedFiles(root string) ([]string, map[string]string, error) {
	out, err := gitOut(root, "ls-files")
	if err != nil {
		return nil, nil, err
	}
	files := lines(out)
	hashesOf := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		sum := sha256.Sum256(b)
		hashesOf[f] = hex.EncodeToString(sum[:])
	}
	return files, hashesOf, nil
}

// remoteHashes are the hashes of the files on the machine, by path; one missing there has none.
func remoteHashes(t Transport, w string, files []string) map[string]string {
	out := map[string]string{}
	list := strings.Join(files, "\n") + "\n"
	got, err := t.Exec("cd "+w+" && tr '\\n' '\\0' | xargs -0 sh -c 'for f; do [ -f \"$f\" ] && printf \"%s  %s\\n\" \"$( (command -v sha256sum >/dev/null && sha256sum || shasum -a 256) < \"$f\" | cut -d\" \" -f1)\" \"$f\"; done' _", strings.NewReader(list))
	if err != nil {
		return out
	}
	for _, l := range lines(string(got)) {
		if h, f, ok := strings.Cut(l, "  "); ok {
			out[f] = h
		}
	}
	return out
}

// tarOf is a tar of the leader's files.
func tarOf(root string, files []string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			return nil, err
		}
		if err := tw.WriteHeader(&tar.Header{Name: f, Mode: 0o644, Size: int64(len(b)), ModTime: time.Now()}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(b); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// MachineLoad is a machine's load, as its `anchors load --json` says it.
type MachineLoad struct {
	CPU     float64 `json:"cpu"`
	UsedCPU float64 `json:"used_cpu"`
	Waiting int     `json:"waiting"`
}

// Free is the CPUs the machine has free for a run, as its own load queue says.
func Free(t Transport) (float64, error) {
	out, err := run(t, "anchors load --json")
	if err != nil {
		return 0, err
	}
	var l MachineLoad
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &l); err != nil {
		return 0, fmt.Errorf("anchors load --json: %w", err)
	}
	return l.CPU - l.UsedCPU, nil
}

// Choose is the machine of the role with the most CPUs free, the first declared on a tie; an
// unreachable machine is left out, and said.
func Choose(machines []Machine, role string, reach func(Machine) Transport, out io.Writer) (Machine, error) {
	var best *Machine
	bestFree := 0.0
	for i, m := range machines {
		if m.Role != role {
			continue
		}
		free, err := Free(reach(m))
		if err != nil {
			fmt.Fprintf(out, "⚠ %s: unreachable or without a load queue (%v) — left out\n", m.Name, err)
			continue
		}
		fmt.Fprintf(out, "%s: %.0f CPU free\n", m.Name, free)
		if best == nil || free > bestFree {
			best, bestFree = &machines[i], free
		}
	}
	if best == nil {
		return Machine{}, fmt.Errorf("no reachable machine of role %q in %s", role, File())
	}
	return *best, nil
}

func hashes(t Transport, w string, reports []string) map[string]string {
	out := map[string]string{}
	for _, rep := range reports {
		b, err := run(t, "cd "+w+" && cat "+shellQuote(rep)+" 2>/dev/null")
		if err != nil || b == "" {
			continue
		}
		sum := sha256.Sum256([]byte(b))
		out[rep] = hex.EncodeToString(sum[:])
	}
	return out
}

func matchesAny(f string, globs []string) bool {
	for _, g := range globs {
		if ok, _ := path.Match(g, f); ok || g == f || strings.HasSuffix(g, "/**") && strings.HasPrefix(f, strings.TrimSuffix(g, "**")) {
			return true
		}
	}
	return false
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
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
