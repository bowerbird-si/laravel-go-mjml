// Adapted from js-beautify 2.0.3 HTML formatting (MIT). See NOTICE.

package beautify

import (
	"regexp"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

func names(s string) map[string]bool {
	m := map[string]bool{}
	for k := range strings.FieldsSeq(s) {
		m[k] = true
	}
	return m
}

var inline = names("a abbr area audio b bdi bdo br button canvas cite code data datalist del dfn em embed i iframe img input ins kbd keygen label map mark math meter noscript object output progress q ruby s samp select small span strong sub sup svg template textarea time u var video wbr text acronym big strike tt")
var void = names("area base br col embed hr img input keygen link menuitem meta param source track wbr !doctype ?xml basefont isindex")
var pClose = names("address article aside blockquote details div dl fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 header hr main menu nav ol p pre section table ul")
var pExcludes = names("a audio del ins map noscript video")

type tag struct {
	name, check, custom                                   string
	start, end, empty, raw, inline, multi, indent, handle bool
	parent                                                *tag
	level                                                 int
}
type printer struct {
	*output
	stack     []*tag
	positions map[string][]int
	level     int
}

func (p *printer) parent() *tag {
	if len(p.stack) == 0 {
		return nil
	}
	return p.stack[len(p.stack)-1]
}
func (p *printer) last(name string) int {
	a := p.positions[name]
	if len(a) == 0 {
		return -1
	}
	return a[len(a)-1]
}
func (p *printer) pop(name string, stops ...string) *tag {
	at := p.last(name)
	if at < 0 {
		return nil
	}
	for _, k := range stops {
		if p.last(k) > at {
			return nil
		}
	}
	t := p.stack[at]
	p.level = t.level
	for _, x := range p.stack[at:] {
		a := p.positions[x.name]
		p.positions[x.name] = a[:len(a)-1]
	}
	p.stack = p.stack[:at]
	return t
}
func (p *printer) optional(name string) bool {
	parent := p.parent()
	if parent == nil {
		return false
	}
	switch name {
	case "body":
		return p.pop("head") != nil
	case "li":
		return p.pop("li", "ol", "ul", "menu") != nil
	case "dt", "dd":
		return p.pop("dt", "dl") != nil || p.pop("dd", "dl") != nil
	case "rt", "rp":
		return p.pop("rt", "ruby", "rtc") != nil || p.pop("rp", "ruby", "rtc") != nil
	case "optgroup":
		return p.pop("optgroup", "select") != nil
	case "option":
		return p.pop("option", "select", "datalist", "optgroup") != nil
	case "colgroup":
		return p.pop("caption", "table") != nil
	case "thead":
		return p.pop("caption", "table") != nil || p.pop("colgroup", "table") != nil
	case "tbody", "tfoot":
		return p.pop("caption", "table") != nil || p.pop("colgroup", "table") != nil || p.pop("thead", "table") != nil || p.pop("tbody", "table") != nil
	case "tr":
		return p.pop("caption", "table") != nil || p.pop("colgroup", "table") != nil || p.pop("tr", "table", "thead", "tbody", "tfoot") != nil
	case "td", "th":
		return p.pop("td", "table", "thead", "tbody", "tfoot", "tr") != nil || p.pop("th", "table", "thead", "tbody", "tfoot", "tr") != nil
	}
	if parent.name == "p" && pClose[name] && (parent.parent == nil || !pExcludes[parent.parent.name]) {
		return p.pop("p") != nil
	}
	return false
}

var tagCheck = regexp.MustCompile(`^<([^` + jswhite.Class + `>]*)`)
var handleCheck = regexp.MustCompile(`^\{\{~?(?:\^|#\*?)?([^` + jswhite.Class + `}]+)`)
var scriptType = regexp.MustCompile(`module|importmap|(?:text|application|dojo)/(?:x-)?(?:javascript|ecmascript|jscript|livescript|(?:ld\+)?json|method|aspect)`)
var htmlType = regexp.MustCompile(`(?:text|application|dojo)/(?:x-)?html`)

func parseTag(tokens []token, i int) *tag {
	x := tokens[i]
	t := &tag{handle: x.raw[0] == '{'}
	pattern := tagCheck
	if t.handle {
		pattern = handleCheck
	}
	if m := pattern.FindStringSubmatch(x.raw); m != nil {
		t.check = m[1]
	}
	if t.handle && strings.HasPrefix(t.check, ">") && strings.HasPrefix(strings.TrimPrefix(x.raw[2:], "~"), "#>") {
		t.check = t.check[1:]
		if t.check == "" && i+1 < len(tokens) {
			t.check, _, _ = strings.Cut(tokens[i+1].raw, " ")
		}
	}
	t.check = strings.ToLower(t.check)
	t.start = !strings.HasPrefix(t.check, "/")
	t.name = strings.TrimPrefix(t.check, "/")
	t.end = !t.start || void[t.check] || x.closed != 0 && tokens[x.closed].raw == "/>"
	if t.handle {
		kind := strings.TrimPrefix(x.raw[2:], "~")
		if kind == "" || kind[0] != '#' && kind[0] != '^' {
			t.end = true
		}
	}
	t.empty = x.kind == comment || t.start && t.end
	t.raw = !t.empty && (t.check == "pre" || t.check == "textarea")
	t.inline = inline[t.name] || strings.Contains(t.name, "-") || t.handle
	if !t.end && x.closed != 0 && (t.name == "script" || t.name == "style") {
		mime := "text/javascript"
		if t.name == "style" {
			mime = "text/css"
		}
		for j := i + 1; j < x.closed; j++ {
			if tokens[j].kind == attr && tokens[j].raw == "type" {
				if j+2 < x.closed && tokens[j+1].kind == equals && tokens[j+2].kind == val {
					mime = tokens[j+2].raw
				}
				break
			}
		}
		switch {
		case strings.Contains(mime, "text/css"):
			t.custom = "css"
		case scriptType.MatchString(mime):
			t.custom = "js"
		case htmlType.MatchString(mime):
			t.custom = "html"
		case strings.Contains(mime, "test/null"):
			t.custom = "null"
		}
	}
	return t
}
func (p *printer) rawToken(x token) {
	for j := strings.Count(x.ws, "\n"); j > 0; j-- {
		p.lines = append(p.lines, line{})
	}
	p.space = false
	p.token(x.ws[strings.LastIndexByte(x.ws, '\n')+1:]+x.raw, -1)
}
func (p *printer) position(t, last *tag, x token, prev byte) {
	if last.raw && !t.start && x.kind == opening {
		p.rawToken(x)
		p.pop(t.name)
		return
	}
	if x.ws != "" {
		if prev != text && strings.Contains(x.ws, "\n") {
			p.newline(false)
		} else {
			p.space = true
		}
	}
	t.parent = p.parent()
	var start *tag
	if !t.empty {
		if t.end {
			start = p.pop(t.name)
		} else {
			if p.optional(t.name) && !t.inline {
				p.newline(false)
			}
			t.parent = p.parent()
			t.level = p.level
			p.positions[t.name] = append(p.positions[t.name], len(p.stack))
			p.stack = append(p.stack, t)
		}
	}
	if t.check == "head" || t.check == "body" || t.check == "/html" {
		p.newline(false)
		if !p.blank() {
			p.newline(true)
		}
	}
	trailingComment := t.name == "!--" && prev == closing && last.end && !strings.Contains(x.raw, "\n")
	if t.empty {
		if t.handle && t.check == "else" {
			idx := max(p.last("if"), p.last("unless"), p.last("each"))
			if idx >= 0 {
				p.level = p.stack[idx].level
			}
			t.indent = true
			if !strings.Contains(string(p.current().text), "{{#if") {
				p.newline(false)
			}
		}
		if !trailingComment && !t.inline {
			p.newline(false)
		}
	} else if t.end {
		if start != nil && start.multi || !t.inline && !last.inline && !(prev == closing && start == last) && prev != text {
			p.newline(false)
		}
	} else {
		t.indent = t.custom == "" && (t.handle || t.name != "html")
		if !t.inline && (prev != text || t.raw) {
			p.newline(false)
		}
	}
	if !trailingComment && (t.empty || !t.end) && t.parent != nil && p.empty() && !(t.inline && t.parent.inline) {
		t.parent.multi = true
	}
	p.token(x.raw, p.level)
}

var trimLine = regexp.MustCompile("\n[ \t]*$")
var wrapped = regexp.MustCompile(`^(<!--[^\n]*|<!\[CDATA\[)(\n?)([ \t\n]*)((?s:.)*)(-->|]]>)$`)

func (p *printer) embedded(x token, kind string, depth int) error {
	remaining := p.limit - p.used
	if len(p.base)+2*(p.level+1) > remaining {
		return ErrLimit
	}
	indent := p.base + strings.Repeat("  ", p.level+1)
	s := trimLine.ReplaceAllString(x.raw, "")
	before, after := "", ""
	white := x.ws[strings.LastIndexByte(x.ws, '\n')+1:]
	if kind != "html" && (strings.HasPrefix(s, "<!--") || strings.HasPrefix(s, "<![CDATA[")) {
		m := wrapped.FindStringSubmatch(s)
		if m == nil {
			p.rawToken(x)
			return nil
		}
		before = indent + m[1] + "\n"
		after = indent + m[5]
		s = trimLine.ReplaceAllString(m[4], "")
		if m[2] != "" || strings.Contains(m[3], "\n") {
			if tail := m[3][strings.LastIndexByte(m[3], '\n')+1:]; tail != "" {
				white = tail
			}
		}
	}
	if s != "" {
		var err error
		switch kind {
		case "js":
			s, err = JavaScript(indent+s, remaining)
		case "css":
			s, err = CSS(indent+s, remaining)
		case "html":
			s, err = formatHTML(indent+s, remaining, depth+1)
		default:
			if white != "" {
				s = strings.ReplaceAll(s, "\n"+white, "\n")
			}
			if strings.Count(s, "\n")+1 > (remaining-len(s))/len(indent) {
				return ErrLimit
			}
			s = indent + strings.ReplaceAll(s, "\n", "\n"+indent)
		}
		if err != nil {
			return err
		}
	}
	if before != "" {
		if s != "" {
			s += "\n"
		}
		s = before + s + after
	}
	p.newline(false)
	if s != "" {
		p.space = false
		p.token(s, -1)
		p.newline(true)
	}
	return nil
}
func HTML(src string, limit int) (string, error) { return formatHTML(src, limit, 0) }
func formatHTML(src string, limit, depth int) (string, error) {
	if depth > 64 {
		return "", ErrLimit
	}
	s, o := start(src, limit)
	tokens, err := tokenize(s)
	if err != nil {
		return "", err
	}
	p := printer{output: o, positions: map[string][]int{}}
	last := &tag{}
	var prev byte
	for i, x := range tokens {
		switch x.kind {
		case opening, comment:
			t := parseTag(tokens, i)
			p.position(t, last, x, prev)
			last = t
		case closing:
			p.space = x.raw == "/>" || last.handle && x.ws != ""
			p.token(x.raw, p.level)
			if last.indent && !last.raw {
				p.level++
				last.indent = false
			}
		case attr, equals, val:
			p.space = x.kind == attr || x.kind == val && prev != equals && x.ws != ""
			p.token(x.raw, p.level)
		case text:
			switch {
			case last.custom != "":
				if err := p.embedded(x, last.custom, depth); err != nil {
					return "", err
				}
			case last.raw:
				p.rawToken(x)
			default:
				p.space = x.ws != ""
				p.token(x.raw, p.level)
			}
		}
		if p.used > p.limit {
			return "", ErrLimit
		}
		prev = x.kind
	}
	return p.result()
}
