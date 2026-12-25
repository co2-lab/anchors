// @anchors
//   code: PLINA
//   ref: DMLDD

package progress

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/co2-lab/anchors/internal/config"
)

// --- a plan as a demand, and the per-plan progress files it replaces ---

// phaseRE is a phase a plan declares in a header: `## FNDTN-W01 — Foundation`.
func phaseRE() *regexp.Regexp {
	return regexp.MustCompile(`(?m)^#{2,4}[^\S\n]+([A-Z0-9]` + config.CodeLengthPattern() + `-` +
		config.PhaseLetter + `\d{2})\b[^\S\n]*—?[^\S\n]*(.*)$`)
}

// titleRE is a markdown document's title.
var titleRE = regexp.MustCompile(`(?m)^#[^\S\n]+(.+)$`)

// cleanText makes a text from a plan fit the format: one line, no separator.
func cleanText(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.ReplaceAll(s, " · ", " - ")
}

// PlanDemand adds a plan as a demand: titled as the plan (or by the title given), with one
// stage per phase the plan declares in its headers. A plan already tracked is refused.
func (f *File) PlanDemand(plan, content, title string) (string, error) {
	plan = cleanPlan(plan)
	for _, d := range f.Demands {
		if d.Plan != "" && cleanPlan(d.Plan) == plan {
			return "", fmt.Errorf("%s is already tracked by %s", plan, d.ID)
		}
	}
	if title == "" {
		if m := titleRE.FindStringSubmatch(content); m != nil {
			title = cleanText(m[1])
		} else {
			title = strings.TrimSuffix(path.Base(plan), path.Ext(plan))
		}
	}
	id, err := f.addDemand(planCode(content, plan, f.root), title, plan)
	if err != nil {
		return "", err
	}
	markers := placeholderMarkers(f.root)
	for _, m := range phaseRE().FindAllStringSubmatch(content, -1) {
		// A phase still titled by the template is not a stage yet: `anchors new plan` seeded
		// "TODO name of the first phase" into the progress, and its title never followed the
		// plan (reported from a project). syncPhases adds it once the plan names it.
		if placeholder(m[2], markers) {
			continue
		}
		stage := m[1]
		if t := cleanText(m[2]); t != "" {
			stage += " — " + t
		}
		if _, err := f.addPhaseStage(id, stage); err != nil {
			return "", err
		}
	}
	return id, nil
}

// placeholderMarkers are the project's placeholder markers, read once per pass: read for each
// phase, the config was loaded again for every phase of every plan (measured on a project:
// two and a half seconds of a `board --json`).
func placeholderMarkers(root string) []string {
	if root != "" {
		if cfg, err := config.Load(filepath.Join(root, config.DefaultFile)); err == nil {
			return cfg.Placeholders()
		}
	}
	return config.DefaultPlaceholderMarkers
}

// placeholder says whether a phase title is still the template's: it holds one of the
// project's placeholder markers (TODO by default).
func placeholder(title string, markers []string) bool {
	for _, m := range markers {
		if m != "" && strings.Contains(title, m) {
			return true
		}
	}
	return false
}

// syncPhases makes each demand of a plan follow the plan's phases: a stage of a phase's code
// takes the phase's title, and a phase the plan names that has no stage yet becomes one. The
// plan is where a phase is named; the progress follows it. A phase still titled by the
// template, or a plan that cannot be read, changes nothing.
func syncPhases(root string, f *File) {
	var markers []string
	for _, d := range f.Demands {
		if d.Plan == "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d.Plan)))
		if err != nil {
			continue
		}
		for _, m := range phaseRE().FindAllStringSubmatch(string(b), -1) {
			n, ok := phaseNumber(m[1], d.ID)
			title := cleanText(m[2])
			if markers == nil {
				markers = placeholderMarkers(root)
			}
			if !ok || title == "" || placeholder(title, markers) {
				continue
			}
			if s := d.stageNumbered(n); s != nil {
				s.Title = title
				continue
			}
			_, _ = f.addPhaseStage(d.ID, m[1]+" — "+title)
		}
	}
}

// stageNumbered is the demand's stage of that number, or nil.
func (d *Demand) stageNumbered(n int) *Stage {
	for _, s := range d.Stages {
		if s.num == n {
			return s
		}
	}
	return nil
}

// addPhaseStage adds a stage from a phase's heading: a phase of the demand's own code is the
// stage of that code, titled by the rest — one identity, not two —; any other heading is a
// stage of the next number, titled by the whole heading.
func (f *File) addPhaseStage(demand, heading string) (string, error) {
	d := f.Demand(demand)
	if d == nil {
		return "", fmt.Errorf("no demand %s", demand)
	}
	if m := leadingPhaseRE.FindStringSubmatch(heading); m != nil {
		if n, ok := phaseNumber(m[1], demand); ok && !d.hasStage(n) {
			t := cleanText(m[3])
			if t == "" {
				t = m[1]
			}
			d.Stages = append(d.Stages, &Stage{ID: m[1], num: n, Title: t, phase: true})
			return m[1], nil
		}
	}
	return f.AddStage(demand, heading)
}

