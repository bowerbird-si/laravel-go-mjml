// Adapted from the PostCSS stringifier (MIT). See NOTICE.

package postcss

import (
	"regexp"
	"strings"
)

var htmlSyntax = regexp.MustCompile(`(?i)<(/?style\b|!--)`)

// String returns the current CSS, including preserved formatting.
func (s *Sheet) String() string {
	var out strings.Builder
	out.WriteString(s.bom)
	var body func(*node)
	body = func(parent *node) {
		last := len(parent.children) - 1
		for last > 0 && parent.children[last].kind == comment {
			last--
		}
		for i, n := range parent.children {
			semi := i != last || parent.semicolon
			if !semi && i+1 < len(parent.children) && (n.kind == at && !n.block || n.kind == 'd' && strings.HasPrefix(n.name, "--")) {
				semi = true
			}
			out.WriteString(n.before)
			switch n.kind {
			case comment:
				out.WriteString(n.value)
				continue
			case 'd':
				out.WriteString(n.name)
				out.WriteString(n.between)
				out.WriteString(n.value)
				out.WriteString(n.priority)
			case at:
				out.WriteByte('@')
				out.WriteString(n.name)
				if n.afterName == "" && n.value != "" && strings.IndexByte("\t\n\f\r \"#'()/;[\\]{}", n.value[0]) < 0 {
					out.WriteByte(' ')
				}
				out.WriteString(n.afterName)
				out.WriteString(n.value)
				out.WriteString(n.between)
			case 'r':
				out.WriteString(n.name)
				out.WriteString(n.between)
			}
			if n.block {
				out.WriteByte('{')
				body(n)
				out.WriteByte('}')
				out.WriteString(n.ownSemi)
			} else if semi {
				out.WriteByte(';')
			}
		}
		out.WriteString(parent.after)
	}
	body(s.root)
	return htmlSyntax.ReplaceAllString(out.String(), `\3c $1`)
}

type Rule struct{ Params, Body string }

// Rules exposes the outer rule list for SVG style optimization. A block's
// body retains its declaration order, nested rules and quoted strings.
func (s *Sheet) Rules(yield func(name string, rule Rule) bool) {
	for _, n := range s.root.children {
		if n.kind != at && n.kind != 'r' {
			continue
		}
		name := n.name
		if n.kind == at {
			name = "@" + name
		}
		body := (&Sheet{root: &node{children: n.children}}).String()
		if !yield(name, Rule{n.value, body}) {
			return
		}
	}
}
