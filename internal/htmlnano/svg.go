// Adapted from the SVGO 4.1.0 default preset (MIT). See NOTICE.

package htmlnano

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

var svgOrder = jswhite.Fields("id width height x x1 x2 y y1 y2 cx cy r fill stroke marker d points")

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
func defsOnly(root *html.Node) bool {
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode && jswhite.Trim(c.Data) == "" || c.Type == html.CommentNode && !strings.HasPrefix(c.Data, "<!--!") {
			continue
		}
		if c.Data != "defs" {
			return false
		}
	}
	return true
}
func svgRefs(root *html.Node) map[string]string {
	if defsOnly(root) {
		return nil
	}
	deoptimized := hasEvent(root)
	ids := map[string]bool{}
	if id := attr(root, "id"); id != "" {
		ids[id] = true
	}
	seen := map[string]bool{}
	var order []string
	collect := func(id string) string {
		if !seen[id] {
			order = append(order, id)
			seen[id] = true
		}
		return ""
	}
	for _, a := range root.Attr {
		references(a.Key, a.Val, collect)
	}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if (n.Data == "script" || n.Data == "style") && n.FirstChild != nil || hasEvent(n) {
			deoptimized = true
			continue
		}
		for _, a := range n.Attr {
			references(a.Key, a.Val, collect)
		}
		if id := attr(n, "id"); id != "" {
			if ids[id] {
				del(n, "id")
			} else if !inDefsOnly(n, root) {
				ids[id] = true
			}
		}
	}
	if deoptimized {
		return nil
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
			delete(ids, id)
			break
		}
	}
	return refs
}
func inDefsOnly(n, root *html.Node) bool {
	for p := n.Parent; p != nil && p != root; p = p.Parent {
		if p.Data == "svg" && defsOnly(p) {
			return true
		}
	}
	return false
}
func svgAttrs(n *html.Node, refs map[string]string) []html.Attribute {
	out := make([]html.Attribute, 0, len(n.Attr))
	for _, a := range n.Attr {
		k, v := a.Key, white.ReplaceAllString(jswhite.Trim(a.Val), " ")
		if k == "style" {
			v = svgInline(v)
		}
		if k == "viewBox" && v == "" {
			v = "0"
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
			if len(v) >= 4 && strings.EqualFold(v[:4], "rgb(") && strings.HasSuffix(v, ")") {
				v = rgbColor(v, true)
			} else {
				if v != "currentColor" && !strings.Contains(v, "url(") && !strings.Contains(v, "var(") {
					v = strings.ToLower(v)
				}
				v = shortColor(v)
			}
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
	sortSVGAttrs(out)
	return out
}
func sortSVGAttrs(out []html.Attribute) {
	slices.SortStableFunc(out, func(a, b html.Attribute) int {
		if v := cmp.Compare(priority(a.Key), priority(b.Key)); v != 0 {
			return v
		}
		return strings.Compare(a.Key, b.Key)
	})
}
func hasEvent(n *html.Node) bool {
	for _, a := range n.Attr {
		if strings.HasPrefix(a.Key, "on") {
			return true
		}
	}
	return false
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
		if hasEvent(n) {
			return false
		}
		d := jswhite.Trim(attr(n, "d"))
		count := len(parsePath(d))
		return count == 0 || count == 1 && inherited(n, "marker-start") == "" && inherited(n, "marker-end") == ""
	case "circle":
		return n.FirstChild == nil && attr(n, "r") == "0"
	case "ellipse":
		return attr(n, "rx") == "0" || attr(n, "ry") == "0"
	case "polyline", "polygon":
		return !has(n, "points") && !hasEvent(n)
	case "rect", "image", "pattern":
		return attr(n, "width") == "0" || attr(n, "height") == "0"
	}
	return false
}

var invalidStyleEnd = regexp.MustCompile(`!\s*(?:;|$)`)
var invalidCSSName = regexp.MustCompile(`(^|;)\s*[0-9][a-zA-Z_-][\w-]*:`)
var namedEntity = regexp.MustCompile(`&[A-Za-z][A-Za-z0-9]+;`)
var xmlEntity = regexp.MustCompile(`&(?:amp|apos|quot|gt|lt|#[0-9]+|#[xX][0-9a-fA-F]+);`)

func validXMLText(n *html.Node) bool {
	if n.Type != html.TextNode || strings.Contains(n.Data, "<![CDATA[") {
		return true
	}
	if strings.Contains(n.Data, "<") {
		return false
	}
	return n.Parent.Data == "script" || validEntityText(n.Data)
}

// The XML reader recognises HTML 4 character entities.
func entityName(s string) (string, bool) {
	name := s[1 : len(s)-1]
	value, ok := xml.HTMLEntity[name]
	if !ok {
		value, ok = xml.HTMLEntity[strings.ToLower(name)]
	}
	return value, ok
}
func unescapeSVG(value string) string {
	return html.UnescapeString(namedEntity.ReplaceAllStringFunc(value, func(s string) string {
		if _, ok := xml.HTMLEntity[s[1:len(s)-1]]; !ok {
			if _, ok := entityName(s); ok {
				return strings.ToLower(s)
			}
		}
		return s
	}))
}
func validEntityText(value string) bool {
	if strings.Contains(value, "&") {
		text := xmlEntity.ReplaceAllString(value, "")
		text = namedEntity.ReplaceAllStringFunc(text, func(s string) string {
			if _, ok := entityName(s); ok {
				return ""
			}
			return s
		})
		return !strings.Contains(text, "&")
	}
	return true
}

func svg(root *html.Node, depth int) (string, bool) {
	// SVGO sees an isolated XML document. HTML ancestors must not
	// influence inherited paint, references or namespace declarations.
	parent, prev, next := root.Parent, root.PrevSibling, root.NextSibling
	root.Parent = &html.Node{Type: html.DocumentNode, FirstChild: root, LastChild: root}
	root.PrevSibling, root.NextSibling = nil, nil
	defer func() { root.Parent, root.PrevSibling, root.NextSibling = parent, prev, next }()
	// The HTML parser treats title contents as text. SVGO parses those
	// contents again as XML, including nested elements produced by Juice.
	if !validNS(root) {
		return "", false
	}
	var titles []*html.Node
	for n := range root.Descendants() {
		// An internal double hyphen makes a comment invalid XML.
		if n.Type == html.CommentNode && len(n.Data) >= 7 && strings.Contains(n.Data[4:len(n.Data)-3], "--") {
			return "", false
		}
		if !validNS(n) {
			return "", false
		}
		if n.Type == html.TextNode && n.Parent.Data == "title" && strings.Contains(n.Data, "<") {
			titles = append(titles, n)
		} else if !validXMLText(n) {
			return "", false
		}
	}
	// Keep the original text until the whole XML fragment validates.
	// On failure htmlnano writes its HTML tree unchanged.
	fragments := make([]*html.Node, len(titles))
	for i, n := range titles {
		// An unbalanced nested tag invalidates the XML fragment, in which
		// case htmlnano preserves the original title as HTML raw text.
		decoder := xml.NewDecoder(strings.NewReader(n.Data))
		for {
			_, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", false
			}
		}
		fragment, err := dom.Parse(n.Data, dom.Options{XML: true}, depth)
		if err != nil {
			return "", false
		}
		fragment.Type, fragment.Data, fragment.Parent = html.ElementNode, "title", n.Parent
		for child := range fragment.Descendants() {
			if !validNS(child) || !validXMLText(child) {
				return "", false
			}
			if child.Type == html.CommentNode {
				child.Data = "<!--" + child.Data + "-->"
			}
		}
		fragments[i] = fragment
	}
	for i, n := range titles {
		fragment := fragments[i]
		for fragment.FirstChild != nil {
			c := fragment.FirstChild
			fragment.RemoveChild(c)
			n.Parent.InsertBefore(c, n)
		}
		n.Parent.RemoveChild(n)
	}
	for i, a := range root.Attr {
		root.Attr[i].Val = unescapeSVG(a.Val)
	}
	for n := range root.Descendants() {
		if n.Type == html.TextNode && !strings.Contains(n.Data, "<![CDATA[") {
			n.Data = unescapeSVG(n.Data)
		}
		for i, a := range n.Attr {
			n.Attr[i].Val = unescapeSVG(a.Val)
		}
	}
	last := ""
	// Unsupported CSS combinators cause the preset to fall back to XML serialization.
	optimize := !invalidCSSName.MatchString(attr(root, "style"))
	for n := range root.Descendants() {
		if invalidStyleEnd.MatchString(attr(n, "style")) || n.Data == "style" && n.FirstChild != nil && strings.Contains(n.FirstChild.Data, "/deep/") {
			optimize = false
		}
	}
	for pass := 0; pass < 10; pass++ {
		if optimize {
			svgStyles(root)
			if hidden(root) || styleValue(root, "opacity") == "0" {
				return "", true
			}
			svgClean(root)
		}
		var b bytes.Buffer
		var write func(*html.Node, bool)
		write = func(n *html.Node, preserve bool) {
			if n.Type != html.ElementNode {
				if n.Type == html.CommentNode && strings.HasPrefix(n.Data, "<!--!") {
					b.WriteString(strings.TrimRightFunc(strings.TrimSuffix(n.Data, "-->"), jswhite.Is) + "-->")
				}
				if n.Type != html.TextNode {
					return
				}
				v := n.Data
				if !preserve {
					v = jswhite.Trim(v)
				}
				if n.Parent.Data == "style" {
					v = strings.TrimSuffix(strings.TrimPrefix(v, "<![CDATA["), "]]>")
				}
				// CDATA in a script is an XML section, including when it is
				// surrounded by JavaScript line comments.
				if n.Parent.Data == "script" {
					for {
						start, rest, found := strings.Cut(v, "<![CDATA[")
						if !found {
							break
						}
						body, end, closed := strings.Cut(rest, "]]>")
						if !closed {
							break
						}
						b.WriteString(svgTextEscape.Replace(start))
						b.WriteString("<![CDATA[" + body + "]]>")
						v = end
					}
				}
				b.WriteString(svgTextEscape.Replace(v))
				return
			}
			switch n.Data {
			case "foreignObject":
				preserve = false
			case "text", "tspan", "textPath", "title", "a":
				preserve = true
			}
			b.WriteString("<" + n.Data)
			for _, a := range n.Attr {
				b.WriteString(" " + a.Key + `="` + svgAttrEscape.Replace(a.Val) + `"`)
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
		if !optimize || pass > 0 && b.Len() >= len(last) {
			return b.String(), true
		}
		last = b.String()
	}
	return last, true
}

var percentNumber = regexp.MustCompile(`% +([0-9])`)
var adjacentWord = regexp.MustCompile(`\)([a-zA-Z])`)
var cssColor = regexp.MustCompile(`(?i)rgba?\([0-9.,% ]+\)|#[a-f0-9]{3,8}\b`)
var cssDimension = regexp.MustCompile(`^([+-]?[0-9]*\.?[0-9]+)(px|em|ex|rem|pt|cm|mm|in|pc|%)?$`)

func colorToken(v string) string {
	if v[0] == '#' {
		return shortColor(v)
	}
	return rgbColor(v, false)
}
func rgbColor(v string, presentation bool) string {
	raw := strings.TrimSuffix(v[strings.IndexByte(v, '(')+1:], ")")
	parts := jswhite.Fields(strings.ReplaceAll(raw, ",", " "))
	if !presentation && len(parts) == 4 && parts[3] == "1" {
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
			if presentation {
				x *= 2.55
			} else {
				x = x * 255 / 100
			}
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
	if strings.Contains(value, "gradient(") {
		value = strings.ReplaceAll(value, " 0%,", " 0,")
		value = cssWord.ReplaceAllStringFunc(value, func(w string) string {
			if c := shortColor(w); len(c) < len(w) {
				return c
			}
			return w
		})
	}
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
	if key == "filter" && !strings.Contains(value, "url(") {
		value = zeroLength.ReplaceAllString(value, "${1}0")
		return strings.ReplaceAll(value, " #", "#")
	}
	if strings.Contains(value, "(") {
		value = percentNumber.ReplaceAllString(value, "%$1")
		if strings.HasPrefix(value, "(") {
			value = adjacentWord.ReplaceAllString(value, ") $1")
		} else {
			value = strings.ReplaceAll(value, ") ", ")")
		}
		return value
	}
	parts := jswhite.Fields(value)
	for i, v := range parts {
		if m := cssDimension.FindStringSubmatch(v); m != nil {
			if num, err := strconv.ParseFloat(m[1], 64); err == nil {
				v = strconv.FormatFloat(num, 'f', -1, 64)
				if strings.HasPrefix(v, "0.") {
					v = v[1:]
				} else if strings.HasPrefix(v, "-0.") {
					v = "-" + v[2:]
				}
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

var zeroLength = regexp.MustCompile(`([ (])0(?:px|em|rem|pt)\b`)
var cssWord = regexp.MustCompile(`[A-Za-z]+`)

var svgAttrEscape = strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;")
var svgTextEscape = strings.NewReplacer("&", "&amp;", `"`, "&quot;", "'", "&apos;", "<", "&lt;", ">", "&gt;")