// phaseNumber is the number of a phase code under a demand's code.
func phaseNumber(phase, demand string) (int, bool) {
	m := stageIDRE.FindStringSubmatch(phase)
	if m == nil || m[1] != demand {
		return 0, false
	}
	n, _ := strconv.Atoi(m[2])
	return n, true
}

// hasStage says whether the demand holds a stage of that number.
func (d *Demand) hasStage(n int) bool {
	for _, s := range d.Stages {
		if s.num == n {
			return true
		}
	}
	return false
}

// LegacySuffix is the suffix of the per-plan progress files anchors.progress.md replaces.
const LegacySuffix = "-progress.md"

var (
	legacyStageRE = regexp.MustCompile(`^#{2,4}\s+(.+?)\s*$`)
	legacyItemRE  = regexp.MustCompile(`^\s*- \[([ xX])\]\s+(.+?)\s*$`)
)

// Migrated is what the migration of one per-plan progress file did.
type Migrated struct {
	File   string // the per-plan file, deleted
	Plan   string
	Demand string // the demand it became; empty when the plan was already tracked
	Tasks  int
	Done   int
}

// LegacyFiles are the per-plan progress files of a project: beside a plan of the same name.
// The directories Anchors never walks are skipped.
func LegacyFiles(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "_build") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, LegacySuffix) {
			return nil
		}
		plan := strings.TrimSuffix(p, LegacySuffix) + ".md"
		if _, err := os.Stat(plan); err != nil {
			return nil // a progress file of no plan is not Anchors'
		}
		rel, _ := filepath.Rel(root, p)
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out, err
}

// MigrateLegacy moves one per-plan progress file into f: its plan becomes a demand with one
// stage per phase section, and each item a task — done when it was checked, weighing 1 as an
// estimate to revise. The placeholder items of an unfilled template are left behind. A plan
// already tracked keeps its demand.
func (f *File) MigrateLegacy(rel, content, who, date string) (Migrated, error) {
	plan := strings.TrimSuffix(rel, LegacySuffix) + ".md"
	m := Migrated{File: rel, Plan: plan}
	for _, d := range f.Demands {
		if d.Plan == plan {
			return m, nil
		}
	}
	title := strings.TrimSuffix(path.Base(plan), ".md")
	if t := titleRE.FindStringSubmatch(content); t != nil {
		title = cleanText(strings.TrimPrefix(t[1], "Progress — "))
	}
	// The demand takes the plan's code: its header's, else the one its phases carry here.
	want := planCode(content, rel, "")
	if f.root != "" {
		if b, err := os.ReadFile(filepath.Join(f.root, filepath.FromSlash(plan))); err == nil {
			if c := planCode(string(b), plan, f.root); c != "" {
				want = c
			}
		}
	}
	id, err := f.addDemand(want, title, plan)
	if err != nil {
		return m, err
	}
	m.Demand = id
	parent := id
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "# ") {
			continue
		}
		if s := legacyStageRE.FindStringSubmatch(line); s != nil {
			parent, err = f.addPhaseStage(id, cleanText(s[1]))
			if err != nil {
				return m, err
			}
			continue
		}
		it := legacyItemRE.FindStringSubmatch(line)
		if it == nil || placeholderRE.MatchString(it[2]) {
			continue
		}
		tid, err := f.AddTask(parent, cleanText(it[2]), 1, true)
		if err != nil {
			return m, err
		}
		m.Tasks++
		if strings.ToLower(it[1]) == "x" {
			if err := f.Done(tid, who, date, 0); err != nil {
				return m, err
			}
			m.Done++
		}
	}
	return m, nil
}

// placeholderRE is an item an unfilled template left: it cites no work yet.
var placeholderRE = regexp.MustCompile(`^(TODO|FIXME|XXX|\.\.\.)\b`)

// MigrateProject moves every per-plan progress file of the project into anchors.progress.md,
// each demand titled as its plan, under its lock, and deletes them. With dryRun nothing is written, and what would be done is
// returned.
func MigrateProject(root, unit, date string, dryRun bool) ([]Migrated, error) {
	files, err := LegacyFiles(root)
	if err != nil || len(files) == 0 {
		return nil, err
	}
	var out []Migrated
	migrate := func(f *File) error {
		for _, rel := range files {
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				return err
			}
			m, err := f.MigrateLegacy(rel, string(b), "migrated", date)
			if err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			// The template titled the file by the plan's code; the demand takes the plan's title.
			if d := f.Demand(m.Demand); d != nil {
				if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(m.Plan))); err == nil {
					if t := titleRE.FindStringSubmatch(string(b)); t != nil {
						d.Title = cleanText(t[1])
					}
				}
			}
			out = append(out, m)
		}
		return nil
	}
	if dryRun {
		f, err := Load(root)
		if err != nil {
			return nil, err
		}
		return out, migrate(f)
	}
	if err := Update(root, unit, migrate); err != nil {
		return nil, err
	}
	for _, rel := range files {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return out, err
		}
	}
	return out, nil
}
