package mailer

import (
	"crypto/tls"
	"errors"
	"net"
	"net/smtp"
	"strconv"
	"time"
)

const (
	dialTimeout = 30 * time.Second
	// sendTimeout covers the whole conversation. Some servers delay their
	// greeting on purpose, so keep it generous.
	sendTimeout = 2 * time.Minute
)

// Server describes how to reach and log in to an SMTP server.
type Server struct {
	Host            string
	Port            int
	User            string // empty skips authentication
	Password        string
	ImplicitTLS     bool        // TLS from the first byte, as on port 465
	RequireStartTLS bool        // fail instead of sending unencrypted
	TLSConfig       *tls.Config // nil means system defaults
}

// Send delivers msg over a new connection.
func (s Server) Send(msg *Message) error {
	tlsConfig := s.TLSConfig.Clone()
	if tlsConfig == nil {
		tlsConfig = &tls.Config{}
	}
	tlsConfig.ServerName = s.Host

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(s.Host, strconv.Itoa(s.Port)), dialTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(sendTimeout)); err != nil {
		return err
	}
	if s.ImplicitTLS {
		conn = tls.Client(conn, tlsConfig)
	}

	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		return err
	}
	defer c.Close()

	if !s.ImplicitTLS {
		// Encrypt whenever the server offers it, even if not required.
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else if s.RequireStartTLS {
			return errors.New("server does not support STARTTLS")
		}
	}
	if s.User != "" {
		// PlainAuth refuses to send the password over an unencrypted
		// connection, except to localhost.
		if err := c.Auth(smtp.PlainAuth("", s.User, s.Password, s.Host)); err != nil {
			return err
		}
	}

	if err := c.Mail(msg.from); err != nil {
		return err
	}
	if err := c.Rcpt(msg.to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg.data); err != nil {
		return err
	}
	// The server accepts or rejects the message here.
	if err := w.Close(); err != nil {
		return err
	}
	// Already accepted: a failed QUIT must not be reported as a failed send.
	_ = c.Quit()
	return nil
}
