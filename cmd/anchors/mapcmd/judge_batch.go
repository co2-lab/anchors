// @anchors
//   code: JDBTJ
//   ref: JDGUE

package mapcmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/mapx"
)

// batchVerdict is one line of `anchors judge --from-file`: a verdict as the single command
// takes it, with no shell quoting in the way.
type batchVerdict struct {
	Target  string `json:"target"`
	Gate    string `json:"gate"`
	Verdict string `json:"verdict"`
	Reason  string `json:"reason"`
}

// resolvedVerdict is a line that passed validation: its target as the map knows it, its gate
// as the config declares it.
type resolvedVerdict struct {
	line    int
	target  string
	gc      config.Gate
	verdict string
	reason  string
}

// judgeFromFile records many verdicts at once (reported from a project: one `anchors judge` per
// file, ~1450 of them, ran in shell loops a permission guard cannot read, each batch a prompt).
//
// Every line is validated before anything is written — the JSON, the verdict and its reason,
// the target in the map, the gate a judgment gate, no target judged twice by one gate —, and
// one invalid line writes nothing: the lines are listed with their errors. A valid file is
// stamped in ONE update of the map; the issues and the queue tasks follow, line by line.
func judgeFromFile(absRoot, mapPath, from string, recordIssues bool, stdin io.Reader) error {
	var raw []byte
	var err error
	if from == "-" {
		raw, err = io.ReadAll(stdin)
	} else {
		raw, err = os.ReadFile(from)
	}
	if err != nil {
		return fmt.Errorf("read the verdicts: %w", err)
	}
	g, err := mapx.Load(mapPath)
	if err != nil {
		return fmt.Errorf("load map: %w (run `anchors map build`)", err)
	}
	cfg, err := config.Load(absRoot + string(os.PathSeparator) + config.DefaultFile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	var ok []resolvedVerdict
	var bad []string
	seen := map[string]int{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}
		r, msg := resolveVerdict(absRoot, g, cfg, n, text)
		if msg != "" {
			bad = append(bad, fmt.Sprintf("line %d: %s", n, msg))
			continue
		}
		key := r.gc.Name + "\x00" + r.target
		if first, dup := seen[key]; dup {
			bad = append(bad, fmt.Sprintf("line %d: %s is judged by %s again (line %d) — one verdict per target and gate", n, r.target, r.gc.Name, first))
			continue
		}
		seen[key] = n
		ok = append(ok, r)
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("read the verdicts: %w", err)
	}
	if len(bad) > 0 {
		for _, b := range bad {
			fmt.Println("✗ " + b)
		}
		return fmt.Errorf("%d of %d verdict(s) invalid — nothing recorded; fix them and run again", len(bad), len(ok)+len(bad))
	}
	if len(ok) == 0 {
		return fmt.Errorf("no verdict in %s — one JSON object per line: {\"target\", \"gate\", \"verdict\", \"reason\"}", from)
	}

	now := time.Now()
	stamped := 0
	if err := mapx.Update(mapPath, func(g *mapx.Graph) error {
		rulers := map[string]bool{}
		for _, r := range ok {
			if !rulers[r.gc.Name] {
				rulers[r.gc.Name] = true
				g.SetRuler(r.gc.Name, gate.RulerRev(r.gc, absRoot))
			}
			stamped += stampJudgment(g, r.gc, r.target, stampOf(r.verdict), now, r.gc.Name)
			keepReason(g, cfg, r.gc, r.target, r.verdict, r.reason, recordIssues, now)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("save stamps: %w (nothing recorded)", err)
	}

	count := map[string]int{}
	var failedIssues []string
	cfgNow := cfg
	for _, r := range ok {
		count[r.verdict]++
		if _, err := settleIssue(absRoot, cfgNow, r.gc, r.target, r.verdict, r.reason, recordIssues, now); err != nil {
			failedIssues = append(failedIssues, fmt.Sprintf("line %d (%s): %v", r.line, r.target, err))
		}
		closeJudgeTask(absRoot, r.gc.Name, r.target)
	}
	fmt.Printf("✓ recorded %d verdict(s): %d pass, %d fail, %d waived — %d edge(s) stamped\n",
		len(ok), count["pass"], count["fail"], count["waived"], stamped)
	refreshTallies(absRoot)
	if len(failedIssues) > 0 {
		for _, f := range failedIssues {
			fmt.Println("✗ issue not written — " + f)
		}
		return fmt.Errorf("%d verdict(s) stamped whose issue could not be written — the stamps stay; record those again with `anchors judge`", len(failedIssues))
	}
	return nil
}

// resolveVerdict validates one line, as the single command validates its flags: the message
// says what is wrong, empty when the line is good.
func resolveVerdict(absRoot string, g *mapx.Graph, cfg *config.Config, line int, text string) (resolvedVerdict, string) {
	var bv batchVerdict
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&bv); err != nil {
		return resolvedVerdict{}, "not a verdict object (" + err.Error() + ") — {\"target\", \"gate\", \"verdict\", \"reason\"}"
	}
	if strings.TrimSpace(bv.Target) == "" || strings.TrimSpace(bv.Gate) == "" {
		return resolvedVerdict{}, "target and gate are mandatory"
	}
	v := strings.ToLower(strings.TrimSpace(bv.Verdict))
	if err := ValidateVerdict(v, bv.Reason); err != nil {
		return resolvedVerdict{}, err.Error()
	}
	if v == "dispensado" {
		v = "waived"
	}
	target := relTo(absRoot, bv.Target)
	if !nodeExists(g, target) {
		if alt := unitExistingPiece(g, target); alt != "" {
			target = alt
		}
	}
	if !nodeExists(g, target) {
		return resolvedVerdict{}, fmt.Sprintf("target %q is not in the map", bv.Target)
	}
	gc, found := findJudgmentGate(cfg, bv.Gate)
	if !found && bv.Gate == "review" {
		gc, found = config.Gate{Name: "review", Blocking: config.Bool(false)}, true
	}
	if !found {
		return resolvedVerdict{}, fmt.Sprintf("gate %q does not exist or is not a judgment gate (measures: judgment)", bv.Gate)
	}
	return resolvedVerdict{line: line, target: target, gc: gc, verdict: v, reason: bv.Reason}, ""
}

// stampOf is the map's word for a verdict: `ok` verified, `issue` failed, `waived` nothing to
// verify.
func stampOf(v string) string {
	switch v {
	case "fail":
		return "issue"
	case "waived":
		return "waived"
	}
	return "ok"
}
