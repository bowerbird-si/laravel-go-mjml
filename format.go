// Adapted from MJML 5.4.1 (MIT). See NOTICE.
package mjml

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/beautify"
	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/htmlnano"
)

// Delimiters identify a template expression inside CSS.
type Delimiters struct{ Prefix, Suffix string }

// MinifyOptions controls transformations in minified output. Nil selects defaults.
type MinifyOptions struct {
	MinifyCSS, CollapseWhitespace, RemoveEmptyAttributes *bool
	RemoveComments                                       bool
}

var ignoreMarker = regexp.MustCompile(`<!--\s*htmlmin:ignore\s*-->`)
var ignorePair = regexp.MustCompile(`(?s)<!--\s*htmlmin:ignore\s*-->(.*?)<!--\s*htmlmin:ignore\s*-->`)
var blockDeclaration = regexp.MustCompile(`sanitized[0-9]:[^;]*;`)
var cssContext = regexp.MustCompile(`(?s)style="([^"]*)"|<style\b[^>]*>(.*?)</style\s*>`)
var doctypeStart = regexp.MustCompile(`(?i)<!doctype\s`)

func enabled(b *bool) bool { return b == nil || *b }

func (o Options) checkTemplate(s string) error {
	syntax := o.TemplateSyntax
	if syntax == nil {
		syntax = []Delimiters{{"{{", "}}"}, {"[[", "]]"}}
	}
	if len(syntax) > 64 {
		return ErrLimit
	}
	var chunks []string
	for _, m := range cssContext.FindAllStringSubmatch(s, -1) {
		chunks = append(chunks, m[1]+m[2])
	}
	css := strings.Join(chunks, "\n")
	var broken []string
	var block, property bool
	for _, d := range syntax {
		if d.Prefix == "" || d.Suffix == "" {
			return errors.New("empty template delimiter")
		}
		a, b := strings.Count(css, d.Prefix), strings.Count(css, d.Suffix)
		if a != b {
			broken = append(broken, fmt.Sprintf("%s…%s (%d open, %d close)", d.Prefix, d.Suffix, a, b))
			continue
		}
		remaining := css
		for {
			before, rest, found := strings.Cut(remaining, d.Prefix)
			if !found {
				break
			}
			_, after, found := strings.Cut(rest, d.Suffix)
			if !found {
				break
			}
			before = before[strings.LastIndexAny(before, ";{")+1:]
			if strings.Contains(before, ":") || strings.HasPrefix(strings.TrimSpace(after), ":") {
				property = true
			} else {
				block = true
			}
			remaining = after
		}
	}
	if len(broken) > 0 {
		hint := "Fix template tokens or disable beautification."
		if o.Minify {
			hint = "Fix template tokens or disable CSS minification with minifyOptions.minifyCSS = false."
		}
		//lint:ignore ST1005 Keep the exact upstream diagnostic.
		return fmt.Errorf("Unbalanced template delimiters found in CSS: %s. %s", strings.Join(broken, ", "), hint)
	}
	if block && property && !o.AllowMixedSyntax {
		//lint:ignore ST1005 Keep the exact upstream diagnostic.
		return errors.New("Mixed variable syntax detected. Use either CSS property syntax (e.g., color: {{variable}}) OR block syntax (e.g., {{variable}}), not both in the same document.")
	}
	return nil
}
func (o Options) format(s string) (string, error) {
	var saved []string
	prefix := "MJMLHTMLIGNORE"
	for strings.Contains(s, prefix) {
		prefix += "_"
		if len(prefix) > 128 {
			return "", ErrLimit
		}
	}
	if o.Minify {
		s = ignorePair.ReplaceAllStringFunc(s, func(raw string) string {
			saved = append(saved, ignorePair.FindStringSubmatch(raw)[1])
			return prefix + strconv.Itoa(len(saved)-1) + "END"
		})
	} else {
		s = ignoreMarker.ReplaceAllString(s, "")
	}
	restore := func(s string) string { return s }
	if o.SanitizeStyles && (!o.Minify || enabled(o.MinifyOptions.MinifyCSS)) {
		if err := o.checkTemplate(s); err != nil {
			return "", err
		}
		var err error
		s, restore, err = o.protect(s)
		if err != nil {
			return "", err
		}
	}
	if !o.Minify {
		pre := ""
		if m := doctypeStart.FindStringIndex(s); m != nil {
			pre, s = s[:m[0]], s[m[0]:]
		}
		formatted, err := beautify.HTML(s, o.Limits.MaxOutput-len(pre))
		if err != nil {
			return "", ErrLimit
		}
		return restore(pre + formatted), nil
	}
	opts := o.MinifyOptions
	result, err := htmlnano.Minify(s, htmlnano.Options{
		CSS: enabled(opts.MinifyCSS), Drop: o.DropComments || opts.RemoveComments,
		Whitespace: enabled(opts.CollapseWhitespace), Empty: enabled(opts.RemoveEmptyAttributes),
	}, o.Limits.htmlDepth(), o.Limits.MaxOutput)
	if errors.Is(err, dom.ErrLimit) {
		return "", ErrLimit
	}
	if err != nil {
		return "", err
	}
	if len(saved) > 0 {
		re := regexp.MustCompile(prefix + `(\d+)END`)
		result = re.ReplaceAllStringFunc(result, func(token string) string {
			i, _ := strconv.Atoi(token[len(prefix) : len(token)-3])
			if i >= len(saved) {
				return token
			}
			return saved[i]
		})
	}
	return restore(result), nil
}

