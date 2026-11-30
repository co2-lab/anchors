// @anchors
//   code: NTTSB
//   ref: NTFYO

package notify

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/co2-lab/anchors/internal/config"
)

func TestSend(t *testing.T) {
	var got []message
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m message
		_ = json.Unmarshal(b, &m)
		got = append(got, m)
		if strings.Contains(m.Text, "refuse") {
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	t.Setenv("OPS_HOOK", srv.URL)
	routes := []config.NotifyRoute{
		{Events: []string{"monitor.*"}, Channel: "ops", WebhookEnv: "OPS_HOOK"},
		{Events: []string{"release"}, WebhookEnv: "OPS_HOOK"},
	}
	t.Run("NTFYO-B01: An event goes, as an incoming webhook's message, to every route that takes it — by name or by family —, and to none other", func(t *testing.T) {
		got = nil
		if p := Send(routes, "monitor.stalled", "⏸ suite stalled"); len(p) != 0 || len(got) != 1 || got[0].Channel != "ops" || got[0].Text != "⏸ suite stalled" || got[0].Username != "anchors" {
			t.Errorf("%v %+v", p, got)
		}
		if p := Send(routes, "stage.failed", "x"); len(p) != 0 || len(got) != 1 {
			t.Errorf("an event no route takes goes nowhere: %v %+v", p, got)
		}
	})
	t.Run("NTFYO-E01: A route whose variable is unset, or a webhook that refuses, is said and does not stop the others", func(t *testing.T) {
		got = nil
		p := Send(append(routes, config.NotifyRoute{Events: []string{"release"}, WebhookEnv: "UNSET_HOOK"}), "release", "refuse it")
		var said []string
		for _, e := range p {
			said = append(said, e.Error())
		}
		if len(p) != 2 || !strings.Contains(strings.Join(said, "\n"), "$UNSET_HOOK is not set") || !strings.Contains(strings.Join(said, "\n"), "403") || len(got) != 1 {
			t.Errorf("%v %+v", p, got)
		}
	})
}
