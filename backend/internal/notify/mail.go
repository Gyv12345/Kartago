// Package notify sends transactional email (lead alerts, AI replies)
// through a plain SMTP account. Both implicit TLS (port 465) and
// STARTTLS (587/25) are supported; unconfigured SMTP makes Send a no-op
// so storefront flows never break on a fresh deployment.
package notify

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
)

// SMTP holds one mail account.
type SMTP struct {
	Host string // e.g. smtp.fastmail.com
	Port int    // 465 implicit TLS, 587/25 STARTTLS
	User string
	Pass string
	From string // envelope sender + From header
}

// Available reports whether mail can possibly be sent.
func (c SMTP) Available() bool {
	return c.Host != "" && c.Port != 0 && c.From != ""
}

// Send delivers a text email to "to". Auth is skipped when User is empty.
func (c SMTP) Send(to, subject, body string) error {
	if !c.Available() {
		return fmt.Errorf("notify: smtp not configured")
	}
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))

	from := c.From
	header := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	host, _, _ := net.SplitHostPort(addr)

	send := func(client *smtp.Client) error {
		auth := smtp.PlainAuth("", c.User, c.Pass, c.Host)
		if c.User != "" {
			if ok, _ := client.Extension("AUTH"); ok {
				if err := client.Auth(auth); err != nil {
					return fmt.Errorf("smtp auth: %w", err)
				}
			}
		}
		if err := client.Mail(from); err != nil {
			return fmt.Errorf("smtp mail from: %w", err)
		}
		if err := client.Rcpt(to); err != nil {
			return fmt.Errorf("smtp rcpt: %w", err)
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(header)); err != nil {
			return err
		}
		return w.Close()
	}

	if c.Port == 465 {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
		if err != nil {
			return fmt.Errorf("smtp tls dial: %w", err)
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer client.Close()
		return send(client)
	}

	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}
	return send(client)
}
