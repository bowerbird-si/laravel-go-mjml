// Adapted from Juice 11.1.1 (MIT). See NOTICE.

package mjml

import (
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
)

func (o JuiceOptions) keepSelector(n mensch.Node, pseudos bool) bool {
	if len(n.Selectors) == 0 {
		return false
	}
	if pseudos && !o.DisablePreservePseudos {
		for _, p := range []string{":hover", ":active", ":focus", ":visited", ":link"} {
			if strings.Contains(n.Selectors[0], p) {
				return true
			}
		}
	}
	for _, s := range n.Selectors {
		for _, p := range o.PreservedSelectors {
			if strings.Contains(s, p) {
				return true
			}
		}
	}
	return false
}

func (o JuiceOptions) preserved(css string, pseudos bool) string {
	rules := mensch.Parse(css)
	if len(rules) > 0 && rules[0].Type == "comment" && jswhite.Trim(rules[0].Text) == "juice ignore" {
		return "\n" + css + "\n"
	}
	var keep []string
	block := -1
	for i := len(rules) - 1; i >= 0; i-- {
		n := rules[i]
		if n.Type == "comment" {
			switch jswhite.Trim(n.Text) {
			case "juice end ignore":
				block = i
			case "juice start ignore":
				chunk := []mensch.Node{n}
				if block != -1 {
					for _, x := range rules[i+1 : block] {
						if x.Type != "comment" {
							chunk = append(chunk, x)
						}
					}
					chunk = append(chunk, rules[block])
					block = -1
				}
				keep = append(keep, mensch.Stringify(chunk, true))
			}
			continue
		}
		if block != -1 {
			continue
		}
		ignored := i > 0 && jswhite.Trim(rules[i-1].Text) == "juice ignore next"
		for _, d := range n.Declarations {
			if jswhite.Trim(d.Text) == "juice ignore next" {
				ignored = true
			}
		}
		if ignored || n.Type == "font-face" && !o.DisablePreserveFontFaces || n.Type == "media" && !o.DisablePreserveMediaQueries || n.Type == "keyframes" && !o.DisablePreserveKeyFrames || o.keepSelector(n, pseudos) {
			keep = append(keep, mensch.Stringify([]mensch.Node{n}, ignored))
		}
	}
	if len(keep) == 0 {
		return ""
	}
	slices.Reverse(keep)
	return "\n" + strings.Join(keep, "\n") + "\n"
}

func (o JuiceOptions) extractStyles(root *html.Node) (string, []*html.Node) {
	var sheets []string
	var styles, remove []*html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "style" {
			continue
		}
		if n.FirstChild == nil || n.FirstChild != n.LastChild {
			if o.RemoveStyleTags {
				remove = append(remove, n)
			}
			continue
		}
		embedded := slices.IndexFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "data-embed" })
		if embedded >= 0 {
			n.Attr = slices.Delete(n.Attr, embedded, embedded+1)
			continue
		}
		styles = append(styles, n)
		css := n.FirstChild.Data
		if o.ApplyStyleTags {
			sheets = append(sheets, css)
		}
		if o.RemoveStyleTags {
			v := o.preserved(css, true)
			if v == "" {
				remove = append(remove, n)
			} else {
				n.FirstChild.Data = v
			}
		}
	}
	for _, n := range remove {
		n.Parent.RemoveChild(n)
	}
	return strings.Join(sheets, "\n"), styles
}

func (o JuiceOptions) updateStyles(root *html.Node, styles []*html.Node, matched map[string]bool, extra string) {
	if o.InsertPreservedExtraCSS || o.InsertPreservedExtraCSSInto != "" {
		if v := o.preserved(extra, false); v != "" {
			dest := root
			for _, sel := range []string{"head", "body"} {
				if o.InsertPreservedExtraCSSInto != "" {
					sel = o.InsertPreservedExtraCSSInto
				}
				group, _ := selector.Parse(sel, o.XMLMode)
				if nodes, _ := selector.Index(root).Select(group); len(nodes) > 0 {
					dest = nodes[0]
				}
				if dest != root || o.InsertPreservedExtraCSSInto != "" {
					break
				}
			}
			if dest != root || o.InsertPreservedExtraCSSInto == "" {
				tag := &html.Node{Type: html.ElementNode, Data: "style"}
				tag.AppendChild(&html.Node{Type: html.TextNode, Data: v})
				dest.AppendChild(tag)
				styles = append(styles, tag)
			}
		}
	}
	if !o.RemoveInlinedSelectors || o.RemoveStyleTags {
		return
	}
	for _, n := range styles {
		var remaining []mensch.Node
		for _, rule := range mensch.Parse(n.FirstChild.Data) {
			if rule.Type == "rule" && !o.keepSelector(rule, true) {
				rule.Selectors = slices.DeleteFunc(rule.Selectors, func(s string) bool { return matched[s] })
				if len(rule.Selectors) == 0 {
					continue
				}
			}
			remaining = append(remaining, rule)
		}
		if text := mensch.Stringify(remaining, false); text != "" {
			n.FirstChild.Data = text
		} else {
			n.Parent.RemoveChild(n)
		}
	}
}
