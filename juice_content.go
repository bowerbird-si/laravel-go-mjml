// Adapted from Juice 11.1.1 (MIT). See NOTICE.

package mjml

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"golang.org/x/net/html"
)

// An element inherits the counter scope visible on its parent at the
// time its first rule matches. Pseudo-elements share their host's scope.
type counters struct {
	parent *counters
	values map[string]int
}

func (c *counters) get(key string) (int, bool) {
	for ; c != nil; c = c.parent {
		if n, ok := c.values[key]; ok {
			return n, true
		}
	}
	return 0, false
}

var counterNumber = regexp.MustCompile(`^[+-]?[0-9]+`)

func (c *counters) apply(decls []mensch.Node, global map[string]int) {
	for _, d := range decls {
		if d.Name != "counter-reset" && d.Name != "counter-increment" {
			continue
		}
		fields := jswhite.Fields(d.Value)
		for i := 0; i < len(fields); i++ {
			key := fields[i]
			incr := d.Name == "counter-increment"
			if incr {
				if _, ok := c.get(key); !ok {
					continue
				}
			}
			amount := 0
			if incr {
				amount = 1
			}
			if i+1 < len(fields) {
				if v, err := strconv.Atoi(counterNumber.FindString(fields[i+1])); err == nil {
					amount = v
					i++
				}
			}
			if incr {
				amount += global[key]
			}
			global[key] = amount
			c.values[key] = amount
		}
	}
}

func counterLabel(n int, style string) string {
	var result string
	switch style {
	case "lower-roman", "upper-roman":
		for _, digit := range []struct {
			n int
			s string
		}{{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
			if n > 0 {
				result += strings.Repeat(digit.s, min(n/digit.n, 4096))
				n %= digit.n
			}
		}
	case "lower-latin", "upper-latin", "lower-alpha", "upper-alpha":
		for n > 0 {
			n--
			result = string(rune('A'+n%26)) + result
			n /= 26
		}
	default:
		return strconv.Itoa(n)
	}
	if strings.HasPrefix(style, "lower-") {
		return strings.ToLower(result)
	}
	return result
}

var contentImage = regexp.MustCompile(`(?i)^[` + jswhite.Class + `]*url[` + jswhite.Class + `]*\([` + jswhite.Class + `]*(.*?)[` + jswhite.Class + `]*\)[` + jswhite.Class + `]*$`)
var contentFn = regexp.MustCompile(`(?i)(var|attr|counter)[` + jswhite.Class + `]*\([` + jswhite.Class + `]*(.*?)[` + jswhite.Class + `]*(,[` + jswhite.Class + `]*(.*?)[` + jswhite.Class + `]*)?\)`)

func (all styles) addContent(el *styledElement, counts *counters) {
	prop := el.props["content"]
	if prop == nil || el.pseudo == "" {
		return
	}
	s := prop.value
	if s == "none" || s == "normal" {
		s = ""
	}
	if match := contentImage.FindStringSubmatch(s); match != nil {
		el.node.Data = "img"
		setAttr(el.node, "src", strings.Trim(match[1], "'\""))
	} else {
		var out strings.Builder
		for _, part := range strings.FieldsFunc(s, func(c rune) bool { return c == '\'' || c == '"' }) {
			m := contentFn.FindStringSubmatch(part)
			if m != nil {
				switch strings.ToLower(m[1]) {
				case "var":
					v := all.variable(el, m[2])
					if v == "" {
						v = m[3]
					}
					part = strings.Trim(v, "'\"")
				case "counter":
					if n, ok := counts.get(m[2]); ok {
						part = counterLabel(n, m[4])
					}
				case "attr":
					part = attrValue(el.parent, m[2])
				}
			}
			out.WriteString(part)
		}
		if out.Len() > 0 {
			el.node.AppendChild(&html.Node{Type: html.TextNode, Data: strings.ReplaceAll(out.String(), "\\", "")})
		}
	}
	if el.pseudo == "before" {
		el.parent.InsertBefore(el.node, el.parent.FirstChild)
	} else {
		el.parent.AppendChild(el.node)
	}
}
