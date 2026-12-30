// Adapted from htmlparser2, domhandler and dom-serializer. See NOTICE.

// Package dom implements the HTML and XML trees used in MJML rendering.
package dom

import (
	"errors"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

var ErrLimit = errors.New("document exceeds tree limits")

func void(name string) bool {
	return strings.Contains(" area base basefont br col command embed frame hr img input isindex keygen link meta param source track wbr ", " "+name+" ")
}
func integration(name string) bool {
	return strings.Contains(" mi mo mn ms mtext annotation-xml foreignobject desc title ", " "+name+" ")
}
func foreign(name string) bool { return name == "svg" || name == "math" }

// Parse retains source order, including comments and processing instructions.
// Parent links describe the tree before selector matching and mutation.
func Parse(src string, o Options, depthLimit int) (*html.Node, error) {
	if o.Version == 0 {
		o.Version = 10
	}
	scan := scanner{Options: o, input: src}
	root := &html.Node{Type: html.DocumentNode}
	parent := root
	depth := 0
	contexts := []bool{o.XML}
	pop := func() { parent = parent.Parent; depth-- }
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			parent.AppendChild(&html.Node{Type: html.TextNode, Data: text.String()})
			text.Reset()
		}
	}
	for count := 0; ; count++ {
		if count >= 500000 {
			return nil, ErrLimit
		}
		t := scan.next()
		// PostHTML ignores unregistered processing instructions. Its text
		// callback appends to the previous string before whitespace collapse.
		if o.SeparateRootText && t.kind == Directive {
			if parts := jswhite.Fields(t.data); len(parts) == 0 || !strings.EqualFold(parts[0], "!doctype") {
				continue
			}
			if parent != root {
				flush()
				text.WriteString("<" + t.data + ">")
				continue
			}
		}
		if t.kind == html.TextNode && (!t.emitEmpty || t.data != "" || text.Len() > 0) {
			text.WriteString(t.data)
			if o.SeparateRootText && parent == root {
				flush()
			}
			continue
		}
		if t.kind == html.ErrorNode {
			flush()
			break
		}
		if t.kind != html.ElementNode {
			flush()
			parent.AppendChild(&html.Node{Type: t.kind, Data: t.data})
			continue
		}
		name := t.data
		if t.attrs == nil {
			if !o.XML && (foreign(name) || integration(name)) && len(contexts) > 0 {
				contexts = contexts[:len(contexts)-1]
			}
			if !o.XML && name == "br" {
				flush()
				parent.AppendChild(&html.Node{Type: html.ElementNode, Data: name})
				continue
			}
			target := parent
			for target != root && target.Data != name {
				target = target.Parent
			}
			if target == root {
				if !o.XML && name == "p" {
					flush()
					parent.AppendChild(&html.Node{Type: html.ElementNode, Data: name})
				}
				continue
			}
			flush()
			for parent != target.Parent {
				pop()
			}
			continue
		}
		flush()
		if !o.XML {
			for parent != root && ImpliedClose(parent.Data, name) {
				pop()
			}
		}
		node := &html.Node{Type: html.ElementNode, Data: name, Attr: t.attrs}
		parent.AppendChild(node)
		if !o.XML && void(name) {
			continue
		}
		if !o.XML && (foreign(name) || integration(name)) {
			contexts = append(contexts, foreign(name))
		}
		if t.slash && (o.SelfClosing || o.XML || len(contexts) > 0 && contexts[len(contexts)-1]) {
			continue
		}
		depth++
		if depth > depthLimit {
			return nil, ErrLimit
		}
		parent = node
	}
	return root, nil
}

func encode(s string, xml, attr, utf8 bool) string {
	var b strings.Builder
	for _, c := range s {
		switch {
		case c == '&':
			b.WriteString("&amp;")
		case c == '"' && (attr || !utf8 || xml):
			b.WriteString("&quot;")
		case c == '\'' && (!utf8 || xml):
			b.WriteString("&apos;")
		case c == '<' && (!attr || !utf8 || xml):
			b.WriteString("&lt;")
		case c == '>' && (!attr || !utf8 || xml):
			b.WriteString("&gt;")
		case c == 160 && utf8 && !xml:
			b.WriteString("&nbsp;")
		case (c > 127 || c == '$') && (!utf8 || xml):
			b.WriteString("&#x" + strconv.FormatInt(int64(c), 16) + ";")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

func Render(root *html.Node, o Options, limit int) (string, error) {
	var b strings.Builder
	var children func(*html.Node, bool) error
	children = func(parent *html.Node, svg bool) error {
		for n := parent.FirstChild; n != nil; n = n.NextSibling {
			if b.Len() > limit {
				return ErrLimit
			}
			switch n.Type {
			case html.CommentNode:
				b.WriteString("<!--" + n.Data + "-->")
			case Directive:
				b.WriteString("<" + n.Data + ">")
			case CDATA:
				b.WriteString("<![CDATA[" + n.Data + "]]>")
			case html.TextNode:
				if o.Decode && (o.XML || svg || !strings.Contains(" style script xmp iframe noembed noframes plaintext noscript ", " "+parent.Data+" ")) {
					b.WriteString(encode(n.Data, o.XML || svg, false, o.UTF8))
				} else {
					b.WriteString(n.Data)
				}
			case html.ElementNode:
				name := n.Data
				if svg && elementNames[name] != "" {
					name = elementNames[name]
				}
				f := !o.XML && (foreign(name) || svg && !integration(strings.ToLower(parent.Data)))
				xml := o.XML || f
				b.WriteString("<" + name)
				for _, a := range n.Attr {
					k, v := a.Key, a.Val
					if f && attributeNames[k] != "" {
						k = attributeNames[k]
					}
					b.WriteString(" " + k)
					if !xml && !o.EmptyAttrs && v == "" {
						continue
					}
					if o.Decode {
						v = encode(v, xml, true, o.UTF8)
					} else {
						v = strings.ReplaceAll(v, `"`, "&quot;")
					}
					b.WriteString(`="` + v + `"`)
				}
				if n.FirstChild == nil && (xml && !o.ExpandXML || !xml && o.SlashVoid && void(name)) {
					if !xml {
						b.WriteByte(' ')
					}
					b.WriteString("/>")
					continue
				}
				b.WriteByte('>')
				if n.FirstChild != nil {
					if err := children(n, f); err != nil {
						return err
					}
				}
				if xml || !void(name) {
					b.WriteString("</" + name + ">")
				}
			}
		}
		return nil
	}
	if err := children(root, false); err != nil || b.Len() > limit {
		return "", ErrLimit
	}
	return b.String(), nil
}
