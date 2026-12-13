// Package mail sends email using the configured SMTP server.
package mail

import (
	"context"
	"log"
	"time"

	"github.com/jrtilak/lqs/internals/env"
	gomail "github.com/wneessen/go-mail"
)

// Send starts background delivery and returns only setup errors.
func Send(ctx context.Context, to, subject, body string) error {
	msg := gomail.NewMsg()
	if err := msg.From(env.Config.MailFrom); err != nil {
		return err
	}
	if err := msg.To(to); err != nil {
		return err
	}
	msg.Subject(subject)
	msg.SetBodyString(gomail.TypeTextPlain, body)

	opts := []gomail.Option{
		gomail.WithPort(env.Config.MailPort),
		gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
		gomail.WithUsername(env.Config.MailUser),
		gomail.WithPassword(env.Config.MailPass),
	}
	if env.Config.MailPort == 465 {
		opts = append(opts, gomail.WithSSL())
	}

	client, err := gomail.NewClient(env.Config.MailHost, opts...)
	if err != nil {
		return err
	}

	go func() {
		// Let delivery finish even after the HTTP request ends.
		sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := client.DialAndSendWithContext(sendCtx, msg); err != nil {
			log.Printf("Email delivery failed: %v", err)
		}
	}()
	return nil
}
