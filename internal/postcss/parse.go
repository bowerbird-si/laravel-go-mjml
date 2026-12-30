// Adapted from PostCSS 8.5.35 (MIT). See NOTICE.

package postcss

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

type node struct {
	keepValue                                                         bool
	kind                                                              byte
	offset                                                            int
	name, value, before, after, between, afterName, ownSemi, priority string
	children                                                          []*node
	block, semicolon                                                  bool
}

// Sheet is a lossless CSS syntax tree.
type Sheet struct {
	root *node
	bom  string
}
type parser struct {
	lexer
	stack  []*node
	spaces strings.Builder
}

func (p *parser) parent() *node { return p.stack[len(p.stack)-1] }
func (p *parser) push(t token, kind byte) *node {
	n := &node{kind: kind, offset: t.start, before: p.spaces.String()}
	p.spaces.Reset()
	parent := p.parent()
	if kind != comment {
		parent.semicolon = false
	}
	parent.children = append(parent.children, n)
	return n
}
func (p *parser) open(n *node) error {
	if len(p.stack) > 1024 {
		return syntax(p.css, n.offset, "Unclosed block")
	}
	p.stack = append(p.stack, n)
	n.block = true
	return nil
}
func (p *parser) unknown(t token) error {
	if t.kind == ws {
		return errors.New("<css input>: Unknown word " + t.raw)
	}
	// A backslash consumes one UTF-16 unit. An unmatched high surrogate
	// cannot be returned as UTF-8, so use the Unicode replacement character.
	if strings.HasPrefix(t.raw, "\\") {
		if c, _ := utf8.DecodeRuneInString(t.raw[1:]); c > 0xffff {
			t.raw = "\\�"
		}
	}
	if t.start >= 5 && p.css[t.start-5] == '\\' {
		if c, _ := utf8.DecodeLastRuneInString(p.css[:t.start]); c > 0xffff {
			return syntax(p.css[:t.start-4]+"�", t.start-1, "Unknown word �"+t.raw)
		}
	}
	return syntax(p.css, t.start, "Unknown word "+t.raw)
}

// Parse retains whitespace and comments for subsequent transformations.
func Parse(s string) (*Sheet, error) {
	sheet := &Sheet{root: &node{}}
	if strings.HasPrefix(s, "\ufeff") || strings.HasPrefix(s, "\ufffe") {
		sheet.bom = "\ufeff"
		s = s[3:]
	}
	p := parser{lexer: lexer{css: s, badParen: -1}, stack: []*node{sheet.root}}
	for p.pos < len(s) {
		t, err := p.next()
		if err != nil {
			return nil, err
		}
		parent := p.parent()
		switch t.kind {
		case ws:
			p.spaces.WriteString(t.raw)
		case ';':
			p.spaces.WriteByte(';')
			if count := len(parent.children); count > 0 {
				last := parent.children[count-1]
				if last.kind == 'r' && last.ownSemi == "" {
					last.ownSemi = p.spaces.String()
					p.spaces.Reset()
				}
			}
		case '}':
			if len(p.stack) == 1 {
				return nil, syntax(s, t.start, "Unexpected }")
			}
			parent.after = p.spaces.String()
			p.spaces.Reset()
			p.stack = p.stack[:len(p.stack)-1]
		case comment:
			p.push(t, comment).value = t.raw
		case at:
			err = p.atRule(t)
		case '{':
			err = p.open(p.push(t, 'r'))
		default:
			err = p.other(t)
		}
		if err != nil {
			return nil, err
		}
	}
	if len(p.stack) > 1 {
		return nil, syntax(s, p.parent().offset, "Unclosed block")
	}
	sheet.root.after = p.spaces.String()
	return sheet, nil
}
func (p *parser) atRule(t token) error {
	if t.raw == "@" {
		return syntax(p.css, t.start, "At-rule without name")
	}
	n := p.push(t, at)
	n.name = t.raw[1:]
	var args []token
	var close []byte
	var open bool
	for p.pos < len(p.css) {
		x, err := p.next()
		if err != nil {
			return err
		}
		if x.kind == '(' || x.kind == '[' || len(close) > 0 && x.kind == '{' {
			close = append(close, closing(x.kind))
		} else if len(close) > 0 && x.kind == close[len(close)-1] {
			close = close[:len(close)-1]
		}
		if len(close) == 0 {
			if x.kind == ';' {
				p.parent().semicolon = true
				break
			}
			if x.kind == '{' {
				open = true
				break
			}
			if x.kind == '}' {
				p.pos = x.start
				break
			}
		}
		args = append(args, x)
	}
	end := len(args)
	for end > 0 && args[end-1].blank() {
		end--
	}
	n.between = join(args[end:])
	start := 0
	for start < end && args[start].blank() {
		start++
	}
	n.afterName = join(args[:start])
	n.value = join(args[start:end])
	if open {
		return p.open(n)
	}
	return nil
}
func closing(k byte) byte {
	if k == '(' {
		return ')'
	}
	if k == '[' {
		return ']'
	}
	return '}'
}
func (p *parser) other(t token) error {
	custom := strings.HasPrefix(t.raw, "--")
	var tokens []token
	var close []byte
	var colon, semi bool
	var opening int
	for t.kind != 0 {
		if t.kind == '(' || t.kind == '[' || custom && colon && t.kind == '{' {
			if len(close) == 0 {
				opening = t.start
			}
			close = append(close, closing(t.kind))
		} else if len(close) > 0 {
			if t.kind == close[len(close)-1] {
				close = close[:len(close)-1]
			}
		} else if t.kind == ';' {
			semi = true
			break
		} else if t.kind == '}' {
			p.pos = t.start
			break
		} else if t.kind == '{' {
			n := p.push(tokens[0], 'r')
			end := len(tokens)
			for end > 0 && tokens[end-1].blank() {
				end--
			}
			n.name = join(tokens[:end])
			n.between = join(tokens[end:])
			return p.open(n)
		} else if t.kind == ':' {
			colon = true
		}
		tokens = append(tokens, t)
		var err error
		t, err = p.next()
		if err != nil {
			return err
		}
	}
	if len(close) > 0 {
		return syntax(p.css, opening, "Unclosed bracket")
	}
	if !colon {
		return p.unknown(tokens[0])
	}
	if !semi && !custom {
		for len(tokens) > 0 && tokens[len(tokens)-1].blank() {
			p.pos = tokens[len(tokens)-1].start
			tokens = tokens[:len(tokens)-1]
		}
	}
	n := p.push(tokens[0], 'd')
	p.parent().semicolon = semi
	return p.decl(n, tokens, custom)
}

