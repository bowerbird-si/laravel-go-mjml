// Adapted from htmlparser2 7, 9 and 10 (MIT). See NOTICE.

package dom

import (
	"cmp"
	"golang.org/x/net/html"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Options describes the parser and serializer settings chosen by the MJML pipeline.
type Options struct {
	// SeparateRootText retains individual tokenizer events for PostHTML.
	SeparateRootText                         bool
	Version                                  int
	XML, Decode, CDATA, SelfClosing          bool
	KeepTags, KeepAttrs, FoldTags, FoldAttrs bool
	EmptyAttrs, SlashVoid, ExpandXML, UTF8   bool
}
type token struct {
	kind      html.NodeType
	data      string
	attrs     []html.Attribute
	slash     bool
	emitEmpty bool
}

const (
	Directive html.NodeType = 100
	CDATA     html.NodeType = 101
)

type scanner struct {
	Options
	input, special, base string
	trailing             string
	pending, resumed     bool
}

func space(c byte) bool    { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }
func boundary(c byte) bool { return space(c) || c == '>' || c == '/' }
func (s *scanner) start(c byte) bool {
	if s.XML {
		return !boundary(c)
	}
	return c|32 >= 'a' && c|32 <= 'z'
}
func (s *scanner) tag(v string) string {
	if s.FoldTags || !s.XML && !s.KeepTags {
		return strings.ToLower(v)
	}
	return v
}
func (s *scanner) text(n int, decode bool) token {
	input := s.input
	v := input[:n]
	s.input = s.input[n:]
	if decode && s.Decode {
		if s.Version == 7 && s.base != "" && strings.Contains(v, "&") {
			// In v7 the entity state returns to the previous raw-text
			// sequence, even immediately after the matching end tag.
			i := strings.IndexByte(v, '&')
			end := i + 1
			for end < len(v) && (v[end]|32 >= 'a' && v[end]|32 <= 'z' || v[end] >= '0' && v[end] <= '9' || v[end] == '#') {
				end++
			}
			if end < len(v) && v[end] == ';' {
				end++
			}
			if i+1 < len(v) && v[i+1] != '#' {
				_, _, length := reference(v[i:], false, false, 7)
				end = i + length
			}
			decoded := unescape(v[:end], false, false, 7)
			if !s.resumed && end < len(v) && (space(v[end]) || v[end] == '>') {
				if decoded == v[:end] {
					decoded = beforeSequence(input[:end], len(s.base)+2)
				}
				var closed bool
				_, s.input, closed = strings.Cut(input[end:], ">")
				s.pending = !closed
				return token{kind: html.TextNode, data: decoded}
			}
			s.resumed = true
			s.special = s.base
			if s.base != "title" {
				return token{kind: html.TextNode, data: decoded + v[end:]}
			}
		}
		v = unescape(v, s.XML, false, s.Version)
	}
	return token{kind: html.TextNode, data: v}
}

// The tokenizer indexes JavaScript strings in UTF-16 code units.
func beforeSequence(v string, units int) string {
	for units > 0 && len(v) > 0 {
		c, n := utf8.DecodeLastRuneInString(v)
		v = v[:len(v)-n]
		units--
		if c > 0xffff {
			units--
		}
	}
	return v
}
func (s *scanner) next() token {
	for len(s.input) > 0 {
		v := s.input
		if name := s.special; name != "" {
			s.special = ""
			for i := 0; i < len(v); {
				j := strings.IndexByte(v[i:], '<')
				if j < 0 {
					break
				}
				i += j
				end := i + 2 + len(name)
				if end < len(v) && v[i+1] == '/' && strings.EqualFold(v[i+2:end], name) && (space(v[end]) || v[end] == '>') {
					if i != 0 {
						s.resumed = true
						t := s.text(i, name == "title")
						s.resumed = false
						s.special = ""
						return t
					}
					return s.closeTag()
				}
				i++
			}
			s.resumed = true
			return s.text(len(v), name == "title")
		}
		if len(v) == 1 || v[0] != '<' {
			i := strings.IndexByte(v[1:], '<')
			if i < 0 {
				return s.text(len(v), true)
			}
			return s.text(i+1, true)
		}
		switch v[1] {
		case '!', '?':
			return s.declaration()
		case '/':
			return s.closeTag()
		default:
			if s.start(v[1]) {
				return s.openTag()
			}
			i := strings.IndexByte(v[1:], '<')
			if i < 0 {
				return s.text(len(v), true)
			}
			return s.text(i+1, true)
		}
	}
	if s.pending {
		s.pending = false
		v := s.trailing
		s.trailing = ""
		return token{kind: html.TextNode, data: v, emitEmpty: true}
	}
	return token{}
}
func (s *scanner) declaration() token {
	v := s.input
	s.input = ""
	if strings.HasPrefix(v, "<!--") {
		if s.Version == 7 && s.base != "" {
			s.base = "-->"
			s.resumed = true
		}
		j := strings.Index(v[2:], "-->")
		if j < 0 {
			return token{kind: html.CommentNode, data: v[4:]}
		}
		s.input = v[j+5:]
		return token{kind: html.CommentNode, data: v[4:max(4, j+2)]}
	}
	if len(v) >= 9 && strings.EqualFold(v[:9], "<![CDATA[") {
		if s.Version == 7 && s.base != "" {
			s.base = "]]>"
			s.resumed = true
		}
		data, rest, _ := strings.Cut(v[9:], "]]>")
		s.input = rest
		if s.XML || s.CDATA {
			return token{kind: CDATA, data: data}
		}
		return token{kind: html.CommentNode, data: "[CDATA[" + data + "]]"}
	}
	start := 2
	if v[1] == '!' && len(v) > 2 {
		start++
		if v[2] == '-' && len(v) > 3 {
			start++
		}
	}
	end := strings.IndexByte(v[start:], '>')
	if end < 0 {
		return token{kind: html.TextNode, data: v[2:]}
	}
	data, rest, ok := strings.Cut(v[start:], ">")
	data = v[2:start] + data
	s.input = rest
	if !ok {
		return token{kind: html.TextNode, data: data}
	}
	return token{kind: Directive, data: v[1:2] + data}
}
func (s *scanner) closeTag() token {
	v := s.input
	s.input = ""
	i := 2
	for i < len(v) && space(v[i]) {
		i++
	}
	if i == len(v) {
		return token{kind: html.TextNode, data: v}
	}
	if v[i] == '>' {
		s.input = v[i+1:]
		return token{kind: html.TextNode, data: v[:i+1]}
	}
	if !s.start(v[i]) {
		val, rest, ok := strings.Cut(v[i:], ">")
		s.input = rest
		if !ok {
			return token{kind: html.TextNode, data: val}
		}
		return token{kind: html.CommentNode, data: val}
	}
	j := i
	for j < len(v) && v[j] != '>' && !space(v[j]) {
		j++
	}
	if j == len(v) {
		return token{}
	}
	if !strings.Contains(v[j:], ">") {
		s.pending = true
		if s.Version >= 9 {
			_, size := utf8.DecodeLastRuneInString(v)
			s.trailing = v[len(v)-size:]
		}
	}
	_, s.input, _ = strings.Cut(v[j:], ">")
	return token{kind: html.ElementNode, data: s.tag(v[i:j]), slash: true}
}

// End tags have nil attrs. Opening tags always have a non-nil slice.
func (s *scanner) openTag() token {
	v := s.input
	s.input = ""
	i := 2
	for i < len(v) && !boundary(v[i]) {
		i++
	}
	if i == len(v) {
		if !s.XML {
			for _, special := range []string{"script", "style", "title", "textarea", "xmp"} {
				if (special != "textarea" || s.Version >= 9) && (special != "xmp" || s.Version >= 10) && strings.HasPrefix(special, strings.ToLower(v[1:])) {
					return token{kind: html.TextNode, data: v[1:]}
				}
			}
		}
		return token{}
	}
	name := s.tag(v[1:i])
	t := token{kind: html.ElementNode, data: name, attrs: []html.Attribute{}}
	seen := map[string]bool{}
	numericKeys := false
	for i < len(v) {
		if space(v[i]) {
			i++
			continue
		}
		if v[i] == '/' {
			i++
			for i < len(v) && space(v[i]) {
				i++
			}
			if i == len(v) {
				if s.Version == 7 {
					return token{kind: html.TextNode, emitEmpty: true}
				}
				return token{kind: html.TextNode, data: v[len(v)-1:]}
			}
			if v[i] != '>' {
				continue
			}
			t.slash = true
		}
		if v[i] == '>' {
			s.input = v[i+1:]
			if !t.slash && !s.XML {
				k := strings.ToLower(name)
				if k == "script" || k == "style" || k == "title" || k == "textarea" && s.Version >= 9 || k == "xmp" && s.Version >= 10 {
					s.special = k
				}
			}
			s.base = s.special
			s.resumed = false
			if numericKeys {
				slices.SortStableFunc(t.attrs, func(a, b html.Attribute) int { return cmp.Compare(arrayIndex(a.Key), arrayIndex(b.Key)) })
			}
			return t
		}
		start := i
		i++
		for i < len(v) && !boundary(v[i]) && v[i] != '=' {
			i++
		}
		key := v[start:i]
		if s.FoldAttrs || !s.XML && !s.KeepAttrs {
			key = strings.ToLower(key)
		}
		for i < len(v) && space(v[i]) {
			i++
		}
		val := ""
		if i < len(v) && v[i] == '=' {
			i++
			for i < len(v) && space(v[i]) {
				i++
			}
			if i == len(v) {
				break
			}
			if q := v[i]; q == '\'' || q == '"' {
				i++
				end := strings.IndexByte(v[i:], q)
				if end < 0 {
					break
				}
				val = v[i : i+end]
				i += end + 1
			} else {
				start = i
				for i < len(v) && !space(v[i]) && v[i] != '>' {
					i++
				}
				val = v[start:i]
			}
		}
		if !seen[key] && key != "__proto__" {
			seen[key] = true
			numericKeys = numericKeys || arrayIndex(key) < 1<<32
			if s.Decode {
				val = unescape(val, s.XML, true, s.Version)
			}
			t.attrs = append(t.attrs, html.Attribute{Key: key, Val: val})
		}
	}
	return token{}
}

// Object.keys enumerates canonical array indices before ordinary names.
func arrayIndex(key string) uint64 {
	if len(key) == 0 || key[0] < '0' || key[0] > '9' || len(key) > 1 && key[0] == '0' {
		return 1 << 32
	}
	if n, err := strconv.ParseUint(key, 10, 32); err == nil && n < 1<<32-1 {
		return n
	}
	return 1 << 32
}

// ScanMJML emits htmlparser2 9 events with undecoded values, case-sensitive
// attributes, CDATA text and explicit self-closing tags. Raw spans index the
// original source so ending components can retain nested markup verbatim.
func ScanMJML(src string) func(func(Event) bool) {
	return func(yield func(Event) bool) {
		s := scanner{Options: Options{Version: 9, KeepAttrs: true, CDATA: true, SelfClosing: true}, input: src}
		for len(s.input) > 0 || s.pending {
			before := s.input
			t := s.next()
			raw := before[:len(before)-len(s.input)]
			if t.kind == html.ErrorNode || raw == "<!--" && t.kind == html.CommentNode {
				return
			}
			e := Event{Raw: raw, Data: t.data, Attrs: t.attrs}
			switch t.kind {
			case html.ElementNode:
				if t.attrs == nil {
					e.Kind = html.EndTagToken
				} else if t.slash || void(t.data) {
					e.Kind = html.SelfClosingTagToken
				} else {
					e.Kind = html.StartTagToken
				}
			case html.CommentNode:
				e.Kind = html.CommentToken
			case CDATA, html.TextNode:
				e.Kind = html.TextToken
			default:
				e.Kind = html.DoctypeToken
			}
			if !yield(e) {
				return
			}
		}
	}
}

type Event struct {
	Kind      html.TokenType
	Raw, Data string
	Attrs     []html.Attribute
}
