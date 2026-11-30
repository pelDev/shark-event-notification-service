package blogforger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/commitshark/notification-svc/internal/domain"
	"github.com/commitshark/notification-svc/internal/domain/templates"
)

type BlogForgerEmailProvider struct {
	URL      string
	Bearer   string
	SenderID string
	client   *http.Client
}

func NewBlogForgerEmailProvider(url, bearer, senderID string) *BlogForgerEmailProvider {
	return &BlogForgerEmailProvider{
		URL:      url,
		Bearer:   bearer,
		SenderID: senderID,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (p *BlogForgerEmailProvider) Name() string {
	return "blogforger-email-provider"
}

func (p *BlogForgerEmailProvider) Send(n *domain.Notification, isMarketing bool) (string, error) {
	if n.Recipient.Email == nil || *n.Recipient.Email == "" {
		return "", fmt.Errorf("email missing for SMS")
	}

	if n.Content.Template == nil || !strings.HasPrefix(*n.Content.Template, prefix) {
		return "", fmt.Errorf("invalid template name %s: expected prefix %q", *n.Content.Template, prefix)
	}

	if n.Content.Data == nil {
		return "", fmt.Errorf("invalid notification %s, data is empty", n.ID)
	}

	emailID := strings.TrimPrefix(*n.Content.Template, prefix)

	log.Println("emailID")
	log.Println(emailID)

	payload := map[string]any{
		"variables": *n.Content.Data,
		"to":        *n.Recipient.Email,
		"senderId":  p.SenderID,
	}

	extraPayload, err := p.getExtraVariablesForPayload(n)
	if err != nil {
		return "", err
	}

	if extraPayload != nil {
		for k, v := range *extraPayload {
			payload[k] = v
		}
	}

	log.Println("Blogforger Payload")
	log.Println(payload)

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal notification: %w", err)
	}

	url := p.URL + fmt.Sprintf("/api/v1/emails/%s/send", emailID)

	log.Println("URL")
	log.Println(url)

	req, err := http.NewRequest("POST", url, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", p.Bearer)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed http call to email provider: %w", err)
	}
	defer resp.Body.Close()

	var responseBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&responseBody)

	if resp.StatusCode >= 300 {
		log.Println(responseBody)
		return "", fmt.Errorf("remote email provider returned status %d", resp.StatusCode)
	}

	return fmt.Sprintf("email sent via blogforger provider: %v", responseBody), nil
}

func (p *BlogForgerEmailProvider) getExtraVariablesForPayload(n *domain.Notification) (*map[string]any, error) {
	log.Printf("Get Extra payload for notification type: %s\n", n.Content.Type)

	switch n.Content.Type {
	case "ticket_ready":
		var data templates.EmailTemplateData
		if err := templates.ParseTemplateData("ticket-ready", *n.Content.Data, &data); err != nil {
			return nil, err
		}

		emailData, ok := data.(*templates.AttendeeTicketPurchaseEmailData)
		if !ok {
			return nil, fmt.Errorf("unexpected template data type %T for ticket_ready", data)
		}

		extra := map[string]any{
			"calendarInvite": map[string]any{
				"type":     "publish",
				"id":       emailData.OccurrenceID,
				"name":     "Eventor Nigeria Events",
				"start":    emailData.StartsRaw,
				"end":      emailData.EndsRaw,
				"summary":  fmt.Sprintf("Event: %s", emailData.EventTitle),
				"location": emailData.Location,
				"timezone": "Africa/Lagos",
			},
		}

		return &extra, nil
	default:
		return nil, nil
	}
}

func (p *BlogForgerEmailProvider) Supports(notificationType domain.NotificationType) bool {
	return notificationType == domain.EmailNotification
}
