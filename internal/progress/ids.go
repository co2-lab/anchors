// @anchors
//   code: DSIXX
//   ref: DMLDD

package progress

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/co2-lab/anchors/internal/code"
	"github.com/co2-lab/anchors/internal/config"
	"github.com/co2-lab/anchors/internal/mapx"
	"github.com/co2-lab/anchors/internal/scan"
)

// --- the ids: the codes the project already uses, the kind in their shape ---
//
// A demand is named by its plan's code, a stage by the plan's phase code, a task by the
// demand's code and the task letter: one identity per piece of work, the one the plan and
// the commits already cite. Before (format v1) the file gave each its own — `D13`,
// `D13.S1`, `D13.T310` — beside the plan's `CHKOP` and `CHKOP-W01`: two names for one thing.
//
//	group    G-01
//	demand   CHKOP        the plan's code; a demand of no plan gets one, as a file does
//	stage    CHKOP-W01    the plan's phase
//	task     CHKOP-K12

// Kinds of item, as Kind says them.
const (
	KindGroup  = "group"
	KindDemand = "demand"
	KindStage  = "stage"
	KindTask   = "task"
)

const idCode = `[A-Z0-9]{3,8}`

var (
	demandIDRE = regexp.MustCompile(`^` + idCode + `$`)
	stageIDRE  = regexp.MustCompile(`^(` + idCode + `)-` + config.PhaseLetter + `(\d{2,})$`)
	taskIDRE   = regexp.MustCompile(`^(` + idCode + `)-` + config.TaskLetter + `(\d{2,})$`)
)

// Kind is the kind of item an id names, read from its shape; empty for none.
func Kind(id string) string {
	switch {
	case IsGroupID(id):
		return KindGroup
	case stageIDRE.MatchString(id):
		return KindStage
	case taskIDRE.MatchString(id):
		return KindTask
	case demandIDRE.MatchString(id):
		return KindDemand
	}
	return ""
}

func stageID(demand string, n int) string {
	return fmt.Sprintf("%s-%s%02d", demand, config.PhaseLetter, n)
}

func taskID(demand string, n int) string {
	return fmt.Sprintf("%s-%s%02d", demand, config.TaskLetter, n)
}

// Phase is the plan phase a stage stands for: the phase code its title starts with — a stage
// of another code's phase —, else its own id, the phase code of its demand.
func (s *Stage) Phase() string {
	if m := leadingPhaseRE.FindStringSubmatch(s.Title); m != nil {
		return m[1]
	}
	return s.ID
}

// demandPart is the demand a stage's or a task's id names.
func demandPart(id string) string {
	d, _, _ := strings.Cut(id, "-")
	return d
}

