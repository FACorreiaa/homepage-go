package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"myapp/internal/db"
)

const (
	// Discord refuses a message over 2000 characters, so a longer lead is cut
	// and the rest is read on the dashboard.
	leadAlertMaxRunes = 1800
	leadAlertTimeout  = 10 * time.Second
	leadDashboardURL  = "https://facorreia.com/admin/dashboard"
)

// SendLeadNotification posts a lead to Discord in the background. The lead is
// already saved, so a failure is only logged.
func SendLeadNotification(webhookURL string, lead db.ProposalLead) {
	if webhookURL == "" {
		fmt.Println("lead alert: not sent, DISCORD_WEBHOOK_URL is not set")
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), leadAlertTimeout)
		defer cancel()
		if err := postLead(ctx, webhookURL, lead); err != nil {
			fmt.Println("lead alert:", err)
		}
	}()
}

func postLead(ctx context.Context, webhookURL string, lead db.ProposalLead) error {
	payload, err := json.Marshal(map[string]any{
		"content": leadMessage(lead),
		// A visitor writes this text: without this, "@everyone" in it would ping.
		"allowed_mentions": map[string]any{"parse": []string{}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(payload))
	if err != nil {
		return errors.New("DISCORD_WEBHOOK_URL is not a valid address")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		// The address is a secret, and url.Error would print it.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return fmt.Errorf("no answer from Discord: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck
	if res.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("refused by Discord: %s", res.Status)
	}
	return nil
}

func leadMessage(lead db.ProposalLead) string {
	msg := "**New proposal request**\n"
	for _, f := range []struct{ label, value string }{
		{"Name", lead.Name},
		{"Email", lead.Email},
		{"Company", lead.Company.String},
		{"Type", lead.ProjectType},
		{"Budget", lead.Budget.String},
		{"Timeline", lead.Timeline.String},
		{"Message", lead.Details},
	} {
		if f.value != "" {
			msg += "**" + f.label + ":** " + f.value + "\n"
		}
	}
	if r := []rune(msg); len(r) > leadAlertMaxRunes {
		msg = string(r[:leadAlertMaxRunes]) + "…\n"
	}
	return msg + "<" + leadDashboardURL + ">"
}
