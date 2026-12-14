// @anchors
//   code: PBTSP
//   ref: PBCNP

package config

import (
	"strings"
	"testing"
)

func TestStatusContext(t *testing.T) {
	t.Run("PBCNP-B01: A gate's status is named by the context", func(t *testing.T) {})
	var none *Publish
	if none.StatusContext("unit-complete") != "anchors/unit-complete" || (&Publish{Context: "ci/{gate}"}).StatusContext("unit-complete") != "ci/unit-complete" {
		t.Error("anchors/{gate} by default, the declared context otherwise")
	}
}

func TestPublishRefused(t *testing.T) {
	t.Run("PBCNP-B02: A publish block no forge could take is refused", func(t *testing.T) {})
	for body, want := range map[string]string{
		"publish:\n  forge: bitbucket\n": "none of github, gitea",
		"publish:\n  context: anchors\n": "holds no {gate}",
		"publish:\n  repo: app\n":        "not owner/name",
	} {
		if _, err := loadFlows(t, body); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("refused with %q: %v", want, err)
		}
	}
}
