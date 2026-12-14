// @anchors
//   code: CSTSC
//   ref: CMSTC

package cistatus

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func env(t *testing.T, vars map[string]string) {
	t.Helper()
	old := Env
	Env = func(k string) string { return vars[k] }
	t.Cleanup(func() { Env = old })
}

func TestResolve(t *testing.T) {
	t.Run("CMSTC-B01: The target comes from anchors.yaml, else from the runner", func(t *testing.T) {})
	env(t, map[string]string{"GITHUB_API_URL": "https://api.github.com", "GITHUB_REPOSITORY": "acme/app", "GITHUB_TOKEN": "t1",
		"GITHUB_SERVER_URL": "https://github.com", "GITHUB_RUN_ID": "9"})
	if g := Resolve(nil); g.Forge != "github" || g.Repo != "acme/app" || g.Token != "t1" || g.RunURL != "https://github.com/acme/app/actions/runs/9" {
		t.Errorf("github runner: %+v", g)
	}
	env(t, map[string]string{"FORGEJO_ACTIONS": "true", "GITHUB_SERVER_URL": "https://forge.x", "GITHUB_REPOSITORY": "acme/app", "GITEA_TOKEN": "t2"})
	if g := Resolve(nil); g.Forge != "gitea" || g.API != "https://forge.x/api/v1" || g.Token != "t2" {
		t.Errorf("forgejo runner: %+v", g)
	}
	env(t, map[string]string{"MY_TOKEN": "t3"})
	if g := Resolve(&config.Publish{Forge: "gitea", API: "https://f/api/v1", Repo: "o/r", TokenEnv: "MY_TOKEN"}); g.Forge != "gitea" || g.Repo != "o/r" || g.Token != "t3" {
		t.Errorf("declared: %+v", g)
	}
}

func TestFromCounts(t *testing.T) {
	t.Run("CMSTC-B02: A gate's status and its counts", func(t *testing.T) {})
	cases := []struct {
		c      Counts
		github string
		gitea  string
	}{
		{Counts{Gate: "a", Blocking: true, Pass: 3, Fail: 1}, "failure", "failure"},
		{Counts{Gate: "b", Judge: 2}, "pending", "pending"},
		{Counts{Gate: "c", Diverge: 1, Pass: 4}, "success", "warning"},
		{Counts{Gate: "d", Pass: 5}, "success", "success"},
	}
	for _, c := range cases {
		if s := FromCounts(c.c, "github", "anchors/"+c.c.Gate, ""); s.State != c.github {
			t.Errorf("%s on github: %s", c.c.Gate, s.State)
		}
		s := FromCounts(c.c, "gitea", "anchors/"+c.c.Gate, "")
		if s.State != c.gitea {
			t.Errorf("%s on gitea: %s", c.c.Gate, s.State)
		}
		back := Parse(c.c.Gate, s.Description)
		if back.Pass != c.c.Pass || back.Fail != c.c.Fail || back.Diverge != c.c.Diverge || back.Judge != c.c.Judge || back.Blocking != c.c.Blocking {
			t.Errorf("%s reads back: %+v from %q", c.c.Gate, back, s.Description)
		}
	}
}

func TestPublish(t *testing.T) {
	t.Run("CMSTC-B03: Statuses are posted with the forge's authorization", func(t *testing.T) {})
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization")+" "+string(b))
	}))
	defer srv.Close()
	st := []Status{{Context: "anchors/a", State: "success", Description: "x"}, {Context: "anchors/b", State: "failure", Description: "y"}}
	if err := Publish(Target{Forge: "github", API: srv.URL, Repo: "o/r", Token: "tk"}, "abc", st); err != nil {
		t.Fatal(err)
	}
	if err := Publish(Target{Forge: "gitea", API: srv.URL, Repo: "o/r", Token: "tk"}, "abc", st[:1]); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || !strings.HasPrefix(got[0], "POST /repos/o/r/statuses/abc Bearer tk") || !strings.Contains(got[1], `"context":"anchors/b"`) || !strings.Contains(got[2], " token tk ") {
		t.Errorf("posted with the forge's authorization:\n%s", strings.Join(got, "\n"))
	}
}

func TestRead(t *testing.T) {
	t.Run("CMSTC-B04: The latest status of each gate is read back", func(t *testing.T) {})
	all := []Status{
		{Context: "anchors/a", State: "failure", UpdatedAt: "2026-12-14T10:00:00Z"},
		{Context: "anchors/a", State: "success", UpdatedAt: "2026-12-14T11:00:00Z"},
		{Context: "ci/lint", State: "success", UpdatedAt: "2026-12-14T11:00:00Z"},
		{Context: "anchors/b", State: "success", UpdatedAt: "2026-12-14T10:30:00Z"},
	}
	body, _ := json.Marshal(all)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
	defer srv.Close()
	got, err := Read(Target{Forge: "gitea", API: srv.URL, Repo: "o/r", Token: "t"}, "abc", "anchors/")
	if err != nil || len(got) != 2 || got[0].State != "success" || got[1].Context != "anchors/b" {
		t.Errorf("the latest of each gate: %v %+v", err, got)
	}
	old := GH
	GH = func(path string) ([]byte, error) { return body, nil }
	t.Cleanup(func() { GH = old })
	if got, err := Read(Target{Forge: "github", Repo: "o/r"}, "abc", "anchors/"); err != nil || len(got) != 2 {
		t.Errorf("through gh with no token: %v %+v", err, got)
	}
}

func TestPublish_refused(t *testing.T) {
	t.Run("CMSTC-E01: Nothing to publish on, or a forge that refuses", func(t *testing.T) {})
	st := []Status{{Context: "anchors/a", State: "success"}}
	if err := Publish(Target{API: "x", Token: "t"}, "abc", st); err == nil || !strings.Contains(err.Error(), "no repository") {
		t.Errorf("no repository: %v", err)
	}
	if err := Publish(Target{API: "x", Repo: "o/r"}, "abc", st); err == nil || !strings.Contains(err.Error(), "no token") {
		t.Errorf("no token: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer srv.Close()
	if err := Publish(Target{API: srv.URL, Repo: "o/r", Token: "t"}, "abc", st); err == nil || !strings.Contains(err.Error(), "anchors/a: the forge answered 403") {
		t.Errorf("the forge refuses: %v", err)
	}
}
