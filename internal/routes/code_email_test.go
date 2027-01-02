package routes

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// mailServer points the API at a local mail server and returns the subject of each email it gets.
func mailServer(t *testing.T) <-chan string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	t.Setenv("SMTP_HOST", host)
	t.Setenv("SMTP_PORT", port)
	subjects := make(chan string, 10)
	serve := func(conn net.Conn) {
		defer conn.Close()
		say := func(s string) { fmt.Fprint(conn, s+"\r\n") }
		say("220 test")
		inData := false
		for lines := bufio.NewScanner(conn); lines.Scan(); {
			line := lines.Text()
			subject, isSubject := strings.CutPrefix(line, "Subject: ")
			switch {
			case inData && isSubject:
				subjects <- subject
			case inData && line == ".":
				inData = false
				say("250 ok")
			case inData:
			case strings.HasPrefix(line, "EHLO"):
				say("250-test\r\n250 AUTH PLAIN")
			case strings.HasPrefix(line, "AUTH"):
				say("235 ok")
			case line == "DATA":
				inData = true
				say("354 go")
			default:
				say("250 ok")
			}
		}
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go serve(conn)
		}
	}()
	return subjects
}

func TestCodeEmailSaysWhatItIsFor(t *testing.T) {
	anon := client{t: t, router: testRouter(t)}
	subjects := mailServer(t)
	run := time.Now().UnixNano()
	for path, want := range map[string]string{
		"/auth/register/code": "Kode pendaftaran BijakBudget",
		"/auth/otp/request":   "Kode reset kata sandi BijakBudget",
	} {
		email := fmt.Sprintf("m%d%d@example.com", len(path), run)
		anon.call("POST", path, obj{"email": email}, 204)
		if got := <-subjects; got != want {
			t.Errorf("%s sent %q, want %q", path, got, want)
		}
		if strings.Contains(mailbox.String(), email) {
			t.Errorf("%s logged the code although a mail server is set", path)
		}
	}
}
