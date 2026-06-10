package channels

import (
	"context"
	"fmt"

	mail "github.com/wneessen/go-mail"
)

// SMTP delivers alerts via email.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	To       []string
}

func (s *SMTP) Deliver(ctx context.Context, a Alert) error {
	subject := fmt.Sprintf("[ALERT] %s", a.TriggerName)
	body := fmt.Sprintf("Trigger: %s\nTime: %s\n\n%s\n",
		a.TriggerName, a.At.Format("2006-01-02T15:04:05Z07:00"), a.Message)

	msg := mail.NewMsg()
	if err := msg.From(s.From); err != nil {
		return fmt.Errorf("smtp: invalid from address: %w", err)
	}
	if err := msg.To(s.To...); err != nil {
		return fmt.Errorf("smtp: invalid to address: %w", err)
	}
	msg.Subject(subject)
	msg.SetBodyString(mail.TypeTextPlain, body)

	c, err := mail.NewClient(s.Host,
		mail.WithPort(s.Port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(s.Username),
		mail.WithPassword(s.Password),
	)
	if err != nil {
		return fmt.Errorf("smtp: create client: %w", err)
	}

	if err := c.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("smtp: send: %w", err)
	}
	return nil
}
