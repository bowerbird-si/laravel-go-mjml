// Adapted from the SVGO 4.1.0 default preset (MIT). See NOTICE.
package htmlnano

import (
	"bytes"
	"cmp"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"github.com/bowerbird-si/laravel-go-mjml/internal/postcss"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var svgOrder = strings.Fields("id width height x x1 x2 y y1 y2 cx cy r fill stroke marker d points")

func priority(k string) int {
	switch {
	case k == "xmlns":
		return -3
	case strings.HasPrefix(k, "xmlns:"):
		return -2
	case strings.Contains(k, ":"):
		return -1
	}
	name, _, _ := strings.Cut(k, "-")
	if i := slices.Index(svgOrder, name); i >= 0 {
		return i
	}
	return len(svgOrder)
}
func shortColor(v string) string {
	c := strings.ToLower(v)
	if x, ok := tables.ColorsNames[c]; ok {
		c = x
	}
	if !strings.HasPrefix(c, "#") {
		return v
	}
	if len(c) == 7 && c[1] == c[2] && c[3] == c[4] && c[5] == c[6] {
		c = string([]byte{'#', c[1], c[3], c[5]})
	}
	if x, ok := tables.ColorsShortNames[c]; ok {
		return x
	}
	return c
}

var svgReference = regexp.MustCompile(`url\(#[^)]*\)`)
var svgNumber = regexp.MustCompile(`^[+-]?(?:\d*\.\d+|\d+)(?:[Ee][+-]?\d+)?(?:px)?$`)
var svgMove = regexp.MustCompile(`^[mM][+-]?(?:\d*\.\d+|\d+)[ ,]+[+-]?(?:\d*\.\d+|\d+)$`)

func svgID(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	s := ""
	for n >= 0 {
		s = string(chars[n%len(chars)]) + s
		n = n/len(chars) - 1
	}
	return s
}
func svgRefs(root *html.Node) map[string]string {
	refs := map[string]string{}
	add := func(id string) {
		if refs[id] == "" {
			refs[id] = svgID(len(refs))
		}
	}
	for n := range root.Descendants() {
		if n.Data == "script" || n.Data == "style" {
			return nil
		}
		for _, a := range n.Attr {
			if (a.Key == "href" || a.Key == "xlink:href") && strings.HasPrefix(a.Val, "#") {
				add(a.Val[1:])
			}
			for _, v := range svgReference.FindAllString(a.Val, -1) {
				add(v[5 : len(v)-1])
			}
		}
	}
	return refs
}
func svgAttrs(n *html.Node, refs map[string]string) []html.Attribute {
	out := n.Attr[:0]
	for _, a := range n.Attr {
		k, v := a.Key, strings.TrimSpace(a.Val)
		if n.Data == "svg" && !slices.Contains(tables.SVGAttrs, k) && !strings.Contains(k, ":") && k != "xmlns" && k != "role" && !strings.HasPrefix(k, "data-") && !strings.HasPrefix(k, "aria-") {
			continue
		}
		if k == "style" {
			v = svgInline(v)
		}
		if v == "" || n.Data == "svg" && k == "version" {
			continue
		}
		if refs != nil {
			switch k {
			case "id":
				v = refs[v]
				if v == "" {
					continue
				}
			case "href", "xlink:href":
				if strings.HasPrefix(v, "#") {
					v = "#" + refs[v[1:]]
				}
			}
			v = svgReference.ReplaceAllStringFunc(v, func(m string) string { return "url(#" + refs[m[5:len(m)-1]] + ")" })
		}
		switch k {
		case "color", "fill", "stroke", "stop-color", "flood-color", "lighting-color":
			v = shortColor(v)
			if k == "fill" && v == "#000" && n.Parent != nil && attr(n.Parent, "fill") == "" {
				continue
			}
		case "width", "height", "x", "y", "x1", "x2", "y1", "y2", "cx", "cy", "r", "rx", "ry", "font-size", "stroke-width", "opacity":
			if svgNumber.MatchString(v) {
				if num, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64); err == nil {
					v = strconv.FormatFloat(num, 'f', -1, 64)
					if v == "0" && k != "font-size" && k != "width" && k != "height" && k != "stroke-width" && n.Data != "text" {
						continue
					}
				}
			}
		}
		a.Val = v
		out = append(out, a)
	}
	slices.SortStableFunc(out, func(a, b html.Attribute) int {
		if v := cmp.Compare(priority(a.Key), priority(b.Key)); v != 0 {
			return v
		}
		return strings.Compare(a.Key, b.Key)
	})
	return out
}
func hidden(n *html.Node) bool {
	if attr(n, "display") == "none" || attr(n, "opacity") == "0" {
		return true
	}
	switch n.Data {
	case "metadata":
		return true
	case "path":
		d := strings.TrimSpace(attr(n, "d"))
		return d == "" || svgMove.MatchString(d) && !has(n, "marker-start") && !has(n, "marker-end")
	case "circle":
		return attr(n, "r") == "0"
	case "ellipse":
		return attr(n, "rx") == "0" || attr(n, "ry") == "0"
	case "rect", "image":
		return attr(n, "width") == "0" || attr(n, "height") == "0"
	}
	return false
}

var nonXML = regexp.MustCompile(`&[[:alpha:]][[:alnum:]]*;`)

