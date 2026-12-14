// @anchors
//   code: BSCBA
//   ref: BRSTB

package ops

import (
	"math"
	"sort"
	"time"

	"github.com/co2-lab/anchors/internal/boardproto"
	"github.com/co2-lab/anchors/internal/cardevents"
	"github.com/co2-lab/anchors/internal/cardstate"
	"github.com/co2-lab/anchors/internal/config"
)

// applyState lays the board's state (anchors.board.yaml) over the tickets of the backend: each
// card's flow, column, stays, hold, last activity, question and answer, and the cards that exist
// only in the state. A card waiting for a person shows in its flow's attention column, with the
// column it waits in as its origin.
func applyState(b *boardproto.Board, cfg *config.Config, st *cardstate.File) {
	if st == nil {
		return
	}
	byID := map[string]int{}
	for i, t := range b.Tickets {
		byID[t.ID] = i
	}
	for _, c := range st.Cards {
		i, ok := byID[c.ID]
		if !ok {
			b.Tickets = append(b.Tickets, boardproto.Ticket{ID: c.ID, Type: "Ticket", Name: c.Title, Published: c.Created,
				Updated: c.Since, DependsOn: []string{}, DependedBy: []string{}, Kind: c.Kind, Target: c.Target, Labels: c.Labels})
			i = len(b.Tickets) - 1
		}
		t := &b.Tickets[i]
		t.Flow, t.State, t.Since, t.LastActivity = c.Flow, c.Column, c.Since, c.LastActivity
		if c.ClaimedBy != "" {
			t.AssignedTo = c.ClaimedBy
		}
		for _, p := range c.Trail {
			t.Trail = append(t.Trail, boardproto.TrailStay{Column: p.Column, EnteredAt: p.Entered, LeftAt: p.Left})
		}
		if q := c.Question; q != nil {
			t.Question = &boardproto.TicketQuestion{Text: q.Text, Framing: q.Framing, Options: q.Options}
		}
		if a := c.Answer; a != nil {
			t.Answer = &boardproto.TicketAnswer{Text: a.Text, By: a.By, At: a.At}
		}
		flow := flowByID(cfg, c.Flow)
		col, _ := flow.Column(c.Column)
		t.IsResolved = col.Final
		if f := c.Flag; f != nil {
			t.BlockedSince, t.BlockedBy = f.Since, f.Reason
			if att := flow.AttentionColumn(); att != "" && f.Reason == "needs-user" {
				t.Origin, t.State = c.Column, att
			}
		}
		t.Execution.State = boardproto.ExecutionState(t.State, c.Flag != nil && c.Flag.Reason == "needs-user", col.Final, col.Resolution == "discarded")
	}
}

func flowByID(cfg *config.Config, id string) config.Flow {
	for _, f := range cfg.FlowsOf() {
		if f.ID == id {
			return f
		}
	}
	return cfg.FlowFor("", nil)
}

// sleOf are, by kind of card, the percentiles of the days from a card's first entry into a doing
// column to its entry into a final one, read from the events file; none without events.
func sleOf(cfg *config.Config, events []cardevents.Event, kinds map[string]string) map[string]boardproto.SLE {
	start, days := map[string]time.Time{}, map[string][]float64{}
	for _, e := range events {
		if e.Type != cardevents.Moved {
			continue
		}
		at, err := time.Parse(time.RFC3339, e.At)
		if err != nil {
			continue
		}
		col, _ := flowByID(cfg, e.Flow).Column(e.To)
		if col.Category == "doing" {
			if _, ok := start[e.Card]; !ok {
				start[e.Card] = at
			}
		}
		if col.Final && col.Resolution == "done" {
			if s, ok := start[e.Card]; ok {
				k := kinds[e.Card]
				if k == "" {
					k = "card"
				}
				days[k] = append(days[k], at.Sub(s).Hours()/24)
				delete(start, e.Card)
			}
		}
	}
	if len(days) == 0 {
		return nil
	}
	out := map[string]boardproto.SLE{}
	for k, ds := range days {
		sort.Float64s(ds)
		out[k] = boardproto.SLE{P50: pct(ds, 50), P85: pct(ds, 85), P95: pct(ds, 95), Cards: len(ds)}
	}
	return out
}

// pct is the nearest-rank percentile of sorted values, in days to one decimal.
func pct(ds []float64, p float64) float64 {
	i := int(math.Ceil(p/100*float64(len(ds)))) - 1
	if i < 0 {
		i = 0
	}
	return math.Round(ds[i]*10) / 10
}
