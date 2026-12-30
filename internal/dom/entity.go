package dom

import (
	"html"
	"strconv"
	"strings"
)

// The standard library supplies the HTML named character table. XML allows
// only its five predefined names. Attribute references have stricter endings.
func unescape(v string, xml, attribute bool, version int) string {
	if !strings.Contains(v, "&") {
		return v
	}
	if !xml && !attribute && !strings.Contains(v, "&#") {
		return html.UnescapeString(v)
	}
	var out strings.Builder
	for {
		i := strings.IndexByte(v, '&')
		if i < 0 {
			out.WriteString(v)
			return out.String()
		}
		out.WriteString(v[:i])
		v = v[i:]
		j := 1
		numeric := len(v) > 1 && v[1] == '#'
		if numeric {
			j++
			base := 10
			if j < len(v) && (v[j] == 'x' || v[j] == 'X') {
				base = 16
				j++
			}
			start := j
			for j < len(v) && (v[j] >= '0' && v[j] <= '9' || base == 16 && v[j]|32 >= 'a' && v[j]|32 <= 'f') {
				j++
			}
			if j > start && (!xml && (!attribute || version >= 9) || j < len(v) && v[j] == ';') {
				num, err := strconv.ParseUint(v[start:j], base, 32)
				if err != nil {
					num = 0xfffd
				}
				out.WriteString(html.UnescapeString("&#" + strconv.FormatUint(num, 10) + ";"))
				if j < len(v) && v[j] == ';' {
					j++
				}
				v = v[j:]
				continue
			}
		} else {
			for j < len(v) && (v[j] >= '0' && v[j] <= '9' || v[j]|32 >= 'a' && v[j]|32 <= 'z') {
				j++
			}
			semi := j < len(v) && v[j] == ';'
			if semi {
				j++
			}
			word := v[:j]
			if xml {
				if word == "&amp;" || word == "&lt;" || word == "&gt;" || word == "&apos;" || word == "&quot;" {
					out.WriteString(html.UnescapeString(word))
					v = v[j:]
					continue
				}
			} else if !attribute || semi || version >= 9 && (j == len(v) || v[j] != '=') {
				val := html.UnescapeString(word)
				if !attribute || val != word && !strings.HasSuffix(val, ";") && (!strings.HasSuffix(val, word[j-1:]) || semi) || word == "&semi;" {
					out.WriteString(val)
					v = v[j:]
					continue
				}
			}
		}
		out.WriteByte('&')
		v = v[1:]
	}
}
