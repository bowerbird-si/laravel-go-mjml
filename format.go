// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-mjml/internal/beautify"
	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/htmlnano"
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// Delimiters identify a template expression inside CSS.
type Delimiters struct{ Prefix, Suffix string }

// MinifyOptions controls transformations in minified output. Nil selects defaults.
type MinifyOptions struct {
	MinifyCSS, CollapseWhitespace, RemoveEmptyAttributes *bool
	RemoveComments                                       bool
}

var ignoreMarker = regexp.MustCompile(`<!--[` + jswhite.Class + `]*htmlmin:ignore[` + jswhite.Class + `]*-->`)
var ignorePair = regexp.MustCompile(`(?s)<!--[` + jswhite.Class + `]*htmlmin:ignore[` + jswhite.Class + `]*-->(.*?)<!--[` + jswhite.Class + `]*htmlmin:ignore[` + jswhite.Class + `]*-->`)
var blockDeclaration = regexp.MustCompile(`sanitized[0-9]:[^;]*;`)

const cssSpace = `[` + jswhite.Class + `]`

var inlineStyle = regexp.MustCompile(`style="([^"]*)"`)
var styleTagPattern = regexp.MustCompile(`(?s)<style\b[^>]*>(.*?)</style` + cssSpace + `*>`)
var collapseSpace = regexp.MustCompile(cssSpace + `+`)
var inlineDeclaration = regexp.MustCompile(`(?s)sanitized([0-9]+):(.*?)(?:;|$)`)

type variableTypes struct{ block, property, value bool }

var doctypeStart = regexp.MustCompile(`(?i)<!doctype[` + jswhite.Class + `]`)

func enabled(b *bool) bool { return b == nil || *b }

