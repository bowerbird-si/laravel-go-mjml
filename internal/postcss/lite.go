// Adapted from cssnano-preset-lite, postcss-discard-comments,
// postcss-normalize-whitespace and postcss-discard-empty (MIT). See NOTICE.

package postcss

import (
	"regexp"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// LiteOptions disables individual plugins in the lite preset.
type LiteOptions struct {
	KeepComments, KeepWhitespace, KeepEmpty bool
}

// Minify runs the three transformations in preset order.
func Minify(css string, options LiteOptions) (string, error) {
	sheet, err := Parse(css)
	if err != nil {
		return "", err
	}
	if err := sheet.transform(sheet.root, options); err != nil {
		return "", err
	}
	return sheet.String(), nil
}
func (s *Sheet) transform(parent *node, opts LiteOptions) error {
	list := parent.children[:0]
	var prev byte
	for i, n := range parent.children {
		remove := func() {
			if parent == s.root && len(list) == 0 && i+1 < len(parent.children) {
				parent.children[i+1].before = n.before
			}
		}
		if !opts.KeepComments {
			if n.kind == comment {
				if !strings.HasPrefix(jswhite.Trim(n.value[2:len(n.value)-2]), "!") {
					remove()
					continue
				}
			} else {
				n.between = uncomment(n.between, false)
				switch n.kind {
				case 'd':
					if !n.keepValue {
						n.value = uncomment(n.value, false)
					}
					if n.priority != "" && !strings.Contains(n.priority, "/*!") {
						n.priority = "!important"
					}
				case 'r':
					if strings.Contains(n.name, "/*") {
						name, err := selectorComments(n.name)
						if err != nil {
							return err
						}
						n.name = name
					}
				case at:
					if n.afterName != "" {
						n.afterName = uncomment(n.afterName, false)
						if n.afterName != "" {
							n.afterName = " " + n.afterName
						}
						n.afterName += " "
					}
					if strings.Contains(n.value, "/*") {
						if !n.keepValue {
							n.value = uncomment(n.value, false)
						}
					}
				}
			}
		}
		if !opts.KeepWhitespace && n.kind != comment {
			n.before = strings.Map(func(c rune) rune {
				if jswhite.Is(c) {
					return -1
				}
				return c
			}, n.before)
			if n.kind == 'd' {
				if n.priority != "" {
					n.priority = "!important"
				}
				if prev != 0 && prev != 'r' {
					n.before = strings.ReplaceAll(n.before, ";", "")
				}
				n.between = ":"
				n.value = normalize(n.value)
				if n.value == "" && strings.HasPrefix(n.name, "--") {
					n.value = " "
				}
			} else {
				n.between = ""
				n.after = ""
				n.semicolon = false
			}
		}
		if n.block {
			if err := s.transform(n, opts); err != nil {
				return err
			}
		}
		prev = n.kind
		if !opts.KeepEmpty {
			if n.kind == 'd' && n.value == "" && !strings.HasPrefix(n.name, "--") || n.kind == 'r' && n.name == "" || n.block && len(n.children) == 0 && !(n.kind == at && n.name == "layer" && n.value != "") || n.kind == at && n.value == "" && !n.block {
				remove()
				continue
			}
		}
		list = append(list, n)
	}
	parent.children = list
	if !opts.KeepWhitespace {
		parent.after = ""
	}
	return nil
}

// discard-comments scans strings before list.space processes escapes.
// A backslash outside a string only affects the latter pass.
func uncomment(s string, selector bool) string {
	if !selector && strings.Contains(s, "/*") {
		var b strings.Builder
		for i := 0; i < len(s); {
			j := i + 1
			if s[i] == '\'' || s[i] == '"' {
				j = stop(s, j, s[i])
				if j < 0 {
					j = len(s)
				}
			} else if strings.HasPrefix(s[i:], "/*") {
				j = strings.Index(s[i+2:], "*/")
				if j < 0 {
					j = len(s)
				} else {
					j += i + 4
				}
				if !strings.HasPrefix(s[i:], "/*!") {
					b.WriteByte(' ')
					i = j
					continue
				}
			}
			b.WriteString(s[i:j])
			i = j
		}
		s = b.String()
	}
	var out strings.Builder
	start, depth := 0, 0
	emit := func(end int) {
		if part := jswhite.Trim(s[start:end]); part != "" {
			if out.Len() > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(part)
		}
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\\':
			i++
		case '\'', '"':
			i = stop(s, i+1, c) - 1
			if i < 0 {
				i = len(s)
			}
		case '/':
			if strings.HasPrefix(s[i:], "/*") {
				end := strings.Index(s[i+2:], "*/")
				if end < 0 {
					i = len(s)
				} else {
					i += end + 3
				}
			}
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && space(c) {
				emit(i)
				start = i + 1
			}
		}
	}
	emit(len(s))
	return out.String()
}

