package templates

import (
	"encoding/json"
	"fmt"
)

type EmailTemplateData interface {
	isEmailTemplateData()
	GetMessage(emailFrom, email, subject, html string) []byte
	GetPreHeader() *string
}

func ParseTemplateData(templateName string, data map[string]interface{}, out *EmailTemplateData) error {
	fmt.Printf("[ParseTemplateData] templateName: %s, data: %v", templateName, data)

	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal map: %w", err)
	}

	switch templateName {
	case "promoter-api-sale":
		var result PromoterKeySaleData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal promoter key sale data: %w", err)
		}
		*out = &result
		return nil
	case "user_plan_activated":
		var result UserPlanActivatedData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal user plan activated data: %w", err)
		}
		*out = &result
		return nil

	case "promoter-application-accepted":
		var result PromotionApplicationAcceptedData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal promoter application accepted data: %w", err)
		}
		*out = &result
		return nil

	case "promoter-application-rejected":
		var result PromotionApplicationRejectedData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal promoter application rejected data: %w", err)
		}
		*out = &result
		return nil

	case "promoter-invite":
		var result PromoterInviteData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal promoter invite data: %w", err)
		}
		*out = &result
		return nil

	case "ticket-ready":
		var result AttendeeTicketPurchaseEmailData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal ticket email data: %w", err)
		}
		*out = &result
		return nil

	case "ticket-sold":
		var result TicketSoldData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal ticket sold email data: %w", err)
		}
		*out = &result
		return nil

	case "otp":
		var result OtpData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal otp email data: %w", err)
		}
		*out = &result
		return nil

	case "welcome":
		var result WelcomeData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal welcome email data: %w", err)
		}
		*out = &result
		return nil

	case "event-published":
		var result EventPublishedData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal event published email data: %w", err)
		}
		*out = &result
		return nil

	case "event-disabled":
		var result EventDisabledData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal event disabled email data: %w", err)
		}
		*out = &result
		return nil

	case "workspace-invitation":
		var result WorkspaceInvitationData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal email data: %w", err)
		}
		*out = &result
		return nil

	case "withdrawal-complete":
		var result WithdrawalCompleteData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal withdrawal complete email data: %w", err)
		}
		*out = &result
		return nil

	case "guest-invite":
		var result GuestInviteData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal withdrawal complete email data: %w", err)
		}
		*out = &result
		return nil

	case "withdrawal-initiated-admin":
		var result WithdrawalInitiatedAdminData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal withdrawal initiated admin email data: %w", err)
		}
		*out = &result
		return nil

	case "withdrawal-initiated":
		var result WithdrawalInitiatedData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal withdrawal initiated email data: %w", err)
		}
		*out = &result
		return nil

	case "ticket-transferred-in":
		var result TicketTransferInData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal ticket transfer in email data: %w", err)
		}
		*out = &result
		return nil

	case "ticket-transferred-out":
		var result TicketTransferOutData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal ticket transfer out email data: %w", err)
		}
		*out = &result
		return nil

	case "withdrawal-failed":
		var result WithdrawalFailedData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal withdrawal failed email data: %w", err)
		}
		*out = &result
		return nil

	case "new-signup":
		var result AdminNewSignupData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal withdrawal failed email data: %w", err)
		}
		*out = &result
		return nil

	case "shell":
		var result ShellData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal shell email data: %w", err)
		}
		*out = &result
		return nil

	case "event-reminder":
		var result ReminderEmailData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal reminder email data: %w", err)
		}
		*out = &result
		return nil

	case "occurrence-cancelled":
		var result OccurrenceCancelledData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal occurrence cancelled email data: %w", err)
		}
		*out = &result
		return nil

	case "promoter-sale":
		var result PromoterSaleData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal occurrence cancelled email data: %w", err)
		}
		*out = &result
		return nil

	case "direct-debit":
		var result DirectDebitData
		if err := json.Unmarshal(raw, &result); err != nil {
			return fmt.Errorf("failed to unmarshal occurrence cancelled email data: %w", err)
		}
		*out = &result
		return nil

	default:
		return fmt.Errorf("unknown template name: %s", templateName)
	}
}
