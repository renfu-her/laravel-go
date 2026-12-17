// Package mail provides the SMTP transport registered as the "smtp"
// mailer, so Laravel-style MAIL_* settings (MAIL_HOST, MAIL_PORT,
// MAIL_SCHEME, MAIL_USERNAME, MAIL_PASSWORD) work: the framework's
// built-in mailers are only log, resend, ses, and failover.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/mail"
)

// SMTPTransport delivers mail through an SMTP server. Scheme "tls"/"ssl"
// (or port 465) uses implicit TLS; otherwise STARTTLS is used when the
// server offers it, which covers port 587 (scheme "smtp").
type SMTPTransport struct {
	Host     string
	Port     int
	Scheme   string
	Username string
	Password string
	Timeout  time.Duration
}

// NewSMTP builds a transport from MAIL_* env values.
func NewSMTP(env *config.Env) *SMTPTransport {
	port := env.Int("MAIL_PORT", 587)
	scheme := strings.ToLower(strings.TrimSpace(env.String("MAIL_SCHEME", "smtp")))
	return &SMTPTransport{
		Host:     strings.TrimSpace(env.String("MAIL_HOST", "")),
		Port:     port,
		Scheme:   scheme,
		Username: env.String("MAIL_USERNAME", ""),
		Password: env.String("MAIL_PASSWORD", ""),
		Timeout:  20 * time.Second,
	}
}

func (t *SMTPTransport) implicitTLS() bool {
	scheme := strings.ToLower(t.Scheme)
	return scheme == "tls" || scheme == "ssl" || scheme == "smtps" || t.Port == 465
}

func (t *SMTPTransport) addr() string {
	return net.JoinHostPort(t.Host, strconv.Itoa(t.Port))
}

// Send delivers one rendered email. It returns an error when the server
// is unreachable, rejects a recipient, or refuses authentication; the
// caller decides how to surface that.
func (t *SMTPTransport) Send(ctx context.Context, email *mail.Email) error {
	if t.Host == "" {
		return fmt.Errorf("mail: SMTP host is not configured (set MAIL_HOST)")
	}
	timeout := t.Timeout
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	hostOnly := t.Host

	var conn net.Conn
	var err error
	dialer := &net.Dialer{Timeout: timeout}
	if t.implicitTLS() {
		tlsCfg := &tls.Config{ServerName: hostOnly, MinVersion: tls.VersionTLS12}
		conn, err = tls.DialWithDialer(dialer, "tcp", t.addr(), tlsCfg)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", t.addr())
	}
	if err != nil {
		return fmt.Errorf("mail: dial %s: %w", t.addr(), err)
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	defer conn.Close()

	client, err := smtp.NewClient(conn, hostOnly)
	if err != nil {
		return fmt.Errorf("mail: connect %s: %w", t.addr(), err)
	}
	defer client.Close()

	if !t.implicitTLS() {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: hostOnly, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("mail: starttls %s: %w", hostOnly, err)
			}
		}
	}

	if t.Username != "" {
		auth := smtp.PlainAuth("", t.Username, t.Password, hostOnly)
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("mail: authenticate as %q: %w", t.Username, err)
			}
		} else if state, ok := client.TLSConnectionState(); !ok || !state.HandshakeComplete {
			// PlainAuth refuses non-TLS servers; without AUTH advertised
			// there is nothing to authenticate against.
			return fmt.Errorf("mail: %s does not offer AUTH and is not TLS", hostOnly)
		}
	}

	from := email.From.Email
	if from == "" {
		return fmt.Errorf("mail: missing sender address")
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("mail: mail from %q: %w", from, err)
	}
	recipients := make([]string, 0, len(email.To)+len(email.CC)+len(email.BCC))
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, a := range list {
			recipients = append(recipients, a.Email)
		}
	}
	if len(recipients) == 0 {
		return fmt.Errorf("mail: missing recipients")
	}
	for _, rcpt := range recipients {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("mail: rcpt %q: %w", rcpt, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("mail: data: %w", err)
	}
	if _, err := w.Write(messageBytes(email)); err != nil {
		_ = w.Close()
		return fmt.Errorf("mail: write message: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mail: finish message: %w", err)
	}
	_ = client.Quit()
	return nil
}

// messageBytes renders the full RFC 5322 message: HTML with a generated
// plain-text alternative when both bodies exist, otherwise whichever
// body the email carries.
func messageBytes(email *mail.Email) []byte {
	var b bytes.Buffer
	to := make([]string, 0, len(email.To))
	for _, a := range email.To {
		to = append(to, a.String())
	}
	b.WriteString("From: " + email.From.String() + "\r\n")
	if len(to) > 0 {
		b.WriteString("To: " + strings.Join(to, ", ") + "\r\n")
	}
	var cc []string
	for _, a := range email.CC {
		cc = append(cc, a.String())
	}
	if len(cc) > 0 {
		b.WriteString("Cc: " + strings.Join(cc, ", ") + "\r\n")
	}
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", email.Subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	for k, v := range email.Headers {
		b.WriteString(k + ": " + v + "\r\n")
	}

	if email.HTML != "" && email.Text != "" {
		boundary := "huhu-" + randomBoundary()
		b.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
		writePart(&b, boundary, "text/plain; charset=utf-8", email.Text)
		writePart(&b, boundary, "text/html; charset=utf-8", email.HTML)
		b.WriteString("--" + boundary + "--\r\n")
		return b.Bytes()
	}
	if email.HTML != "" {
		b.WriteString("Content-Type: text/html; charset=utf-8\r\n\r\n")
		b.WriteString(email.HTML)
		return b.Bytes()
	}
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
	b.WriteString(email.Text)
	return b.Bytes()
}

func writePart(b *bytes.Buffer, boundary, contentType, body string) {
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: " + contentType + "\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	for len(encoded) > 76 {
		b.WriteString(encoded[:76] + "\r\n")
		encoded = encoded[76:]
	}
	b.WriteString(encoded + "\r\n")
}

func randomBoundary() string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "boundary"
	}
	return base64.RawURLEncoding.EncodeToString(raw[:])
}