var ieHack = regexp.MustCompile(`[` + jswhite.Class + `]*(\\9)[` + jswhite.Class + `]*`)

// Walk value-parser functions and separators. Operators within calc()
// have different whitespace rules from ordinary value separators.
func normalize(s string) string {
	if loc := ieHack.FindStringSubmatchIndex(s); loc != nil {
		s = s[:loc[0]] + s[loc[2]:loc[3]] + s[loc[1]:]
	}
	type frame struct{ variable, calc, math bool }
	stack := []frame{{}}
	returnedToRoot := false
	var out strings.Builder
	nameStart := 0
	lastDiv := false
	for i := 0; i < len(s); {
		c := s[i]
		j := i + 1
		f := stack[len(stack)-1]
		if c <= 32 {
			for j < len(s) && s[j] <= 32 {
				j++
			}
			before, after := byte(0), byte(0)
			if i > 0 {
				before = s[i-1]
			}
			if j < len(s) {
				after = s[j]
			}
			div := func(b byte) bool { return b == ',' || b == ':' || b == '/' && !f.math }
			if before == '(' || after == ')' && len(stack) > 1 {
				if f.variable {
					out.WriteString(s[i:j])
				}
			} else if lastDiv || div(after) && !(after == '/' && len(stack) == 1 && returnedToRoot) && !strings.HasPrefix(s[j:], "/*") {
				if f.calc {
					out.WriteString(s[i:j])
				}
			} else {
				out.WriteByte(' ')
			}
			i = j
			nameStart = i
			continue
		}
		lastDiv = (c == ',' || c == ':' || c == '/' && !f.math && !strings.HasPrefix(s[i:], "/*"))
		switch c {
		case '\'', '"':
			j = stop(s, j, c)
			if j < 0 {
				j = len(s)
			}
			nameStart = j
		case '\\':
			if j < len(s) {
				j++
			}
		case '/':
			if strings.HasPrefix(s[i:], "/*") {
				if k := strings.Index(s[i+2:], "*/"); k >= 0 {
					j = i + k + 4
				}
			}
			nameStart = j
		case ',', ':':
			nameStart = j
		case '(':
			name := s[nameStart:i]
			lower := strings.ToLower(name)
			if name == "url" {
				k := j
				for k < len(s) && s[k] <= 32 {
					k++
				}
				if k < len(s) && s[k] != '"' && s[k] != '\'' {
					end := stop(s, k, ')')
					if end > 0 {
						out.WriteString("(" + jswhite.Trim(s[k:end-1]) + ")")
						i = end
						nameStart = i
						continue
					}
				}
			}
			stack = append(stack, frame{variable: lower == "var" || lower == "env" || lower == "constant", calc: f.calc || lower == "calc", math: name == "calc"})
			nameStart = j
		case ')':
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
				returnedToRoot = len(stack) == 1
			}
			nameStart = j
		}
		out.WriteString(s[i:j])
		i = j
	}
	return out.String()
}
