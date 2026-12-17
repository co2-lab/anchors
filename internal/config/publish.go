// @anchors
//   code: PBCNC
//   ref: PBCNP

package config

import (
	"fmt"
	"strconv"
	"strings"
)

// Publish says where `anchors check --publish` posts each gate's outcome as a commit status of
// its own — what a branch protection or a flow's requirement points at by name — and where
// `anchors check --last --ci` reads them back. Every field is optional: in a CI run the forge,
// its API, the repository and the token are read from the runner's environment.
type Publish struct {
	// Forge is github or gitea (Gitea and Forgejo speak the same API).
	Forge string `yaml:"forge,omitempty"`
	// API is the forge's API root: https://api.github.com, https://forge.example/api/v1.
	API string `yaml:"api,omitempty"`
	// Repo is owner/name.
	Repo string `yaml:"repo,omitempty"`
	// TokenEnv is the environment variable holding the token (default GITHUB_TOKEN, else
	// GITEA_TOKEN on gitea).
	TokenEnv string `yaml:"token_env,omitempty"`
	// Context is the name of each gate's status, with {gate} for the gate (default anchors/{gate}).
	Context string `yaml:"context,omitempty"`
	// Notes says whether the check's whole result — every gate's counts and its findings — is
	// also kept as a git note of the commit (refs/notes/anchors) and pushed, for `check --last
	// --ci` to read on any machine. On unless false.
	Notes *bool `yaml:"notes,omitempty"`
	// NoteFindings caps the findings a note keeps per gate (default 200); the ones left out are
	// counted.
	NoteFindings int `yaml:"note_findings,omitempty"`
}

// DefaultNoteFindings is how many findings per gate a note keeps when the project says nothing.
const DefaultNoteFindings = 200

// NotesOn says whether the check's result goes to a git note too.
func (p *Publish) NotesOn() bool { return p == nil || p.Notes == nil || *p.Notes }

// NoteFindingsCap is how many findings per gate a note keeps.
func (p *Publish) NoteFindingsCap() int {
	if p == nil || p.NoteFindings <= 0 {
		return DefaultNoteFindings
	}
	return p.NoteFindings
}

// DefaultStatusContext names a gate's status when the project says nothing.
const DefaultStatusContext = "anchors/{gate}"

// StatusContext is the name of a gate's status.
func (p *Publish) StatusContext(gate string) string {
	ctx := DefaultStatusContext
	if p != nil && p.Context != "" {
		ctx = p.Context
	}
	return strings.ReplaceAll(ctx, "{gate}", gate)
}

// validatePublish refuses a forge Anchors does not speak, or a context that does not name the gate.
func validatePublish(p *Publish) error {
	if p == nil {
		return nil
	}
	if p.Forge != "" && p.Forge != "github" && p.Forge != "gitea" {
		return fmt.Errorf("publish.forge: %q is none of github, gitea (Forgejo speaks gitea's API)", p.Forge)
	}
	if p.Context != "" && !strings.Contains(p.Context, "{gate}") {
		return fmt.Errorf("publish.context %q holds no {gate}: every gate's status would have one name", p.Context)
	}
	if p.NoteFindings < 0 {
		return fmt.Errorf("publish.note_findings %d: a count of findings is 0 (the default, %d) or more", p.NoteFindings, DefaultNoteFindings)
	}
	if p.Repo != "" && strings.Count(p.Repo, "/") != 1 {
		return fmt.Errorf("publish.repo %q is not owner/name", p.Repo)
	}
	return nil
}

// Ledger is a repository apart for what the CI records and only a reader asks for: the check's
// whole result of each commit, kept as git notes. The notes name commits by hash, so the
// ledger holds no code and the project's repository does not grow with them. With no ledger,
// the notes live in the project's own origin.
type Ledger struct {
	// Remote is the ledger's git URL, or a path.
	Remote string `yaml:"remote"`
	// TokenEnv is the environment variable holding a token to push and fetch over https — the
	// CI's own token reaches its repository alone. Empty: git's own credentials.
	TokenEnv string `yaml:"token_env,omitempty"`
	// Keep is how long a note is kept, in days (`90d`); empty keeps every note.
	Keep string `yaml:"keep,omitempty"`
}

// KeepDays is how many days a note is kept; 0 keeps every note.
func (l *Ledger) KeepDays() int {
	if l == nil || l.Keep == "" {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSuffix(l.Keep, "d"))
	if err != nil {
		return 0
	}
	return n
}

// validateLedger refuses a ledger with no remote, or a keep that is no count of days.
func validateLedger(l *Ledger) error {
	if l == nil {
		return nil
	}
	if strings.TrimSpace(l.Remote) == "" {
		return fmt.Errorf("ledger.remote is empty: name the repository the CI's results go to (a git URL or a path), or remove the ledger block to keep them in origin")
	}
	if l.Keep != "" {
		n, err := strconv.Atoi(strings.TrimSuffix(l.Keep, "d"))
		if err != nil || n <= 0 || !strings.HasSuffix(l.Keep, "d") {
			return fmt.Errorf("ledger.keep %q is no count of days: write it as 90d, or leave it out to keep every note", l.Keep)
		}
	}
	return nil
}
