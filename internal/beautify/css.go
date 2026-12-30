// Adapted from js-beautify 2.0.3 CSS formatting (MIT). See NOTICE.
package beautify

import (
	"regexp"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

var ignoreStart = regexp.MustCompile(`/\*[` + jswhite.Class + `]*beautify[` + jswhite.Class + `]+ignore:start[` + jswhite.Class + `]*\*/`)
var ignoreEnd = regexp.MustCompile(`/\*[` + jswhite.Class + `]*beautify[` + jswhite.Class + `]+ignore:end[` + jswhite.Class + `]*\*/`)

// For each character, record whether a nested selector's opening brace
// precedes the next semicolon, closing brace or unmatched parenthesis.
func nestedSelectors(s string) []bool {
	next := make([]bool, len(s)+2)
	// The first non-parenthesis delimiter inside any nested function
	// still terminates the scan. A matched ')' resumes at its successor.
	end := len(s)
	var stack [][2]int
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case '{', ';', '}':
			end = i
		case ')':
			stack = append(stack, [2]int{i, end})
			end = i
		case '(':
			if len(stack) > 0 {
				pair := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if end == pair[0] {
					end = pair[1]
				}
			}
		}
		next[i] = end < len(s) && s[end] == '{'
	}
	return next
}
func CSS(src string, limit int) (string, error) {
	s, out := start(src, limit)
	level, nested, parens := 0, 0, 0
	var rule, value, conditional, at, scss, grid bool
	var prev byte
	nestedAt := nestedSelectors(s)
	nameEnd := 0
	i := 0
	peek := func() byte {
		if i >= len(s) {
			return 0
		}
		return s[i]
	}
	eat := func(allow bool) {
		for i < len(s) && whitespace(s[i]) {
			if allow && s[i] == '\n' {
				out.newline(true)
				allow = false
			}
			i++
		}
	}
	read := func(end string) string {
		start := i
		for i < len(s) {
			ch := s[i]
			i++
			if ch == '\\' {
				if i == len(s) {
					return s[start:] + "null"
				}
				i++
				continue
			}
			if ch == '\n' || strings.IndexByte(end, ch) >= 0 {
				break
			}
		}
		return s[start:i]
	}
	print := func(v string) { out.token(v, level) }
	down := func() {
		if level > 0 {
			level--
		}
	}
	for i < len(s) {
		from := i
		eat(false)
		spaced := i != from
		if i >= len(s) {
			break
		}
		pos := i
		c := s[i]
		i++
		if c == '\\' && i < len(s) {
			i++
			c = 0
		}
		token := s[pos:i]
		back := func(v string) bool { return pos >= len(v) && strings.EqualFold(s[pos-len(v):pos], v) }
		switch {
		case c == '/' && peek() == '*':
			out.newline(false)
			end := strings.Index(s[i+1:], "*/")
			if end < 0 {
				i = len(s)
			} else {
				i += end + 3
			}
			if ignoreStart.MatchString(s[pos:i]) {
				if loc := ignoreEnd.FindStringIndex(s[i:]); loc != nil {
					i += loc[1]
				} else {
					i = len(s)
				}
			}
			print(s[pos:i])
			eat(true)
			out.newline(false)
		case c == '/' && peek() == '/':
			out.space = true
			for i < len(s) && s[i] != '\n' {
				i++
			}
			print(s[pos:i])
			eat(true)
		case (c == '@' || c == '#') && peek() == '{':
			out.space = out.space || spaced
			print(token + read("}"))
		case c == '$' || c == '@':
			out.space = out.space || spaced
			print(token)
			// Several @ or $ tokens can share the next delimiter.
			nameEnd = max(nameEnd, i)
			for nameEnd < len(s) && strings.IndexByte(": ,;{}()[]/='\"", s[nameEnd]) < 0 {
				nameEnd++
			}
			name := s[i:min(nameEnd+1, len(s))]
			property := false
			if strings.HasSuffix(name, " ") || strings.HasSuffix(name, ":") {
				name = strings.TrimRight(read(": "), " \r\n\t\f")
				property = strings.Contains(name, ":")
				print(name)
				out.space = true
			}
			if parens == 0 && property {
				value = true
				level++
			} else if c == '@' {
				switch name {
				case "media", "supports", "document":
					nested++
					conditional = true
				case "page", "font-face", "keyframes":
					nested++
				default:
					if parens == 0 && !value {
						at = true
					}
				}
			}
		case c == '{':
			if value {
				value = false
				down()
			}
			at = false
			if conditional {
				conditional = false
				rule = level >= nested
			} else {
				rule = level >= nested-1
			}
			if rule && len(out.lines) > 1 && out.lines[len(out.lines)-2].last != "{" {
				out.above()
			}
			out.space = prev != '('
			if prev != '(' && prev != ',' {
				level++
			}
			print(token)
			eat(true)
			out.newline(false)
		case c == '}':
			down()
			out.newline(false)
			if prev == '{' {
				out.trim()
			}
			if value {
				down()
				value = false
			}
			print(token)
			rule = false
			if nested > 0 {
				nested--
			}
			eat(true)
			out.newline(false)
			if !out.blank() && peek() != '}' {
				out.newline(true)
			}
			if peek() == ')' {
				out.trim()
			}
		case c == ':':
			if back("grid-template-areas") || back("grid-template") {
				grid = true
			}
			if (rule || conditional) && !back("&") && !nestedAt[i+1] && !back("(") && !at && parens == 0 {
				print(":")
				if !value {
					value = true
					out.space = true
					eat(true)
					level++
				}
			} else {
				out.space = out.space || back(" ")
				if peek() == ':' {
					i++
					print("::")
				} else {
					print(":")
				}
			}
		case quote(c):
			out.space = out.space || quote(prev) || spaced
			print(token + read(token))
			eat(true)
		case c == ';':
			grid = false
			if parens == 0 {
				if value {
					down()
					value = false
				}
				at = false
				print(token)
				eat(true)
				if peek() != '/' {
					out.newline(false)
				}
			} else {
				print(token)
				eat(true)
				out.space = true
			}
		case c == '(':
			if back("url") {
				print(token)
				eat(false)
				parens++
				level++
				if i < len(s) && peek() != ')' && !quote(peek()) {
					first := s[i : i+1]
					i++
					print(first + read(")"))
					parens--
					down()
				}
			} else {
				out.space = out.space || spaced || back("with")
				print(token)
				if value && prev == '$' {
					out.newline(false)
					scss = true
				} else {
					eat(false)
					parens++
					level++
				}
			}
		case c == ')':
			if parens > 0 {
				parens--
				down()
			}
			if scss && peek() == ';' {
				scss = false
				down()
				out.newline(false)
			}
			print(token)
		case c == ',':
			print(token)
			eat(true)
			if (!value || scss) && parens == 0 && !at {
				out.newline(false)
			} else {
				out.space = true
			}
		case (c == '>' || c == '+' || c == '~') && !value && parens == 0:
			print(token)
			eat(false)
		case c == ']':
			print(token)
		case c == '[':
			out.space = out.space || spaced
			print(token)
		case c == '=':
			eat(false)
			print(token)
		case c == '!' && !back("\\"):
			out.space = true
			print(token)
		default:
			out.space = out.space || quote(prev) || spaced
			print(token)
			if peek() == '\n' && grid {
				out.newline(false)
			}
		}
		prev = c
	}
	return out.result()
}
