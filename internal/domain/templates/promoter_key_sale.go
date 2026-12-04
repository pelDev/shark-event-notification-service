package templates

import (
	"fmt"
	"time"
)

type PromoterKeySaleData struct {
	CommissionEarned string    `json:"commission_earned"`
	TicketsSold      int32     `json:"tickets_sold"`
	Reference        string    `json:"reference"`
	KeyName          string    `json:"key_name"`
	OccurredOn       time.Time `json:"occurred_on"`
}

func (o *PromoterKeySaleData) isEmailTemplateData() {}

func (o *PromoterKeySaleData) GetMessage(emailFrom, email, subject, html string) []byte {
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

func (o *PromoterKeySaleData) GetPreHeader() *string {
	return nil
}