// newDemandCode is the code of a new demand: the one given (its plan's) when the file does not
// use it yet, else one generated from the title, free in the file and among the codes the
// project's files hold.
func (f *File) newDemandCode(want, title string) string {
	used := map[string]bool{}
	for k := range f.taken {
		used[k] = true
	}
	for _, d := range f.Demands {
		used[d.ID] = true
	}
	if want != "" && demandIDRE.MatchString(want) && f.Demand(want) == nil {
		return want
	}
	// The generator takes the title's letters and digits only: a title opening with a
	// parenthesis gave `(DDAP`, which the file could not read back (measured on a project's file).
	name := strings.Join(strings.FieldsFunc(title, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
	if c := code.GenerateUnique(name, used); demandIDRE.MatchString(c) {
		return c
	}
	return code.GenerateUnique("demand", used)
}

// planCode is the code a plan names itself by: its header's, else the one its phases carry.
// The header is read with the comments the project's configuration gives the plan's path.
func planCode(content, plan, root string) string {
	var cfg *config.Config
	if root != "" {
		cfg, _ = config.Load(filepath.Join(root, config.DefaultFile))
	}
	if c := scan.HeaderCodeOf(content, cfg.CommentsFor(plan)); c != "" {
		return c
	}
	if m := phaseRE().FindStringSubmatch(content); m != nil {
		return demandPart(m[1])
	}
	return ""
}

// projectCodes are the codes the project's files hold, read from its map: a generated demand
// code must not take one. No map is no code.
func projectCodes(root string) map[string]bool {
	out := map[string]bool{}
	g, err := mapx.LoadGraphOnly(filepath.Join(root, mapx.DefaultPath))
	if err != nil {
		return out
	}
	for _, n := range g.Nodes {
		if n.Code != "" {
			out[n.Code] = true
		}
		if n.FileCode != "" {
			out[n.FileCode] = true
		}
	}
	return out
}

// --- format v1, read and converted ---

const headerLineV1 = "<!-- anchors:progress v1 — written by `anchors progress`; never edit by hand -->"

var (
	v1DemandRE = regexp.MustCompile(`^## D(\d+) — (.+?)(?: \(plan: ([^)]+)\))? — (?:\d+%|—) \([0-9.]+/[0-9.]+\)$`)
	v1StageRE  = regexp.MustCompile(`^### D(\d+)\.S(\d+) — (.+) — (?:\d+%|—) \([0-9.]+/[0-9.]+\)$`)
	v1TaskRE   = regexp.MustCompile(`^- \[([ ~x-])\] (D\d+)\.T(\d+) — (.+)$`)
	v1IDRE     = regexp.MustCompile(`^D(\d+)(?:\.([ST])(\d+))?$`)
)

// IsLegacyFile says whether a text is a progress file of format v1.
func IsLegacyFile(text string) bool {
	return strings.HasPrefix(strings.ReplaceAll(text, "\r\n", "\n"), headerLineV1+"\n")
}

// Legacy says whether the file was read in format v1 and not converted yet.
func (f *File) Legacy() bool { return f.legacy }

// WriteCodes makes a file converted from format v1 be written with the codes: a merge one of
// whose sides is already of the codes writes the codes, never v1 back.
func (f *File) WriteCodes() { f.keepV1 = false }

// Upgrade converts a file read in format v1 to the codes: each demand takes its plan's code
// (read under root; one generated from its title when the plan names none), each stage the
// plan's phase code its title starts with (the next free number otherwise), each task its
// number under the demand's code. It gives old → new for each demand and stage; a task follows
// its demand (`D13.T310` → `CHKOP-K310`). The same file and plans give the same codes.
func (f *File) Upgrade(root string) map[string]string {
	if !f.legacy {
		return nil
	}
	if f.taken == nil && root != "" {
		f.taken = projectCodes(root)
	}
	renamed := map[string]string{}
	f.v1Titles = map[*Stage][2]string{}
	old := f.Demands
	f.Demands = nil
	for _, d := range old {
		want, planText := "", ""
		if d.Plan != "" && root != "" {
			if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Plan))); err == nil {
				want = planCode(string(b), d.Plan, root)
				planText = string(b)
			}
		}
		if want == "" {
			for _, s := range d.Stages {
				if m := leadingPhaseRE.FindStringSubmatch(s.Title); m != nil {
					want = demandPart(m[1])
					break
				}
			}
		}
		was := d.ID
		d.ID = f.newDemandCode(want, d.Title)
		f.Demands = append(f.Demands, d)
		renamed[was] = d.ID
		// The stages whose title starts with this demand's phase code take its number.
		taken := map[int]bool{}
		var rest []*Stage
		for _, s := range d.Stages {
			wasS := s.ID
			m := leadingPhaseRE.FindStringSubmatch(s.Title)
			// A title naming the phase by its number alone (`W01 — Base`) is the demand's own.
			if b := barePhaseRE.FindStringSubmatch(s.Title); m == nil && b != nil {
				m = []string{"", d.ID + "-" + config.PhaseLetter + b[1], b[1], b[2]}
			}
			if m != nil && demandPart(m[1]) == d.ID {
				n, _ := strconv.Atoi(m[2])
				if !taken[n] {
					taken[n] = true
					s.num, s.ID, s.phase = n, m[1], true
					if t := strings.TrimSpace(m[3]); t != "" {
						f.v1Titles[s] = [2]string{s.Title, t}
						s.Title = t
					}
					renamed[wasS] = s.ID
					continue
				}
			}
			rest = append(rest, s)
		}
		rest = f.matchPhaseTitles(d, rest, planText, taken, renamed)
		// The others take the numbers after the coded ones, as a stage added later does: the
		// same file read again gives each the same code.
		next := 0
		for n := range taken {
			next = max(next, n)
		}
		for _, s := range rest {
			next++
			n := next
			taken[n] = true
			wasS := s.ID
			s.num, s.ID = n, stageID(d.ID, n)
			renamed[wasS] = s.ID
		}
		for _, t := range d.AllTasks() {
			t.ID = taskID(d.ID, t.num)
		}
	}
	for _, g := range f.Groups {
		for i, m := range g.Members {
			g.Members[i] = resolveWith(renamed, m)
		}
	}
	f.legacy = false
	f.keepV1 = true
	f.renamed = renamed
	return renamed
}

