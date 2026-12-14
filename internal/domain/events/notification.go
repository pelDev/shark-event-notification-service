package events

import (
	"encoding/json"
	"fmt"
)

type NotificationMessagePayload struct {
	Type    string   `json:"type"` // e.g. "ticket.created"
	Channel string   `json:"channel"`
	UserID  string   `json:"user_id"`            // the user being notified
	UserIDs []string `json:"user_ids,omitempty"` // additional users to notify

	Subject  string  `json:"subject"`
	Message  *string `json:"message,omitempty"`  // plain text body
	HTML     *string `json:"html,omitempty"`     // HTML email body
	Template *string `json:"template,omitempty"` // optional template ID

	Data *map[string]any `json:"data,omitempty"` // metadata payload
}

// RecipientIDs returns the de-duplicated, non-empty user IDs from UserID and UserIDs.
func (m *NotificationMessagePayload) RecipientIDs() []string {
	seen := make(map[string]struct{}, len(m.UserIDs)+1)
	ids := make([]string, 0, len(m.UserIDs)+1)
	for _, id := range append([]string{m.UserID}, m.UserIDs...) {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func (m *NotificationMessagePayload) Validate() error {
	if len(m.RecipientIDs()) == 0 {
		return fmt.Errorf("user_id or user_ids is required")
	}
	if m.Subject == "" {
		return fmt.Errorf("content.title is required")
	}
	if (m.Message == nil || *m.Message == "") && (m.Data == nil) {
		return fmt.Errorf("content.body and content.data cannot be empty")
	}
	return nil
}

func DecodeNotificationRequestPayload(e *DomainEvent, p *NotificationMessagePayload) error {
	if e.EventType != "notification.requested" {
		return fmt.Errorf("wrong event type: %s", e.EventType)
	}

	if err := json.Unmarshal(e.Payload, p); err != nil {
		return fmt.Errorf("invalid notification payload: %w", err)
	}

	if err := p.Validate(); err != nil {
		return err
	}

	return nil
}
