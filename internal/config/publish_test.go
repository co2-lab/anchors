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

func TestPublishNotes(t *testing.T) {
	t.Run("PBCNP-B03: The result goes to a git note unless notes is false, with 200 findings per gate unless note_findings says", func(t *testing.T) {})
	var none *Publish
	off := false
	if !none.NotesOn() || !(&Publish{}).NotesOn() || (&Publish{Notes: &off}).NotesOn() {
		t.Error("on unless false")
	}
	if none.NoteFindingsCap() != DefaultNoteFindings || (&Publish{NoteFindings: 5}).NoteFindingsCap() != 5 {
		t.Error("200 per gate by default, the declared count otherwise")
	}
	if _, err := loadFlows(t, "publish:\n  note_findings: -1\n"); err == nil || !strings.Contains(err.Error(), "note_findings") {
		t.Errorf("a negative count is refused: %v", err)
	}
}
