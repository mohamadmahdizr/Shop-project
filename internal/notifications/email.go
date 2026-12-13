package notifications

import (
	"fmt"
	"net"
	"net/smtp"
	"strconv"
)

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type SimpleEmail struct {
	To      string
	Subject string
	Body    string
}

type EmailNotifier struct {
	config *SMTPConfig
}

func NewEmailNotifier(config *SMTPConfig) *EmailNotifier {
	return &EmailNotifier{config: config}
}

func (en *EmailNotifier) SendSimpleEmail(email *SimpleEmail) error {
	addr := net.JoinHostPort(en.config.Host, strconv.Itoa(en.config.Port))

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()
	client, err := smtp.NewClient(conn, en.config.Host)
	if err != nil {
		return err
	}
	defer func() {
		_ = client.Close()
	}()
	if en.config.Username != "" || en.config.Password != "" {
		aut := smtp.PlainAuth("", en.config.Username, en.config.Password, en.config.Host)
		if err := client.Auth(aut); err != nil {
			return err
		}
	}
	if err := client.Mail(en.config.From); err != nil {
		return err
	}
	if err := client.Rcpt(email.To); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	defer func() {
		_ = w.Close()
	}()
	msg := fmt.Sprintf("From : %s\r\n To: %s\r\nSubject: %s\r\n\r\n%s\r\n", en.config.From, email.To, email.Subject, email.Body)
	_, err = w.Write([]byte(msg))
	if err != nil {
		return err
	}
	return w.Close()
}

func (en *EmailNotifier) SendLoginNotification(userEmail, userName string) error {
	email := &SimpleEmail{
		To:      userEmail,
		Subject: "Login Notification",
		Body: fmt.Sprintf(`Hello %s!,
			\r\nYou have Successfully Logged In!
			if this was not you please contact our support team
			Best Regards Rest API Shop Team`, userName),
	}
	return en.SendSimpleEmail(email)
}
