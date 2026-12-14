package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/commitshark/notification-svc/internal/application/services"
	"github.com/commitshark/notification-svc/internal/domain"
	"github.com/commitshark/notification-svc/internal/domain/events"
	"github.com/commitshark/notification-svc/internal/domain/ports"
	"github.com/google/uuid"
)

// KafkaMessageHandler adapts Kafka messages to application service
type KafkaMessageHandler struct {
	service        *services.NotificationService
	userDataSource ports.UserDataAdapter
	logger         *log.Logger
}

func NewKafkaMessageHandler(service *services.NotificationService, userAdapter ports.UserDataAdapter) *KafkaMessageHandler {
	return &KafkaMessageHandler{
		service:        service,
		userDataSource: userAdapter,
		logger:         log.New(log.Writer(), "[KafkaHandler] ", log.LstdFlags),
	}
}

// HandleMessage processes incoming Kafka messages
// This handler assumes the message is a DomainEvent with NotificationMessagePayload
func (h *KafkaMessageHandler) HandleMessage(ctx context.Context, ev events.DomainEvent) error {
	var payload events.NotificationMessagePayload
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return fmt.Errorf("notification[%s]: invalid payload: %w", ev.ID, err)
	}

	content, err := domain.NewContent(
		payload.Subject,
		payload.Type,
		payload.Message,
		payload.Data,
		payload.HTML,
		payload.Template,
	)
	if err != nil {
		return fmt.Errorf("notification[%s]: invalid content: %w", ev.ID, err)
	}

	isShell := 0
	if payload.Type == "shell" {
		isShell = 1
	}

	userIDs := payload.RecipientIDs()
	if len(userIDs) == 0 {
		return fmt.Errorf("notification[%s]: no recipient (user_id or user_ids) provided", ev.ID)
	}

	// Single recipient keeps the event ID as notification ID (backward compatible).
	// Multiple recipients each get a deterministic ID derived from event ID + user ID,
	// since the notification ID is the primary key.
	multi := len(userIDs) > 1

	var errs []error
	for _, userID := range userIDs {
		notificationID := ev.ID
		if multi {
			notificationID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(ev.ID+":"+userID)).String()
		}

		if err := h.notifyUser(ctx, notificationID, userID, payload.Channel, *content, isShell); err != nil {
			err = fmt.Errorf("notification[%s]: user %s: %w", ev.ID, userID, err)
			h.logger.Println(err)
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (h *KafkaMessageHandler) notifyUser(
	ctx context.Context,
	notificationID, userID, channel string,
	content domain.Content,
	isShell int,
) error {
	user, err := h.userDataSource.GetContactInfo(ctx, userID)
	if err != nil {
		return fmt.Errorf("getContactInfo failed: %w", err)
	}

	recipient, err := domain.NewRecipient(
		userID,
		&user.Email,
		user.Phone,
		user.DeviceID,
	)
	if err != nil {
		return fmt.Errorf("invalid recipient: %w", err)
	}

	return h.service.ProcessNotification(
		ctx,
		notificationID,
		domain.NotificationType(channel),
		*recipient,
		content,
		3,
		isShell,
	)
}
