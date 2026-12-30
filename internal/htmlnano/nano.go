// Adapted from htmlnano 3.3.1, posthtml-parser and posthtml-render. See NOTICE.

// Package htmlnano implements the HTML minification passes used by MJML.
package htmlnano

import (
	"regexp"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

type Options struct{ CSS, Drop, Whitespace, Empty bool }

var white = regexp.MustCompile(`[\t\n\f\r ]+`)
var safeComment = regexp.MustCompile(`(?i)^[` + jswhite.Class + `]*(more\b|/?[` + jswhite.Class + `]*(?:noindex|sse)[` + jswhite.Class + `]*$)`)
var templates = regexp.MustCompile(`^text/(?:html|template|x-template|x-handlebars-template|x-handlebars|x-mustache-template|x-underscore-template|x-jsrender|x-jquery-tmpl|x-kendo-template|ng-template)$`)

func attr(n *html.Node, k string) string {
	for _, a := range n.Attr {
		if a.Key == k {
			return a.Val
		}
	}
	return ""
}
func has(n *html.Node, k string) bool {
	for _, a := range n.Attr {
		if a.Key == k {
			return true
		}
	}
	return false
}
func setText(n *html.Node, s string) {
	for n.FirstChild != nil {
		n.RemoveChild(n.FirstChild)
	}
	n.AppendChild(&html.Node{Type: html.TextNode, Data: s})
}
func removeComment(s string) bool {
	s = jswhite.Trim(s)
	if !strings.HasPrefix(s, "<!--") || strings.HasPrefix(s, "<!--[if") || s == "<!--<![endif]-->" {
		return false
	}
	return !strings.HasSuffix(s, "-->") || len(s) < 7 || !safeComment.MatchString(s[4:len(s)-3])
}
func prepare(n *html.Node, cw bool) {
	if n.Type == html.ElementNode {
		for i, a := range n.Attr {
			v := strings.ReplaceAll(a.Val, "&quot;", `"`)
			if tables.AttributesWithLists.applies(strings.ToLower(a.Key), strings.ToLower(n.Data)) {
				v = sortList(v)
			}
			n.Attr[i].Val = v
		}
		switch n.Data {
		case "script", "style", "pre", "textarea", "template":
			cw = false
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.ElementNode:
			prepare(c, cw)
			continue
		case html.CommentNode:
			c.Data = "<!--" + c.Data + "-->"
		case dom.Directive:
			if strings.HasPrefix(strings.ToLower(c.Data), "!doctype") {
				c.Data = "<" + c.Data + ">"
			} else {
				c.Data = ""
			}
		}
		if cw {
			if !strings.HasPrefix(jswhite.Trim(c.Data), "<!--") {
				c.Data = white.ReplaceAllString(c.Data, " ")
			}
			if n.Type == html.DocumentNode || n.Data == "html" || n.Data == "head" {
				c.Data = jswhite.Trim(c.Data)
			}
		}
	}
}
func styles(n *html.Node) error {
	if has(n, "integrity") {
		return nil
	}
	t, _, _ := strings.Cut(attr(n, "type"), ";")
	if n.Data == "style" && n.FirstChild != nil && !has(n, "amp-boilerplate") && !has(n, "amp4ads-boilerplate") && !has(n, "amp4email-boilerplate") && (attr(n, "type") == "" || strings.EqualFold(jswhite.Trim(t), "text/css")) {
		var parts []string
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode {
				parts = append(parts, "[object Object]")
			} else {
				parts = append(parts, c.Data)
			}
		}
		css := strings.Join(parts, " ")
		trim := jswhite.Trim(css)
		cdata := strings.HasPrefix(trim, "<![CDATA[") && strings.HasSuffix(trim, "]]>")
		if cdata {
			css = trim[9 : len(trim)-3]
		}
		result, err := minifyCSS(css, false)
		if err != nil {
			return err
		}
		if cdata {
			result = "<![CDATA[" + result + "]]>"
		}
		setText(n, result)
	} else {
		for i, a := range n.Attr {
			if a.Key == "style" {
				v, err := minifyCSS(a.Val, true)
				if err != nil {
					return err
				}
				n.Attr[i].Val = v
			}
		}
	}
	return nil
}
func Minify(src string, o Options, depth, limit int) (string, error) {
	return minify(src, o, depth, limit, true)
}
func minify(src string, o Options, depth, limit int, nested bool) (string, error) {
	root, err := dom.Parse(src, dom.Options{Version: 7, SeparateRootText: true, KeepTags: true, KeepAttrs: true}, depth)
	if err != nil {
		return "", err
	}
	prepare(root, o.Whitespace)
	if o.CSS {
		for n := range root.Descendants() {
			if n.Type == html.ElementNode {
				if err := styles(n); err != nil {
					return "", err
				}
			}
		}
	}
	if nested {
		for n := range root.Descendants() {
			if n.Type != html.ElementNode || has(n, "integrity") {
				continue
			}
			// Template rules normalize attribute names before matching.
			var mime string
			for _, a := range n.Attr {
				if strings.EqualFold(a.Key, "type") {
					mime = a.Val
				}
			}
			t, _, _ := strings.Cut(mime, ";")
			if strings.EqualFold(n.Data, "template") || strings.EqualFold(n.Data, "script") && !has(n, "src") && templates.MatchString(strings.ToLower(jswhite.Trim(t))) {
				s, err := render(n, limit)
				if err != nil {
					return "", err
				}
				if jswhite.Trim(s) != "" {
					v, err := minify(s, o, depth, limit, false)
					if err != nil {
						return "", err
					}
					setText(n, v)
				}
			}
		}
	}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			if o.Drop && removeComment(n.Data) {
				n.Data = ""
			}
			continue
		}
		if n.Data == "svg" {
			if value, ok := svg(n, depth); ok {
				setText(n, value)
				n.Type = html.TextNode
				n.Data = value
				continue
			}
		}
		attrs(n, o.Empty)
		mime, _, _ := strings.Cut(attr(n, "type"), ";")
		mime = strings.ToLower(jswhite.Trim(mime))
		if (strings.HasSuffix(mime, "/json") || strings.HasSuffix(mime, "+json")) && !has(n, "integrity") && n.FirstChild != nil {
			var text strings.Builder
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				if child.Type != html.TextNode && child.Type != html.CommentNode {
					text.Reset()
					break
				}
				if child.Type == html.CommentNode && removeComment(child.Data) {
					continue
				}
				text.WriteString(child.Data)
			}
			if text.Len() > 0 {
				if v := minifyJSON(text.String()); v != "" {
					setText(n, v)
				}
			}
		}
	}
	return render(root, limit)
}

