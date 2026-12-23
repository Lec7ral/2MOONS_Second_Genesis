// Package mail implementa el envío de correo del original (Mail.class.php)
// usando solo net/smtp y crypto/tls de la biblioteca estándar.
package mail

import (
	"crypto/tls"
	"log"
	"net"
	"net/smtp"
	"strconv"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
)

// Send envía un correo simple usando la configuración SMTP del admin. Si no
// hay servidor configurado (desarrollo), registra el mensaje en el log.
func Send(s config.Settings, to, subject, body string) error {
	from := s.SMTPSendmail
	if from == "" || from == "noreply@2moons.local" && s.SMTPHost == "" {
		log.Printf("[mail dev] Para: %s · Asunto: %s · %s", to, subject, body)
		return nil
	}
	if s.SMTPHost == "" {
		log.Printf("[mail] sin smtp_host configurado; Mensaje para %s: %s", to, body)
		return nil
	}
	addr := net.JoinHostPort(s.SMTPHost, strconv.Itoa(s.SMTPPort))
	msg := "From: " + from + "\r\nTo: " + to + "\r\nSubject: " + subject + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body
	var auth smtp.Auth
	if s.SMTPUser != "" {
		auth = smtp.PlainAuth("", s.SMTPUser, s.SMTPPass, s.SMTPHost)
	}
	if s.SMTPSSL == "tls" || s.SMTPSSL == "ssl" {
		var c *smtp.Client
		if s.SMTPSSL == "ssl" {
			tlsCfg := &tls.Config{ServerName: s.SMTPHost, MinVersion: tls.VersionTLS12}
			conn, err := tls.Dial("tcp", addr, tlsCfg)
			if err != nil {
				return err
			}
			c, err = smtp.NewClient(conn, s.SMTPHost)
			if err != nil {
				conn.Close()
				return err
			}
		} else {
			conn, err := net.Dial("tcp", addr)
			if err != nil {
				return err
			}
			c, err = smtp.NewClient(conn, s.SMTPHost)
			if err != nil {
				conn.Close()
				return err
			}
			if err := c.StartTLS(&tls.Config{ServerName: s.SMTPHost, MinVersion: tls.VersionTLS12}); err != nil {
				c.Close()
				return err
			}
		}
		defer c.Close()
		if auth != nil {
			if err := c.Auth(auth); err != nil {
				return err
			}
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
		if _, err := w.Write([]byte(msg)); err != nil {
			return err
		}
		return w.Close()
	}
	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
}

// IsConfigured indica si hay SMTP real disponible.
func IsConfigured(s config.Settings) bool {
	return strings.TrimSpace(s.SMTPHost) != ""
}
