package mailer

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"
)

func TestNewMessage(t *testing.T) {
	body := "第一行\n.\n" + strings.Repeat("長", 500) + "\nlast = line"
	msg, err := NewMessage("小明 <a@example.com>", "b@example.com", "測試郵件", body)
	if err != nil {
		t.Fatal(err)
	}
	if msg.from != "a@example.com" || msg.to != "b@example.com" {
		t.Errorf("envelope = %q, %q", msg.from, msg.to)
	}
	for _, line := range strings.Split(string(msg.data), "\r\n") {
		if len(line) > 78 {
			t.Errorf("line too long (%d): %s", len(line), line)
		}
		if strings.ContainsFunc(line, func(r rune) bool { return r > 126 || r == '\n' }) {
			t.Errorf("not plain ASCII: %q", line)
		}
	}

	m, err := mail.ReadMessage(strings.NewReader(string(msg.data)))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil || subject != "測試郵件" {
		t.Errorf("subject = %q, %v", subject, err)
	}
	from, err := m.Header.AddressList("From")
	if err != nil || from[0].Name != "小明" || from[0].Address != "a@example.com" {
		t.Errorf("from = %v, %v", from, err)
	}
	if _, err := m.Header.Date(); err != nil {
		t.Errorf("date: %v", err)
	}
	if id := m.Header.Get("Message-ID"); !strings.HasSuffix(id, "@example.com>") {
		t.Errorf("message id = %q", id)
	}
	got, err := io.ReadAll(quotedprintable.NewReader(m.Body))
	if err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != body {
		t.Errorf("body = %q, %v", got, err)
	}
}

func TestNewMessageRejectsBadInput(t *testing.T) {
	for name, in := range map[string][3]string{
		"subject with line break": {"a@example.com", "b@example.com", "x\r\nBcc: c@example.com"},
		"sender with line break":  {"a@example.com\r\nBcc: c@example.com", "b@example.com", "x"},
		"bad sender":              {"nobody", "b@example.com", "x"},
		"two receivers":           {"a@example.com", "b@example.com,c@example.com", "x"},
	} {
		if _, err := NewMessage(in[0], in[1], in[2], "body"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

// fakeSMTP serves one connection and records what it received.
type fakeSMTP struct {
	port      int
	done      chan struct{}
	encrypted bool   // TLS was active when the message arrived
	auth      string // decoded AUTH PLAIN credentials
	data      string
	clientTLS *tls.Config
}

func startSMTP(t *testing.T, implicitTLS, startTLS bool) *fakeSMTP {
	t.Helper()
	// Borrow httptest's certificate, which is valid for 127.0.0.1.
	https := httptest.NewTLSServer(nil)
	https.Close()
	serverTLS := &tls.Config{Certificates: https.TLS.Certificates}
	roots := x509.NewCertPool()
	roots.AddCert(https.Certificate())

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	s := &fakeSMTP{port: ln.Addr().(*net.TCPAddr).Port, done: make(chan struct{}), clientTLS: &tls.Config{RootCAs: roots}}

	go func() {
		defer close(s.done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { conn.Close() }()
		encrypted := implicitTLS
		if implicitTLS {
			conn = tls.Server(conn, serverTLS)
		}
		r := bufio.NewReader(conn)
		reply := func(s string) { _, _ = io.WriteString(conn, s+"\r\n") }
		reply("220 fake")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"):
				reply("250-fake")
				if startTLS && !encrypted {
					reply("250-STARTTLS")
				}
				reply("250 AUTH PLAIN")
			case cmd == "STARTTLS":
				reply("220 go")
				conn = tls.Server(conn, serverTLS)
				r, encrypted = bufio.NewReader(conn), true
			case strings.HasPrefix(cmd, "AUTH PLAIN "):
				b, _ := base64.StdEncoding.DecodeString(strings.Fields(line)[2])
				s.auth = strings.ReplaceAll(string(b), "\x00", "|")
				reply("235 ok")
			case cmd == "DATA":
				reply("354 go")
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if line == ".\r\n" {
						break
					}
					s.data += line
				}
				s.encrypted = encrypted
				reply("250 ok")
			case cmd == "QUIT":
				reply("221 bye")
				return
			default:
				reply("250 ok")
			}
		}
	}()
	return s
}

func TestSend(t *testing.T) {
	msg, err := NewMessage("a@example.com", "b@example.com", "hi", "body")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name                         string
		implicitTLS, offers, require bool
		user                         string
		wantErr, wantEncrypted       bool
		wantAuth                     string
	}{
		{name: "plain without login"},
		{name: "implicit TLS", implicitTLS: true, user: "u", wantEncrypted: true, wantAuth: "|u|p"},
		{name: "implicit TLS ignores use_starttls", implicitTLS: true, require: true, wantEncrypted: true},
		{name: "STARTTLS required", offers: true, require: true, user: "u", wantEncrypted: true, wantAuth: "|u|p"},
		{name: "STARTTLS used when offered", offers: true, wantEncrypted: true},
		{name: "STARTTLS required but missing", require: true, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := startSMTP(t, tt.implicitTLS, tt.offers)
			err := Server{
				Host: "127.0.0.1", Port: fake.port, User: tt.user, Password: "p",
				ImplicitTLS: tt.implicitTLS, RequireStartTLS: tt.require, TLSConfig: fake.clientTLS,
			}.Send(msg)
			<-fake.done
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if fake.data != "" {
					t.Error("message was sent anyway")
				}
				return
			}
			if fake.data == "" || fake.encrypted != tt.wantEncrypted || fake.auth != tt.wantAuth {
				t.Errorf("encrypted = %v, auth = %q, data = %q", fake.encrypted, fake.auth, fake.data)
			}
		})
	}
}

func TestSendRejectsUntrustedCertificate(t *testing.T) {
	msg, err := NewMessage("a@example.com", "b@example.com", "hi", "body")
	if err != nil {
		t.Fatal(err)
	}
	fake := startSMTP(t, false, true)
	if err := (Server{Host: "127.0.0.1", Port: fake.port}).Send(msg); err == nil {
		t.Error("want a certificate error")
	}
}
