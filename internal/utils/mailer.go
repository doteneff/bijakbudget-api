package utils

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"os"
	"time"
)

// smtpTimeout keeps a mail server that does not answer, such as one behind a blocked port, from
// holding the request until the app gives up without a message.
var smtpTimeout = 20 * time.Second

// SendCode emails a one-time code. With no SMTP server, OTP_DEV_LOG=true prints it instead.
// The address must already have been validated, since it goes into a message header.
func SendCode(to, code string) error {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		if os.Getenv("OTP_DEV_LOG") == "true" {
			log.Printf("[dev] email code for %s: %s", to, code)
			return nil
		}
		return errors.New("SMTP_HOST is not set")
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	user, from := os.Getenv("SMTP_USER"), os.Getenv("SMTP_FROM")
	if from == "" {
		from = user
	}
	msg := fmt.Sprintf("From: BijakBudget <%s>\r\nTo: %s\r\nSubject: Kode BijakBudget\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\n\r\nKode kamu: %s\r\nBerlaku 10 menit. Jangan berikan kode ini ke siapa pun.\r\n", from, to, code)
	return sendMail(host, port, smtp.PlainAuth("", user, os.Getenv("SMTP_PASS"), host), from, to, []byte(msg))
}

// sendMail is smtp.SendMail with a time limit.
func sendMail(host, port string, auth smtp.Auth, from, to string, msg []byte) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), smtpTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(smtpTimeout)); err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if err := c.Auth(auth); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	// The server accepts or refuses the message here. A failure to say goodbye does not matter.
	if err := w.Close(); err != nil {
		return err
	}
	_ = c.Quit()
	return nil
}