var wordChar = regexp.MustCompile(`\w`)

func (p *parser) decl(n *node, tokens []token, custom bool) error {
	i := 0
	for i < len(tokens) && tokens[i].kind != word {
		i++
	}
	if i == len(tokens) {
		return p.unknown(tokens[i-1])
	}
	n.before += join(tokens[:i])
	start := i
	for i < len(tokens) && !tokens[i].blank() && tokens[i].kind != ':' {
		i++
	}
	n.name = join(tokens[start:i])
	if n.name[0] == '_' || n.name[0] == '*' {
		n.before += n.name[:1]
		n.name = n.name[1:]
	}
	begin := i
	for i < len(tokens) {
		t := tokens[i]
		i++
		if t.kind == ':' {
			break
		}
		if t.kind == word && wordChar.MatchString(t.raw) {
			return p.unknown(t)
		}
	}
	n.between = join(tokens[begin:i])
	begin = i
	for i < len(tokens) && tokens[i].blank() {
		i++
	}
	end := len(tokens)
	j := end - 1
	for j >= i && tokens[j].blank() {
		j--
	}
	if j >= i {
		if strings.EqualFold(tokens[j].raw, "important") {
			j--
			for j >= i && tokens[j].blank() {
				j--
			}
			if j < i || tokens[j].raw != "!" {
				j = -1
			}
		} else if !strings.EqualFold(tokens[j].raw, "!important") {
			j = -1
		}
		if j >= i {
			for j > i && tokens[j-1].kind == ws {
				j--
			}
			n.priority = join(tokens[j:])
			end = j
		}
	}
	if i < end {
		n.between += join(tokens[begin:i])
	} else {
		i = begin
	}
	n.value = join(tokens[i:end])
	// The discard-comments plugin only examines a value alongside a
	// nonstandard important marker when PostCSS recorded raw formatting.
	if n.priority != "" && n.priority != " !important" {
		n.keepValue = true
		for j := i; j < end; j++ {
			if tokens[j].kind == comment && (j == i || j == end-1 || tokens[j-1].kind == ws || tokens[j+1].kind == ws || strings.HasSuffix(tokens[j-1].raw, ",")) || tokens[j].kind == ws && j == end-1 && !custom {
				n.keepValue = false
				break
			}
		}
	}
	if !custom && strings.Contains(n.value, ":") {
		level := 0
		for k := i; k < end; k++ {
			t := tokens[k]
			switch t.kind {
			case '(':
				level++
			case ')':
				level--
			case ':':
				if level != 0 {
					continue
				}
				if k == i {
					return syntax(p.css, t.start, "Double colon")
				}
				if tokens[k-1].raw == "progid" {
					continue
				}
				count := 0
				pos := 0
				for j := k - 1; j >= i; j-- {
					prev := tokens[j]
					pos = prev.start
					if prev.kind == word {
						pos = prev.end
					}
					if prev.kind != ws {
						count++
						if count == 2 {
							break
						}
					}
				}
				return syntax(p.css, pos, "Missed semicolon")
			}
		}
	}
	return nil
}
