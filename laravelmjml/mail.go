// Package laravelmjml prepares MJML messages for Laravel for Go.
package laravelmjml

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/bowerbird-si/laravel-go-mjml"
	laravel "go.laravel.com"
	"go.laravel.com/mail"
)

// Package installs the compiler as a Laravel service. Keep the options and
// their maps read-only once registered.
type Package struct{ Options mjml.Options }

// Register binds the compiler to the application.
func (p Package) Register(app *laravel.Registrar) error {
	app.Services(&Service{p.Options})
	return nil
}

// Service builds messages with the application's compiler options.
type Service struct{ Options mjml.Options }

// From resolves the service registered by Package.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// Mailable is a prepared email. Use mail.To to select recipients.
type Mailable struct{ message mail.Message }

var _ mail.Mailable = Mailable{}

// Build returns a copy of the message without recompiling the template.
func (m Mailable) Build(context.Context) mail.Message { return m.message }

// FromMJML compiles before delivery. Empty text lets Laravel derive plain text.
func (s Service) FromMJML(subject, source, text string) (Mailable, error) {
	if strings.IndexFunc(subject, unicode.IsControl) >= 0 {
		return Mailable{}, errors.New("invalid subject")
	}
	r, err := mjml.Compile(source, s.Options)
	if err != nil {
		return Mailable{}, err
	}
	return Mailable{mail.Message{Subject: subject, HTML: r.HTML, Text: text}}, nil
}

// FromTemplate creates a multipart message with an explicit text alternative.
func (s Service) FromTemplate(t mjml.EmailTemplate) (Mailable, error) {
	r, err := t.Render(s.Options)
	if err != nil {
		return Mailable{}, err
	}
	return Mailable{mail.Message{Subject: r.Subject, HTML: r.HTML, Text: r.Text}}, nil
}
