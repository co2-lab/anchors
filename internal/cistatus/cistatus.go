// @anchors
//   code: CSINC
//   ref: CMSTC

// Package cistatus posts each gate's outcome as a commit status of its own — on GitHub, and on
// Gitea or Forgejo, which speak one API — and reads them back. A branch protection, a required
// check or a flow's requirement then points at a gate by name (`anchors/<gate>`), and a reader
// sees the CI's result of a commit without running the gates on its own machine.
package cistatus

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

// Target is where statuses go: the forge, its API, the repository and the token.
type Target struct {
	Forge  string
	API    string
	Repo   string
	Token  string
	RunURL string
}

// Counts are a gate's verdicts by level, as a check report gives them.
type Counts struct {
	Gate                                          string
	Blocking                                      bool
	Pass, Fail, Diverge, Pending, Judge, Awaiting int
}

// Status is one commit status.
type Status struct {
	Context     string `json:"context"`
	State       string `json:"state"`
	Description string `json:"description"`
	TargetURL   string `json:"target_url,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

// Env reads the runner's environment; a test replaces it.
var Env = os.Getenv

// Resolve is the target: what anchors.yaml declares, else what the runner says — a Gitea or
// Forgejo runner says so (GITEA_ACTIONS, FORGEJO_ACTIONS), any other is GitHub's.
func Resolve(p *config.Publish) Target {
	if p == nil {
		p = &config.Publish{}
	}
	t := Target{Forge: p.Forge, API: p.API, Repo: p.Repo}
	if t.Forge == "" {
		t.Forge = "github"
		if Env("GITEA_ACTIONS") == "true" || Env("FORGEJO_ACTIONS") == "true" {
			t.Forge = "gitea"
		}
	}
	if t.API == "" {
		t.API = Env("GITHUB_API_URL")
		if t.API == "" && t.Forge == "github" {
			t.API = "https://api.github.com"
		}
		if t.API == "" && Env("GITHUB_SERVER_URL") != "" {
			t.API = strings.TrimRight(Env("GITHUB_SERVER_URL"), "/") + "/api/v1"
		}
	}
	if t.Repo == "" {
		t.Repo = Env("GITHUB_REPOSITORY")
	}
	tokenEnv := p.TokenEnv
	if tokenEnv == "" {
		tokenEnv = "GITHUB_TOKEN"
		if t.Forge == "gitea" && Env("GITHUB_TOKEN") == "" {
			tokenEnv = "GITEA_TOKEN"
		}
	}
	t.Token = Env(tokenEnv)
	if s, r, id := Env("GITHUB_SERVER_URL"), Env("GITHUB_REPOSITORY"), Env("GITHUB_RUN_ID"); s != "" && r != "" && id != "" {
		t.RunURL = fmt.Sprintf("%s/%s/actions/runs/%s", strings.TrimRight(s, "/"), r, id)
	}
	return t
}

// FromCounts is a gate's status: failure when a blocking gate failed; pending while a target
// awaits judgment or another run; otherwise success — or, on Gitea, warning when the gate found
// something it only informs of. The description carries the counts, so a reader rebuilds them.
func FromCounts(c Counts, forge, context, runURL string) Status {
	s := Status{Context: context, TargetURL: runURL, Description: Describe(c)}
	switch {
	case c.Blocking && c.Fail > 0:
		s.State = "failure"
	case c.Judge > 0 || c.Awaiting > 0:
		s.State = "pending"
	case forge == "gitea" && (c.Fail > 0 || c.Diverge > 0):
		s.State = "warning"
	default:
		s.State = "success"
	}
	return s
}

// Describe writes a gate's counts as a status description, which `Parse` reads back.
func Describe(c Counts) string {
	b := "informs"
	if c.Blocking {
		b = "blocks"
	}
	return fmt.Sprintf("%s · pass %d · fail %d · diverge %d · pending %d · judge %d", b, c.Pass, c.Fail, c.Diverge, c.Pending, c.Judge+c.Awaiting)
}

var countRE = regexp.MustCompile(`(pass|fail|diverge|pending|judge) (\d+)`)

// Parse reads a description `Describe` wrote back into counts.
func Parse(gate, desc string) Counts {
	c := Counts{Gate: gate, Blocking: strings.HasPrefix(desc, "blocks")}
	for _, m := range countRE.FindAllStringSubmatch(desc, -1) {
		n, _ := strconv.Atoi(m[2])
		switch m[1] {
		case "pass":
			c.Pass = n
		case "fail":
			c.Fail = n
		case "diverge":
			c.Diverge = n
		case "pending":
			c.Pending = n
		case "judge":
			c.Judge = n
		}
	}
	return c
}

var client = &http.Client{Timeout: 15 * time.Second}

func (t Target) auth(req *http.Request) {
	if t.Token == "" {
		return
	}
	if t.Forge == "gitea" {
		req.Header.Set("Authorization", "token "+t.Token)
	} else {
		req.Header.Set("Authorization", "Bearer "+t.Token)
	}
}

// Publish posts the statuses on the commit, each in turn; the first the forge refuses stops it.
func Publish(t Target, sha string, statuses []Status) error {
	if t.Repo == "" || t.API == "" || sha == "" {
		return errors.New("no repository, API or commit to publish on — run it in a CI job, or declare `publish:` in anchors.yaml")
	}
	if t.Token == "" {
		return errors.New("no token: the job passes it in the environment (GITHUB_TOKEN, or `publish.token_env`), with the permission to write commit statuses")
	}
	for _, s := range statuses {
		body, _ := json.Marshal(map[string]string{"state": s.State, "context": s.Context, "description": trim(s.Description, 140), "target_url": s.TargetURL})
		req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/repos/%s/statuses/%s", strings.TrimRight(t.API, "/"), t.Repo, sha), bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		t.auth(req)
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%s: %w", s.Context, err)
		}
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s: the forge answered %s", s.Context, resp.Status)
		}
	}
	return nil
}

// GH runs `gh api` for a read with no token, on GitHub; a test replaces it.
var GH = func(path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), NetworkTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", "api", "--paginate", path)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return out, fmt.Errorf("no answer in %s", NetworkTimeout)
	}
	return out, err
}

// NetworkTimeout is how long a read of the forge or of the remote waits: a panel that asks
// the CI must not hang on a network that does not answer.
var NetworkTimeout = 20 * time.Second

// Read is the latest status of each context of a commit that starts with prefix.
func Read(t Target, sha, prefix string) ([]Status, error) {
	path := fmt.Sprintf("repos/%s/commits/%s/statuses", t.Repo, sha)
	var body []byte
	if t.Token == "" && t.Forge == "github" {
		b, err := GH(path)
		if err != nil {
			return nil, fmt.Errorf("read the commit's statuses with `gh api`: %w — sign in with `gh auth login`, or set the token", err)
		}
		body = b
	} else {
		req, err := http.NewRequest(http.MethodGet, strings.TrimRight(t.API, "/")+"/"+path, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		t.auth(req)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("the forge answered %s", resp.Status)
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		body = buf.Bytes()
	}
	var all []Status
	if err := json.Unmarshal(body, &all); err != nil {
		return nil, err
	}
	latest := map[string]Status{}
	var order []string
	for _, s := range all {
		if !strings.HasPrefix(s.Context, prefix) {
			continue
		}
		if had, ok := latest[s.Context]; !ok || s.UpdatedAt > had.UpdatedAt {
			if !ok {
				order = append(order, s.Context)
			}
			latest[s.Context] = s
		}
	}
	out := make([]Status, 0, len(order))
	for _, c := range order {
		out = append(out, latest[c])
	}
	return out, nil
}

func trim(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

// NotesRef is where the check's whole result lives, one note per commit: the statuses carry the
// counts alone, and a reader on another machine wants the findings too — the divergences and the
// pendings of gates that run only in the CI. A note travels with git, on any forge, and needs
// no artifact API.
const NotesRef = "refs/notes/anchors"

// notesName is the ref as `git notes --ref` takes it.
const notesName = "anchors"

// Remote is where the notes go and come from: the ledger — a repository apart —, or origin.
// Token, when set, authenticates over https: the CI's own token reaches its repository alone.
type Remote struct {
	URL   string
	Token string
}

// Origin is the project's own remote.
var Origin = Remote{URL: "origin"}

// LedgerRemote is the ledger the project declares, else origin.
func LedgerRemote(l *config.Ledger) Remote {
	if l == nil || l.Remote == "" {
		return Origin
	}
	r := Remote{URL: l.Remote}
	if l.TokenEnv != "" {
		r.Token = Env(l.TokenEnv)
	}
	return r
}

// env is what git needs to reach the remote: with a token over https, a header of its own for
// the remote's host, replacing what the runner set for it (actions/checkout sets the token of
// the project's repository, which another repository refuses). It goes by GIT_CONFIG_* in the
// environment, so the token is in no process's arguments.
func (r Remote) env() []string {
	if r.Token == "" || !strings.HasPrefix(r.URL, "https://") {
		return nil
	}
	host := r.URL
	if i := strings.Index(host[len("https://"):], "/"); i >= 0 {
		host = host[:len("https://")+i+1]
	}
	auth := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + r.Token))
	key := "http." + host + ".extraheader"
	return []string{"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=" + key, "GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1=" + key, "GIT_CONFIG_VALUE_1=AUTHORIZATION: basic " + auth}
}

// git runs git in root as a neutral author: a CI runner has none configured, and a note's
// commit names no person.
func git(root string, stdin []byte, args ...string) ([]byte, error) {
	return gitEnv(root, nil, stdin, args...)
}

func gitEnv(root string, env []string, stdin []byte, args ...string) ([]byte, error) {
	return gitEnvCtx(context.Background(), root, env, stdin, args...)
}

func gitEnvCtx(ctx context.Context, root string, env []string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "-c", "user.name=anchors", "-c", "user.email=anchors@localhost"}, args...)...)
	// git's helper (git-remote-http) outlives a killed git and holds the pipe: the read waits
	// no longer than this for it.
	cmd.WaitDelay = 2 * time.Second
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, redact(strings.TrimSpace(stderr.String())))
	}
	return out, nil
}

var basicAuthRE = regexp.MustCompile(`(?i)basic [A-Za-z0-9+/=]+`)

// redact keeps a token out of an error.
func redact(s string) string { return basicAuthRE.ReplaceAllString(s, "basic ***") }

// remoteGit runs git with what reaching the remote needs.
// A fetch — a read — waits NetworkTimeout for an answer; a push, the CI's write, waits as
// long as it takes.
func remoteGit(root string, r Remote, args ...string) ([]byte, error) {
	if len(args) == 0 || args[0] != "fetch" {
		return gitEnv(root, r.env(), nil, args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), NetworkTimeout)
	defer cancel()
	return gitEnvCtx(ctx, root, r.env(), nil, args...)
}

// WriteNote keeps content as the note of commit sha, replacing the one it had.
func WriteNote(root, sha string, content []byte) error {
	_, err := git(root, content, "notes", "--ref="+notesName, "add", "-f", "-F", "-", sha)
	return err
}

// fetchRemoteNotes brings the remote's notes to refs/notes/anchors-remote and returns the
// commit they are at; empty when the remote has none.
func fetchRemoteNotes(root string, r Remote) string {
	if _, err := remoteGit(root, r, "fetch", "-q", r.URL, "+"+NotesRef+":refs/notes/anchors-remote"); err != nil {
		return "" // @resilient: the remote holds no notes yet
	}
	out, err := git(root, nil, "rev-parse", "refs/notes/anchors-remote")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// PushNote sends the notes to the remote. Another job may have pushed notes meanwhile: the
// push is then refused, theirs are fetched and merged — a commit both noted keeps ours, the
// latest run — and the push tried again, three times in all.
func PushNote(root string, r Remote) error {
	var err error
	for try := 0; try < 3; try++ {
		if _, err = remoteGit(root, r, "push", "-q", r.URL, NotesRef+":"+NotesRef); err == nil {
			return nil
		}
		if fetchRemoteNotes(root, r) == "" {
			continue
		}
		if _, merr := git(root, nil, "notes", "--ref="+notesName, "merge", "-q", "-s", "ours", "anchors-remote"); merr != nil {
			return merr
		}
	}
	return err
}

// FetchNotes brings the remote's notes over the local ones: on a reader's machine they are the
// CI's, never written there.
func FetchNotes(root string, r Remote) error {
	_, err := remoteGit(root, r, "fetch", "-q", r.URL, "+"+NotesRef+":"+NotesRef)
	return err
}

// PruneEvery is how many writes the notes' history takes before a prune looks at it: a prune
// reads the date of every noted commit, and doing it at every run would cost more than the
// notes it saves.
const PruneEvery = 50

// PruneNotes drops the notes of commits older than keepDays, or that the repository no longer
// has, and rewrites the notes' history as one commit holding the rest: git keeps a removed
// note in the history otherwise, and the ledger would grow forever. It pushes with a lease, so
// a note another job pushed meanwhile is never lost — that prune waits for the next run.
// Nothing is done before the history holds PruneEvery writes.
func PruneNotes(root string, r Remote, keepDays int, now time.Time) (removed int, err error) {
	if keepDays <= 0 {
		return 0, nil
	}
	if out, err := git(root, nil, "rev-list", "--count", NotesRef); err != nil {
		return 0, nil // @resilient: no notes yet
	} else if n, _ := strconv.Atoi(strings.TrimSpace(string(out))); n < PruneEvery {
		return 0, nil
	}
	lease := fetchRemoteNotes(root, r)
	if lease != "" {
		if _, err := git(root, nil, "notes", "--ref="+notesName, "merge", "-q", "-s", "ours", "anchors-remote"); err != nil {
			return 0, err
		}
	}
	list, err := git(root, nil, "notes", "--ref="+notesName, "list")
	if err != nil {
		return 0, err
	}
	var commits []string
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			commits = append(commits, f[1])
		}
	}
	dates := commitTimes(root, commits)
	cutoff := now.AddDate(0, 0, -keepDays).Unix()
	var old []string
	for _, c := range commits {
		if t, ok := dates[c]; !ok || t < cutoff {
			old = append(old, c)
		}
	}
	if len(old) == 0 {
		return 0, nil
	}
	if _, err := git(root, nil, append([]string{"notes", "--ref=" + notesName, "remove", "--ignore-missing"}, old...)...); err != nil {
		return 0, err
	}
	tree, err := git(root, nil, "rev-parse", NotesRef+"^{tree}")
	if err != nil {
		return 0, err
	}
	root1, err := git(root, nil, "commit-tree", strings.TrimSpace(string(tree)), "-m", fmt.Sprintf("anchors: notes of the last %d days", keepDays))
	if err != nil {
		return 0, err
	}
	if _, err := git(root, nil, "update-ref", NotesRef, strings.TrimSpace(string(root1))); err != nil {
		return 0, err
	}
	if _, err := remoteGit(root, r, "push", "-q", "--force-with-lease="+NotesRef+":"+lease, r.URL, NotesRef+":"+NotesRef); err != nil {
		return 0, err
	}
	return len(old), nil
}

// commitTimes is the committer time of each commit the repository has, read in one process; a
// commit it lacks has none.
func commitTimes(root string, commits []string) map[string]int64 {
	out := map[string]int64{}
	if len(commits) == 0 {
		return out
	}
	cmd := exec.Command("git", "-C", root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(commits, "\n") + "\n")
	b, err := cmd.Output()
	if err != nil {
		return out
	}
	rd := bufio.NewReader(bytes.NewReader(b))
	for _, c := range commits {
		header, err := rd.ReadString('\n')
		if err != nil {
			break
		}
		f := strings.Fields(header)
		if len(f) != 3 {
			continue // "<sha> missing"
		}
		size, _ := strconv.Atoi(f[2])
		body := make([]byte, size+1)
		if _, err := io.ReadFull(rd, body); err != nil {
			break
		}
		if f[1] != "commit" {
			continue
		}
		for _, line := range strings.Split(string(body), "\n") {
			if strings.HasPrefix(line, "committer ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					t, _ := strconv.ParseInt(parts[len(parts)-2], 10, 64)
					out[c] = t
				}
				break
			}
		}
	}
	return out
}

// ReadNote is the note of commit sha; ok=false when it has none.
func ReadNote(root, sha string) ([]byte, bool) {
	out, err := git(root, nil, "notes", "--ref="+notesName, "show", sha)
	if err != nil {
		return nil, false
	}
	return out, true
}
