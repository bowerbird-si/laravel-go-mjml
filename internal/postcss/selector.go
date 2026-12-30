// Adapted from postcss-selector-parser (MIT). See NOTICE.

package postcss

import (
	"fmt"
	"regexp"
	"strings"
)

// A pseudo immediately followed by a namespace separator contributes
// both its pseudo name and the namespace to the serialized selector.
var pseudoNamespace = regexp.MustCompile(`:([a-zA-Z_][-a-zA-Z_0-9]*)\|\*`)

// discard-comments invokes the selector parser only for selectors with
// comment delimiters. It accepts CSS extensions such as /deep/ and &.
func selectorComments(s string) (string, error) {
	var out strings.Builder
	attribute := false
	depth := 0
	for i := 0; i < len(s); {
		c := s[i]
		j := i + 1
		if space(c) && !attribute {
			// A descendant combinator stores its raw value separately from
			// leading and trailing spaces, where the plugin strips comments.
			j = i
			comments := false
			for j < len(s) {
				if space(s[j]) {
					j++
					continue
				}
				if !strings.HasPrefix(s[j:], "/*") {
					break
				}
				k := strings.Index(s[j+2:], "*/")
				if k < 0 {
					return "", selectorError("Unclosed comment")
				}
				comments = true
				j += k + 4
			}
			raw := s[i:j]
			if comments && !strings.Contains(raw, "/*!") {
				if j == len(s) || strings.IndexByte(",)>+~|", s[j]) >= 0 {
					raw = ""
				} else if c == ' ' || s[j-1] == ' ' || i > 0 && s[i-1] == ',' {
					raw = " "
				}
			}
			out.WriteString(raw)
			i = j
			continue
		}
		switch c {
		case '\\':
			if j < len(s) && (!space(s[j]) || s[j] == ' ') {
				j++
			}
		case '"', '\'':
			j = stop(s, j, c)
			if j < 0 {
				return "", selectorError("Unclosed quote")
			}
		case '[':
			if attribute {
				return "", selectorError("Unexpected \"[\" found.")
			}
			attribute = true
		case ']':
			if !attribute {
				return "", selectorError("Expected an opening square bracket.")
			}
			attribute = false
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return "", selectorError("Expected an opening parenthesis.")
			}
			depth--
		case ':':
			for j < len(s) && s[j] == ':' {
				j++
			}
			if !attribute && (j == len(s) || space(s[j]) || strings.IndexByte("!$&'()*+,/:;<=>[\\]^\"|~", s[j]) >= 0 && s[j] != '\\') {
				return "", selectorError("Expected a pseudo-class or pseudo-element.")
			}
		case ';':
			return "", selectorError("Expected a backslash preceding the semicolon.")
		case '/', '!':
			if c == '/' && j < len(s) && s[j] == '*' {
				k := strings.Index(s[j+1:], "*/")
				if k < 0 {
					return "", selectorError("Unclosed comment")
				}
				j += k + 3
				if !strings.HasPrefix(s[i:], "/*!") {
					i = j
					continue
				}
			} else if c == '/' {
				for j < len(s) && !space(s[j]) && strings.IndexByte("/!*()[]:,", s[j]) < 0 {
					j++
				}
				if j == i+1 || j == len(s) || s[j] != '/' {
					return "", selectorError(fmt.Sprintf("Unexpected '%c'. Escaping special characters with \\ may help.", c))
				}
				j++
			} else {
				return "", selectorError(fmt.Sprintf("Unexpected '%c'. Escaping special characters with \\ may help.", c))
			}
		}
		out.WriteString(s[i:j])
		i = j
	}
	if depth != 0 {
		return "", selectorError("Expected a closing parenthesis.")
	}
	if attribute {
		return "", selectorError("Expected a closing square bracket.")
	}
	return uncomment(pseudoNamespace.ReplaceAllString(out.String(), ":$1$1|*"), true), nil
}

// Keep the selector parser's diagnostic spelling and punctuation intact.
type selectorError string

func (e selectorError) Error() string { return string(e) }
