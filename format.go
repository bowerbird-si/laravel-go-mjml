// Adapted from MJML 5.4.1 (MIT). See NOTICE.
package mjml

import (
	"errors"
	"fmt"
	"golang.org/x/net/html"
	"regexp"
	"slices"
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
var cssCombinator = regexp.MustCompile(`\s*([+~>])\s*`)
var cssPunctuation = regexp.MustCompile(`\s*([{};])\s*`)
var emptyDeclaration = regexp.MustCompile(`(^|;)[a-zA-Z-]+:(;|$)`)
var cssImportant = regexp.MustCompile(`\s*!important`)
var mediaCondition = regexp.MustCompile(`\([^()]*\)`)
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
	if !inline && strings.Contains(s, "(") {
		var out strings.Builder
		last := 0
		for _, pos := range mediaCondition.FindAllStringIndex(s, -1) {
			out.WriteString(cssColon.ReplaceAllString(s[last:pos[0]], ":"))
			out.WriteString(s[pos[0]:pos[1]])
			last = pos[1]
		}
		out.WriteString(cssColon.ReplaceAllString(s[last:], ":"))
		s = out.String()
	} else {
		s = cssColon.ReplaceAllString(s, ":")
	}
	s = cssImportant.ReplaceAllString(s, "!important")
	s = strings.ReplaceAll(s, ";}", "}")
	s = strings.ReplaceAll(s, "@goodbye{@gmail}", "")
	s = strings.ReplaceAll(s, ", sans-serif", ",sans-serif")
	if inline {
		s = ws.ReplaceAllString(s, " ")
		s = strings.ReplaceAll(s, " / ", " /")
		s = emptyDeclaration.ReplaceAllString(s, "$1")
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
	list, err := parts(s, o.Limits.htmlDepth(), o.Minify, false)
	if err != nil {
		return "", err
	}
	if !o.Minify {
		return restore(pre + pretty(list)), nil
	}
	var b strings.Builder
	previousSpace := false
	body, style, preformatted := !strings.Contains(s, "<html"), false, false
	opts := o.MinifyOptions
	for _, p := range list {
		n := p.node
		if n == nil {
			v := p.raw
			switch {
			case strings.HasPrefix(v, "<!--"):
				if (opts.RemoveComments || o.DropComments) && !strings.HasPrefix(v, "<!--[") && !strings.HasPrefix(v, "<!--<!") {
					previousSpace = false
					continue
				}
			case style:
				if enabled(opts.MinifyCSS) {
					if err := declarationError(v); err != nil {
						return "", err
					}
					v = compactCSS(v, false)
				}
			case enabled(opts.CollapseWhitespace) && !preformatted:
				v = ws.ReplaceAllString(v, " ")
				if previousSpace && !opts.RemoveComments {
					v = strings.TrimPrefix(v, " ")
				}
				if !body {
					v = strings.TrimSpace(v)
				}
			}
			b.WriteString(v)
			if v != "" {
				previousSpace = strings.HasSuffix(v, " ")
			}
			continue
		}
		previousSpace = false
		switch n.Data {
		case "body":
			body = !p.closing || !strings.Contains(s, "<html")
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
			if a.Key == "checked" || a.Key == "disabled" || a.Key == "selected" || a.Key == "readonly" {
				a.Val = ""
			}
			if a.Key == "class" || a.Key == "rel" || a.Key == "ping" {
				values := strings.Fields(a.Val)
				slices.Sort(values)
				a.Val = strings.Join(slices.Compact(values), " ")
			}
			if a.Val == "" && enabled(opts.RemoveEmptyAttributes) && strings.Contains(" class style id title lang dir rel src ", " "+a.Key+" ") {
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
	paren := 0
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
		if c == '(' {
			paren++
		} else if c == ')' && paren > 0 {
			paren--
		}
		if paren > 0 {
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
				selectors[i] = cssCombinator.ReplaceAllString(strings.TrimSpace(selectors[i]), "$1")
			}
			line(strings.Join(selectors, ",\n"+strings.Repeat("  ", depth)) + " {")
			if strings.HasPrefix(item, "@media") && strings.Contains(item, "yahoo") && !strings.Contains(item, ",") {
				b.WriteByte('\n')
			}
			depth = min(depth+1, 128)
			continue
		}
		if c == ';' {
			item += ";"
		}
		if item != "" {
			if k, v, ok := strings.Cut(item, ":"); ok && !strings.HasPrefix(item, "@") {
				sep := ": "
				if strings.Contains(v[:len(v)-len(strings.TrimLeft(v, " \t\n\r"))], "\n") {
					sep = ":\n" + strings.Repeat("  ", depth+1)
				}
				item = k + sep + strings.TrimSpace(v)
			}
			line(cssImportant.ReplaceAllString(item, " !important"))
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
	type opening struct{ depth, line int }
	opened := map[*html.Node]opening{}
	lines := 0
	line := func(s string) {
		lines++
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
				if !strings.Contains(p.raw, "\n") && i > 0 && i+1 < len(list) && list[i-1].closing && inlineTag(list[i-1].node.Data) && list[i+1].node != nil && (list[i+1].closing && inlineTag(list[i+1].node.Data) || list[i+1].node.Data == "br") {
					b.WriteByte(' ')
					inline = true
				}
				continue
			}
			if style {
				b.WriteString(prettyCSS(v, depth))
				continue
			}
			if strings.HasPrefix(v, "<!--") && i > 0 && list[i-1].node != nil && !list[i-1].closing && !list[i-1].self {
				b.WriteString(v)
				inline = true
				continue
			}
			if strings.HasPrefix(v, "<!") && i > 0 && (list[i-1].self || list[i-1].closing) && strings.HasPrefix(v, "<!--<!") {
				b.WriteString(v)
				inline = false
				continue
			}
			if strings.HasPrefix(v, "</") {
				line(v)
				inline = false
				continue
			}
			if strings.HasPrefix(v, "<!") {
				if i > 0 && list[i-1].closing && inlineTag(list[i-1].node.Data) {
					b.WriteString(v)
					inline = false
					continue
				}
				if i > 0 && list[i-1].node == nil && !strings.HasSuffix(list[i-1].raw, "\n") && (inline || strings.HasPrefix(list[i-1].raw, "<!--")) {
					b.WriteString(v)
				} else {
					line(v)
				}
				inline = strings.HasSuffix(v, "<!-->") && i+1 < len(list) && list[i+1].node != nil && list[i+1].node.Data == "input"
				continue
			}
			text := ws.ReplaceAllString(p.raw, " ")
			if (lines > 0 && i+1 < len(list) && list[i+1].node != nil && ((list[i+1].closing && !inlineTag(list[i+1].node.Data) && lines > opened[list[i+1].node].line) || list[i+1].node.Data == "br" && i > 0 && list[i-1].node != nil && list[i-1].node.Data == "strong" && !list[i-1].closing)) && strings.HasSuffix(strings.TrimRight(p.raw, " \t"), "\n") {
				text = strings.TrimRight(text, " ")
				inline = false
			} else {
				inline = true
			}
			b.WriteString(text)
			continue
		}
		if n.Data == "style" {
			style = !p.closing
		}
		if p.closing {
			p.raw = "</" + n.Data + ">"
			start := opened[n]
			delete(opened, n)
			depth = start.depth
			if lines > start.line && !inlineTag(n.Data) && !(n.FirstChild != nil && n.FirstChild == n.LastChild && inlineTag(n.FirstChild.Data)) {
				inline = false
			}
			if n.LastChild != nil && n.LastChild.Data == "p" && i > 0 && list[i-1].node == nil {
				inline = false
			}
			if n.Data == "html" {
				b.WriteByte('\n')
			}
			if inline || i > 0 && list[i-1].node == n {
				b.WriteString(p.raw)
			} else {
				line(p.raw)
			}
			inline = inlineTag(n.Data) && i+1 < len(list) && list[i+1].node != nil && list[i+1].closing && list[i+1].node == n.Parent
			continue
		}
		if n.Data == "head" || n.Data == "body" {
			b.WriteByte('\n')
		}
		tag := tagText(n, false, strings.Contains(p.raw, `=""`))
		if strings.Contains(p.raw, "{%") {
			tag = p.raw
		}
		if p.self && strings.HasSuffix(p.raw, "/>") {
			tag = strings.TrimSuffix(tag, ">") + " />"
		}
		if inline || (inlineTag(n.Data) || n.Data == "input" || n.Data == "img" || n.Data == "br") && i > 0 && list[i-1].node != nil && (!list[i-1].closing || inlineTag(list[i-1].node.Data)) {
			b.WriteString(tag)
		} else {
			line(tag)
		}
		if !p.self {
			opened[n] = opening{depth, lines}
		}
		if !p.self && n.Data != "html" {
			depth++
		}
		inline = p.self && (n.Data == "br" || n.Data == "img" || n.Data == "input") && i+1 < len(list) && list[i+1].node != nil && (list[i+1].closing || list[i+1].node.Data != "div")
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

func inlineTag(s string) bool {
	return strings.Contains(" span b a strong em i small u code label ", " "+s+" ")
}
