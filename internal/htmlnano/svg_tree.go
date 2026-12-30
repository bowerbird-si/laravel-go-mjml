// Adapted from SVGO 4.1.0 cleanupIds, removeUselessDefs, moveGroupAttrsToElems,
// removeUnusedNS, sortDefsChildren and the default preset (MIT). See NOTICE.

package htmlnano

import (
	"regexp"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

var xmlName = regexp.MustCompile(`^[\pL_:][\pL\pM\pN_.:·-]*$`)

func validNS(n *html.Node) bool {
	if n.Type == html.ElementNode {
		if !xmlName.MatchString(n.Data) {
			return false
		}
		if ns, _, ok := strings.Cut(n.Data, ":"); ok && ns != "xml" && inheritedNS(n, ns) == "" {
			return false
		}
	}
	for _, a := range n.Attr {
		if !xmlName.MatchString(a.Key) || strings.Contains(a.Val, "&") && !validEntityText(a.Val) {
			return false
		}
		ns, _, ok := strings.Cut(a.Key, ":")
		if !ok || ns == "xmlns" || ns == "xml" {
			continue
		}
		if inheritedNS(n, ns) == "" {
			return false
		}
	}
	return true
}
func inheritedNS(n *html.Node, ns string) string {
	for ; n != nil && n.Type == html.ElementNode; n = n.Parent {
		if v := attr(n, "xmlns:"+ns); v != "" {
			return v
		}
	}
	return ""
}
func promoteDefinitions(n *html.Node) {
	var collect func(*html.Node)
	var useful []*html.Node
	collect = func(parent *html.Node) {
		for c := parent.FirstChild; c != nil; {
			next := c.NextSibling
			parent.RemoveChild(c)
			if c.Type == html.ElementNode {
				if has(c, "id") || c.Data == "style" {
					useful = append(useful, c)
				} else {
					collect(c)
				}
			}
			c = next
		}
	}
	collect(n)
	for _, c := range useful {
		n.AppendChild(c)
	}
}
func svgClean(root *html.Node) {
	editors := map[string]bool{}
	for _, a := range root.Attr {
		if strings.HasPrefix(a.Key, "xmlns:") && slices.Contains(spec.EditorNamespaces, a.Val) {
			editors[a.Key[6:]] = true
		}
	}
	removed := map[string]bool{}
	referenced := map[string]bool{}
	for _, a := range root.Attr {
		references(a.Key, a.Val, func(id string) string { referenced[id] = true; return "" })
	}
	for n := range root.Descendants() {
		for _, a := range n.Attr {
			references(a.Key, a.Val, func(id string) string { referenced[id] = true; return "" })
		}
	}
	refs := svgRefs(root)
	used := map[string]bool{}
	filter := false
	dynamic := hasEvent(root)
	var cssStroke, cssURL bool
	for n := range root.Descendants() {
		if n.Data == "style" && n.FirstChild != nil || n.Data == "script" || hasEvent(n) {
			dynamic = true
		}
		if n.Data == "style" && n.FirstChild != nil {
			cssStroke = cssStroke || strings.Contains(n.FirstChild.Data, "stroke:")
			cssURL = cssURL || strings.Contains(n.FirstChild.Data, "url(")
		}
		if n.Data == "filter" {
			filter = true
		}
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "foreignObject" {
			if v := attr(n, "style"); v != "" {
				put(n, "style", svgInline(v))
			}
			// The style and ID passes visit embedded HTML even though
			// the SVG attribute filter skips the foreign subtree.
			for child := range n.Descendants() {
				for i, a := range child.Attr {
					if a.Key == "style" {
						a.Val = svgInline(a.Val)
					}
					if refs != nil {
						a.Val = references(a.Key, a.Val, func(id string) string { return refs[id] })
					}
					child.Attr[i].Val = a.Val
				}
			}
			for c := n.FirstChild; c != nil; {
				next := c.NextSibling
				if c.Type == html.TextNode && jswhite.Trim(c.Data) == "" {
					n.RemoveChild(c)
				}
				c = next
			}
			return
		}
		// removeUselessDefs promotes referenced descendants out of
		// anonymous containers before checking allowed children.
		if n.Data == "defs" || !has(n, "id") && slices.Contains(spec.ElemsGroups["nonRendering"], n.Data) {
			promoteDefinitions(n)
		}
		preserve := slices.Contains(spec.TextElems, n.Data)
		if len(editors) > 0 {
			n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { ns, _, _ := strings.Cut(a.Key, ":"); return editors[ns] })
		}
		if n.Data == "svg" && n != root && defsOnly(n) || inDefsOnly(n, root) {
			n.Attr = svgAttrs(n, nil)
		} else {
			n.Attr = svgAttrs(n, refs)
		}
		if refs != nil {
			paint(n)
		}
		if !filter {
			del(n, "enable-background")
			if v := attr(n, "style"); strings.Contains(v, "enable-background:") {
				parts := strings.Split(v, ";")
				parts = slices.DeleteFunc(parts, func(s string) bool { return strings.HasPrefix(s, "enable-background:") })
				if len(parts) == 0 {
					del(n, "style")
				} else {
					put(n, "style", strings.Join(parts, ";"))
				}
			}
		}
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Type == html.ElementNode {
				e := spec.Elems[n.Data]
				_, known := spec.Elems[c.Data]
				ns, _, _ := strings.Cut(c.Data, ":")
				if editors[ns] || c.Data != "foreignObject" && !strings.Contains(c.Data, ":") && (!known || len(e.Content) > 0 && !slices.Contains(e.Content, c.Data)) {
					n.RemoveChild(c)
				} else {
					walk(c)
					if c.Parent == n {
						empty := c.FirstChild == nil
						unused := (n.Data == "defs" || slices.Contains(spec.ElemsGroups["nonRendering"], c.Data)) && !has(c, "id") && c.Data != "style"
						if unused {
							for child := range c.Descendants() {
								if has(child, "id") || child.Data == "style" {
									unused = false
									break
								}
							}
						}
						if !dynamic && refs == nil && slices.Contains(spec.ElemsGroups["nonRendering"], c.Data) && !referenced[attr(c, "id")] && c.Data != "defs" {
							unused = true
						}
						if unused || hidden(c) || c.Data != "g" && emptySVG(c) {
							if id := attr(c, "id"); id != "" && (n.Data == "defs" || empty && slices.Contains(spec.ElemsGroups["container"], c.Data)) {
								removed[id] = true
							}
							n.RemoveChild(c)
						}
					}
				}
			} else if c.Type == html.TextNode {
				if !preserve {
					c.Data = jswhite.Trim(c.Data)
				}
				if c.Data == "" || n.Data == "defs" {
					n.RemoveChild(c)
				}
			} else if !strings.HasPrefix(c.Data, "<!--!") {
				n.RemoveChild(c)
			}
			c = next
		}

		if n.Data == "defs" {
			sortDefs(n)
		}
		if n.Data == "ellipse" {
			x, y := attr(n, "rx"), attr(n, "ry")
			if x == "" {
				x = "0"
			}
			if y == "" {
				y = "0"
			}
			if x == y || x == "auto" || y == "auto" {
				if x == "auto" {
					x = y
				}
				n.Data = "circle"
				del(n, "rx", "ry")
				put(n, "r", x)
			}
		}
		if n.Data == "g" && refs != nil {
			groupAttrs(n)
		}
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Data == "g" && emptySVG(c) {
				if id := attr(c, "id"); id != "" {
					removed[id] = true
				}
				n.RemoveChild(c)
			}
			c = next
		}
		for _, a := range n.Attr {
			if ns, _, ok := strings.Cut(a.Key, ":"); ok && ns != "xmlns" {
				used[ns] = true
			}
		}
		if ns, _, ok := strings.Cut(n.Data, ":"); ok {
			used[ns] = true
		}
	}
	walk(root)
	// Group transforms propagate from outer groups to paths before coordinates
	// are rounded. Merge paths only after each individual transform is applied.
	for n := range root.Descendants() {
		if n.Data == "g" {
			moveTransform(n)
		}
	}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if slices.Contains([]string{"path", "glyph", "missing-glyph"}, n.Data) && has(n, "d") {
			optimizePath(n, cssStroke)
		}
		for _, k := range []string{"transform", "gradientTransform", "patternTransform"} {
			simplifyTransform(n, k)
		}
	}
	for _, k := range []string{"transform", "gradientTransform", "patternTransform"} {
		simplifyTransform(root, k)
	}
	sortSVGAttrs(root.Attr)
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && n.Data != "foreignObject" {
			sortSVGAttrs(n.Attr)
		}
	}
	mergePaths(root, cssURL)
	for n := range root.Descendants() {
		if n.Type == html.ElementNode {
			mergePaths(n, cssURL)
		}
	}

	if len(removed) > 0 {
		var uses []*html.Node
		for n := range root.Descendants() {
			if n.Data == "use" {
				for _, a := range n.Attr {
					if (a.Key == "href" || strings.HasSuffix(a.Key, ":href")) && removed[strings.TrimPrefix(a.Val, "#")] {
						uses = append(uses, n)
						break
					}
				}
			}
		}
		for _, n := range uses {
			n.Parent.RemoveChild(n)
		}
	}
	root.Attr = slices.DeleteFunc(root.Attr, func(a html.Attribute) bool { return strings.HasPrefix(a.Key, "xmlns:") && !used[a.Key[6:]] })
}
func sortDefs(n *html.Node) {
	var children []*html.Node
	counts := map[string]int{}
	for n.FirstChild != nil {
		c := n.FirstChild
		counts[c.Data]++
		children = append(children, c)
		n.RemoveChild(c)
	}
	slices.SortStableFunc(children, func(a, b *html.Node) int {
		if d := counts[b.Data] - counts[a.Data]; d != 0 {
			return d
		}
		if d := len(b.Data) - len(a.Data); d != 0 {
			return d
		}
		return strings.Compare(b.Data, a.Data)
	})
	for _, c := range children {
		n.AppendChild(c)
	}
}

