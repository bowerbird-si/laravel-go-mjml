// Adapted from SVGO 4.1.0 mergeStyles, inlineStyles and minifyStyles (MIT).

package htmlnano

import (
	"regexp"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"github.com/bowerbird-si/laravel-go-mjml/internal/postcss"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
)

var classSelector = regexp.MustCompile(`\.[a-zA-Z_][-\w]*`)
var combinator = regexp.MustCompile(`[` + jswhite.Class + `]*([>+~,])[` + jswhite.Class + `]*`)
var dynamicPseudo = regexp.MustCompile(`:(?:hover|focus|target|active|link|visited|before|after|root)\b`)

type svgMatch struct {
	selector, declarations string
	priority               int
}

func svgStyles(root *html.Node) {
	var styles []*html.Node
	scripts := hasEvent(root)
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "script" || hasEvent(n) {
			scripts = true
		}
		if n.Data == "style" && n.FirstChild != nil {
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
		code := jswhite.Trim(n.FirstChild.Data)
		code = strings.TrimSuffix(strings.TrimPrefix(code, "<![CDATA["), "]]>")
		media := attr(n, "media")
		allowInline := (attr(n, "type") == "" || attr(n, "type") == "text/css") && n.Parent.Data != "foreignObject"
		if i > 0 {
			parent := n.Parent
			parent.RemoveChild(n)
			if parent.Data == "foreignObject" && parent.FirstChild == nil {
				parent.Parent.RemoveChild(parent)
			}
		}
		del(n, "media")
		var at string
		if strings.Contains(code, "@") {
			var ordinary string
			ordinary, at = svgAtRules(code, func(sel string) bool {
				for _, list := range hits {
					for _, m := range list {
						if sel == m.selector {
							return false
						}
					}
				}
				g, err := selector.Parse(sel, true)
				if err != nil {
					return true
				}
				nodes, _ := index.Select(g)
				return scripts || len(nodes) > 0
			})

			code = ordinary
		}
		rules := mensch.Parse(code)
		var chunk strings.Builder
		lastSelector := ""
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
				if allowInline && len(nodes) == 1 && err == nil && (!dynamicPseudo.MatchString(name) || name == ":root") && (media == "" || media == "screen" || media == "all") {
					node := nodes[0]
					priority := 100*strings.Count(name, "#") + 10*(strings.Count(name, ".")+strings.Count(name, "[")) + strings.Count(name, " ")
					hits[node] = append(hits[node], svgMatch{name, body, priority})
				} else if len(nodes) != 0 || scripts || err != nil || strings.ContainsAny(name, "[:") {
					// A negated condition can change at runtime. Drop the
					// rule only when its subject is absent altogether.
					if subject, _, ok := strings.Cut(base, ":not("); ok && subject != "" && len(nodes) == 0 && !scripts && err == nil {
						if group, parseErr := selector.Parse(subject, true); parseErr == nil {
							if candidates, matchErr := index.Select(group); matchErr == nil && len(candidates) == 0 {
								continue
							}
						}
					}
					keep = append(keep, name)
				}
			}
			if len(keep) > 0 {
				sel := strings.Join(keep, ",")
				if sel == lastSelector && chunk.Len() > 0 {
					old := chunk.String()
					chunk.Reset()
					chunk.WriteString(old[:len(old)-1] + ";" + body + "}")
				} else {
					chunk.WriteString(sel + "{" + body + "}")
				}
				lastSelector = sel
			}
		}
		if at != "" {
			for _, list := range hits {
				for _, m := range list {
					if strings.Contains(at, m.selector+"{") {
						at = regexp.MustCompile(regexp.QuoteMeta(m.selector)+`\{[^{}]*\}`).ReplaceAllString(at, "")
					}
				}
			}
			at = emptyMedia.ReplaceAllString(at, "")
			if !strings.HasSuffix(css.String(), at) {
				css.WriteString(at)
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
		classes := jswhite.Fields(attr(n, "class"))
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
					remaining = regexp.MustCompile("[^{}]*"+regexp.QuoteMeta(key)+":[^{}]+\\{[^{}]*\\}").ReplaceAllString(remaining, "")
				}
			}
		}
	}
	if remaining == "" {
		parent := styles[0].Parent
		parent.RemoveChild(styles[0])
		if parent.Data == "foreignObject" && parent.FirstChild == nil {
			parent.Parent.RemoveChild(parent)
		}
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
		v = svgDeclaration(k, compactURL(jswhite.Trim(strings.TrimSuffix(v, "!important"))))
		if k == "color" || k == "background" || slices.Contains(spec.ColorsProps, k) {
			if c := shortColor(v); len(c) <= len(v) {
				v = c
			}
		}
		if important {
			v += "!important"
		}
		if prior, ok := values[k]; ok {
			// CSSO preserves prefixed fallbacks for older mail clients.
			if strings.HasPrefix(prior, "-webkit-") && !strings.HasPrefix(v, "-webkit-") {
				v = prior + ";" + k + ":" + v
			}
			order = slices.DeleteFunc(order, func(v string) bool { return v == k })
		}
		order = append(order, k)
		values[k] = v
	}
	// Combine a shorthand with subsequent longhand overrides before
	// selecting the shortest representation of the four sides.
	for _, k := range []string{"margin", "padding"} {
		parts := jswhite.Fields(values[k])
		if len(parts) == 0 || len(parts) > 4 || strings.Contains(values[k], "(") {
			continue
		}
		sides := []string{parts[0], parts[0], parts[0], parts[0]}
		if len(parts) > 1 {
			sides[1], sides[3] = parts[1], parts[1]
		}
		if len(parts) > 2 {
			sides[2] = parts[2]
		}
		if len(parts) > 3 {
			sides[3] = parts[3]
		}
		for j, suffix := range []string{"-top", "-right", "-bottom", "-left"} {
			if idx := slices.Index(order, k+suffix); idx >= 0 && !strings.Contains(values[k+suffix], "!") {
				if idx > slices.Index(order, k) {
					sides[j] = values[k+suffix]
				}
				delete(values, k+suffix)
			}
		}
		values[k] = svgDeclaration(k, strings.Join(sides, " "))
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

var cssURL = regexp.MustCompile(`url\((?:'([^']*)'|"([^"]*)")\)`)
var urlEscape = strings.NewReplacer(" ", "\\ ", `"`, `\"`, "'", "\\'", "(", "\\(", ")", "\\)")

func compactURL(v string) string {
	return cssURL.ReplaceAllStringFunc(v, func(m string) string { return "url(" + urlEscape.Replace(m[5:len(m)-2]) + ")" })
}

var emptyMedia = regexp.MustCompile(`@(?:media|supports|document)[^{}]*\{\}`)
var cssSpace = regexp.MustCompile(`[` + jswhite.Class + `]+`)
var parenSpace = regexp.MustCompile(`:[` + jswhite.Class + `]+`)

func svgAtRules(code string, active func(string) bool) (string, string) {
	tree, err := postcss.Parse(code)
	if err != nil {
		return "", code
	}
	var ordinary, header, frames, blocks strings.Builder
	seenRule := false
	for name, rule := range tree.Rules {
		params, body := rule.Params, rule.Body
		if !strings.HasPrefix(name, "@") {
			ordinary.WriteString(name + "{" + body + "}")
			seenRule = true
			continue
		}
		params = compactURL(parenSpace.ReplaceAllString(cssSpace.ReplaceAllString(params, " "), ":"))
		label := name
		if params != "" {
			label += " " + params
		}
		switch name {
		case "@charset":
			header.WriteString(strings.ReplaceAll(label, "'", `"`) + ";")
		case "@import":
			if !seenRule {
				blocks.WriteString(label + ";")
			}
		case "@namespace":
			seenRule = true
			blocks.WriteString(label + ";")
		case "@keyframes":
			nested, err := postcss.Parse(body)
			if err != nil {
				continue
			}
			var keys []string
			values := map[string]string{}
			for selector, rule := range nested.Rules {
				decl := rule.Body
				if selector == "100%" {
					selector = "to"
				}
				if _, ok := values[selector]; !ok {
					keys = append(keys, selector)
				}
				values[selector] = svgInline(values[selector] + ";" + decl)
			}
			grouped := map[string][]string{}
			for _, k := range keys {
				v := values[k]
				grouped[v] = append(grouped[v], k)
			}
			frames.WriteString(label + "{")
			for _, k := range keys {
				v := values[k]
				if group := grouped[v]; len(group) > 0 {
					frames.WriteString(strings.Join(group, ",") + "{" + v + "}")
					delete(grouped, v)
				}
			}
			frames.WriteByte('}')
		case "@media", "@supports", "@document":
			nested, err := postcss.Parse(body)
			if err != nil {
				continue
			}
			var parts strings.Builder
			for selector, rule := range nested.Rules {
				decl := rule.Body
				if active(selector) {
					parts.WriteString(selector + "{" + svgInline(decl) + "}")
				}
			}
			if parts.Len() != 0 {
				blocks.WriteString(label + "{" + parts.String() + "}")
			}
		default:
			blocks.WriteString(label + "{" + svgInline(body) + "}")
		}
	}
	return ordinary.String(), header.String() + frames.String() + blocks.String()
}
