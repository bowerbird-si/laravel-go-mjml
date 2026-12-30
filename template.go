// Adapted from laravel-rust-mjml 0.4 (MIT).

package mjml

import (
	"cmp"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// EmailTheme selects three- or six-digit hexadecimal colors. Empty values use defaults.
type EmailTheme struct{ Background, Surface, Text, Muted, Accent, AccentText, Border string }

// EmailTemplate builds a transactional email from plain text. The zero theme
// uses a light surface with dark text. CTAURL must be absolute HTTP or HTTPS.
type EmailTemplate struct {
	Subject, Heading, Preheader string
	Paragraphs                  []string
	CTALabel, CTAURL, Footer    string
	Theme                       EmailTheme
}

// RenderedEmail holds the subject, HTML and plain-text alternative.
type RenderedEmail struct{ Subject, HTML, Text string }

var hexColor = regexp.MustCompile(`(?i)^#([0-9a-f]{3}){1,2}$`)

func webURL(v string) bool {
	u, err := url.Parse(v)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && !strings.Contains(v, "\\") && strings.IndexFunc(v, unicode.IsControl) < 0 && jswhite.Trim(v) == v
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 && r != '\t' && r != '\n' && r != '\r' || r == 0xfffe || r == 0xffff {
			return -1
		}
		return r
	}, s)
}
func escape(s string) string { return html.EscapeString(clean(s)) }

// MJML escapes text and attributes and returns template source.
func (t EmailTemplate) MJML() (string, error) {
	if strings.IndexFunc(t.Subject, unicode.IsControl) >= 0 {
		return "", errors.New("invalid subject")
	}
	if (t.CTALabel != "" || t.CTAURL != "") && !webURL(t.CTAURL) {
		return "", errors.New("invalid action URL")
	}
	theme := t.Theme
	for _, c := range []string{theme.Background, theme.Surface, theme.Text, theme.Muted, theme.Accent, theme.AccentText, theme.Border} {
		if c != "" && !hexColor.MatchString(c) {
			return "", errors.New("invalid theme color")
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<mjml><mj-head><mj-title>%s</mj-title>", escape(t.Subject))
	if t.Preheader != "" {
		fmt.Fprintf(&b, "<mj-preview>%s</mj-preview>", escape(t.Preheader))
	}
	text := cmp.Or(theme.Text, "#0f172a")
	fmt.Fprintf(&b, `<mj-style>.email-heading div { font-weight: bold; }</mj-style></mj-head><mj-body background-color="%s"><mj-section background-color="%s"><mj-column><mj-text css-class="email-heading" font-family="Arial, sans-serif" font-size="24px" color="%s">%s</mj-text>`, cmp.Or(theme.Background, "#f8fafc"), cmp.Or(theme.Surface, "#ffffff"), text, escape(t.Heading))
	for _, p := range t.Paragraphs {
		fmt.Fprintf(&b, `<mj-text font-family="Arial, sans-serif" font-size="16px" line-height="1.5" color="%s">%s</mj-text>`, text, escape(p))
	}
	if t.CTAURL != "" {
		fmt.Fprintf(&b, `<mj-button font-family="Arial, sans-serif" align="left" href="%s" background-color="%s" color="%s">%s</mj-button>`, escape(t.CTAURL), cmp.Or(theme.Accent, "#0f172a"), cmp.Or(theme.AccentText, "#ffffff"), escape(t.CTALabel))
	}
	if t.Footer != "" {
		fmt.Fprintf(&b, `<mj-divider border-color="%s" border-width="1px" /><mj-text font-family="Arial, sans-serif" color="%s">%s</mj-text>`, cmp.Or(theme.Border, "#e2e8f0"), cmp.Or(theme.Muted, "#475569"), escape(t.Footer))
	}
	b.WriteString("</mj-column></mj-section></mj-body></mjml>")
	return b.String(), nil
}

// Render compiles the template with the supplied options.
func (t EmailTemplate) Render(o Options) (RenderedEmail, error) {
	src, err := t.MJML()
	if err != nil {
		return RenderedEmail{}, err
	}
	res, err := Compile(src, o)
	if err != nil {
		return RenderedEmail{}, err
	}
	plain := []string{t.Heading}
	plain = append(plain, t.Paragraphs...)
	if t.CTAURL != "" {
		plain = append(plain, t.CTALabel+": "+t.CTAURL)
	}
	if t.Footer != "" {
		plain = append(plain, t.Footer)
	}
	return RenderedEmail{t.Subject, res.HTML, clean(strings.Join(plain, "\n\n"))}, nil
}
