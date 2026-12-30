// Package jswhite implements ECMAScript WhiteSpace and LineTerminator.
package jswhite

import (
	"strings"
	"unicode"
)

// Class is the body of the corresponding regular expression character class.
const Class = `\t-\r\p{Zs}\x{2028}\x{2029}\x{FEFF}`

func Is(r rune) bool {
	return r == ' ' || r >= '\t' && r <= '\r' || r >= 0xa0 && (r == 0xfeff || r == 0x2028 || r == 0x2029 || unicode.Is(unicode.Zs, r))
}
func Trim(s string) string     { return strings.TrimFunc(s, Is) }
func Fields(s string) []string { return strings.FieldsFunc(s, Is) }
