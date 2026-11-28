package email

import (
	"bytes"
	"crypto/tls"
	"embed"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"text/template"
	"time"

	"github.com/davidkuda/bellevue/internal/i18n"
	"github.com/davidkuda/bellevue/internal/models"
	"github.com/davidkuda/bellevue/internal/viewmodels"
)

//go:embed email.tmpl email.txt.tmpl email.html.tmpl
var emailTemplateFiles embed.FS

func Send(
	cfg EmailConfig,
	user *models.User,
	invoice *models.InvoiceV2,
	viewInvoice *viewmodels.Invoice,
	language string,
) error {
	body, subject, err := render(cfg, user, invoice, viewInvoice, language)
	if err != nil {
		return err
	}

	em := email{
		from:    cfg.SMTP.User,
		to:      []string{user.Email},
		subject: subject,
		body:    body,
	}

	if err := sendViaImplicitTLS(cfg, em); err != nil {
		return fmt.Errorf("could not send email: %v", err)
	}

	return nil
}

func render(
	cfg EmailConfig,
	user *models.User,
	invoice *models.InvoiceV2,
	viewInvoice *viewmodels.Invoice,
	language string,
) ([]byte, string, error) {
	files := []string{
		"email.tmpl",
		"email.txt.tmpl",
		"email.html.tmpl",
	}

	translator := i18n.New(language)
	funcs := template.FuncMap{
		"fmtCHF":  formatCurrency,
		"fmtDate": formatDate,
		"t":       translator.T,
		"dbt":     translator.DB,
	}

	tmpl := template.New("email").Funcs(funcs)
	t, err := tmpl.ParseFS(emailTemplateFiles, files...)
	if err != nil {
		return nil, "", fmt.Errorf("parse email templates: %w", err)
	}

	data := newTemplateData(
		cfg, user, invoice, viewInvoice, translator,
	)

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "email", data); err != nil {
		return nil, "", fmt.Errorf("could not execute template: %v", err)
	}

	return buf.Bytes(), data.Subject, nil
}

type email struct {
	from    string
	to      []string
	subject string
	body    []byte
}

func newEmail() {}

type TemplateData struct {
	Subject     string
	To          string
	From        string
	Name        string
	Date        string
	SenderName  string
	SenderEmail string
	Domain      string

	Recipient        BankAccount
	PaymentReference string

	User        *models.User
	Invoice     *models.InvoiceV2
	ViewInvoice *viewmodels.Invoice
}

func newTemplateData(
	cfg EmailConfig,
	user *models.User,
	invoice *models.InvoiceV2,
	viewInvoice *viewmodels.Invoice,
	translator i18n.Translator,
) *TemplateData {
	subject := cfg.EmailSubject
	if subject == "" {
		subject = translator.T("email.subject")
	}
	data := TemplateData{
		Subject:          subject,
		To:               user.Email,
		From:             cfg.SMTP.User,
		Date:             time.Now().Format(time.RFC1123Z),
		SenderName:       cfg.SenderName,
		SenderEmail:      cfg.SenderEmail,
		Domain:           cfg.Domain,
		Recipient:        cfg.Recipient,
		PaymentReference: paymentReference(viewInvoice, user, translator),
		User:             user,
		Invoice:          invoice,
		ViewInvoice:      viewInvoice,
	}
	return &data
}

func paymentReference(invoice *viewmodels.Invoice, user *models.User, translator i18n.Translator) string {
	positions := make([]string, 0, len(invoice.Categories))
	for _, cat := range invoice.Categories {
		name := translator.DB("financial_account", cat.Code, cat.Name)
		positions = append(positions, fmt.Sprintf("%s %s", name, formatCurrency(cat.TotalPrice)))
	}

	// TODO: it would be nice to add something like 2026-03 or 2026-Q1 to the string
	return fmt.Sprintf("%s: %s", user.FirstName, strings.Join(positions, ", "))
}

func sendViaImplicitTLS(cfg EmailConfig, em email) error {
	tlsCfg := &tls.Config{
		ServerName: cfg.SMTP.Host,
		MinVersion: tls.VersionTLS12,
	}

	conn, err := tls.Dial("tcp", net.JoinHostPort(cfg.SMTP.Host, cfg.SMTP.Port), tlsCfg)
	if err != nil {
		return fmt.Errorf("tls dial: %w", err)
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, cfg.SMTP.Host)
	if err != nil {
		return fmt.Errorf("smtp newclient: %w", err)
	}
	defer c.Quit()

	auth := smtp.PlainAuth("", cfg.SMTP.User, cfg.SMTP.Pass, cfg.SMTP.Host)
	if err := c.Auth(auth); err != nil {
		return fmt.Errorf("auth: %w", err)
	}

	if err := c.Mail(em.from); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}
	for _, rcpt := range em.to {
		if err := c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("RCPT TO %s: %w", rcpt, err)
		}
	}

	writer, err := c.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}

	if _, err := writer.Write(em.body); err != nil {
		return fmt.Errorf("write body: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("close data: %w", err)
	}

	return nil
}

// formatCurrency converts an integer (in Rappen) to a currency string like "22.50 CHF".
func formatCurrency(value int) string {
	return fmt.Sprintf("%.2f", float64(value)/100)
}

func formatDate(t time.Time) string {
	return t.Format("2.01.2006")
}
