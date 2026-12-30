// Adapted from js-beautify 2.0.3 HTML tokenization (MIT). See NOTICE.

package beautify

import (
	"regexp"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

const (
	opening byte = iota + 1
	closing
	comment
	text
	attr
	equals
	val
)

type token struct {
	kind    byte
	raw, ws string
	closed  int
}

func until(s string, start int, end string) int {
	if j := strings.Index(s[start:], end); j >= 0 {
		return start + j + len(end)
	}
	return len(s)
}

var endTag = map[string]*regexp.Regexp{
	"style":    regexp.MustCompile(`(?i)</style[\t\n ]*>`),
	"script":   regexp.MustCompile(`(?i)</script[\t\n ]*>`),
	"pre":      regexp.MustCompile(`(?i)</pre[\t\n ]*>`),
	"textarea": regexp.MustCompile(`(?i)</textarea[\t\n ]*>`),
}
var htmlIgnore = regexp.MustCompile(`<!--[` + jswhite.Class + `]*beautify[` + jswhite.Class + `]+ignore:start[` + jswhite.Class + `]*-->`)
var htmlResume = regexp.MustCompile(`<!--[` + jswhite.Class + `]*beautify[` + jswhite.Class + `]+ignore:end[` + jswhite.Class + `]*-->`)

func commentEnd(s string, i int) int {
	switch {
	case strings.HasPrefix(s[i:], "<!--"):
		end := until(s, i+4, "-->")
		if htmlIgnore.MatchString(s[i:end]) {
			if pos := htmlResume.FindStringIndex(s[end:]); pos != nil {
				return end + pos[1]
			}
			return len(s)
		}
		return end
	case strings.HasPrefix(s[i:], "<![CDATA["):
		return until(s, i+9, "]]>")
	case strings.HasPrefix(s[i:], "<!["):
		return until(s, i+3, "]>")
	case strings.HasPrefix(s[i:], "<?"):
		return until(s, i+2, "?>")
	}
	return i
}
func part(s string, i int, kind byte) int {
	for i < len(s) {
		v := s[i:]
		if len(v) > 1 && (v[0] == '<' || v[0] == '{') {
			switch {
			case strings.HasPrefix(v, "<?php") || strings.HasPrefix(v, "<?=") || strings.HasPrefix(v, "<? "):
				i = until(s, i+3, "?>")
				continue
			case strings.HasPrefix(v, "<%") && len(v) > 2 && v[2] != '%':
				i += 3
				for i < len(s) {
					if i+2 < len(s) && s[i] != '%' && s[i+1:i+3] == "%>" {
						i += 3
						break
					}
					i++
				}
				continue
			case strings.HasPrefix(v, "{#"):
				i = until(s, i+2, "#}")
				continue
			case strings.HasPrefix(v, "{%"):
				i = until(s, i+2, "%}")
				continue
			case strings.HasPrefix(v, "{{"):
				if kind == text {
					return i
				}
				if strings.HasPrefix(v, "{{!--") {
					i = until(s, i+5, "--}}")
				} else if strings.HasPrefix(v, "{{{") {
					i = until(s, i+3, "}}}")
				} else {
					i = until(s, i+2, "}}")
				}
				continue
			}
		}
		c := s[i]
		if quote(kind) {
			if c == kind {
				return i + 1
			}
		} else if c == ' ' || c == '\t' || c == '\n' || kind == text && c == '<' || kind == opening && (c == '>' || c == '/') || kind == attr && (c == '=' || c == '>' || strings.HasPrefix(v, "/>")) {
			break
		}
		i++
	}
	return i
}
func tokenize(s string) ([]token, error) {
	var result []token
	open := -1
	special := ""
	for i := 0; i < len(s); {
		if len(result) > 1000000 {
			return nil, ErrLimit
		}
		start := i
		for i < len(s) && (s[i] == ' ' || s[i] == '\n' || s[i] == '\t') {
			i++
		}
		if i == len(s) {
			break
		}
		t := token{ws: s[start:i], kind: text}
		start = i
		v := s[i:]
		if strings.HasPrefix(v, "{{") {
			special = ""
		}
		if special != "" {
			name := special
			special = ""
			if (name == "style" || name == "script") && (strings.HasPrefix(v, "<!--") || strings.HasPrefix(v, "<![CDATA[")) {
				i = commentEnd(s, i)
			} else if loc := endTag[name].FindStringIndex(v); loc != nil {
				i += loc[0]
			} else {
				i = len(s)
			}
		}
		switch {
		case i > start:
		case open >= 0 && result[open].raw[0] == '{':
			if strings.HasPrefix(v, "}}") {
				i += 2
				t.kind = closing
			} else if j := strings.Index(v, "}}"); j >= 0 {
				i += j
			} else {
				i = len(s)
			}
		case open >= 0:
			switch {
			case v[0] == '>':
				i++
				t.kind = closing
			case strings.HasPrefix(v, "/>"):
				i += 2
				t.kind = closing
			case v[0] == '=':
				i++
				t.kind = equals
			case quote(v[0]):
				i = part(s, i+1, v[0])
				t.kind = val
			default:
				i = part(s, i, attr)
				t.kind = attr
				if result[len(result)-1].kind == equals {
					t.kind = val
				}
			}
		case strings.HasPrefix(v, "{{"):
			if strings.HasPrefix(v, "{{!") {
				t.kind = comment
				if strings.HasPrefix(v, "{{!--") {
					i = until(s, i+5, "--}}")
				} else {
					i = until(s, i+3, "}}")
				}
			} else {
				t.kind = opening
				if k := strings.IndexAny(v, "\t\n }"); k >= 0 {
					i += k
				} else {
					i = len(s)
				}
			}
		default:
			i = part(s, i, text)
			if i == start {
				if j := commentEnd(s, i); j != i {
					t.kind = comment
					i = j
				} else {
					t.kind = opening
					i++
					if i < len(s) && s[i] == '/' {
						i++
					}
					i = part(s, i, opening)
				}
			}
		}
		if i == start {
			i++
		}
		t.raw = s[start:i]
		if t.kind == opening {
			open = len(result)
		} else if t.kind == closing {
			result[open].closed = len(result)
			if t.raw == ">" {
				name := strings.ToLower(result[open].raw[1:])
				if endTag[name] != nil {
					special = name
				}
			}
			open = -1
		}
		result = append(result, t)
	}
	return result, nil
}
