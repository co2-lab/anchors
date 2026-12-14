// @anchors
//   code: PBCNC
//   ref: PBCNP

package config

import (
	"fmt"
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
	if p.Repo != "" && strings.Count(p.Repo, "/") != 1 {
		return fmt.Errorf("publish.repo %q is not owner/name", p.Repo)
	}
	return nil
}