// renderV1 writes a converted file back in format v1, under the ids it was read with: only
// `anchors migrate` writes it with the codes (Convert), so a project whose other tools still
// read v1 converts when it chooses. A demand or a stage added since takes the next old number;
// a stage keeps the title it was read with while nobody renamed it.
func renderV1(f *File) string {
	inv := map[string]string{}
	maxD := 0
	maxS := map[string]int{}
	for old, now := range f.renamed {
		inv[now] = old
		m := v1IDRE.FindStringSubmatch(old)
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		maxD = max(maxD, n)
		if m[2] == "S" {
			sn, _ := strconv.Atoi(m[3])
			d := "D" + pad2(m[1])
			maxS[d] = max(maxS[d], sn)
		}
	}
	unit := f.Unit
	if unit == "" {
		unit = DefaultUnit
	}
	var b strings.Builder
	b.WriteString(headerLineV1 + "\n")
	b.WriteString(totalLine(f, unit))
	line := func(t *Task, d string) string {
		l := taskLine(t)
		return strings.Replace(l, t.ID, fmt.Sprintf("%s.T%d", d, t.num), 1)
	}
	for _, d := range f.Demands {
		od, ok := inv[d.ID]
		if !ok {
			maxD++
			od = fmt.Sprintf("D%02d", maxD)
		}
		b.WriteString("\n")
		dd, dt := Totals(d.AllTasks())
		plan := ""
		if d.Plan != "" {
			plan = " (plan: " + d.Plan + ")"
		}
		b.WriteString("## " + od + " — " + d.Title + plan + " — " + ratio(dd, dt) + ")\n")
		for _, t := range d.Tasks {
			b.WriteString(line(t, od) + "\n")
		}
		for _, s := range d.Stages {
			os, ok := inv[s.ID]
			if !ok {
				maxS[od]++
				os = fmt.Sprintf("%s.S%d", od, maxS[od])
			}
			title := s.Title
			if v, ok := f.v1Titles[s]; ok && v[1] == s.Title {
				title = v[0]
			} else if s.phase && !(ok && v[0] == s.Title) {
				// A stage of a phase keeps its code at the head of its title: the next read
				// places it by that code (a title without it was placed nowhere, and the
				// phase added again, empty, on every write).
				title = s.ID + " — " + s.Title
			}
			sd, stt := Totals(s.Tasks)
			b.WriteString("### " + os + " — " + title + " — " + ratio(sd, stt) + ")\n")
			for _, t := range s.Tasks {
				b.WriteString(line(t, od) + "\n")
			}
		}
	}
	b.WriteString("\n")
	content := b.String()
	return content + "<!-- anchors:progress sum=" + sumOf(content) + " -->\n"
}

