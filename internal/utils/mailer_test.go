package utils

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// smtpServer points the mailer at a local server and returns its listener.
func smtpServer(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	for k, v := range map[string]string{"SMTP_HOST": host, "SMTP_PORT": port, "SMTP_USER": "u",
		"SMTP_PASS": "p", "SMTP_FROM": "kode@example.com"} {
		t.Setenv(k, v)
	}
	return ln
}

func TestSendCode(t *testing.T) {
	ln := smtpServer(t)
	got := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		say := func(s string) { conn.Write([]byte(s + "\r\n")) }
		say("220 test")
		var all strings.Builder
		inData := false
		for lines := bufio.NewScanner(conn); lines.Scan(); {
			line := lines.Text()
			all.WriteString(line + "\n")
			switch {
			case inData:
				if line == "." {
					inData = false
					say("250 ok")
				}
			case strings.HasPrefix(line, "EHLO"):
				say("250-test\r\n250 AUTH PLAIN")
			case strings.HasPrefix(line, "AUTH"):
				say("235 ok")
			case line == "DATA":
				inData = true
				say("354 go")
			case line == "QUIT":
				say("221 bye")
				got <- all.String()
				return
			default:
				say("250 ok")
			}
		}
	}()
	if err := SendCode("rani@example.com", "123456", CodeForReset); err != nil {
		t.Fatal(err)
	}
	mail := <-got
	for _, want := range []string{"MAIL FROM:<kode@example.com>", "RCPT TO:<rani@example.com>", "Kode kamu: 123456"} {
		if !strings.Contains(mail, want) {
			t.Errorf("missing %q in:\n%s", want, mail)
		}
	}
}

func TestSendCodeGivesUpOnSilentServer(t *testing.T) {
	smtpServer(t) // accepts connections but never answers
	old := smtpTimeout
	smtpTimeout = 200 * time.Millisecond
	t.Cleanup(func() { smtpTimeout = old })
	start := time.Now()
	if err := SendCode("rani@example.com", "123456", CodeForReset); err == nil {
		t.Fatal("no error")
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("took %v", took)
	}
}
