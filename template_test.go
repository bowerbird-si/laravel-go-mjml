package mjml

import (
	"strings"
	"testing"
)

func TestTemplate(t *testing.T) {
	msg := EmailTemplate{Subject: "Receipt", Heading: "Hi <b>", Preheader: "Preview", Paragraphs: []string{"One & two"}, CTALabel: "Open", CTAURL: "https://example.org/view?a=1&b=2", Footer: "Thanks"}
	email, err := msg.Render(Options{ValidationLevel: "strict"})
	if err != nil || !strings.Contains(email.HTML, "Hi &lt;b&gt;") || email.Text != "Hi <b>\n\nOne & two\n\nOpen: https://example.org/view?a=1&b=2\n\nThanks" {
		t.Fatal(err, email.Text)
	}
	msg.Theme.Accent = "blue"
	if _, err = msg.MJML(); err == nil {
		t.Fatal("theme")
	}
	msg.Theme.Accent = "#abc"
	msg.CTAURL = "file:///test"
	if _, err = msg.MJML(); err == nil {
		t.Fatal("url")
	}
}
