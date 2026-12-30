// Adapted from MJML 5.4.1 (MIT). See NOTICE.
package mjml

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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
var cssContext = regexp.MustCompile(`(?s)style="([^"]*)"|<style\b[^>]*>(.*?)</style\s*>`)
var cssPunctuation = regexp.MustCompile(`\s*([{};])\s*`)
var cssColon = regexp.MustCompile(`:\s+`)
var ws = regexp.MustCompile(`\s+`)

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
func compactCSS(s string, inline bool) string {
	s = strings.TrimSpace(cssComment.ReplaceAllString(s, ""))
	s = cssPunctuation.ReplaceAllString(s, "$1")
	s = cssColon.ReplaceAllString(s, ":")
	s = strings.ReplaceAll(s, " !important", "!important")
	s = strings.ReplaceAll(s, ";}", "}")
	if inline {
		s = strings.TrimSuffix(s, ";")
		s = strings.ReplaceAll(s, ", ", ",")
	}
	return s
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
	pre := ""
	if !o.Minify {
		if i := strings.Index(s, "<!doctype html>"); i > 0 {
			pre, s = s[:i], s[i:]
		}
	}
	list, err := parts(s, o.Limits.htmlDepth())
	if err != nil {
		return "", err
	}
	if !o.Minify {
		return restore(pre + pretty(list)), nil
	}
	var b strings.Builder
	body, style, preformatted := false, false, false
	opts := o.MinifyOptions
	for _, p := range list {
		n := p.node
		if n == nil {
			v := p.raw
			switch {
			case strings.HasPrefix(v, "<!--"):
				if (opts.RemoveComments || o.DropComments) && !strings.HasPrefix(v, "<!--[") && !strings.HasPrefix(v, "<!--<!") {
					continue
				}
			case style:
				if enabled(opts.MinifyCSS) {
					v = compactCSS(v, false)
				}
			case enabled(opts.CollapseWhitespace) && !preformatted:
				v = ws.ReplaceAllString(v, " ")
				if !body {
					v = strings.TrimSpace(v)
				}
			}
			b.WriteString(v)
			continue
		}
		switch n.Data {
		case "body":
			body = !p.closing
		case "style":
			style = !p.closing
		case "pre", "textarea":
			preformatted = !p.closing
		}
		if p.closing {
			b.WriteString(p.raw)
			continue
		}
		attrs := n.Attr[:0]
		for _, a := range n.Attr {
			if a.Key == "style" && enabled(opts.MinifyCSS) {
				a.Val = compactCSS(a.Val, true)
			}
			if a.Val == "" && enabled(opts.RemoveEmptyAttributes) && strings.Contains(" class style id title lang dir ", " "+a.Key+" ") {
				continue
			}
			attrs = append(attrs, a)
		}
		n.Attr = attrs
		b.WriteString(tagText(n, false, false))
	}
	result := b.String()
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

func prettyCSS(s string, depth int) string {
	var b strings.Builder
	line := func(v string) { b.WriteString("\n" + strings.Repeat("  ", depth) + v) }
	start := 0
	quote := rune(0)
	for i, c := range s {
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c != '{' && c != '}' && c != ';' {
			continue
		}
		item := strings.TrimSpace(s[start:i])
		start = i + 1
		if c == '{' {
			if b.Len() > 0 && strings.HasSuffix(b.String(), "}") {
				b.WriteByte('\n')
			}
			selectors := cssSplit(item, ',')
			for i := range selectors {
				selectors[i] = strings.TrimSpace(selectors[i])
			}
			line(strings.Join(selectors, ",\n"+strings.Repeat("  ", depth)) + " {")
			depth = min(depth+1, 128)
			continue
		}
		if c == ';' {
			item += ";"
		}
		if item != "" {
			if k, v, ok := strings.Cut(item, ":"); ok && !strings.HasPrefix(item, "@") {
				item = k + ": " + strings.TrimSpace(v)
			}
			line(item)
		}
		if c == '}' {
			depth = max(0, depth-1)
			line("}")
		}
	}
	if v := strings.TrimSpace(s[start:]); v != "" {
		line(v)
	}
	return b.String()
}

func pretty(list []htmlPart) string {
	var b strings.Builder
	depth := 0
	line := func(s string) {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(strings.Repeat("  ", depth) + s)
	}
	style, inline := false, false
	for i, p := range list {
		n := p.node
		if n == nil {
			v := strings.TrimSpace(p.raw)
			if v == "" {
				continue
			}
			if style {
				b.WriteString(prettyCSS(v, depth))
				continue
			}
			if strings.HasPrefix(v, "<!--") && i > 0 && list[i-1].node != nil && !list[i-1].closing {
				b.WriteString(v)
				inline = true
				continue
			}
			if strings.HasPrefix(v, "<!") {
				line(v)
				inline = false
				continue
			}
			b.WriteString(ws.ReplaceAllString(p.raw, " "))
			inline = true
			continue
		}
		if n.Data == "style" {
			style = !p.closing
		}
		if p.closing {
			if n.Data != "html" {
				depth = max(0, depth-1)
			}
			if n.Data == "html" {
				b.WriteByte('\n')
			}
			if inline || i > 0 && list[i-1].node == n {
				b.WriteString(p.raw)
			} else {
				line(p.raw)
			}
			inline = strings.Contains(" span b a strong em i ", " "+n.Data+" ")
			continue
		}
		if n.Data == "head" || n.Data == "body" {
			b.WriteByte('\n')
		}
		tag := tagText(n, false, true)
		if p.self && strings.HasSuffix(p.raw, "/>") {
			tag = strings.TrimSuffix(tag, ">") + " />"
		}
		if inline {
			b.WriteString(tag)
		} else {
			line(tag)
		}
		if !p.self && n.Data != "html" {
			depth++
		}
		inline = false
	}
	return b.String()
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
				b.WriteString(before)
				if strings.HasPrefix(strings.TrimSpace(after), ":") {
					// A property name and its following value are restored as a pair.
				} else if strings.Contains(before[strings.LastIndexAny(before, ";{")+1:], ":") {
					if inline && !o.Minify && strings.TrimSpace(before) != ":" && !strings.Contains(before[strings.LastIndex(before, ";")+1:], prefix) {
						token += " "
					}
				} else {
					block = true
					d := syntax[j]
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
		return re.ReplaceAllStringFunc(v, func(key string) string {
			i, err := strconv.Atoi(key[len(prefix) : len(key)-3])
			if err != nil || i >= len(tokens) {
				return key
			}
			return tokens[i]
		})
	}, nil
}