func (o Options) checkTemplate(s string, detected *variableTypes) error {
	syntax := o.TemplateSyntax
	if syntax == nil {
		syntax = []Delimiters{{"{{", "}}"}, {"[[", "]]"}}
	}
	if len(syntax) > 64 {
		return ErrLimit
	}
	var chunks []string
	for _, re := range []*regexp.Regexp{inlineStyle, styleTagPattern} {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			chunks = append(chunks, m[1])
		}
	}
	css := strings.Join(chunks, "\n")
	var broken []string

	for _, d := range syntax {
		if d.Prefix == "" || d.Suffix == "" {
			return errors.New("empty template delimiter")
		}
		if !utf8.ValidString(d.Prefix) || !utf8.ValidString(d.Suffix) {
			return errors.New("invalid template delimiter")
		}
		a, b := strings.Count(css, d.Prefix), strings.Count(css, d.Suffix)
		if a != b {
			broken = append(broken, fmt.Sprintf("%s…%s (%d open, %d close)", d.Prefix, d.Suffix, a, b))
			continue
		}
		if len(d.Prefix)+len(d.Suffix) > 512 {
			return ErrLimit
		}
		if a == 0 {
			continue
		}
		valuePattern := regexp.MustCompile(`(?i)[a-z-]+` + cssSpace + `*:` + cssSpace + `*[^;}"]*` + regexp.QuoteMeta(d.Prefix))
		detected.value = detected.value || valuePattern.MatchString(css)
		exclude := strings.ReplaceAll(regexp.QuoteMeta(d.Prefix+d.Suffix), "-", `\-`)
		simple := regexp.MustCompile(regexp.QuoteMeta(d.Prefix) + "[^" + exclude + "]*" + regexp.QuoteMeta(d.Suffix))
		start := 0
		for _, m := range simple.FindAllStringIndex(css, -1) {
			before := css[start:m[0]]
			before = before[strings.LastIndexAny(before, ";{")+1:]
			if strings.HasPrefix(strings.TrimLeftFunc(css[m[1]:], jswhite.Is), ":") {
				detected.property = true
			} else if !strings.Contains(before, ":") {
				detected.block = true
			}
			start = m[0]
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
	if detected.block && (detected.value || detected.property) && !o.AllowMixedSyntax {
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
		var detected variableTypes
		if err := o.checkTemplate(s, &detected); err != nil {
			return "", err
		}
		var err error
		s, restore, err = o.protect(s, detected)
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
func (o Options) protect(s string, detected variableTypes) (string, func(string) string, error) {
	syntax := o.TemplateSyntax
	if syntax == nil {
		syntax = []Delimiters{{"{{", "}}"}, {"[[", "]]"}}
	}
	if !detected.value && !detected.property && !detected.block {
		return s, func(v string) string { return v }, nil
	}
	// Preserve the width of MJML’s variable_temp_N in CSS diagnostics.
	prefix := "MJMLCSSVAR_"
	for strings.Contains(s, prefix) {
		prefix += "_"
		if len(prefix) > 128 {
			return "", nil, ErrLimit
		}
	}
	var tokens []string
	// MJML scans attributes and style elements separately. The scans can
	// overlap when a template contains markup inside a style element.
	transform := func(s string, f func(string, bool) string) string {
		for _, re := range []*regexp.Regexp{inlineStyle, styleTagPattern} {
			s = re.ReplaceAllStringFunc(s, func(raw string) string {
				m := re.FindStringSubmatchIndex(raw)
				return raw[:m[2]] + f(raw[m[2]:m[3]], re == inlineStyle) + raw[m[3]:]
			})
		}
		return s
	}
	for _, property := range []bool{false, true} {
		if property && !detected.property || !property && !detected.value {
			continue
		}
		var patterns, values []*regexp.Regexp
		for _, d := range syntax {
			tok := "(?s)" + regexp.QuoteMeta(d.Prefix) + ".*?" + regexp.QuoteMeta(d.Suffix)
			values = append(values, regexp.MustCompile(tok))
			if property {
				tok = "(" + tok + ")" + cssSpace + "*:"
			} else {
				tok = ":" + cssSpace + "*(" + tok + ")"
			}
			patterns = append(patterns, regexp.MustCompile(tok))
		}
		s = transform(s, func(raw string, inline bool) string {
			for i, re := range patterns {
				// MJML locates variables after colons, then replaces each
				// token at its first occurrence, including in shorthands.
				// Queue substitutions by token to avoid rescanning the style.
				keys := map[string][]string{}
				for _, loc := range re.FindAllStringSubmatchIndex(raw, -1) {
					token := raw[loc[2]:loc[3]]
					key := prefix + strconv.Itoa(len(tokens)) + "END"
					tokens = append(tokens, token)
					if property {
						text := raw[loc[0]:loc[1]]
						keys[text] = append(keys[text], "--"+key+":")
					} else {
						keys[token] = append(keys[token], " "+key+" ")
					}
				}
				if len(keys) == 0 {
					continue
				}
				if !property {
					re = values[i]
				}
				raw = re.ReplaceAllStringFunc(raw, func(m string) string {
					q := keys[m]
					if len(q) == 0 {
						return m
					}
					keys[m] = q[1:]
					return q[0]
				})
			}
			if inline {
				return jswhite.Trim(collapseSpace.ReplaceAllString(raw, " "))
			}
			return raw
		})
	}
	if detected.block {
		var patterns []*regexp.Regexp
		for _, d := range syntax {
			patterns = append(patterns, regexp.MustCompile("(?s)("+cssSpace+"*)"+regexp.QuoteMeta(d.Prefix)+"(.*?)"+regexp.QuoteMeta(d.Suffix)+"("+cssSpace+"*)"))
		}
		s = transform(s, func(raw string, inline bool) string {
			for i, re := range patterns {
				raw = re.ReplaceAllStringFunc(raw, func(m string) string {
					parts := re.FindStringSubmatch(m)
					name := "sanitized" + strconv.Itoa(i) + ":"
					if inline {
						return parts[1] + name + jswhite.Trim(parts[2]) + ";" + parts[3]
					}
					return name + parts[2] + ";"
				})
			}
			if inline {
				return strings.TrimSuffix(raw, ";")
			}
			return raw
		})
	}
	re := regexp.MustCompile(`(--)?` + prefix + `(\d+)END`)
	return s, func(v string) string {
		v = re.ReplaceAllStringFunc(v, func(key string) string {
			i, err := strconv.Atoi(re.FindStringSubmatch(key)[2])
			if err != nil || i >= len(tokens) {
				return key
			}
			return tokens[i]
		})
		if detected.block {
			v = inlineStyle.ReplaceAllStringFunc(v, func(m string) string {
				raw := inlineDeclaration.ReplaceAllStringFunc(m[7:len(m)-1], func(decl string) string {
					parts := inlineDeclaration.FindStringSubmatch(decl)
					i, err := strconv.Atoi(parts[1])
					if err != nil || i >= len(syntax) {
						return decl
					}
					return syntax[i].Prefix + parts[2] + syntax[i].Suffix
				})
				return `style="` + strings.TrimSuffix(raw, ";") + `"`
			})
			v = blockDeclaration.ReplaceAllStringFunc(v, func(m string) string {
				j := int(m[9] - '0')
				if j >= len(syntax) {
					return m
				}
				return syntax[j].Prefix + m[11:len(m)-1] + syntax[j].Suffix
			})
		}
		return v
	}, nil
}
