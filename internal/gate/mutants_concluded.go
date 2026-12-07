// @anchors
//   code: MCGMT
//   ref: MTCNM

package gate

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/i18n"
	"github.com/co2-lab/anchors/internal/mapx"
)

// mutants-concluded: does every surviving mutant carry a conclusion? A survivor is one of
// three things — a test that is missing, a mutation with no effect, or a behaviour no rule
// decided —, and only a person tells them apart. The score counts them; this gate asks each
// one its answer, so the third is not closed by a test that pins what nobody chose.
//
// The conclusions live on the survivor's line, or the comment line right above it:
//
//	`@equivalent: <why>` — the mutation changes nothing observable;
//	`@spec-gap: <issue>` — no rule decides this; the spec is to change, and the survivor
//	                       waits for that decision.
//
// A test that kills the mutant needs no mark: the next run no longer reports it.

// equivalentRE and specGapRE are the conclusions, each with its reason.
var (
	equivalentRE     = regexp.MustCompile(`@equivalent[^\S\n]*:[^\S\n]*\S`)
	specGapRE        = regexp.MustCompile(`@spec-gap[^\S\n]*:[^\S\n]*\S`)
	bareConclusionRE = regexp.MustCompile(`@(?:equivalent|spec-gap)\b`)
)

// survivedLines are the survivors a conclusion is asked for, read as mutation-score reads the
// score: the isolated run's when it is current — the unit's own test leaves them alive —, else
// the full run's, else the last ingestion's. A scope kept before its lines were recorded has
// none to give, and the signal's are read.
func survivedLines(n mapx.Node) []int {
	for _, name := range []string{"isolated", "full"} {
		if m, ok := n.Signal.MutationByScope[name]; ok && !m.Stale(n.Rev) && (m.SurvivedAt != "" || m.Survived == 0) {
			return m.SurvivedLines()
		}
	}
	return n.Signal.SurvivedLines()
}

func checkMutantsConcluded(content string, n mapx.Node, _ string, _ *mapx.Graph, _ *config.Config) (Verdict, string) {
	if n.Kind != mapx.KindCode {
		return Skip, i18n.T("gate.mutants_concluded.skip_not_code")
	}
	if n.Signal == nil || n.Signal.MutationAtRev == "" {
		return Skip, i18n.T("gate.mutants_concluded.no_signal")
	}
	// The lines of a run at another revision may have moved: a conclusion read at them could
	// be read on the wrong line. `mutation-score` asks the run again.
	if n.MutationStale() {
		return Skip, i18n.T("gate.mutants_concluded.stale")
	}
	lines := strings.Split(content, "\n")
	at := func(l int) string {
		if l >= 1 && l <= len(lines) {
			return lines[l-1]
		}
		return ""
	}
	var open, gaps, bare []string
	for _, l := range survivedLines(n) {
		here, above := at(l), at(l-1)
		switch {
		case equivalentRE.MatchString(here) || equivalentRE.MatchString(above):
		case specGapRE.MatchString(here) || specGapRE.MatchString(above):
			gaps = append(gaps, strconv.Itoa(l))
		case bareConclusionRE.MatchString(here) || bareConclusionRE.MatchString(above):
			bare = append(bare, strconv.Itoa(l))
		default:
			open = append(open, strconv.Itoa(l))
		}
	}
	if len(open) > 0 || len(bare) > 0 {
		msg := ""
		if len(open) > 0 {
			msg = i18n.T("gate.mutants_concluded.open", len(open), strings.Join(open, ", "))
		}
		if len(bare) > 0 {
			msg = strings.TrimSpace(msg + " " + i18n.T("gate.mutants_concluded.bare", strings.Join(bare, ", ")))
		}
		return Fail, msg + " " + i18n.T("gate.mutants_concluded.ways_out")
	}
	if len(gaps) > 0 {
		return Awaiting, i18n.T("gate.mutants_concluded.spec_gap", len(gaps), strings.Join(gaps, ", "))
	}
	return Pass, ""
}
