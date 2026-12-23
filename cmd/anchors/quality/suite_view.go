// @anchors
//   code: STVWS
//   ref: STPRS

package quality

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/checklog"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/shell"
	"github.com/co2-lab/anchors/internal/testsig"
)

// suiteRun is how one run of a suite went, as the short listing and `--json` say it.
type suiteRun struct {
	Workspace string        `json:"workspace,omitempty"`
	Layer     string        `json:"layer"`
	Scope     string        `json:"scope,omitempty"`
	Command   string        `json:"command"`
	OK        bool          `json:"ok"`
	Passed    int           `json:"passed"`
	Failed    int           `json:"failed"`
	Skipped   int           `json:"skipped"`
	Seconds   float64       `json:"seconds"`
	Failures  []caseFailure `json:"failures,omitempty"`
	// Tail is the end of what the run printed, when it failed and its report named no
	// failing test.
	Tail string `json:"tail,omitempty"`
	// Log is the file the run's whole output was written to, in the short mode.
	Log string `json:"log,omitempty"`
}

type caseFailure struct {
	Name    string `json:"name"`
	File    string `json:"file,omitempty"`
	Message string `json:"message,omitempty"`
}

// suiteView is how this run of `test`/`mutation` prints: short — each suite's runner output
// to a log, the screen getting one line per suite and the failures — unless --full streams
// it live. The runs are kept for `--json`.
type suiteView struct {
	short bool
	runs  []suiteRun
}

var view suiteView

// shortFailureLines bounds what of a failure's message the screen shows.
const shortFailureLines = 8

// tailLines bounds the end of the output shown for a failed run whose report named no test.
const tailLines = 30

// execSuite runs the suite's command line: live with --full, else to its log, keeping the end.
func execSuite(cs suiteCommand, s config.Suite, linha, absRoot string) (string, string, error) {
	if !view.short {
		said, err := execAtRootTail(linha, absRoot)
		return said, "", err
	}
	logPath := filepath.Join(absRoot, checklog.Dir, suiteLogName(cs, s))
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	f, ferr := os.Create(logPath)
	cmd, err := shell.Command(linha)
	if err != nil {
		if f != nil {
			f.Close()
		}
		return "", "", err
	}
	tail := &tailBuffer{max: tailMax}
	var out io.Writer = tail
	if ferr == nil {
		out = io.MultiWriter(f, tail)
		defer f.Close()
	} else {
		logPath = ""
	}
	cmd.Dir = absRoot
	cmd.Stdout, cmd.Stderr, cmd.Stdin = out, out, os.Stdin
	err = cmd.Run()
	return tail.String(), logPath, err
}

// suiteLogName is the log a suite's run is written to: `test-<workspace>-<layer>[-scope].log`.
func suiteLogName(cs suiteCommand, s config.Suite) string {
	parts := []string{cs.nome}
	for _, p := range []string{s.Workspace, s.Layer, s.Scope} {
		if p != "" {
			parts = append(parts, strings.Map(func(r rune) rune {
				if r == '/' || r == '\\' || r == ' ' {
					return '-'
				}
				return r
			}, p))
		}
	}
	return strings.Join(parts, "-") + ".log"
}

// reportRun records how a run went — counts and failures from the JUnit report it wrote, the
// end of its output when it failed and named no test — and, in the short mode, says it.
func reportRun(s config.Suite, linha, absRoot, junit, said, logPath string, start time.Time, errRun error) {
	r := suiteRun{Workspace: s.Workspace, Layer: s.Layer, Scope: s.Scope, Command: linha, OK: errRun == nil,
		Seconds: float64(time.Since(start).Milliseconds()) / 1000}
	if logPath != "" {
		r.Log = relSlash(absRoot, logPath)
	}
	if junit != "" {
		if st, err := os.Stat(junit); err == nil && !st.ModTime().Before(start.Add(-mtimeSlack)) {
			if rep, err := testsig.ParseJUnit(junit); err == nil {
				for _, c := range rep.Cases {
					switch {
					case c.Failed:
						r.Failed++
						r.Failures = append(r.Failures, caseFailure{Name: c.Name, File: c.File, Message: strings.TrimSpace(c.Failure)})
					case c.Skipped:
						r.Skipped++
					default:
						r.Passed++
					}
				}
			}
		}
	}
	if errRun != nil && len(r.Failures) == 0 {
		r.Tail = lastLines(said, tailLines)
	}
	view.runs = append(view.runs, r)
	if view.short {
		printRun(os.Stdout, r)
	}
}

func printRun(w io.Writer, r suiteRun) {
	label := r.Layer
	if r.Workspace != "" {
		label = r.Workspace + "/" + label
	}
	if r.Scope != "" {
		label += " " + r.Scope
	}
	mark := "✓"
	if !r.OK {
		mark = "✗"
	}
	counts := fmt.Sprintf("%d passed", r.Passed)
	if r.Failed > 0 {
		counts = fmt.Sprintf("%d failed, %d passed", r.Failed, r.Passed)
	}
	if r.Skipped > 0 {
		counts += fmt.Sprintf(", %d skipped", r.Skipped)
	}
	if r.Passed+r.Failed+r.Skipped == 0 {
		counts = "no report read"
		if r.OK {
			counts = "passed, no report read"
		}
	}
	line := fmt.Sprintf("%s [%s] %s · %.1fs", mark, label, counts, r.Seconds)
	if r.Log != "" {
		line += " · output: " + r.Log
	}
	fmt.Fprintln(w, line)
	for _, f := range r.Failures {
		where := ""
		if f.File != "" {
			where = " (" + f.File + ")"
		}
		fmt.Fprintf(w, "  ✗ %s%s\n", f.Name, where)
		if f.Message != "" {
			fmt.Fprint(w, indent(lastLines(headLines(f.Message, shortFailureLines), shortFailureLines), "      "))
		}
	}
	if r.Tail != "" {
		fmt.Fprintf(w, "  the end of the output:\n%s", indent(r.Tail, "    "))
	}
}

func headLines(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = append(ls[:n], "…")
	}
	return strings.Join(ls, "\n") + "\n"
}

func lastLines(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n") + "\n"
}

func relSlash(root, p string) string {
	if rel, err := filepath.Rel(root, p); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p)
}
