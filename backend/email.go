package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Email sending (2026-11). Everything that sends mail goes through the
// small EmailSender interface, so the provider can be swapped by changing
// environment variables only:
//
//	EMAIL_PROVIDER=console  (default) prints the email to the server log.
//	                        For development: the link is right there to
//	                        copy, and nothing leaves the machine.
//	EMAIL_PROVIDER=brevo    sends through Brevo's HTTPS API. Needs
//	                        BREVO_API_KEY and EMAIL_FROM.
//
// EMAIL_FROM is the sender address and EMAIL_FROM_NAME the display name
// (default "KeyCount"). With Brevo, EMAIL_FROM must be a sender that has
// been added and confirmed in the Brevo account.

type EmailMessage struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

type EmailSender interface {
	Send(ctx context.Context, msg EmailMessage) error
}

// consoleSender prints emails instead of sending them.
type consoleSender struct{}

func (consoleSender) Send(_ context.Context, msg EmailMessage) error {
	log.Printf("EMAIL (console sender, not actually sent)\n  To: %s\n  Subject: %s\n\n%s\n", msg.To, msg.Subject, msg.Text)
	return nil
}

// brevoSender sends through https://api.brevo.com/v3/smtp/email.
type brevoSender struct {
	apiKey   string
	from     string
	fromName string
	endpoint string // overridden in tests
	client   *http.Client
}

const brevoEndpoint = "https://api.brevo.com/v3/smtp/email"

