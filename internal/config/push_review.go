// @anchors
//   code: PRCPA
//   ref: PSRVA

package config

import (
	"fmt"
	"path"
	"strings"
)

// PushReview asks each push to carry its evidence before it leaves the machine: a review of
// the commits it sends, written to a file the repository keeps, and — apart — an answer from
// every judgment gate those commits reach. The pre-push hook confronts both; the agent
// pushing reviews, runs the judgment gates while it does, and records the verdict.
type PushReview struct {
	// Required makes the pre-push hook refuse commits no review covers, or whose latest
	// review failed.
	Required bool `yaml:"required,omitempty"`
	// File is where the reviews are written, relative to the root (default REVIEWS.md).
	File string `yaml:"file,omitempty" path:"write"`
	// Dir, in place of File, writes each review to a file of its own in this folder, so pull
	// requests reviewed in parallel never change the same file.
	Dir string `yaml:"dir,omitempty" path:"write"`
	// Retention is how long a review stays in the file, in days (`30d`): writing a review
	// drops those older. Empty keeps every review.
	Retention string `yaml:"retention,omitempty"`
	// RequireJudgment makes the pre-push hook refuse commits that reach a judgment gate no
	// verdict answers in the map the push sends.
	RequireJudgment bool `yaml:"require_judgment,omitempty"`
	// RequireGates makes the pre-push hook run the blocking gates over what the pushed
	// commits reach, as the pushed tip holds it, with no waiver a commit message declared: a
	// waiver frees a commit in the middle of the work, and is settled before the push.
	RequireGates bool `yaml:"require_gates,omitempty"`
}

// DefaultReviewFile is where the reviews are written when the project names no file.
const DefaultReviewFile = "REVIEWS.md"

// FileOrDefault is the declared file, or REVIEWS.md.
func (p *PushReview) FileOrDefault() string {
	if p != nil && strings.TrimSpace(p.File) != "" {
		return path.Clean(strings.TrimSpace(p.File))
	}
	return DefaultReviewFile
}

// ReviewsPath is where the reviews live: the folder with a trailing `/` when `dir:` is
// declared, else the file.
func (p *PushReview) ReviewsPath() string {
	if p != nil && strings.TrimSpace(p.Dir) != "" {
		return strings.TrimSuffix(path.Clean(strings.ReplaceAll(strings.TrimSpace(p.Dir), "\\", "/")), "/") + "/"
	}
	return p.FileOrDefault()
}

// RetentionDays is Retention in days, 0 when every review is kept.
func (p *PushReview) RetentionDays() int {
	if p == nil {
		return 0
	}
	return ExternalSystem{MaxAge: p.Retention}.MaxAgeDays()
}

// Enforced says whether the pre-push hook confronts anything: a review, the judgments, or
// the blocking gates.
func (p *PushReview) Enforced() bool {
	return p != nil && (p.Required || p.RequireJudgment || p.RequireGates)
}

// validatePushReview refuses a retention that is not a number of days, and a file outside
// the project.
func validatePushReview(p *PushReview) error {
	if p == nil {
		return nil
	}
	if r := strings.TrimSpace(p.Retention); r != "" && !maxAgeRE.MatchString(r) {
		return fmt.Errorf("`push_review.retention` must be a number of days (30d), got %q", p.Retention)
	}
	if strings.TrimSpace(p.File) != "" && strings.TrimSpace(p.Dir) != "" {
		return fmt.Errorf("`push_review.file` and `push_review.dir` name the same thing: declare one")
	}
	for key, f := range map[string]string{"file": strings.TrimSpace(p.File), "dir": strings.TrimSpace(p.Dir)} {
		if f == "" {
			continue
		}
		clean := path.Clean(strings.ReplaceAll(f, "\\", "/"))
		if path.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(f, ":") {
			return fmt.Errorf("`push_review.%s` must be a path inside the project, got %q", key, f)
		}
	}
	return nil
}
