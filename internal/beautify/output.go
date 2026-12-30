// Package beautify formats HTML, JavaScript and CSS using MJML's js-beautify settings.
// Adapted from js-beautify 2.0.3 (MIT). See NOTICE.
package beautify

import (
	"errors"
	"regexp"
	"strings"
)

var ErrLimit = errors.New("formatted document exceeds output limit")
var breaks = regexp.MustCompile("\r\n|[\r\n]")

type line struct {
	text   []byte
	last   string
	indent int
}
type output struct {
	lines       []line
	base, eol   string
	space       bool
	limit, used int
}

func start(s string, limit int) (string, *output) {
	eol := breaks.FindString(s)
	if eol == "" {
		eol = "\n"
	} else if strings.ContainsRune(s, '\r') {
		s = breaks.ReplaceAllString(s, "\n")
	}
	base := s[:len(s)-len(strings.TrimLeft(s, "\t "))]
	return s, &output{lines: []line{{}}, base: base, eol: eol, limit: limit}
}
func (o *output) current() *line { return &o.lines[len(o.lines)-1] }
func (o *output) empty() bool    { return len(o.current().text) == 0 }
func (o *output) blank() bool {
	return o.empty() && (len(o.lines) == 1 || len(o.lines[len(o.lines)-2].text) == 0)
}
func (o *output) newline(force bool) {
	if o.empty() && (!force || len(o.lines) == 1) {
		return
	}
	o.lines = append(o.lines, line{})
}
func (o *output) trim() {
	for len(o.lines) > 1 && o.empty() {
		o.lines = o.lines[:len(o.lines)-1]
	}
}
func (o *output) above() {
	for i := len(o.lines) - 2; i >= 0; i-- {
		p := o.lines[i]
		if len(p.text) == 0 {
			return
		}
		if p.text[0] != '/' && p.last != "," {
			o.lines = append(o.lines, line{})
			copy(o.lines[i+2:], o.lines[i+1:])
			o.lines[i+1] = line{}
			return
		}
	}
}
func (o *output) token(v string, level int) {
	l := o.current()
	if len(l.text) == 0 {
		if len(o.lines) == 1 && level > 0 {
			level = 0
		}
		l.indent = level
		if level >= 0 {
			o.used += len(o.base) + 2*level
		}
	} else if o.space {
		o.used++
		l.text = append(l.text, ' ')
	}
	o.space = false
	o.used += len(v)
	l.last = v
	l.text = append(l.text, v...)
}
func (o *output) result() (string, error) {
	o.trim()
	var b strings.Builder
	for i, l := range o.lines {
		if i != 0 {
			b.WriteByte('\n')
		}
		if len(l.text) > 0 {
			if l.indent >= 0 {
				if b.Len()+len(o.base)+2*l.indent > o.limit {
					return "", ErrLimit
				}
				b.WriteString(o.base)
				b.WriteString(strings.Repeat("  ", l.indent))
			}
			b.Write(l.text)
		}
		if b.Len() > o.limit {
			return "", ErrLimit
		}
	}
	v := strings.TrimRight(b.String(), "\n")
	if o.eol != "\n" {
		v = strings.ReplaceAll(v, "\n", o.eol)
	}
	if len(v) > o.limit {
		return "", ErrLimit
	}
	return v, nil
}
func whitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == '\v'
}
func quote(c byte) bool { return c == '"' || c == '\'' }
