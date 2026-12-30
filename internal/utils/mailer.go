package utils

import (
	"errors"
	"fmt"
	"log"
	"net/smtp"
	"os"
)

// SendLoginCode emails a one-time code. With no SMTP server, OTP_DEV_LOG=true prints it instead.
// The address must already have been validated, since it goes into a message header.
func SendLoginCode(to, code string) error {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		if os.Getenv("OTP_DEV_LOG") == "true" {
			log.Printf("[dev] login code for %s: %s", to, code)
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
	return smtp.SendMail(host+":"+port, smtp.PlainAuth("", user, os.Getenv("SMTP_PASS"), host), from, []string{to}, []byte(msg))
}
