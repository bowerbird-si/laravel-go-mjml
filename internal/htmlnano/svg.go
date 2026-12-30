// Adapted from the SVGO 4.1.0 default preset (MIT). See NOTICE.
package htmlnano

import (
	"bytes"
	"cmp"
	"golang.org/x/net/html"
	"net/url"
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

func svgID(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	s := ""
	for n >= 0 {
		s = string(chars[n%len(chars)]) + s
		n = n/len(chars) - 1
	}
	return s
}

var svgReference = regexp.MustCompile(`\burl\(["']?#([^)"']+)["']?\)`)
var svgTiming = regexp.MustCompile(`(\w+)\.[a-zA-Z]`)

func references(k, v string, resolve func(string) string) string {
	id := func(name string) string {
		decoded, err := url.PathUnescape(name)
		if err != nil {
			return name
		}
		if s := resolve(decoded); s != "" {
			return s
		}
		return name
	}
	if (k == "href" || strings.HasSuffix(k, ":href")) && strings.HasPrefix(v, "#") {
		return "#" + id(v[1:])
	}
	if k == "begin" {
		if m := svgTiming.FindStringSubmatchIndex(v); m != nil {
			return v[:m[2]] + id(v[m[2]:m[3]]) + v[m[3]:]
		}
	}
	if slices.Contains(spec.ReferencesProps, k) {
		return svgReference.ReplaceAllStringFunc(v, func(m string) string {
			a := strings.IndexByte(m, '#') + 1
			b := len(m) - 1
			if m[b-1] == '\'' || m[b-1] == '"' {
				b--
			}
			return m[:a] + id(m[a:b]) + m[b:]
		})
	}
	return v
}
func svgRefs(root *html.Node) map[string]string {
	onlyDefs := true
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if c.Data != "defs" && strings.TrimSpace(c.Data) != "" && c.Type != html.CommentNode {
			onlyDefs = false
		}
	}
	if onlyDefs {
		return nil
	}
	ids := map[string]bool{}
	seen := map[string]bool{}
	var order []string
	collect := func(id string) string {
		if !seen[id] {
			order = append(order, id)
			seen[id] = true
		}
		return ""
	}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "script" || n.Data == "style" && n.FirstChild != nil {
			return nil
		}
		for _, a := range n.Attr {
			if strings.HasPrefix(a.Key, "on") {
				return nil
			}
			references(a.Key, a.Val, collect)
		}
		if id := attr(n, "id"); id != "" {
			if ids[id] {
				del(n, "id")
			} else {
				ids[id] = true
			}
		}
	}
	refs := map[string]string{}
	next := 0
	for _, id := range order {
		if !ids[id] {
			continue
		}
		for {
			short := svgID(next)
			next++
			if seen[short] && !ids[short] {
				continue
			}
			refs[id] = short
			break
		}
	}
	return refs
}
func svgAttrs(n *html.Node, refs map[string]string) []html.Attribute {
	out := n.Attr[:0]
	for _, a := range n.Attr {
		k, v := a.Key, white.ReplaceAllString(strings.TrimSpace(a.Val), " ")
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
			default:
				v = references(k, v, func(id string) string { return refs[id] })
			}
		}
		v = numeric(k, v)
		if slices.Contains(spec.ColorsProps, k) {
			v = shortColor(v)
		}
		if !allowed(n, k, v) {
			continue
		}
		if n.Data == "g" && slices.Contains(spec.AttrsGroups["presentation"], k) && !slices.Contains(spec.InheritableAttrs, k) && !slices.Contains(spec.PresentationNonInheritableGroupAttrs, k) {
			continue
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
	if attr(n, "visibility") == "hidden" {
		visible := false
		for c := range n.Descendants() {
			if attr(c, "visibility") == "visible" {
				visible = true
				break
			}
		}
		if !visible {
			return true
		}
	}
	if styleValue(n, "display") == "none" && n.Data != "marker" || styleValue(n, "opacity") == "0" && !has(n, "id") && !inGroup(n, "nonRendering") {
		return true
	}
	switch n.Data {
	case "metadata":
		return true
	case "path":
		d := strings.TrimSpace(attr(n, "d"))
		count := len(parsePath(d))
		return count == 0 || count == 1 && !has(n, "marker-start") && !has(n, "marker-end")
	case "circle":
		return n.FirstChild == nil && attr(n, "r") == "0"
	case "ellipse":
		return attr(n, "rx") == "0" || attr(n, "ry") == "0"
	case "polyline", "polygon":
		return !has(n, "points")
	case "rect", "image", "pattern":
		return attr(n, "width") == "0" || attr(n, "height") == "0"
	}
	return false
}

var nonXML = regexp.MustCompile(`&[[:alpha:]][[:alnum:]]*;`)

func svg(root *html.Node) (string, bool) {
	if !validNS(root) {
		return "", false
	}
	for n := range root.Descendants() {
		if !validNS(n) {
			return "", false
		}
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
	last := ""
	for pass := 0; pass < 10; pass++ {
		svgStyles(root)
		svgClean(root)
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
			case "text", "tspan", "textPath", "title", "a":
				preserve = true
			}
			b.WriteString("<" + n.Data)
			for _, a := range n.Attr {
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
		if pass > 0 && b.Len() >= len(last) {
			return b.String(), true
		}
		last = b.String()
	}
	return last, true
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
				v = svgFloat(num)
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