func svg(root *html.Node) (string, bool) {
	for n := range root.Descendants() {
		if n.Type == html.TextNode && n.Parent.Data != "script" {
			for _, e := range nonXML.FindAllString(n.Data, -1) {
				switch e {
				case "&amp;", "&quot;", "&apos;", "&gt;", "&lt;":
				default:
					return "", false
				}
			}
		}
	}
	svgStyles(root)
	refs := svgRefs(root)
	var b bytes.Buffer
	var write func(*html.Node, bool)
	write = func(n *html.Node, preserve bool) {
		if n.Type != html.ElementNode {
			if n.Type != html.TextNode {
				return
			}
			v := n.Data
			if !preserve {
				v = strings.TrimSpace(v)
			}
			if n.Parent.Data == "style" {
				v = strings.TrimSuffix(strings.TrimPrefix(v, "<![CDATA["), "]]>")
			}
			b.WriteString(v)
			return
		}
		if n != root && hidden(n) {
			return
		}
		switch n.Data {
		case "text", "tspan", "textPath", "script":
			preserve = true
		}
		if n.Data == "ellipse" && attr(n, "rx") == attr(n, "ry") && has(n, "rx") {
			n.Data = "circle"
			n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "ry" })
			for i := range n.Attr {
				if n.Attr[i].Key == "rx" {
					n.Attr[i].Key = "r"
				}
			}
		}
		b.WriteString("<" + n.Data)
		for _, a := range svgAttrs(n, refs) {
			b.WriteString(" " + a.Key + `="` + strings.ReplaceAll(a.Val, `"`, "&quot;") + `"`)
		}
		if n.FirstChild == nil {
			b.WriteString("/>")
			return
		}
		b.WriteByte('>')
		start := b.Len()
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			write(c, preserve)
		}
		if start == b.Len() {

			b.Truncate(start - 1)
			b.WriteString("/>")
		} else {
			b.WriteString("</" + n.Data + ">")
		}
	}
	write(root, false)
	return b.String(), true
}

// The default SVG stylesheet pass removes rules for elements, IDs and
// classes that are absent from this document. Keep dynamic selectors.
func svgStyles(root *html.Node) {
	var styles []*html.Node
	for n := range root.Descendants() {
		if n.Data == "script" {
			return
		}
		if n.Data == "style" && n.FirstChild != nil {
			styles = append(styles, n)
		}
	}
	if len(styles) == 0 {
		return
	}
	index := selector.Index(root)
	for _, n := range styles {
		css := strings.TrimSpace(n.FirstChild.Data)
		css = strings.TrimSuffix(strings.TrimPrefix(css, "<![CDATA["), "]]>")
		tree, err := postcss.Parse(css)
		if err != nil {
			continue
		}
		tree.FilterRules(func(s string) bool {
			if strings.Contains(s, ":") {
				return true
			}
			group, err := selector.Parse(s, true)
			if err != nil {
				return true
			}
			nodes, err := index.Select(group)
			return err != nil || len(nodes) > 0
		})
		if value := tree.String(); value == "" {
			n.Parent.RemoveChild(n)
		} else {
			setText(n, value)
		}
	}
}

var cssColor = regexp.MustCompile(`(?i)rgba?\([0-9.,% ]+\)|#[a-f0-9]{3,8}\b`)
var cssDimension = regexp.MustCompile(`^([+-]?[0-9]*\.?[0-9]+)(px|em|ex|rem|pt|cm|mm|in|pc|%)?$`)

func colorToken(v string) string {
	if v[0] == '#' {
		return shortColor(v)
	}
	raw := strings.TrimSuffix(v[strings.IndexByte(v, '(')+1:], ")")
	parts := strings.Fields(strings.ReplaceAll(raw, ",", " "))
	if len(parts) == 4 && parts[3] == "1" {
		parts = parts[:3]
	}
	if len(parts) != 3 {
		return v
	}
	var b strings.Builder
	b.WriteByte('#')
	for _, p := range parts {
		x, err := strconv.ParseFloat(strings.TrimSuffix(p, "%"), 64)
		if err != nil {
			return v
		}
		if strings.HasSuffix(p, "%") {
			x = x * 255 / 100
		}
		h := strconv.FormatInt(int64(min(255, max(0, x+0.5))), 16)
		if len(h) == 1 {
			b.WriteByte('0')
		}
		b.WriteString(h)
	}
	return shortColor(b.String())
}
func svgDeclaration(key, value string) string {
	if strings.ContainsAny(value, "\"'") {
		return value
	}
	if key == "font-weight" {
		switch value {
		case "bold":
			return "700"
		case "normal":
			return "400"
		}
	}
	value = cssColor.ReplaceAllStringFunc(value, colorToken)
	if strings.Contains(value, "(") {
		return strings.ReplaceAll(value, ") ", ")")
	}
	parts := strings.Fields(value)
	for i, v := range parts {
		if m := cssDimension.FindStringSubmatch(v); m != nil {
			if num, err := strconv.ParseFloat(m[1], 64); err == nil {
				v = strconv.FormatFloat(num, 'f', -1, 64)
				if num != 0 || m[2] == "%" {
					v += m[2]
				}
				parts[i] = v
			}
		}
	}
	switch key {
	case "margin", "padding", "border-color", "border-width", "border-style", "inset":
		if len(parts) == 4 && parts[3] == parts[1] {
			parts = parts[:3]
		}
		if len(parts) == 3 && parts[2] == parts[0] {
			parts = parts[:2]
		}
		if len(parts) == 2 && parts[1] == parts[0] {
			parts = parts[:1]
		}
	}
	return strings.Join(parts, " ")
}
func svgInline(value string) string {
	rules := mensch.Parse("a{" + value + "}")
	if len(rules) != 1 {
		return value
	}
	var fields []string
	seen := map[string]bool{}
	for _, d := range rules[0].Declarations {
		if d.Type != "property" || d.Name == "" {
			return value
		}
		item := d.Name + ":" + svgDeclaration(d.Name, d.Value)
		if !seen[item] {
			fields = append(fields, item)
			seen[item] = true
		}
	}
	return strings.Join(fields, ";")
}
