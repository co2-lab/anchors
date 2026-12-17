// @anchors
//   code: CSINC
//   ref: CMSTC

// Package cistatus posts each gate's outcome as a commit status of its own — on GitHub, and on
// Gitea or Forgejo, which speak one API — and reads them back. A branch protection, a required
// check or a flow's requirement then points at a gate by name (`anchors/<gate>`), and a reader
// sees the CI's result of a commit without running the gates on its own machine.
package cistatus

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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
	return exec.Command("gh", "api", "--paginate", path).Output()
}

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

// git runs git in root as a neutral author: a CI runner has none configured, and a note's
// commit names no person.
func git(root string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=anchors", "-c", "user.email=anchors@localhost"}, args...)...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// WriteNote keeps content as the note of commit sha, replacing the one it had.
func WriteNote(root, sha string, content []byte) error {
	_, err := git(root, content, "notes", "--ref="+notesName, "add", "-f", "-F", "-", sha)
	return err
}

// PushNote sends the notes to the remote. Another job may have pushed notes meanwhile: the
// push is then refused, theirs are fetched and merged — a commit both noted keeps ours, the
// latest run — and the push tried again, three times in all.
func PushNote(root, remote string) error {
	var err error
	for try := 0; try < 3; try++ {
		if _, err = git(root, nil, "push", remote, NotesRef+":"+NotesRef); err == nil {
			return nil
		}
		if _, ferr := git(root, nil, "fetch", remote, "+"+NotesRef+":refs/notes/anchors-remote"); ferr != nil {
			continue // @resilient: the remote has no notes yet, or cannot be read — the next push says why
		}
		if _, merr := git(root, nil, "notes", "--ref="+notesName, "merge", "-s", "ours", "anchors-remote"); merr != nil {
			return merr
		}
	}
	return err
}

// FetchNotes brings the remote's notes over the local ones: on a reader's machine they are the
// CI's, never written there.
func FetchNotes(root, remote string) error {
	_, err := git(root, nil, "fetch", "-q", remote, "+"+NotesRef+":"+NotesRef)
	return err
}

// ReadNote is the note of commit sha; ok=false when it has none.
func ReadNote(root, sha string) ([]byte, bool) {
	out, err := git(root, nil, "notes", "--ref="+notesName, "show", sha)
	if err != nil {
		return nil, false
	}
	return out, true
}
