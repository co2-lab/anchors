// @anchors
//   code: JNINJ
//   ref: JUIJN

// Package testsig ingere SINAIS de qualidade de teste que o projeto já gera — o
// Anchors NÃO roda o teste, consome o artefato do runner (JUnit para execução, lcov
// para cobertura). Mantém o agnosticismo (D3): qualquer stack que emita esses
// formatos padrão é suportada sem o CLI saber rodar jest/pytest/go.
package testsig

import (
	"encoding/xml"
	"github.com/co2-lab/anchors/internal/config"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// CaseResult é um caso de teste individual, do JUnit.
type CaseResult struct {
	Name    string // nome do caso (ex.: "SPCRX-V01: eixo vertical...")
	Class   string // classe/suite (ex.: "Spacer (atom)")
	File    string // arquivo, se o reporter emitiu (atributo file)
	Failed  bool
	Skipped bool
	// Seconds is the case's run time, from its `time` attribute; 0 when absent or unreadable.
	Seconds float64
	// Failure is what the failure says: its message and its body, the stack included.
	Failure string
	// RanAt is the `timestamp` of the testsuite the case ran in — its own, else the nearest
	// enclosing one's —, or empty when none carries one. A report merged from runs of
	// different times dates each case by its suite.
	RanAt string
}

// SuiteResult agrupa casos por arquivo/suite.
type ExecReport struct {
	Cases []CaseResult
	// RanAt is the earliest `timestamp` a testsuite of the report carries — when the run
	// began —, or empty when none does (Maestro writes none).
	RanAt string
}

// --- estruturas do JUnit XML (o subconjunto universal) ---

type junitTestsuites struct {
	XMLName xml.Name         `xml:"testsuites"`
	Suites  []junitTestsuite `xml:"testsuite"`
	// alguns reporters emitem <testsuite> na raiz, sem <testsuites>
}

type junitTestsuite struct {
	XMLName   xml.Name         `xml:"testsuite"`
	Name      string           `xml:"name,attr"`
	File      string           `xml:"file,attr"`
	Timestamp string           `xml:"timestamp,attr"`
	Cases     []junitTestcase  `xml:"testcase"`
	Suites    []junitTestsuite `xml:"testsuite"` // aninhamento
}

type junitTestcase struct {
	Name      string       `xml:"name,attr"`
	Classname string       `xml:"classname,attr"`
	File      string       `xml:"file,attr"`
	Time      string       `xml:"time,attr"`
	Failure   *junitDetail `xml:"failure"`
	Error     *junitDetail `xml:"error"`
	Skipped   *junitDetail `xml:"skipped"`
}

type junitDetail struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// ParseJUnit lê um arquivo JUnit XML e devolve os casos, aceitando tanto a raiz
// <testsuites> quanto <testsuite> solto, e suites aninhadas.
func ParseJUnit(path string) (*ExecReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseJUnitBytes(data)
}

// ParseJUnitBytes is ParseJUnit over a report's content.
func ParseJUnitBytes(data []byte) (*ExecReport, error) {
	rep := &ExecReport{}

	// tenta <testsuites> na raiz
	var roots junitTestsuites
	if err := xml.Unmarshal(data, &roots); err == nil && len(roots.Suites) > 0 {
		for _, s := range roots.Suites {
			collectSuite(s, rep, "")
		}
		return rep, nil
	}
	// tenta <testsuite> solto na raiz
	var single junitTestsuite
	if err := xml.Unmarshal(data, &single); err == nil {
		collectSuite(single, rep, "")
		return rep, nil
	}
	return rep, nil
}

func collectSuite(s junitTestsuite, rep *ExecReport, ranAt string) {
	if t := strings.TrimSpace(s.Timestamp); t != "" {
		ranAt = t
		if rep.RanAt == "" || t < rep.RanAt {
			rep.RanAt = t
		}
	}
	for _, c := range s.Cases {
		file := c.File
		if file == "" {
			file = s.File
		}
		failure := ""
		for _, d := range []*junitDetail{c.Failure, c.Error} {
			if d != nil {
				failure += d.Message + "\n" + d.Text + "\n"
			}
		}
		rep.Cases = append(rep.Cases, CaseResult{
			Name:    c.Name,
			Class:   c.Classname,
			File:    file,
			Failed:  c.Failure != nil || c.Error != nil,
			Skipped: c.Skipped != nil,
			Seconds: caseSeconds(c.Time),
			Failure: failure,
			RanAt:   ranAt,
		})
	}
	for _, nested := range s.Suites {
		collectSuite(nested, rep, ranAt)
	}
}

// scenarioCodeRE — extrai códigos de cenário do NOME de um caso (ex.: "SPCRX-V01: ...").
// Mesma gramática do resto do projeto (TRACEABILITY §3).
// caseCodeRE is built from the CURRENT vocabulary (`SetRuleLetters`, `SetCodeLenPattern`)
// and cached until it changes. A package-level `var` froze the defaults at load, so the
// setters changed nothing: a project's own letter (`-Z01`) was never read from a case
// name, and its rule showed no green test.
var (
	caseCodeMu  sync.Mutex
	caseCodeKey string
	caseCodeVal *regexp.Regexp
)

func caseCodeRE() *regexp.Regexp {
	caseCodeMu.Lock()
	defer caseCodeMu.Unlock()
	if key := ruleLetters + "\x00" + codeLenPattern; key != caseCodeKey || caseCodeVal == nil {
		caseCodeKey, caseCodeVal, caseScenarioVal = key, mustCodeRE(), mustScenarioRE()
	}
	return caseCodeVal
}

var caseScenarioVal *regexp.Regexp

func caseScenarioRE() *regexp.Regexp {
	caseCodeRE()
	caseCodeMu.Lock()
	defer caseCodeMu.Unlock()
	return caseScenarioVal
}

// ScenarioCodesInCase are the scenario codes a case's name mentions, each with its variant
// suffix when it carries one (`RDCH-B02#02`).
func ScenarioCodesInCase(name string) []string {
	return caseScenarioRE().FindAllString(name, -1)
}

// capturedStateRE is a visual-regression code that names the state it captures:
// `BUTTN-VR-S01` captures `BUTTN-S01`.
var capturedStateRE = regexp.MustCompile(`^([A-Z0-9]+)-VR-([A-Z]` + config.RuleNumber + `)$`)

// withCapturedState is the code, and — for a visual-regression code of a state — the state
// it captures. A green capture of a state proves the state: it shows it under its condition,
// looking as the spec says.
func withCapturedState(code string) []string {
	if m := capturedStateRE.FindStringSubmatch(code); m != nil {
		return []string{code, m[1] + "-" + m[2]}
	}
	return []string{code}
}

// CodesInCase devolve os códigos de cenário mencionados no nome de um caso.
func CodesInCase(name string) []string {
	return caseCodeRE().FindAllString(name, -1)
}

// PassedCodes devolve os códigos de cenário que aparecem em casos que PASSARAM
// (não falharam nem foram pulados) — a base da cobertura semântica por cenário.
func (r *ExecReport) PassedCodes() map[string]bool {
	out := map[string]bool{}
	for _, c := range r.Cases {
		if c.Failed || c.Skipped {
			continue
		}
		for _, code := range ScenarioCodesInCase(c.Name) {
			for _, k := range withCapturedState(strings.ToUpper(code)) {
				out[k] = true
			}
		}
	}
	return out
}

// PassedCodesRanAt is, for each code PassedCodes holds, the earliest RanAt of the cases that
// passed it; a code no dated case passed is left out.
func (r *ExecReport) PassedCodesRanAt() map[string]string {
	out := map[string]string{}
	for _, c := range r.Cases {
		if c.Failed || c.Skipped || c.RanAt == "" {
			continue
		}
		for _, code := range ScenarioCodesInCase(c.Name) {
			for _, k := range withCapturedState(strings.ToUpper(code)) {
				if t, ok := out[k]; !ok || c.RanAt < t {
					out[k] = c.RanAt
				}
			}
		}
	}
	return out
}

// SeenCodes are the scenario codes named by ANY case of the report — passed, failed or
// skipped. A partial run uses it to know which scenarios it actually measured: a code it
// did not see keeps the proof it had (see mapx.IngestExecutionSuite).
func (r *ExecReport) SeenCodes() map[string]bool {
	out := map[string]bool{}
	for _, c := range r.Cases {
		for _, code := range ScenarioCodesInCase(c.Name) {
			for _, k := range withCapturedState(strings.ToUpper(code)) {
				out[k] = true
			}
		}
	}
	return out
}

// caseSeconds reads a case's `time` attribute: seconds, possibly fractional. A missing,
// malformed or negative value is 0 — a case the report did not time, not an error in the
// report.
func caseSeconds(v string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || f < 0 {
		return 0
	}
	return f
}