func render(root *html.Node, limit int) (string, error) {
	var b strings.Builder
	var children func(*html.Node) error
	children = func(p *html.Node) error {
		for n := p.FirstChild; n != nil; n = n.NextSibling {
			if b.Len() > limit {
				return dom.ErrLimit
			}
			if n.Type != html.ElementNode {
				b.WriteString(n.Data)
				continue
			}
			b.WriteByte('<')
			b.WriteString(n.Data)
			for _, a := range n.Attr {
				b.WriteByte(' ')
				b.WriteString(a.Key)
				if a.Namespace == "boolean" {
					continue
				}
				v := a.Val
				trim := jswhite.Trim(v)
				if strings.HasPrefix(trim, "{") && strings.HasSuffix(trim, "}") && strings.Contains(trim, `":`) && !strings.Contains(v, "'") {
					b.WriteString("='" + v + "'")
					continue
				}
				b.WriteString(`="`)
				b.WriteString(strings.ReplaceAll(v, `"`, "&quot;"))
				b.WriteByte('"')
			}
			b.WriteByte('>')
			if err := children(n); err != nil {
				return err
			}
			switch strings.ToLower(n.Data) {
			case "area", "base", "br", "col", "command", "embed", "hr", "img", "input", "keygen", "link", "menuitem", "meta", "param", "source", "track", "wbr":
			default:
				b.WriteString("</" + n.Data + ">")
			}
		}
		return nil
	}
	if err := children(root); err != nil || b.Len() > limit {
		return "", dom.ErrLimit
	}
	return b.String(), nil
}
