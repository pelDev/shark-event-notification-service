package templates

import "fmt"

type EventDisabledData struct {
	EventTitle string `json:"event_title"`
	EventID    string `json:"event_id"`
	Reason     string `json:"reason"`
	DisabledAt string `json:"disabled_at"`
}

func (e *EventDisabledData) isEmailTemplateData() {}

func (e *EventDisabledData) GetMessage(emailFrom, email, subject, html string) []byte {
	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=\"UTF-8\"\r\n"+
			"\r\n"+
			"%s\r\n",
		emailFrom,
		email,
		subject,
		html,
	)

	return []byte(message)
}

func (e *EventDisabledData) GetPreHeader() *string {
	preHeader := fmt.Sprintf("'%s' has been taken down and is no longer visible to attendees.", e.EventTitle)
	return &preHeader
}
