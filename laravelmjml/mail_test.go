package laravelmjml

import (
	"github.com/bowerbird-si/laravel-go-mjml"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"strings"
	"testing"
)

func TestMailable(t *testing.T) {
	s := Service{Options: mjml.Options{ValidationLevel: "strict", Partials: map[string]string{"body": "<mj-section/>"}}}
	m, err := s.FromMJML("Receipt", `<mjml><mj-body><mj-include path="body"/></mj-body></mjml>`, "Receipt")
	if err != nil {
		t.Fatal(err)
	}
	msg := m.Build(t.Context())
	if msg.Subject != "Receipt" || msg.Text != "Receipt" || !strings.Contains(msg.HTML, "<table") {
		t.Fatal("missing message fields")
	}
	m, err = s.FromTemplate(mjml.EmailTemplate{Subject: "Hello", Heading: "Hi"})
	if err != nil || m.Build(t.Context()).Text != "Hi" {
		t.Fatal(err)
	}
	if _, err = s.FromMJML("Receipt", "bad", ""); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestRegistration(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_ENV": "testing", "APP_KEY": strings.Repeat("x", 32), "MAIL_MAILER": "log"}),
		Packages: []laravel.Package{Package{Options: mjml.Options{ValidationLevel: "strict"}}},
	})
	if From(client.Context()).Options.ValidationLevel != "strict" {
		t.Fatal("missing options")
	}
}
