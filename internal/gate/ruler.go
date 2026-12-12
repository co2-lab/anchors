// @anchors
//   code: RLGTA
//   ref: RLRVG

package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"sync"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/pathref"
)

// The RULER of a judgment is what the judge reads to answer it: the gate's guide (a file of
// the project or a URL), the gate's question and every Anchors guide the question or the guide
// names (`anchors guide <name>`), which ship inside the binary. A judgment records the
// revision of its ruler, and holds only while the ruler is the same: a guide that changes asks
// its targets again, as a target that changes does.
//
// Without it, a judgment whose gate declared no `governs:` edge was kept on the target's own
// edges, and nothing about the guide reached it: the project changed its guide and every
// target kept the verdict given against the old one.

var (
	embeddedMu     sync.RWMutex
	embeddedGuides map[string]string
	rulerMemo      sync.Map
)

// SetEmbeddedGuides gives the gates the Anchors guides by name, as `anchors guide <name>`
// prints them: the ruler of a judgment whose question names one changes when the guide does.
func SetEmbeddedGuides(m map[string]string) {
	embeddedMu.Lock()
	defer embeddedMu.Unlock()
	embeddedGuides = m
}

// embeddedGuideRE finds an Anchors guide a text names.
var embeddedGuideRE = regexp.MustCompile("anchors guide ([a-z][a-z-]*)")

// RulerRev is the revision of a judgment gate's ruler, empty for a gate that is not a judgment
// or whose guide cannot be read — an unread ruler moves nothing.
func RulerRev(g config.Gate, root string) string {
	if !g.IsJudgment() {
		return ""
	}
	key := root + "\x00" + g.Name + "\x00" + g.Guide + "\x00" + g.Ask
	if v, ok := rulerMemo.Load(key); ok {
		return v.(string)
	}
	h := sha256.New()
	h.Write([]byte("ask\x00" + g.Ask + "\x00"))
	texts := g.Ask
	if g.Guide != "" {
		body, err := pathref.Read(root, g.Guide)
		if err != nil {
			rulerMemo.Store(key, "")
			return ""
		}
		h.Write([]byte("guide\x00"))
		h.Write(body)
		texts += "\n" + string(body)
	}
	names := map[string]bool{}
	for _, m := range embeddedGuideRE.FindAllStringSubmatch(texts, -1) {
		names[m[1]] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	embeddedMu.RLock()
	for _, n := range sorted {
		if body, ok := embeddedGuides[n]; ok {
			h.Write([]byte("\x00embedded\x00" + n + "\x00" + body))
		}
	}
	embeddedMu.RUnlock()
	rev := hex.EncodeToString(h.Sum(nil))[:12]
	rulerMemo.Store(key, rev)
	return rev
}
