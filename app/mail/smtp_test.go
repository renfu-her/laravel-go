package mail

import (
	"bufio"
	"context"
	"encoding/base64"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"
)

// fakeSMTP is a minimal plain-text SMTP server: it records the envelope
// and DATA payload so tests can assert what would be sent to Mailtrap.
type fakeSMTP struct {
	addr string
	data strings.Builder
	from string
	rcpt []string
}

func startFakeSMTP(t *testing.T) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	f := &fakeSMTP{addr: ln.Addr().String()}
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		io_write := func(s string) { _, _ = conn.Write([]byte(s)) }
		io_write("220 fake ESMTP\r\n")
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			trimmed := strings.TrimSpace(line)
			if inData {
				if trimmed == "." {
					inData = false
					io_write("250 ok\r\n")
					continue
				}
				f.data.WriteString(line)
				continue
			}
			upper := strings.ToUpper(trimmed)
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				io_write("250-fake\r\n250 8BITMIME\r\n")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				f.from = trimmed
				io_write("250 ok\r\n")
			case strings.HasPrefix(upper, "RCPT TO:"):
				f.rcpt = append(f.rcpt, trimmed)
				io_write("250 ok\r\n")
			case upper == "DATA":
				inData = true
				io_write("354 go ahead\r\n")
			case upper == "QUIT":
				io_write("221 bye\r\n")
				return
			default:
				io_write("250 ok\r\n")
			}
		}
	}()
	return f
}

func (f *fakeSMTP) hostPort() (string, int) {
	host, portStr, _ := net.SplitHostPort(f.addr)
	port, _ := strconv.Atoi(portStr)
	return host, port
}

func TestSMTPTransportDelivers(t *testing.T) {
	fake := startFakeSMTP(t)
	host, port := fake.hostPort()

	tr := &SMTPTransport{Host: host, Port: port, Timeout: 5 * time.Second}
	email := &mail.Email{
		From:    mail.Addr("no-reply@ai-tracks.com", "呼呼鍋物"),
		To:      []mail.Address{mail.Addr("ming@example.com", "王小明")},
		Subject: "驗證你的電子信箱｜呼呼鍋物",
		Text:    "請點連結驗證：https://example.com/email/verify/1/abc",
		HTML:    "<p>請點連結驗證</p>",
	}
	if err := tr.Send(context.Background(), email); err != nil {
		t.Fatalf("send: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for fake.data.Len() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	body := fake.data.String()
	for _, want := range []string{"ming@example.com", "multipart/alternative"} {
		if !strings.Contains(body, want) {
			t.Errorf("message missing %q:\n%s", want, body)
		}
	}
	// Parts are base64; the decoded text part must carry the link.
	decoded, err := decodeParts(body)
	if err != nil {
		t.Fatalf("decode parts: %v\n%s", err, body)
	}
	if !strings.Contains(decoded, "/email/verify/1/abc") {
		t.Errorf("decoded body missing link:\n%s", decoded)
	}
	if !strings.Contains(fake.from, "no-reply@ai-tracks.com") {
		t.Errorf("envelope from = %q", fake.from)
	}
	if len(fake.rcpt) != 1 || !strings.Contains(fake.rcpt[0], "ming@example.com") {
		t.Errorf("envelope rcpt = %v", fake.rcpt)
	}
}

// decodeParts joins every base64 part body in a captured message.
func decodeParts(message string) (string, error) {
	var out strings.Builder
	lines := strings.Split(message, "\r\n")
	inPart := false
	var b64 strings.Builder
	flush := func() error {
		if b64.Len() == 0 {
			return nil
		}
		raw, err := base64.StdEncoding.DecodeString(b64.String())
		if err != nil {
			return err
		}
		out.Write(raw)
		b64.Reset()
		return nil
	}
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "Content-Transfer-Encoding: base64"):
			inPart = true
		case strings.HasPrefix(line, "--"):
			if err := flush(); err != nil {
				return "", err
			}
			inPart = false
		case inPart && line != "":
			b64.WriteString(line)
		}
	}
	if err := flush(); err != nil {
		return "", err
	}
	return out.String(), nil
}

func TestSMTPTransportRequiresHost(t *testing.T) {
	tr := &SMTPTransport{}
	err := tr.Send(context.Background(), &mail.Email{
		From:    mail.Addr("no-reply@ai-tracks.com"),
		To:      []mail.Address{mail.Addr("ming@example.com")},
		Subject: "hi",
		Text:    "body",
	})
	if err == nil {
		t.Fatal("want error when MAIL_HOST is empty")
	}
}

func TestMessageBytesPlainOnly(t *testing.T) {
	email := &mail.Email{
		From:    mail.Addr("no-reply@ai-tracks.com"),
		To:      []mail.Address{mail.Addr("ming@example.com")},
		Subject: "重設你的密碼",
		Text:    "plain body",
	}
	got := string(messageBytes(email))
	if !strings.Contains(got, "text/plain; charset=utf-8") || !strings.Contains(got, "plain body") {
		t.Errorf("unexpected message:\n%s", got)
	}
	if strings.Contains(got, "multipart") {
		t.Errorf("plain-only message must not be multipart:\n%s", got)
	}
}
