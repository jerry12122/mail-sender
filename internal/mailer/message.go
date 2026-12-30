// Package mailer builds plain-text emails and sends them over SMTP.
package mailer

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"time"
)

// Message is an email that is ready to send.
type Message struct {
	from, to string // bare addresses for the SMTP envelope
	data     []byte
}

// NewMessage builds a UTF-8 plain-text email. Addresses may include a name,
// as in "Name <user@example.com>".
func NewMessage(from, to, subject, body string) (*Message, error) {
	sender, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("invalid sender address %q: %w", from, err)
	}
	receiver, err := mail.ParseAddress(to)
	if err != nil {
		return nil, fmt.Errorf("invalid receiver address %q: %w", to, err)
	}
	// A line break would let the subject add headers such as Bcc.
	if strings.ContainsAny(subject, "\r\n") {
		return nil, errors.New("subject must not contain line breaks")
	}
	domain := sender.Address[strings.LastIndex(sender.Address, "@")+1:]

	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", sender)
	fmt.Fprintf(&b, "To: %s\r\n", receiver)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.BEncoding.Encode("UTF-8", subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", rand.Text(), domain)
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

	w := quotedprintable.NewWriter(&b)
	if _, err := w.Write([]byte(body)); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return &Message{from: sender.Address, to: receiver.Address, data: b.Bytes()}, nil
}
