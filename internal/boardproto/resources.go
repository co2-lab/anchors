// @anchors
//   code: RSRCB
//   ref: RSRCP

package boardproto

// The RESOURCE contracts: each piece the perspectives share — a plan, a phase, a task, a ticket,
// a dependency, a release, a milestone, the calendar, the forecast, a date — has a contract of
// its own, versioned on its own, and a perspective (the board, the roadmap) only composes them.
// A perspective that appears later composes the same resources with no new contract, and a
// consumer gates on the version of the resources it reads (`contracts` at a document's top).
//
// They keep the shape `anchors.board/v1` already had — camelCase, the same identifiers —, so
// the board is a composition of them as it was. A resource grows by optional fields; only a
// change that breaks a reader gives it a new version.

// The resource contracts and their versions.
const (
	PlanContract       = "anchors.plan"
	PhaseContract      = "anchors.phase"
	TaskContract       = "anchors.task"
	TicketContract     = "anchors.ticket"
	DependencyContract = "anchors.dependency"
	ReleaseContract    = "anchors.release"
	MilestoneContract  = "anchors.milestone"
	CalendarContract   = "anchors.calendar"
	ForecastContract   = "anchors.forecast"
	DateContract       = "anchors.date"
	WorkflowContract   = "anchors.workflow"
	ResourceVersion    = "v1"
)

// BoardContracts are the resources the board carries.
func BoardContracts() map[string]string {
	return contracts(PlanContract, PhaseContract, TicketContract, DateContract, WorkflowContract)
}

func contracts(names ...string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		out[n] = ResourceVersion
	}
	return out
}

// Dates are the dates a plan or phase is scheduled by (`anchors.date/v1`): a day (2027-03-15),
// a month (2027-03), a quarter (2027-Q1), a half (2027-H1) or a year (2027) — as precise as it
// is known. Planned is what the plan says now; Baseline what it said at the baseline; Actual
// what happened, read from the progress. SlipDays is the planned target minus the baseline's, in
// days, by each one's last day.
type Dates struct {
	Start    string     `json:"start,omitempty"`
	Target   string     `json:"target,omitempty"`
	Release  string     `json:"release,omitempty"`
	Baseline *Baseline  `json:"baseline,omitempty"`
	SlipDays *int       `json:"slipDays,omitempty"`
	Actual   *Actual    `json:"actual,omitempty"`
	Work     *WorkTotal `json:"work,omitempty"`
}

// Baseline is what the plan said at the baseline: the revision read and its dates.
type Baseline struct {
	Ref    string `json:"ref"`
	Start  string `json:"start,omitempty"`
	Target string `json:"target,omitempty"`
}