func moveTransform(n *html.Node) {
	t := attr(n, "transform")
	if t == "" || n.FirstChild == nil {
		return
	}
	for _, a := range n.Attr {
		if strings.Contains(a.Val, "url(") {
			return
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || has(c, "id") || !slices.Contains([]string{"path", "g", "text", "glyph", "missing-glyph"}, c.Data) {
			return
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		put(c, "transform", jswhite.Trim(t+" "+attr(c, "transform")))
	}
	del(n, "transform")
}

// Hoist inheritable properties that have the same value on all children.
func groupAttrs(n *html.Node) {
	if n.FirstChild == nil || n.FirstChild == n.LastChild {
		return
	}
	common := map[string]string{}
	paths := true
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			return
		}
		if c.Data != "path" && c.Data != "glyph" && c.Data != "missing-glyph" {
			paths = false
		}
		if c == n.FirstChild {
			for _, a := range c.Attr {
				if slices.Contains(spec.InheritableAttrs, a.Key) {
					common[a.Key] = a.Val
				}
			}
		} else {
			for k, v := range common {
				if attr(c, k) != v {
					delete(common, k)
				}
			}
		}
	}
	if paths || has(n, "filter") || has(n, "clip-path") || has(n, "mask") {
		delete(common, "transform")
	}
	for k, v := range common {
		if k == "transform" && has(n, k) {
			v = attr(n, k) + " " + v
		}
		put(n, k, v)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			del(c, k)
		}
	}
}

func emptySVG(n *html.Node) bool {
	if n.FirstChild != nil {
		return n.Data == "desc" && (strings.HasPrefix(n.FirstChild.Data, "Created with") || strings.HasPrefix(n.FirstChild.Data, "Created using"))
	}
	switch n.Data {
	case "style":
		return attr(n, "type") == "" || attr(n, "type") == "text/css"
	case "tref":
		return !has(n, "xlink:href")
	case "text", "tspan", "desc":
		return true
	case "svg":
		return false
	case "pattern":
		if len(n.Attr) > 0 {
			return false
		}
	case "mask":
		if has(n, "id") {
			return false
		}
	}
	return slices.Contains(spec.ElemsGroups["container"], n.Data) && n.Parent.Data != "switch" && (n.Data != "g" || styleValue(n, "filter") == "")
}