// Protect CSS expressions before rewriting declaration punctuation. Keep the
// original spelling and whitespace of value tokens, including embedded lines.
func (o Options) protect(s string) (string, func(string) string, error) {
	syntax := o.TemplateSyntax
	if syntax == nil {
		syntax = []Delimiters{{"{{", "}}"}, {"[[", "]]"}}
	}
	prefix := "MJMLCSSVAR"
	for strings.Contains(s, prefix) {
		prefix += "_"
		if len(prefix) > 128 {
			return "", nil, ErrLimit
		}
	}
	var tokens []string
	var patterns []*regexp.Regexp
	for _, d := range syntax {
		if len(d.Prefix)+len(d.Suffix) > 512 {
			return "", nil, ErrLimit
		}
		patterns = append(patterns, regexp.MustCompile("(?s)"+regexp.QuoteMeta(d.Prefix)+".*?"+regexp.QuoteMeta(d.Suffix)))
	}
	block := false
	s = cssContext.ReplaceAllStringFunc(s, func(raw string) string {
		inline := strings.HasPrefix(raw, "style=")
		for j, re := range patterns {
			var b strings.Builder
			last := 0
			for _, pos := range re.FindAllStringIndex(raw, -1) {
				before, after := raw[last:pos[0]], raw[pos[1]:]
				token := raw[pos[0]:pos[1]]
				property := strings.HasPrefix(strings.TrimLeft(after, " \t\n\r"), ":")
				value := strings.Contains(before[strings.LastIndexAny(before, ";{")+1:], ":")
				if !inline && !property && !value {
					before = strings.TrimRight(before, " \t\n\r")
				}
				b.WriteString(before)
				if property {
					// A property name and its following value are restored as a pair.
				} else if value {
					// MJML protects a standalone value immediately following
					// the colon. Nested expressions stay in CSS functions.
					if !strings.HasSuffix(strings.TrimSpace(before), ":") {
						b.WriteString(token)
						last = pos[1]
						continue
					}
					if inline && !o.Minify && !strings.Contains(before, "url(") && strings.TrimSpace(before) != ":" && !strings.Contains(before[strings.LastIndex(before, ";")+1:], prefix) {
						token += " "
					}
				} else {
					block = true
					d := syntax[j]
					if !inline {
						// Standalone stylesheet fragments are declarations during formatting.
						b.WriteString("sanitized" + strconv.Itoa(j) + ":" + token[len(d.Prefix):len(token)-len(d.Suffix)] + ";")
						last = pos[1] + len(after) - len(strings.TrimLeft(after, " \t\n\r"))
						continue
					}
					token = d.Prefix + strings.TrimSpace(token[len(d.Prefix):len(token)-len(d.Suffix)]) + d.Suffix
					if strings.HasPrefix(after, ";") {
						pos[1]++
						if o.Minify {
							pos[1] += len(raw[pos[1]:]) - len(strings.TrimLeft(raw[pos[1]:], " \t\n\r"))
						}
					}
				}
				b.WriteString(prefix + strconv.Itoa(len(tokens)) + "END")
				tokens = append(tokens, token)
				last = pos[1]
			}
			b.WriteString(raw[last:])
			raw = b.String()
		}
		return raw
	})
	if block {
		s = cssContext.ReplaceAllStringFunc(s, func(raw string) string {
			if strings.HasPrefix(raw, "style=") && strings.HasSuffix(raw, `;"`) {
				return raw[:len(raw)-2] + `"`
			}
			return raw
		})
	}
	re := regexp.MustCompile(prefix + `(\d+)END`)
	return s, func(v string) string {
		if block {
			v = blockDeclaration.ReplaceAllStringFunc(v, func(m string) string {
				j := int(m[9] - '0')
				if j >= len(syntax) {
					return m
				}
				return syntax[j].Prefix + m[11:len(m)-1] + syntax[j].Suffix
			})
		}
		return re.ReplaceAllStringFunc(v, func(key string) string {
			i, err := strconv.Atoi(key[len(prefix) : len(key)-3])
			if err != nil || i >= len(tokens) {
				return key
			}
			return tokens[i]
		})
	}, nil
}