func (b *brevoSender) Send(ctx context.Context, msg EmailMessage) error {
	payload := map[string]any{
		"sender":      map[string]string{"name": b.fromName, "email": b.from},
		"to":          []map[string]string{{"email": msg.To}},
		"subject":     msg.Subject,
		"htmlContent": msg.HTML,
		"textContent": msg.Text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", b.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := b.client.Do(req)
	if err != nil {
		return fmt.Errorf("brevo: request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	// Brevo's error body is {"code": "...", "message": "..."}. It never
	// contains the API key, so it is safe to log.
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	return fmt.Errorf("brevo: status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
}

// newEmailSenderFromEnv picks the sender from EMAIL_PROVIDER. A provider
// that is selected but not fully configured is an error, so a deploy with
// a missing key fails loudly at startup instead of silently dropping
// every email.
func newEmailSenderFromEnv() (EmailSender, error) {
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("EMAIL_PROVIDER")))
	switch provider {
	case "", "console":
		return consoleSender{}, nil
	case "brevo":
		key := strings.TrimSpace(os.Getenv("BREVO_API_KEY"))
		from := strings.TrimSpace(os.Getenv("EMAIL_FROM"))
		if key == "" {
			return nil, fmt.Errorf("EMAIL_PROVIDER=brevo needs BREVO_API_KEY")
		}
		if from == "" {
			return nil, fmt.Errorf("EMAIL_PROVIDER=brevo needs EMAIL_FROM (a sender address confirmed in Brevo)")
		}
		name := strings.TrimSpace(os.Getenv("EMAIL_FROM_NAME"))
		if name == "" {
			name = "KeyCount"
		}
		return &brevoSender{
			apiKey:   key,
			from:     from,
			fromName: name,
			endpoint: brevoEndpoint,
			client:   &http.Client{Timeout: 15 * time.Second},
		}, nil
	default:
		return nil, fmt.Errorf("EMAIL_PROVIDER must be console or brevo, got %q", provider)
	}
}

const defaultEmailTimeout = 20 * time.Second

// sendEmail sends in the background so a slow or failing provider never
// delays or changes the HTTP response (which matters most for forgot
// password, whose response must look the same whether or not the email
// exists). A failure is logged with the recipient and subject only, never
// the body, because the body contains the link.
func (s *Server) sendEmail(msg EmailMessage) {
	send := func() {
		timeout := s.emailTimeout
		if timeout == 0 {
			timeout = defaultEmailTimeout
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := s.Mailer.Send(ctx, msg); err != nil {
			log.Printf("email: could not send %q to %s: %v", msg.Subject, msg.To, err)
		}
	}
	if s.SyncEmail {
		send()
		return
	}
	go send()
}

// --- the emails themselves ----------------------------------------------

// emailLayout wraps the text paragraphs (and an optional button link) in
// a plain HTML body. Every value is escaped.
func emailLayout(paragraphs []string, linkLabel, link string) string {
	var b strings.Builder
	b.WriteString(`<div style="font-family:Arial,Helvetica,sans-serif;font-size:15px;line-height:1.5;color:#222;max-width:520px">`)
	b.WriteString(`<p style="font-size:18px;font-weight:bold;margin:0 0 16px">KeyCount</p>`)
	for _, p := range paragraphs {
		b.WriteString("<p>" + html.EscapeString(p) + "</p>")
	}
	if link != "" {
		esc := html.EscapeString(link)
		b.WriteString(`<p><a href="` + esc + `" style="display:inline-block;background:#e8590c;color:#ffffff;text-decoration:none;padding:10px 16px;border-radius:6px;font-weight:bold">` + html.EscapeString(linkLabel) + `</a></p>`)
		b.WriteString(`<p style="font-size:13px;color:#666">If the button does not work, copy this link into your browser:<br>` + esc + `</p>`)
	}
	b.WriteString(`</div>`)
	return b.String()
}

func buildEmail(to, subject string, paragraphs []string, linkLabel, link string) EmailMessage {
	text := strings.Join(paragraphs, "\n\n")
	if link != "" {
		text += "\n\n" + linkLabel + ":\n" + link
	}
	return EmailMessage{To: to, Subject: subject, Text: text + "\n", HTML: emailLayout(paragraphs, linkLabel, link)}
}

// Links put the token after "#" so it is never sent to a web server or
// written to an access log: the browser keeps the part after "#" to
// itself and the page reads it with JavaScript.
func (s *Server) appLink(path, token string) string {
	return s.AppURL + path + "#token=" + token
}

func (s *Server) verifyEmailMessage(to, username, token string) EmailMessage {
	return buildEmail(to, "Verify your email for KeyCount", []string{
		"Hi " + username + ",",
		"Please confirm this is your email address. The link works once and expires in 24 hours.",
		"If you did not create a KeyCount account, you can ignore this email.",
	}, "Verify my email", s.appLink("/verify-email", token))
}

func (s *Server) resetPasswordMessage(to, username, token string) EmailMessage {
	return buildEmail(to, "Reset your KeyCount password", []string{
		"Hi " + username + ",",
		"Someone asked to reset the password for this KeyCount account. The link works once and expires in 1 hour.",
		"If that was not you, ignore this email. Your password stays the same.",
	}, "Choose a new password", s.appLink("/reset-password", token))
}

func (s *Server) confirmEmailChangeMessage(to, username, token string) EmailMessage {
	return buildEmail(to, "Confirm your new email for KeyCount", []string{
		"Hi " + username + ",",
		"Confirm that you want to use this address for your KeyCount account. The link works once and expires in 1 hour.",
		"Your account keeps its current email until you confirm. If you did not ask for this, ignore this email.",
	}, "Use this email", s.appLink("/confirm-email-change", token))
}

func (s *Server) passwordChangedMessage(to, username string) EmailMessage {
	return buildEmail(to, "Your KeyCount password was changed", []string{
		"Hi " + username + ",",
		"The password for your KeyCount account was just changed, and every browser was signed out.",
		"If that was not you, reset your password now from the sign-in page with \"Forgot password?\", then check the devices listed in Settings.",
	}, "", "")
}

func (s *Server) emailChangeRequestedMessage(to, username, newEmail string) EmailMessage {
	return buildEmail(to, "A change of email was requested for your KeyCount account", []string{
		"Hi " + username + ",",
		"Someone signed in to your KeyCount account asked to change its email to " + newEmail + ". Nothing changes unless the link sent to that new address is opened.",
		"If that was not you, change your password now in Settings.",
	}, "", "")
}

func (s *Server) emailChangedMessage(to, username, newEmail string) EmailMessage {
	return buildEmail(to, "Your KeyCount email was changed", []string{
		"Hi " + username + ",",
		"The email for your KeyCount account is now " + newEmail + ". This address is no longer used to sign in.",
		"If that was not you, someone who knew your password made this change.",
	}, "", "")
}

func (s *Server) accountDeletedMessage(to, username string) EmailMessage {
	return buildEmail(to, "Your KeyCount account was deleted", []string{
		"Hi " + username + ",",
		"Your KeyCount account and everything stored for it on our server have been deleted. This cannot be undone.",
		"Data kept by the KeyCount app on your own computers was not touched. Uninstalling the app or deleting its data file removes that.",
	}, "", "")
}
