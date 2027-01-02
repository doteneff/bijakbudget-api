package utils

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
)

// CodePurpose is what an emailed code is for, and picks the wording of the email.
type CodePurpose int

const (
	CodeForReset CodePurpose = iota
	CodeForRegister
)

// codeCopy is the wording of one code email. Subject goes into a header, so keep it plain ASCII.
type codeCopy struct{ Subject, Title, Intro, NotYou string }

var codeCopies = map[CodePurpose]codeCopy{
	CodeForReset: {
		Subject: "Kode reset kata sandi BijakBudget",
		Title:   "Buat kata sandi baru",
		Intro:   "Masukkan kode ini di BijakBudget untuk mengganti kata sandi kamu.",
		NotYou:  "Kalau kamu tidak memintanya, abaikan email ini. Kata sandi kamu tidak berubah.",
	},
	CodeForRegister: {
		Subject: "Kode pendaftaran BijakBudget",
		Title:   "Konfirmasi email kamu",
		Intro:   "Masukkan kode ini di BijakBudget untuk menyelesaikan pendaftaran.",
		NotYou:  "Kalau kamu tidak mendaftar, abaikan email ini.",
	},
}

//go:embed code_email.html
var codeEmailHTML string

var codeEmailTemplate = template.Must(template.New("code_email").Parse(codeEmailHTML))

// codeMessage builds the whole email, headers included, as plain text with an HTML alternative.
func codeMessage(from, to, code string, purpose CodePurpose) ([]byte, error) {
	words, ok := codeCopies[purpose]
	if !ok {
		return nil, fmt.Errorf("no email wording for code purpose %d", purpose)
	}
	text := fmt.Sprintf("%s\r\n\r\n%s\r\n\r\nKode kamu: %s\r\nBerlaku 10 menit.\r\n\r\n"+
		"Jangan berikan kode ini ke siapa pun. %s\r\n", words.Title, words.Intro, code, words.NotYou)
	var html bytes.Buffer
	if err := codeEmailTemplate.Execute(&html, struct {
		codeCopy
		Code string
	}{words, code}); err != nil {
		return nil, err
	}

	var body bytes.Buffer
	parts := multipart.NewWriter(&body)
	// Mail apps show the last part they support, so HTML goes second.
	for _, p := range []struct {
		kind    string
		content []byte
	}{{"text/plain", []byte(text)}, {"text/html", html.Bytes()}} {
		w, err := parts.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {p.kind + "; charset=utf-8"},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		qp := quotedprintable.NewWriter(w)
		if _, err := qp.Write(p.content); err != nil {
			return nil, err
		}
		if err := qp.Close(); err != nil {
			return nil, err
		}
	}
	if err := parts.Close(); err != nil {
		return nil, err
	}
	head := fmt.Sprintf("From: BijakBudget <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: multipart/alternative; boundary=%q\r\n\r\n", from, to, words.Subject, parts.Boundary())
	return append([]byte(head), body.Bytes()...), nil
}
