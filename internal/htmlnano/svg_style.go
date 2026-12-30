// Adapted from SVGO 4.1.0 mergeStyles, inlineStyles and minifyStyles (MIT).
package htmlnano

import (
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
	"regexp"
	"slices"
	"strings"
)

var classSelector = regexp.MustCompile(`\.[a-zA-Z_][-\w]*`)
var combinator = regexp.MustCompile(`\s*([>+~,])\s*`)
var dynamicPseudo = regexp.MustCompile(`:(?:hover|focus|target|active|link|visited|before|after|root)\b`)

type svgMatch struct {
	selector, declarations string
	priority               int
}

func svgStyles(root *html.Node) {
	var styles []*html.Node
	scripts := false
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "script" {
			scripts = true
		}
		for _, a := range n.Attr {
			if strings.HasPrefix(a.Key, "on") {
				scripts = true
			}
		}
		if n.Data == "style" && n.FirstChild != nil {
			if attr(n, "type") != "" && attr(n, "type") != "text/css" || n.Parent.Data == "foreignObject" {
				if s, err := minifyCSS(n.FirstChild.Data, false); err == nil {
					setText(n, s)
				}
				continue
			}
			styles = append(styles, n)
		}
	}
	if len(styles) == 0 {
		return
	}
	doc := &html.Node{Type: html.DocumentNode, FirstChild: root, LastChild: root}
	index := selector.Index(doc)
	hits := map[*html.Node][]svgMatch{}
	var css strings.Builder
	for i, n := range styles {
		code := strings.TrimSpace(n.FirstChild.Data)
		code = strings.TrimSuffix(strings.TrimPrefix(code, "<![CDATA["), "]]>")
		media := attr(n, "media")
		if i > 0 {
			n.Parent.RemoveChild(n)
		}
		del(n, "media")
		rules := mensch.Parse(code)
		if strings.HasPrefix(code, "@") {
			css.WriteString(code)
			continue
		}
		var chunk strings.Builder
		for _, r := range rules {
			if len(r.Selectors) == 0 {
				continue
			}
			var declarations []string
			for _, p := range r.Declarations {
				if p.Type == "property" {
					declarations = append(declarations, p.Name+":"+p.Value)
				}
			}
			body := svgInline(strings.Join(declarations, ";"))
			if body == "" {
				continue
			}
			var keep []string
			for _, name := range r.Selectors {
				name = combinator.ReplaceAllString(name, "$1")
				base := dynamicPseudo.ReplaceAllString(name, "")
				if name == ":root" {
					base = "svg"
				}
				g, err := selector.Parse(base, true)
				if err != nil {
					keep = append(keep, name)
					continue
				}
				nodes, err := index.Select(g)
				if len(nodes) == 1 && err == nil && (!dynamicPseudo.MatchString(name) || name == ":root") && (media == "" || media == "screen" || media == "all") {
					node := nodes[0]
					priority := 100*strings.Count(name, "#") + 10*(strings.Count(name, ".")+strings.Count(name, "[")) + strings.Count(name, " ")
					hits[node] = append(hits[node], svgMatch{name, body, priority})
				} else if len(nodes) != 0 || scripts || err != nil || strings.ContainsAny(name, "[:") {
					keep = append(keep, name)
				}
			}
			if len(keep) > 0 {
				chunk.WriteString(strings.Join(keep, ",") + "{" + body + "}")
			}
		}
		if chunk.Len() != 0 {
			if media != "" && media != "all" {
				css.WriteString("@media " + media + "{" + chunk.String() + "}")
			} else {
				css.WriteString(chunk.String())
			}
		}
	}
	remaining := css.String()
	for n, list := range hits {
		slices.SortStableFunc(list, func(a, b svgMatch) int { return a.priority - b.priority })
		var values []string
		classes := strings.Fields(attr(n, "class"))
		for _, m := range list {
			values = append(values, m.declarations)
			for _, key := range classSelector.FindAllString(m.selector, -1) {
				if !strings.Contains(remaining, key+"{") {
					classes = slices.DeleteFunc(classes, func(s string) bool { return s == key[1:] })
				}
			}
		}
		if id := attr(n, "id"); id != "" {
			for _, m := range list {
				if strings.Contains(m.selector, "#"+id) {
					del(n, "id")
					break
				}
			}
		}
		if len(classes) == 0 {
			del(n, "class")
		} else {
			put(n, "class", strings.Join(classes, " "))
		}
		values = append(values, attr(n, "style"))
		style := svgInline(strings.Join(values, ";"))
		for _, part := range strings.Split(style, ";") {
			key, _, _ := strings.Cut(part, ":")
			if !strings.Contains(remaining, "["+key) {
				del(n, key)
			}
		}
		put(n, "style", style)
	}
	for _, list := range hits {
		for _, m := range list {
			for _, key := range classSelector.FindAllString(m.selector, -1) {
				if strings.Contains(remaining, key+":") {
					remaining = regexp.MustCompile(regexp.QuoteMeta(key)+":[^{}]+\\{[^{}]*\\}").ReplaceAllString(remaining, "")
				}
			}
		}
	}
	if remaining == "" {
		styles[0].Parent.RemoveChild(styles[0])
	} else {
		setText(styles[0], remaining)
	}
}
func svgInline(value string) string {
	rules := mensch.Parse("a{" + value + "}")
	if len(rules) != 1 {
		return value
	}
	var order []string
	values := map[string]string{}
	for _, d := range rules[0].Declarations {
		if d.Type != "property" || d.Name == "" {
			return value
		}
		k, v := d.Name, d.Value
		important := strings.HasSuffix(v, "!important")
		if !important && strings.HasSuffix(values[k], "!important") {
			continue
		}
		v = svgDeclaration(k, strings.TrimSpace(strings.TrimSuffix(v, "!important")))
		if k == "color" || k == "background" || slices.Contains(spec.ColorsProps, k) {
			if c := shortColor(v); len(c) <= len(v) {
				v = c
			}
		}
		if important {
			v += "!important"
		}
		if _, ok := values[k]; !ok {
			order = append(order, k)
		}
		values[k] = v
	}
	var fields []string
	for _, k := range order {
		if _, ok := values[k]; !ok {
			continue
		}
		if prefix, _, ok := strings.Cut(k, "-"); ok && (prefix == "padding" || prefix == "margin") {
			var sides []string
			for _, side := range []string{"top", "right", "bottom", "left"} {
				if v, ok := values[prefix+"-"+side]; ok {
					sides = append(sides, v)
				}
			}
			if len(sides) == 4 {
				for _, side := range []string{"top", "right", "bottom", "left"} {
					delete(values, prefix+"-"+side)
				}
				fields = append(fields, prefix+":"+svgDeclaration(prefix, strings.Join(sides, " ")))
				continue
			}
		}
		fields = append(fields, k+":"+values[k])
	}
	return strings.Join(fields, ";")
}
