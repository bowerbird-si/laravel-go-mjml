// Adapted from css-what 6.2.2 and css-select 5.2.2. See NOTICE.

// Package selector parses and evaluates CSS selectors on HTML and XML trees.
package selector

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

var (
	errInvalid    = errors.New("invalid CSS selector")
	namePattern   = regexp.MustCompile(`^[^\\#]?(?:\\(?:[\da-f]{1,6}[` + jswhite.Class + `]?|.)|[\w\-\x{b0}-\x{10ffff}])+`)
	escapePattern = regexp.MustCompile(`(?i)\\([\da-f]{1,6}[` + jswhite.Class + `]?|[` + jswhite.Class + `]|.)`)
)

func decode(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	return escapePattern.ReplaceAllStringFunc(s, func(raw string) string {
		x := raw[1:]
		n, err := strconv.ParseUint(jswhite.Trim(x), 16, 32)
		if err != nil {
			return x
		}
		return string(rune(n))
	})
}
func space(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' }
func quote(c byte) bool { return c == '"' || c == '\'' }

type parser struct {
	s     string
	i     int
	xml   bool
	depth int
}

func (p *parser) peek() byte {
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}
func (p *parser) take(c byte) bool {
	if p.peek() != c {
		return false
	}
	p.i++
	return true
}
func (p *parser) skip() {
	for space(p.peek()) {
		p.i++
	}
}
func (p *parser) name() string {
	s := namePattern.FindString(p.s[p.i:])
	p.i += len(s)
	return decode(s)
}
func (p *parser) fold(s string) string {
	if p.xml {
		return s
	}
	return strings.ToLower(s)
}
func (p *parser) readValue(end byte) (string, error) {
	start := p.i
	depth := 0
	for p.i < len(p.s) {
		c := p.peek()
		if c == '\\' {
			p.i++
			if p.i < len(p.s) {
				_, width := utf8.DecodeRuneInString(p.s[p.i:])
				p.i += width
			}
			continue
		}
		if end == 0 && (space(c) || c == ']') {
			break
		}
		if c == end && depth == 0 {
			v := p.s[start:p.i]
			p.i++
			return decode(v), nil
		}
		if end == ')' {
			if c == '(' {
				depth++
			} else if c == ')' {
				depth--
			}
		}
		p.i++
	}
	if end == 0 {
		return decode(p.s[start:p.i]), nil
	}
	return "", errInvalid
}

// A group is a comma-separated union. Each step filters the results of
// the traversal that precedes it. A leading traversal is relative to scope.
type Group []path
type path []step
type step struct {
	relation byte
	filters  []filter
}
type filter struct {
	kind            byte
	name, value, op string
	insensitive     bool
	sub             Group
	a, b            int
}

func (p *parser) attribute() (filter, error) {
	p.i++
	p.skip()
	p.take('|')
	name := p.fold(p.name())
	if name == "" {
		return filter{}, errInvalid
	}
	f := filter{kind: '[', name: name}
	p.skip()
	if p.take(']') {
		return f, nil
	}
	if strings.IndexByte("~^$*!|", p.peek()) >= 0 {
		f.op = string(p.peek())
		p.i++
	}
	if !p.take('=') {
		return f, errInvalid
	}
	f.op += "="
	p.skip()
	end := byte(0)
	if quote(p.peek()) {
		end = p.peek()
		p.i++
	}
	v, err := p.readValue(end)
	if err != nil {
		return f, err
	}
	f.value = v
	p.skip()
	switch p.peek() | 32 {
	case 'i':
		f.insensitive = true
		p.i++
		p.skip()
	case 's':
		p.i++
		p.skip()
	default:
		f.insensitive = !p.xml && strings.Contains(foldedAttrs, " "+name+" ")
	}
	if !p.take(']') {
		return f, errInvalid
	}
	return f, nil
}

const foldedAttrs = " accept accept-charset align alink axis bgcolor charset checked clear codetype color compact declare defer dir direction disabled enctype face frame hreflang http-equiv lang language link media method multiple nohref noresize noshade nowrap readonly rel rev rules scope scrolling selected shape target text type valign valuetype vlink "

func (p *parser) pseudo() (filter, error) {
	p.i++
	element := p.take(':')
	f := filter{kind: ':', name: strings.ToLower(p.name())}
	args := p.take('(')
	if f.name == "" {
		return f, errors.New("Expected name, found " + p.s[p.i-1:])
	}
	if p.depth > 32 {
		return f, errInvalid
	}
	if element {
		f.kind = 'E'
		if args {
			_, err := p.readValue(')')
			return f, err
		}
		return f, nil
	}
	switch f.name {
	case "is", "not", "where", "matches", "has":
		if !args || quote(p.peek()) {
			return f, errInvalid
		}
		p.depth++
		var err error
		f.sub, err = p.group()
		p.depth--
		if err != nil || !p.take(')') {
			return f, errInvalid
		}
		return f, nil
	}
	if args {
		v, err := p.readValue(')')
		if err != nil {
			return f, err
		}
		if (f.name == "contains" || f.name == "icontains") && len(v) > 1 && quote(v[0]) && v[0] == v[len(v)-1] {
			v = v[1 : len(v)-1]
		}
		f.value = decode(v)
	}
	if alias, ok := aliases[f.name]; ok {
		if args {
			return f, errInvalid
		}
		q := parser{s: alias, xml: p.xml, depth: p.depth + 1}
		f.name = "is"
		var err error
		f.sub, err = q.group()
		return f, err
	}
	switch f.name {
	case "empty", "first-child", "last-child", "only-child", "first-of-type", "last-of-type", "only-of-type":
		if args {
			return f, errInvalid
		}
	case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
		var ok bool
		f.a, f.b, ok = formula(f.value)
		if !ok {
			f.kind = '!'
		}
	case "root", "scope", "hover", "active", "visited", "contains", "icontains":
		if !args && (f.name == "contains" || f.name == "icontains") {
			f.value = "null"
		}
	case "first", "last", "eq", "lt", "gt", "nth", "even", "odd":
		f.kind = '@'
	default:
		f.kind = '!'
	}
	return f, nil
}

// Parse compiles CSS for a document. XML comparisons preserve name case.
func Parse(s string, xml bool) (Group, error) {
	p := parser{s: s, xml: xml}
	g, err := p.group()
	if p.i != len(s) {
		if p.i == 0 {
			//lint:ignore ST1005 Keep css-what diagnostics for MJML selectors.
			return nil, errors.New("Empty sub-selector")
		}
		return nil, errors.New("Unmatched selector: " + s[p.i:])
	}
	return g, err
}
func (p *parser) group() (Group, error) {
	p.skip()
	if p.i == len(p.s) {
		return nil, nil
	}
	var g Group
	var steps path
	var current step
	for {
		c := p.peek()
		if p.i >= len(p.s) || c == ',' || c == ')' {
			if len(current.filters) > 0 || current.relation != ' ' && current.relation != 0 {
				steps = append(steps, current)
			}
			if len(steps) == 0 {
				return nil, errInvalid
			}
			g = append(g, steps)
			if c != ',' {
				return g, nil
			}
			p.i++
			p.skip()
			steps = nil
			current = step{}
			continue
		}
		if strings.HasPrefix(p.s[p.i:], "/*") {
			j := strings.Index(p.s[p.i+2:], "*/")
			if j < 0 {
				return nil, errInvalid
			}
			p.i += j + 4
			if len(steps) == 0 && len(current.filters) == 0 {
				p.skip()
			}
			continue
		}
		if space(c) || strings.IndexByte(">+~<", c) >= 0 {
			if len(current.filters) > 0 {
				steps = append(steps, current)
			} else if current.relation != 0 && current.relation != ' ' {
				return nil, errInvalid
			}
			if space(c) {
				c = ' '
			}
			current = step{relation: c}
			p.i++
			p.skip()
			continue
		}
		var f filter
		var err error
		switch c {
		case '.', '#':
			p.i++
			f = filter{kind: '[', name: "id", op: "=", value: p.name()}
			if c == '.' {
				f.name = "class"
				f.op = "~="
			}
			if f.value == "" {
				return nil, errInvalid
			}
		case '[':
			f, err = p.attribute()
		case ':':
			f, err = p.pseudo()
		case '*':
			p.i++
			if p.take('|') && !p.take('*') {
				return nil, errInvalid
			}
			f.kind = '*'
		case '|':
			return nil, errInvalid
		default:
			f = filter{kind: 't', name: p.fold(p.name())}
			if f.name == "" || p.peek() == '|' {
				return nil, errInvalid
			}
		}
		if err != nil {
			return nil, err
		}
		current.filters = append(current.filters, f)
	}
}
