// @anchors
//   code: MJCMS
//   ref: MSJSM

package quality

import (
	"encoding/json"
	"io"
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/gate"
	"github.com/co2-lab/anchors/internal/health"
)

// The measurement contracts: what `anchors check` and `anchors doctor` found, as one
// versioned document each, in the envelope the board's protocol uses (BRDPS) — a protocol name
// with its version and the time it was made —, each with its own schema.
const (
	CheckProtocol  = "anchors.check/v1"
	DoctorProtocol = "anchors.doctor/v1"
)

// CheckReport is a check's result: the scope, whether the blocking gates passed, each gate's
// counts and every finding that is not a pass.
type CheckReport struct {
	Protocol    string         `json:"protocol"`
	GeneratedAt string         `json:"generatedAt"`
	Scope       string         `json:"scope"`
	Passed      bool           `json:"passed"`
	Gates       []GateCounts   `json:"gates"`
	Findings    []CheckFinding `json:"findings"`
}

// LastCheck is a check's result as it is kept on disk for whoever reads it later without
// running the gates: the report, and when it ran, on which commit and branch.
type LastCheck struct {
	CheckReport
	CheckedAt string `json:"checked_at"`
	Commit    string `json:"commit,omitempty"`
	Branch    string `json:"branch,omitempty"`
	// Source is where the result comes from: empty for a check run here, `ci` for the commit
	// statuses a CI run published (`check --last --ci`).
	Source string `json:"source,omitempty"`
	// FindingsOmitted counts, by gate, the findings a CI note left out past its cap
	// (`publish.note_findings`).
	FindingsOmitted map[string]int `json:"findingsOmitted,omitempty"`
	// AnchorsVersion is the binary that ran the check: read back from a CI note, it says which
	// version the CI runs (`anchors brief`).
	AnchorsVersion string `json:"anchorsVersion,omitempty"`
	// ReadAt is when the CI's result was read from the forge, for one given from the copy
	// this machine kept (`check --last --ci --offline`, or a forge that did not answer): its
	// age is the reader's to judge.
	ReadAt string `json:"readAt,omitempty"`
}

// GateCounts are a gate's verdicts by level.
type GateCounts struct {
	Name          string `json:"name"`
	Blocking      bool   `json:"blocking"`
	Pass          int    `json:"pass"`
	Fail          int    `json:"fail"`
	Diverge       int    `json:"diverge"`
	Pending       int    `json:"pending"`
	Indeterminate int    `json:"indeterminate"`
	Judge         int    `json:"judge"`
	Frozen        int    `json:"frozen"`
	Awaiting      int    `json:"awaiting"`
}

// CheckFinding is one verdict that is not a pass nor indeterminate.
type CheckFinding struct {
	Gate     string `json:"gate"`
	Rule     string `json:"rule,omitempty"`
	Target   string `json:"target"`
	Verdict  string `json:"verdict"`
	Blocks   bool   `json:"blocks"`
	WaivedBy string `json:"waivedBy,omitempty"`
	Detail   string `json:"detail"`
}

// checkReport is the profile of a check as its report.
func checkReport(p gate.Profile, scope string, now time.Time) CheckReport {
	r := CheckReport{Protocol: CheckProtocol, GeneratedAt: now.UTC().Format(time.RFC3339), Scope: scope,
		Passed: p.Passed, Gates: []GateCounts{}, Findings: []CheckFinding{}}
	for name, s := range p.ByGate {
		r.Gates = append(r.Gates, GateCounts{Name: name, Blocking: s.Blocking, Pass: s.Pass, Fail: s.Fail,
			Diverge: s.Diverge, Pending: s.Pending, Indeterminate: s.Skip, Judge: s.Judge, Frozen: s.Frozen, Awaiting: s.Awaiting})
	}
	sort.Slice(r.Gates, func(i, j int) bool { return r.Gates[i].Name < r.Gates[j].Name })
	for _, res := range p.Results {
		if res.Verdict == gate.Pass || res.Verdict == gate.Skip {
			continue
		}
		r.Findings = append(r.Findings, CheckFinding{Gate: res.Gate, Rule: res.Regra, Target: res.Target,
			Verdict: verdictName(res.Verdict), Blocks: res.Blocks(), WaivedBy: res.WaivedBy, Detail: res.Detail})
	}
	sort.SliceStable(r.Findings, func(i, j int) bool {
		if r.Findings[i].Gate != r.Findings[j].Gate {
			return r.Findings[i].Gate < r.Findings[j].Gate
		}
		return r.Findings[i].Target < r.Findings[j].Target
	})
	return r
}

// verdictName is a verdict's name in the contract.
func verdictName(v gate.Verdict) string {
	switch v {
	case gate.Fail:
		return "fail"
	case gate.Diverge:
		return "diverge"
	case gate.Pending:
		return "pending"
	case gate.Judge:
		return "judge"
	case gate.Frozen:
		return "frozen"
	case gate.Awaiting:
		return "awaiting"
	}
	return "other"
}

// DoctorReport is the doctor's diagnosis: the map's size and every finding.
type DoctorReport struct {
	Protocol    string          `json:"protocol"`
	GeneratedAt string          `json:"generatedAt"`
	Nodes       int             `json:"nodes"`
	Edges       int             `json:"edges"`
	Layers      int             `json:"layers"`
	Findings    []DoctorFinding `json:"findings"`
}

// DoctorFinding is one finding of the diagnosis.
type DoctorFinding struct {
	Check    string `json:"check"`
	Severity string `json:"severity"`
	Subject  string `json:"subject"`
	Detail   string `json:"detail"`
}

// doctorReport is the diagnosis as its report.
func doctorReport(r health.Report, now time.Time) DoctorReport {
	d := DoctorReport{Protocol: DoctorProtocol, GeneratedAt: now.UTC().Format(time.RFC3339),
		Nodes: r.Nodes, Edges: r.Edges, Layers: r.Layers, Findings: []DoctorFinding{}}
	for _, f := range r.Findings {
		d.Findings = append(d.Findings, DoctorFinding{Check: f.Check, Severity: string(f.Severity), Subject: f.Subject, Detail: f.Detail})
	}
	return d
}

// writeJSON writes a report as indented JSON.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
