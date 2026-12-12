// @anchors
//   code: DCTDF
//   ref: DFCND

package initx

import (
	"slices"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/i18n"
)

func TestDefaultConcerns(t *testing.T) {
	t.Run("DFCND-B01: The starting list names five concerns, each with its question", func(t *testing.T) {})
	t.Cleanup(func() { _ = i18n.Set(i18n.Default) })
	for _, lang := range []string{"en", "pt-BR"} {
		_ = i18n.Set(lang)
		cs := DefaultConcerns()
		var names []string
		for _, c := range cs {
			names = append(names, c.Name)
			if c.Ask == "" || strings.HasPrefix(c.Ask, "init.concern.") {
				t.Errorf("%s: %s has no question: %q", lang, c.Name, c.Ask)
			}
		}
		if !slices.Equal(names, []string{"security", "performance", "privacy", "observability", "accessibility"}) {
			t.Errorf("%s: names %v", lang, names)
		}
	}
}
