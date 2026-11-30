// @anchors
//   code: NTCDN
//   ref: NTFYO

// Package notify sends the events Anchors already produces — a run that stalled or died, a
// stage of the pipeline that passed or failed, a release written, gates that bar a protected
// branch — to the chat the project routes them to, through an incoming webhook (Mattermost's,
// which Slack's format also fits). Nothing is read back: the repository stays the source, the
// chat only hears. The webhook's URL is a secret, read from the environment variable the route
// names, never from the file.
package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/co2-lab/anchors/internal/config"
)

// client posts the messages; a variable so the tests post to their own server.
var client = &http.Client{Timeout: 5 * time.Second}

// message is an incoming webhook's body.
type message struct {
	Text     string `json:"text"`
	Channel  string `json:"channel,omitempty"`
	Username string `json:"username,omitempty"`
}

// Send posts the event to every route that takes it, and says what could not be sent: a route
// whose variable is unset, a webhook that refused. A project with no route sends nothing.
func Send(routes []config.NotifyRoute, event, text string) []error {
	var problems []error
	for _, r := range routes {
		if !r.Takes(event) {
			continue
		}
		url := strings.TrimSpace(os.Getenv(r.WebhookEnv))
		if url == "" {
			problems = append(problems, fmt.Errorf("notify: $%s is not set — %s was not sent", r.WebhookEnv, event))
			continue
		}
		body, _ := json.Marshal(message{Text: text, Channel: r.Channel, Username: "anchors"})
		resp, err := client.Post(url, "application/json", bytes.NewReader(body))
		if err != nil {
			problems = append(problems, fmt.Errorf("notify: %s to $%s: %v", event, r.WebhookEnv, err))
			continue
		}
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			problems = append(problems, fmt.Errorf("notify: %s to $%s answered %s", event, r.WebhookEnv, resp.Status))
		}
	}
	return problems
}
