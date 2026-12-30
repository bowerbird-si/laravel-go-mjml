// Adapted from PostCSS 8.5.35 (MIT). See NOTICE.

// Package postcss implements the CSS parser and lite preset used by MJML.
package postcss

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	word     byte = 'w'
	comment  byte = 'c'
	quoted   byte = 'q'
	brackets byte = 'b'
	at       byte = '@'
	ws       byte = ' '
)

type token struct {
	kind       byte
	start, end int
	raw        string
}
type lexer struct {
	css           string
	pos, badParen int
}

func space(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' }
func hex(c byte) bool   { return c >= '0' && c <= '9' || c|32 >= 'a' && c|32 <= 'f' }
func syntax(s string, pos int, msg string) error {
	prefix := s[:min(len(s), max(pos, 0))]
	row := strings.Count(prefix, "\n") + 1
	col := 1
	for _, c := range prefix[strings.LastIndexByte(prefix, '\n')+1:] {
		col++
		if c > 0xffff {
			col++
		}
	}
	return fmt.Errorf("<css input>:%d:%d: %s", row, col, msg)
}
func stop(s string, i int, c byte) int {
	for i < len(s) {
		if s[i] == c {
			return i + 1
		}
		if s[i] == '\\' {
			i++
		}
		i++
	}
	return -1
}
func (l *lexer) next() (token, error) {
	s := l.css
	start := l.pos
	if start >= len(s) {
		return token{start: start, end: start}, nil
	}
	k := s[start]
	i := start + 1
	switch k {
	case ' ', '\t', '\n', '\r', '\f':
		k = ws
		for i < len(s) && space(s[i]) {
			i++
		}
	case '[', ']', '{', '}', ':', ';', ')':
	case '(':
		url := start >= 3 && strings.EqualFold(s[start-3:start], "url") && (start == 3 || strings.IndexByte(" \t\r\n\f\"'(),/:;[]{}", s[start-4]) >= 0)
		j := i
		if url {
			for j < len(s) && space(s[j]) {
				j++
			}
		}
		if url && (j == len(s) || s[j] != '\'' && s[j] != '"') {
			i = stop(s, i, ')')
			if i < 0 {
				return token{}, syntax(s, start, "Unclosed bracket")
			}
			k = brackets
		} else if start > l.badParen {
			end := strings.IndexByte(s[i:], ')')
			if end < 0 {
				l.badParen = len(s)
			} else if strings.ContainsAny(s[i:i+end], "\r\n\"'(/\\") {
				l.badParen = i + end
			} else {
				k = brackets
				i += end + 1
			}
		}
	case '\'', '"':
		i = stop(s, i, k)
		if i < 0 {
			return token{}, syntax(s, start, "Unclosed string")
		}
		k = quoted
	case '@':
		for i < len(s) && strings.IndexByte("\t\n\f\r \"#'()/;[\\]{}", s[i]) < 0 {
			i++
		}
	case '\\':
		k = word
		for i < len(s) && s[i] == '\\' {
			i++
		}
		if (i-start)%2 == 1 && i < len(s) && s[i] != '/' && !space(s[i]) {
			if hex(s[i]) {
				for i < len(s) && hex(s[i]) {
					i++
				}
				if strings.HasPrefix(s[i:], "\r\n") {
					i += 2
				} else if i < len(s) && space(s[i]) {
					i++
				}
			} else {
				_, n := utf8.DecodeRuneInString(s[i:])
				i += n
			}
		}
	default:
		if k == '/' && i < len(s) && s[i] == '*' {
			end := strings.Index(s[i+1:], "*/")
			if end < 0 {
				return token{}, syntax(s, start, "Unclosed comment")
			}
			i += end + 3
			k = comment
		} else {
			k = word
			for i < len(s) && strings.IndexByte("\t\n\f\r !\"#'():;@[\\]{}", s[i]) < 0 && !strings.HasPrefix(s[i:], "/*") {
				i++
			}
		}
	}
	l.pos = i
	return token{k, start, i, s[start:i]}, nil
}
func (t token) blank() bool { return t.kind == ws || t.kind == comment }
func join(tokens []token) string {
	var b strings.Builder
	for _, t := range tokens {
		b.WriteString(t.raw)
	}
	return b.String()
}