// matchPhaseTitles gives the stages read without a phase code the phase their title is the
// plan's heading of, and drops an empty stage whose title another stage of the demand already
// holds: what a v1 file written by 0.2.126 to 0.2.144 left — a stage retitled from its phase
// lost the code its title started with, the next read could not place it, and each write
// added the phase again as an empty stage (reported from a project: 318 of them). A stage
// with tasks is placed before an empty one, so the work keeps the phase. It returns the
// stages still to number.
func (f *File) matchPhaseTitles(d *Demand, rest []*Stage, planText string, taken map[int]bool, renamed map[string]string) []*Stage {
	if len(rest) == 0 {
		return rest
	}
	phases := map[string]int{}
	if planText != "" {
		for _, m := range phaseRE().FindAllStringSubmatch(planText, -1) {
			if n, ok := phaseNumber(m[1], d.ID); ok {
				if t := cleanText(m[2]); t != "" {
					if _, seen := phases[t]; !seen {
						phases[t] = n
					}
				}
			}
		}
	}
	held := map[string]bool{}
	for _, s := range d.Stages {
		if taken[s.num] && s.ID != "" && strings.HasPrefix(s.ID, d.ID+"-") {
			held[s.Title] = true
		}
	}
	numbered := map[int]string{}
	for t, n := range phases {
		numbered[n] = t
	}
	ordered := append([]*Stage(nil), rest...)
	sort.SliceStable(ordered, func(i, j int) bool { return len(ordered[i].Tasks) > 0 && len(ordered[j].Tasks) == 0 })
	place := func(s *Stage, n int) {
		f.v1Titles[s] = [2]string{s.Title, s.Title}
		taken[n] = true
		wasS := s.ID
		s.num, s.ID, s.phase = n, stageID(d.ID, n), true
		renamed[wasS] = s.ID
		held[s.Title] = true
		held[numbered[n]] = true
	}
	placed := map[*Stage]bool{}
	// First the stage whose title is its phase's heading and whose old number is the phase's:
	// a plan's stages were born one per phase, in order. Then a stage with work by its title
	// alone; then a stage with work whose title is a phase another stage took — a title the
	// defect moved — takes the phase of its old number, when that phase is free; and last an
	// empty stage by its title.
	for _, s := range ordered {
		if n, ok := phases[s.Title]; ok && n == s.num && !taken[n] {
			place(s, n)
			placed[s] = true
		}
	}
	byTitle := func(work bool) {
		for _, s := range ordered {
			if placed[s] || (len(s.Tasks) > 0) != work {
				continue
			}
			if n, ok := phases[s.Title]; ok && !taken[n] {
				place(s, n)
				placed[s] = true
			}
		}
	}
	byTitle(true)
	for _, s := range ordered {
		if placed[s] || len(s.Tasks) == 0 {
			continue
		}
		if _, ok := phases[s.Title]; ok && numbered[s.num] != "" && !taken[s.num] {
			place(s, s.num)
			placed[s] = true
		}
	}
	byTitle(false)
	var out []*Stage
	dropped := map[*Stage]bool{}
	for _, s := range ordered {
		if placed[s] {
			continue
		}
		if len(s.Tasks) == 0 && held[s.Title] {
			dropped[s] = true
			continue
		}
		held[s.Title] = true
		out = append(out, s)
	}
	if len(dropped) > 0 {
		kept := d.Stages[:0]
		for _, s := range d.Stages {
			if !dropped[s] {
				kept = append(kept, s)
			}
		}
		d.Stages = kept
	}
	// The stages to number keep the file's order.
	var inOrder []*Stage
	for _, s := range rest {
		for _, o := range out {
			if o == s {
				inOrder = append(inOrder, s)
			}
		}
	}
	return inOrder
}