// Actual is when the work really started and ended: the first task started or done, and the
// last task done once every task is.
type Actual struct {
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

// WorkTotal is the weight done and the weight that counts, in the progress unit.
type WorkTotal struct {
	Done  float64 `json:"done"`
	Total float64 `json:"total"`
	// Spent is the effort the done tasks recorded, and SpentEstimate what those same tasks
	// were estimated at: estimate against spent.
	Spent         float64 `json:"spent,omitempty"`
	SpentEstimate float64 `json:"spentEstimate,omitempty"`
}

// WorkTask is a piece of work of the progress (`anchors.task/v1`): its weight in the progress unit,
// whether the weight is still an estimate, whether the plan listed it, its state and the dates
// it was started and done.
type WorkTask struct {
	ID        string  `json:"id"`
	Demand    string  `json:"demand"`
	Plan      string  `json:"plan,omitempty"`
	Phase     string  `json:"phase,omitempty"`
	Title     string  `json:"title"`
	Weight    float64 `json:"weight"`
	Estimate  bool    `json:"estimate,omitempty"`
	Unplanned bool    `json:"unplanned,omitempty"`
	// State is todo, doing, done or cancelled.
	State     string `json:"state"`
	StartedAt string `json:"startedAt,omitempty"`
	DoneAt    string `json:"doneAt,omitempty"`
	By        string `json:"by,omitempty"`
	// Spent is the effort a done task took, in the progress unit.
	Spent float64 `json:"spent,omitempty"`
	// Groups are the progress groups the task falls in, inherited ones counted, in tree order.
	Groups []string `json:"groups,omitempty"`
	// Tally — of a task that counts many items of its demand (the judgments of its plan's
	// units): the counts and the weight of one item. Its Weight is every item's, and the done
	// part the answered ones'.
	Tally *TaskTally `json:"tally,omitempty"`
}

// TaskTally is what a counting task counts: open and answered items of a kind, each weighing
// Each.
type TaskTally struct {
	Kind     string  `json:"kind"`
	Open     int     `json:"open"`
	Answered int     `json:"answered"`
	Each     float64 `json:"each"`
}

// DoneWeight is the weight of a task that is done: all of it when it is, the answered items'
// of a counting task.
func (t WorkTask) DoneWeight() float64 {
	if t.Tally != nil {
		return float64(t.Tally.Answered) * t.Tally.Each
	}
	if t.State == "done" {
		return t.Weight
	}
	return 0
}

// Dependency is an edge of the schedule (`anchors.dependency/v1`): to waits on from — FS,
// finish to start, unless the type says SS, FF or SF —, LagDays after it.
type Dependency struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Type    string `json:"type"`
	LagDays int    `json:"lagDays"`
}

// Release is a version plans are grouped into (`anchors.release/v1`).
type Release struct {
	Name    string   `json:"name"`
	Start   string   `json:"start,omitempty"`
	Target  string   `json:"target,omitempty"`
	Shipped string   `json:"shipped,omitempty"`
	Plans   []string `json:"plans"`
	// Group is the progress group whose work ships in the release; Work and Actual are that
	// work's weight, effort and real dates (the first task started, the last done).
	Group  string     `json:"group,omitempty"`
	Work   *WorkTotal `json:"work,omitempty"`
	Actual *Actual    `json:"actual,omitempty"`
}

// Milestone is a point of the timeline (`anchors.milestone/v1`).
type Milestone struct {
	Name    string `json:"name"`
	Date    string `json:"date"`
	Release string `json:"release,omitempty"`
	Kind    string `json:"kind,omitempty"`
}

// Calendar is when work happens (`anchors.calendar/v1`).
type Calendar struct {
	Workdays []string `json:"workdays"`
	Blocked  []Window `json:"blocked"`
}

// Window is a span of days of the calendar, both ends included.
type Window struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
	Kind  string `json:"kind,omitempty"`
}

// Forecast is the inputs of a forecast and the one Anchors computes (`anchors.forecast/v1`).
// The computed one is linear on the velocity of the window, labelled by its method, and never
// replaces a planned date; a consumer that wants percentiles runs its own over the inputs.
type Forecast struct {
	Method string `json:"method"`
	// WindowWeeks is how many weeks of done work the velocity read, ending at AsOf.
	WindowWeeks int     `json:"windowWeeks"`
	AsOf        string  `json:"asOf"`
	Unit        string  `json:"unit"`
	Remaining   float64 `json:"remaining"`
	// Velocity is the weight done per week over the window; Low and High the slowest and the
	// fastest week of it.
	Velocity     float64 `json:"velocity"`
	VelocityLow  float64 `json:"velocityLow"`
	VelocityHigh float64 `json:"velocityHigh"`
	// Expected is the day the remaining work ends at the velocity; Optimistic and Pessimistic
	// at the fastest and the slowest week. Empty when nothing was done in the window.
	Expected    string `json:"expected,omitempty"`
	Optimistic  string `json:"optimistic,omitempty"`
	Pessimistic string `json:"pessimistic,omitempty"`
	// Done are the inputs: each day's done weight.
	Done []DoneDay `json:"done"`
}

// DoneDay is the weight done on a day.
type DoneDay struct {
	Date   string  `json:"date"`
	Weight float64 `json:"weight"`
}
