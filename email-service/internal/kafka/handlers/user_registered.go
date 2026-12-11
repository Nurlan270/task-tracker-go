package handlers

import (
	"context"
	"fmt"

	"github.com/Nurlan270/task-tracker-go/email-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/templates"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/templates/renderer"

	mj "github.com/mailjet/mailjet-apiv3-go/v4"
)

type UserRegisteredHandler struct {
	mjClient      *mj.Client
	emailRenderer *renderer.EmailRenderer
	senderEmail   string
}

func NewUserRegisteredHandler(
	mjClient *mj.Client,
	emailRenderer *renderer.EmailRenderer,
	senderEmail string,
) *UserRegisteredHandler {
	return &UserRegisteredHandler{
		mjClient:      mjClient,
		emailRenderer: emailRenderer,
		senderEmail:   senderEmail,
	}
}

func (h *UserRegisteredHandler) Handle(ctx context.Context, data kafka.EventData) error {
	const op = "kafka.handlers.user_registered.Handle"

	//	Get email from event data
	email, ok := data["email"].(string)
	if !ok {
		return fmt.Errorf("%s: email not found in event data, has invalid type or nil", op)
	}

	//	Generate HTML template
	html, err := h.emailRenderer.Render("welcome.html", templates.DailyReportData{
		UserName: email,
	})
	if err != nil {
		return fmt.Errorf("%s: error rendering template: %w", op, err)
	}

	//	Build email message
	messagesInfo := []mj.InfoMessagesV31{
		{
			From: &mj.RecipientV31{
				Email: h.senderEmail,
				Name:  "Task Tracker",
			},
			To: &mj.RecipientsV31{
				mj.RecipientV31{Email: email},
			},
			Subject:  "Welcome to Task Tracker!",
			HTMLPart: html,
		},
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		messages := mj.MessagesV31{Info: messagesInfo}

		//	Send email message
		if _, err := h.mjClient.SendMailV31(&messages); err != nil {
			return fmt.Errorf("%s: error sending email: %w", op, err)
		}

		return nil
	}
}
