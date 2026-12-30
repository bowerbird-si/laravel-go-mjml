package mjml

import (
	"bytes"
	"fmt"
	"strings"
)

// PostCSS reports the first unknown word, measured in UTF-16 columns.
// htmlnano wraps style attributes in a synthetic rule before parsing.
func declarationError(s string) error {
	start, depth, parens := 0, 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == 39 {
			quote = c
			continue
		}
		if c == '/' && strings.HasPrefix(s[i:], "/*") {
			if end := strings.Index(s[i+2:], "*/"); end >= 0 {
				if strings.TrimSpace(s[start:i]) == "" {
					start = i + end + 4
				}
				i += end + 3
				continue
			}
		}
		if c == '(' {
			parens++
		}
		if c == ')' && parens > 0 {
			parens--
		}
		if parens != 0 {
			continue
		}
		switch c {
		case '{':
			depth++
			start = i + 1
		case ';', '}':
			v := strings.TrimSpace(s[start:i])
			if depth > 0 && v != "" && !strings.ContainsAny(v, ":@") {
				pos := start + strings.Index(s[start:i], v)
				line := strings.Count(s[:pos], "\n") + 1
				col := 1
				for _, r := range s[strings.LastIndexByte(s[:pos], '\n')+1 : pos] {
					col++
					if r > 65535 {
						col++
					}
				}
				return fmt.Errorf("<css input>:%d:%d: Unknown word %s", line, col, strings.Fields(v)[0])
			}
			if c == '}' {
				depth--
			}
			start = i + 1
		}
	}
	return nil
}

// cssnano-lite discards empty nodes and normalizes declaration values,
// preserving whitespace in media conditions and selector lists.
func compactRules(s string) string {
	var b bytes.Buffer
	var stack []int
	start := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if quote == c {
				quote = 0
			}
			continue
		}
		if c == 39 || c == '"' {
			quote = c
			continue
		}
		if c != '{' && c != '}' && c != ';' {
			continue
		}
		item := s[start:i]
		start = i + 1
		if c == '{' {
			stack = append(stack, b.Len())
		} else if len(stack) > 0 && !strings.HasPrefix(item, "@") {
			if k, v, ok := strings.Cut(item, ":"); ok {
				item = strings.TrimSpace(k) + ":" + strings.ReplaceAll(v, ", ", ",")
			}
		}
		b.WriteString(item)
		if c == '}' && len(stack) > 0 {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if bytes.HasSuffix(b.Bytes(), []byte("{")) {
				b.Truncate(j)
				continue
			}
		}
		b.WriteByte(c)
	}
	b.WriteString(s[start:])
	return b.String()
}
