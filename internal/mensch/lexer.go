// Package mensch parses the CSS syntax accepted by Juice.
// Adapted from Mensch 0.3.4 (MIT). See NOTICE.
package mensch

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Point is a one-based location in UTF-16 code units.
type Point struct {
	Line int `json:"line"`
	Col  int `json:"col"`
}
type Position struct {
	Start Point `json:"start"`
	End   Point `json:"end"`
}

type token struct {
	kind, name, value, text, prefix string
	pos                             Position
}

type state byte

const (
	beforeSelector state = iota
	selector
	beforeName
	name
	beforeValue
	value
	paren
	group
	beforeAtValue
	atValue
	comment
	single
	double
)

var atRules = []string{"media", "keyframes", "-webkit-keyframes", "-moz-keyframes", "-ms-keyframes", "-o-keyframes", "font-face", "import", "charset", "supports", "viewport", "namespace", "document", "-moz-document", "page"}

func trim(v string) string {
	return strings.TrimFunc(v, func(r rune) bool { return r == '\ufeff' || r != '\u0085' && unicode.IsSpace(r) })
}

func lex(css string) []token {
	states := []state{beforeSelector}
	top := func() state { return states[len(states)-1] }
	replace := func(s state) { states[len(states)-1] = s }
	push := func(s state) { states = append(states, s) }
	pop := func() {
		if len(states) > 1 {
			states = states[:len(states)-1]
		}
	}
	var buf strings.Builder
	var tokens []token
	depth := 0
	point := Point{1, 1}
	var t token
	start := func(kind string) { t = token{kind: kind, pos: Position{Start: point}} }
	emit := func() { t.pos.End = point; tokens = append(tokens, t); buf.Reset(); t = token{} }
	advance := func(s string) {
		for _, c := range s {
			if c == '\n' {
				point.Line++
				point.Col = 1
			} else {
				point.Col++
				if c > 0xffff {
					point.Col++
				}
			}
		}
	}
	// A failed search for a comment end remains valid for the rest of the input.
	noEnd := false
	for i := 0; i < len(css); {
		c, size := utf8.DecodeRuneInString(css[i:])
		escaped := i > 0 && css[i-1] == '\\'
		rest := css[i+size:]
		s := top()
		keep := false
		switch c {
		case ' ', '\n', '\t', '\r', '\f':
			switch s {
			case selector, value, paren, group, comment, single, double:
				keep = true
			case atValue:
				if c == ' ' {
					keep = true
				} else if c == '\n' {
					t.value = trim(buf.String())
					emit()
					pop()
				}
			}
		case ':':
			switch s {
			case name:
				t.name = trim(buf.String())
				buf.Reset()
				replace(beforeValue)
			case beforeSelector:
				start("selector")
				push(selector)
				keep = true
			default:
				if s == beforeValue {
					replace(value)
				}
				keep = true
			}
		case ';':
			switch s {
			case name, beforeValue, value:
				if v := trim(buf.String()); v != "" {
					t.value = v
					emit()
				}
				replace(beforeName)
			case atValue:
				t.value = trim(buf.String())
				emit()
				pop()
			case beforeName:
			default:
				keep = true
			}
		case '{':
			switch s {
			case selector:
				if escaped {
					keep = true
					break
				}
				t.text = trim(buf.String())
				emit()
				replace(beforeName)
				depth++
			case group:
				t.name = trim(buf.String())
				switch t.kind {
				case "font-face", "viewport", "page":
					push(beforeName)
				default:
					push(beforeSelector)
				}
				emit()
				depth++
			case name:
				t.name = trim(buf.String())
				emit()
				push(beforeName)
				depth++
			case comment, single, double:
				keep = true
			case beforeValue:
				replace(value)
				keep = true
			}
		case '}':
			switch s {
			case beforeName, name, beforeValue, value:
				if buf.Len() > 0 {
					t.value = trim(buf.String())
				}
				if t.name != "" && t.value != "" {
					emit()
				}
				start("end")
				emit()
				pop()
				if top() == group {
					start("at-group-end")
					emit()
					pop()
				}
				if depth > 0 {
					depth--
				}
			case group, beforeSelector, selector:
				if escaped {
					keep = true
					break
				}
				if depth > 0 && len(states) > 1 && states[len(states)-2] == group {
					start("at-group-end")
					emit()
				}
				if depth > 1 {
					pop()
				}
				if depth > 0 {
					depth--
				}
			case single, double, comment:
				keep = true
			}
		case '"', '\'':
			q := single
			if c == '"' {
				q = double
			}
			switch s {
			case single, double:
				if s == q && !escaped {
					pop()
				}
			case beforeAtValue:
				replace(atValue)
				push(q)
			case beforeValue:
				replace(value)
				push(q)
			case comment:
			default:
				if !escaped {
					push(q)
				}
			}
			keep = true
		case '/':
			switch s {
			case comment, single, double:
				keep = true
			case beforeValue, selector, name, value:
				if strings.HasPrefix(rest, "*") {
					if !noEnd {
						if j := strings.Index(css[i:], "*/"); j >= 0 {
							size = j + 2
						} else {
							noEnd = true
						}
					}
				} else {
					if s == beforeValue {
						replace(value)
					}
					keep = true
				}
			default:
				if strings.HasPrefix(rest, "*") {
					start("comment")
					push(comment)
					size++
				} else {
					keep = true
				}
			}
		case '*':
			keep = true
			switch s {
			case comment:
				if strings.HasPrefix(rest, "/") {
					t.text = buf.String()
					point.Col++
					emit()
					point.Col--
					pop()
					size++
					keep = false
				}
			case beforeSelector:
				start("selector")
				push(selector)
			case beforeValue:
				replace(value)
			}
		case '@':
			keep = true
			switch s {
			case comment, single, double:
			case beforeValue:
				replace(value)
			default:
				for _, rule := range atRules {
					if !strings.HasPrefix(rest, rule) {
						continue
					}
					start(rule)
					if strings.HasPrefix(rule, "-") {
						k := strings.LastIndexByte(rule, '-') + 1
						t.kind = rule[k:]
						t.prefix = rule[:k]
					}
					switch rule {
					case "import", "charset", "namespace":
						push(beforeAtValue)
					default:
						push(group)
					}
					size += len(rule)
					keep = false
					break
				}
			}
		case '(', ')':
			if c == '(' && s == value {
				push(paren)
			} else if c == ')' && s == paren {
				pop()
			} else if s == beforeValue {
				replace(value)
			}
			keep = true
		default:
			switch s {
			case beforeSelector:
				start("selector")
				push(selector)
			case beforeName:
				start("property")
				replace(name)
			case beforeValue:
				replace(value)
			case beforeAtValue:
				replace(atValue)
			}
			keep = true
		}
		if keep {
			buf.WriteString(css[i : i+size])
		}
		advance(css[i : i+size])
		i += size
	}
	return tokens
}