// barePhaseRE is a stage title that starts with a phase's number alone: `W01 — Base`.
var barePhaseRE = regexp.MustCompile(`^` + config.PhaseLetter + `(\d{2,})\b(?:\s*—\s*(.*))?$`)

// leadingPhaseRE is a stage title that starts with a phase code: `CHKOP-W01 — Foundation`.
var leadingPhaseRE = regexp.MustCompile(`^(` + idCode + `-` + config.PhaseLetter + `(\d{2,}))\b(?:\s*—\s*(.*))?$`)

// resolveWith is an id of format v1 as the renames give it now; any other id as it is.
func resolveWith(renamed map[string]string, id string) string {
	m := v1IDRE.FindStringSubmatch(id)
	if m == nil {
		return id
	}
	if to, ok := renamed[id]; ok {
		return to
	}
	d, ok := renamed["D"+pad2(m[1])]
	if !ok || m[2] != "T" {
		return id
	}
	n, _ := strconv.Atoi(m[3])
	return taskID(d, n)
}

func pad2(s string) string {
	n, _ := strconv.Atoi(s)
	return fmt.Sprintf("%02d", n)
}

// Resolve is the id an old one (`D13`, `D13.S1`, `D13.T310`) names now: from the conversion the
// file just went through, else from the renames recorded in anchors.renames.yaml. Any other id
// comes back as it is, with false.
func (f *File) Resolve(root, id string) (string, bool) {
	if !v1IDRE.MatchString(id) {
		return id, false
	}
	renamed := f.renamed
	if len(renamed) == 0 {
		renamed = RecordedRenames(root)
	}
	to := resolveWith(renamed, id)
	return to, to != id
}

// RenamesFile is where the conversion records old → new, beside the codes `anchors migrate`
// renamed: the old ids stay in old commits, messages and issues.
const RenamesFile = "anchors.renames.yaml"

var recordedRE = regexp.MustCompile(`^\s+"(D\d+(?:\.S\d+)?)":\s*(\S+)\s*$`)

// RecordedRenames are the progress ids the conversion recorded, old → new.
func RecordedRenames(root string) map[string]string {
	b, err := os.ReadFile(filepath.Join(root, RenamesFile))
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if m := recordedRE.FindStringSubmatch(line); m != nil {
			out[m[1]] = m[2]
		}
	}
	return out
}

// recordRenames appends the conversion's old → new to anchors.renames.yaml. The old ids are
// quoted: they are not codes, and the code renames the file also holds never read them as one.
func recordRenames(root string, renamed map[string]string) error {
	if len(renamed) == 0 {
		return nil
	}
	ids := make([]string, 0, len(renamed))
	for k := range renamed {
		ids = append(ids, k)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := v1IDRE.FindStringSubmatch(ids[i]), v1IDRE.FindStringSubmatch(ids[j])
		an, _ := strconv.Atoi(a[1])
		bn, _ := strconv.Atoi(b[1])
		if an != bn {
			return an < bn
		}
		as, _ := strconv.Atoi(a[3])
		bs, _ := strconv.Atoi(b[3])
		return as < bs
	})
	var b strings.Builder
	b.WriteString("# Progress ids converted to the codes (" + FileName + " v2): old → new. A task follows its\n")
	b.WriteString("# demand, its number kept: D13.T310 → <demand's code>-" + config.TaskLetter + "310.\n")
	fmt.Fprintf(&b, "progress-%s:\n", time.Now().Format("2006-01-02"))
	for _, id := range ids {
		fmt.Fprintf(&b, "  %q: %s\n", id, renamed[id])
	}
	p := filepath.Join(root, RenamesFile)
	prev, _ := os.ReadFile(p)
	if len(prev) > 0 && !strings.HasSuffix(string(prev), "\n") {
		prev = append(prev, '\n')
	}
	return os.WriteFile(p, append(prev, []byte(b.String())...), 0o644)
}
