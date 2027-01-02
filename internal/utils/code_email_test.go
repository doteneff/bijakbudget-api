package utils

import (
	"bytes"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/mail"
	"os"
	"strings"
	"testing"
)

// readCodeEmail parses a message the way a mail app does and returns its text and HTML parts.
func readCodeEmail(t *testing.T, raw []byte) (head mail.Header, text, html string) {
	t.Helper()
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	kind, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || kind != "multipart/alternative" {
		t.Fatalf("content type %q: %v", kind, err)
	}
	var bodies []string
	r := multipart.NewReader(msg.Body, params["boundary"])
	for _, want := range []string{"text/plain; charset=utf-8", "text/html; charset=utf-8"} {
		p, err := r.NextPart() // also decodes quoted-printable
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Header.Get("Content-Type"); got != want {
			t.Errorf("part is %q, want %q", got, want)
		}
		b, err := io.ReadAll(p)
		if err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, string(b))
	}
	if _, err := r.NextPart(); err != io.EOF {
		t.Errorf("unexpected extra part: %v", err)
	}
	return msg.Header, bodies[0], bodies[1]
}

func TestCodeMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		purpose                CodePurpose
		subject, title, notYou string
	}{
		"reset": {CodeForReset, "Kode reset kata sandi BijakBudget", "Buat kata sandi baru",
			"Kata sandi kamu tidak berubah."},
		"register": {CodeForRegister, "Kode pendaftaran BijakBudget", "Konfirmasi email kamu",
			"Kalau kamu tidak mendaftar, abaikan email ini."},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := codeMessage("kode@example.com", "rani@example.com", "012345", tc.purpose)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(string(raw), "\r\n") {
				if len(line) > 998 || strings.Contains(line, "\n") {
					t.Errorf("line breaks the mail format: %q", line)
				}
			}
			head, text, html := readCodeEmail(t, raw)
			if got := head.Get("Subject"); got != tc.subject {
				t.Errorf("subject %q", got)
			}
			if got := head.Get("To"); got != "rani@example.com" {
				t.Errorf("to %q", got)
			}
			if got := head.Get("From"); got != "BijakBudget <kode@example.com>" {
				t.Errorf("from %q", got)
			}
			for part, body := range map[string]string{"text": text, "html": html} {
				for _, want := range []string{"012345", tc.title, tc.notYou, "Berlaku 10 menit", "Jangan berikan kode ini ke siapa pun."} {
					if !strings.Contains(body, want) {
						t.Errorf("%s part misses %q:\n%s", part, want, body)
					}
				}
			}
			if strings.Contains(text, "<") {
				t.Errorf("markup in the text part:\n%s", text)
			}
		})
	}
}

func TestCodeMessageUnknownPurpose(t *testing.T) {
	if _, err := codeMessage("a@example.com", "b@example.com", "123456", CodePurpose(99)); err == nil {
		t.Fatal("no error")
	}
}

func TestSendCodeLogsOnlyWithoutServer(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	t.Setenv("OTP_DEV_LOG", "true")

	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("SMTP_PORT", "1")
	if err := SendCode("rani@example.com", "123456", CodeForReset); err == nil {
		t.Error("no error from a server that is not there")
	}
	if strings.Contains(out.String(), "123456") {
		t.Errorf("code logged although a server is set: %s", out.String())
	}

	t.Setenv("SMTP_HOST", "")
	if err := SendCode("rani@example.com", "123456", CodeForReset); err != nil {
		t.Error(err)
	}
	if !strings.Contains(out.String(), "123456") {
		t.Error("code not logged for development")
	}
}
