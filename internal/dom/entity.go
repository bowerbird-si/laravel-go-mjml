package dom

import (
	_ "embed"
	"encoding/json"
	"html"
	"strconv"
	"strings"
)

// The entity maps are shared by entities 3, 4 and 7 (BSD-2-Clause, see NOTICE).
//
//go:embed entities.json
var namesJSON []byte

//go:embed legacy.json
var legacyJSON []byte

//go:embed xml.json
var xmlJSON []byte

func table(data []byte) map[string]string {
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		panic(err)
	}
	return m
}

var named, legacy, xmlNames = table(namesJSON), table(legacyJSON), table(xmlJSON)
var prefixes = func() map[string]bool {
	m := make(map[string]bool)
	for name := range named {
		for i := 1; i <= len(name); i++ {
			m[name[:i]] = true
		}
	}
	return m
}()

// Match the longest entity. The consumed prefix can extend beyond the
// last legacy match while the decoder searches for a terminating semicolon.
func reference(v string, xml, attribute bool, version int) (string, int, int) {
	end := 1
	value := ""
	consumed := 0
	for end < len(v) && prefixes[v[1:end+1]] {
		end++
		if !xml && (!attribute || version >= 9) {
			if x := legacy[v[1:end]]; x != "" {
				value = x
				consumed = end
			}
		}
	}
	name := v[1:end]
	if end < len(v) && v[end] == ';' {
		m := named
		if xml {
			m = xmlNames
		}
		if x := m[name]; x != "" {
			return x, end + 1, end + 1
		}
	}
	if attribute && value != "" {
		// entities 7 encodes semicolon-required names as terminal trie nodes.
		terminal := end == consumed || version >= 10 && named[name] != ""
		if !terminal || end < len(v) && (v[end] == '=' || v[end]|32 >= 'a' && v[end]|32 <= 'z' || v[end] >= '0' && v[end] <= '9') {
			return "", 0, end
		}
	}
	return value, consumed, end
}

func unescape(v string, xml, attribute bool, version int) string {
	if !strings.Contains(v, "&") {
		return v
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
		} else if value, n, _ := reference(v, xml, attribute, version); n > 0 {
			out.WriteString(value)
			v = v[n:]
			continue
		}
		out.WriteByte('&')
		v = v[1:]
	}
}

// DecodeXML decodes the references allowed in a Juice style attribute.
func DecodeXML(v string) string { return unescape(v, true, true, 9) }
