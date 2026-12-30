// Adapted from MJML 5.4.1 (MIT). See NOTICE.
package mjml

// CSS priority and presentation attributes follow Juice 11.1.1 (MIT).
import (
	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"

	"errors"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
	"regexp"
	"strconv"
	"strings"
)

// JuiceOptions controls inlining of styles marked inline.
type JuiceOptions struct {
	ApplyStyleTags, RemoveStyleTags, RemoveInlinedSelectors, XMLMode                                        bool
	InsertPreservedExtraCSS                                                                                 bool
	InsertPreservedExtraCSSInto                                                                             string
	DisablePreserveMediaQueries, DisablePreserveFontFaces, DisablePreserveKeyFrames, DisablePreservePseudos bool
	PreservedSelectors                                                                                      []string
	ExcludedProperties                                                                                      []string
	PreserveImportant                                                                                       bool
	DisableCSSVariables, InlineDuplicateProperties, DecodeStyleAttributes, InlinePseudoElements             bool
	StyleAttributeName                                                                                      string
	ExtraCSS                                                                                                string
	DisableWidthAttributes, DisableHeightAttributes, DisableTableAttributes                                 bool
}

// htmlPart keeps comments and text intact. Selector matching uses the same
// element order without inserting an implicit body or moving table content.
type htmlPart struct {
	raw           string
	node          *html.Node
	closing, self bool
}

func parts(s string, limit int, repair bool, xml bool) ([]htmlPart, error) {
	root := &html.Node{Type: html.DocumentNode}
	parent := root
	z := html.NewTokenizer(strings.NewReader(s))
	var list []htmlPart
	depth := 0
	closeParent := func() {
		list = append(list, htmlPart{node: parent, closing: true, raw: "</" + parent.Data + ">"})
		parent = parent.Parent
		depth--
	}
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}
		raw := string(z.Raw())
		p := htmlPart{raw: raw}
		switch kind {
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			n := &html.Node{Type: html.ElementNode, Data: string(name)}
			a, keys := tagAttributes(raw)
			for _, k := range keys {
				n.Attr = append(n.Attr, html.Attribute{Key: k, Val: a[k]})
			}
			if repair && !xml {
				for parent != root && dom.ImpliedClose(parent.Data, n.Data) {
					closeParent()
				}
			}
			parent.AppendChild(n)
			p.node = n
			p.self = kind == html.SelfClosingTagToken && (!repair || xml) || !xml && void[n.Data]
			if !p.self {
				parent = n
				depth++
				if depth > limit {
					return nil, ErrLimit
				}
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			for n := parent; n != root; n = n.Parent {
				if n.Data == string(name) {
					p.node = n
					p.closing = true
					if repair {
						p.raw = "</" + n.Data + ">"
					}
					if repair {
						for parent != n {
							closeParent()
						}
					}
					for parent != n.Parent {
						parent = parent.Parent
						depth--
					}
					break
				}
			}
			if repair && !xml && p.node == nil && (string(name) == "p" || string(name) == "br") {
				n := &html.Node{Type: html.ElementNode, Data: string(name)}
				parent.AppendChild(n)
				list = append(list, htmlPart{node: n, raw: "<" + n.Data + ">", self: n.Data == "br"})
				if n.Data == "p" {
					p.node = n
					p.closing = true
				}
			}
			if repair && p.node == nil {
				continue
			}
		case html.CommentToken:
			parent.AppendChild(&html.Node{Type: html.CommentNode, Data: raw})
		case html.TextToken:
			parent.AppendChild(&html.Node{Type: html.TextNode, Data: raw})
		}
		if len(list) >= 500000 {
			return nil, ErrLimit
		}
		list = append(list, p)
	}
	if repair {
		for parent != root {
			closeParent()
		}
	}
	return list, nil
}
func setAttr(n *html.Node, k, v string) {
	for i, a := range n.Attr {
		if a.Key == k {
			n.Attr[i].Val = v
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: k, Val: v})
}
func tagText(n *html.Node, empty, xml bool) string {
	var b strings.Builder
	b.WriteString("<" + n.Data)
	for _, a := range n.Attr {
		if a.Val == "" && !xml {
			b.WriteString(" " + a.Key)
		} else {
			b.WriteString(attr(a.Key, strings.ReplaceAll(a.Val, `"`, "&quot;")))
		}
	}
	if empty {
		b.WriteByte('/')
	}
	b.WriteByte('>')
	return b.String()
}

type rule struct {
	raw          string
	pseudo       string
	selector     selector.Group
	specificity  [3]int
	declarations []mensch.Node
	cost         int
	attrs        []html.Attribute
}

func (r *renderer) addSelector(n *Node) {
	if n.Tag != "mj-selector" {
		return
	}
	var attrs []html.Attribute
	for _, c := range n.Children {
		if k := c.Attributes["name"]; c.Tag == "mj-html-attribute" && k != "" {
			attrs = append(attrs, html.Attribute{Key: k, Val: c.Content})
		}
	}
	if sel, err := selector.Parse(n.Attributes["path"], true); err == nil {
		r.selectors = append(r.selectors, rule{selector: sel, attrs: attrs})
	}
}

func cssSplit(s string, sep byte) []string {
	var result []string
	start, depth := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if c == sep && depth == 0 {
				result = append(result, s[start:i])
				start = i + 1
			}
		}
	}
	return append(result, s[start:])
}

var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

func (r *renderer) rewrite(s string, xml bool) (string, error) {
	var restore func(string) string
	if !xml {
		var err error
		s, restore, err = protectBlocks(s, r.JuicePreserveTags)
		if err != nil {
			return "", err
		}
	}
	rules := r.selectors
	options := dom.Options{Version: 9, XML: xml || r.JuiceOptions.XMLMode}
	if xml {
		options.Version = 10
	}
	root, err := dom.Parse(s, options, r.Limits.htmlDepth())
	if err != nil {
		return "", ErrLimit
	}
	var styleTags []*html.Node
	var extra string
	matched := map[string]bool{}
	if !xml {
		extra = r.JuiceOptions.ExtraCSS
		if extra == "" {
			extra = strings.Join(r.inline, "")
		}
		var css string
		css, styleTags = r.JuiceOptions.extractStyles(root)
		rules = inlineRules(css+"\n"+extra, options.XML)
	}
	budget := 4000000

	for n := range root.Descendants() {
		if n.Type == html.ElementNode {
			budget -= len(rules)
			if budget < 0 {
				return "", ErrLimit
			}

		}
	}
	if xml {
		index := selector.Index(root)
		for _, rule := range rules {
			nodes, _ := index.Select(rule.selector)
			for _, a := range rule.attrs {
				for _, n := range nodes {
					if !r.charge(len(a.Key) + len(a.Val)) {
						return "", ErrLimit
					}
					setAttr(n, a.Key, a.Val)
				}
			}
		}
	} else if err := r.inlineDocument(root, rules, matched); err != nil {
		return "", err
	}
	if !xml {
		r.JuiceOptions.updateStyles(root, styleTags, matched, extra)
	}
	out, err := dom.Render(root, options, r.Limits.MaxOutput)
	if err != nil {
		return "", ErrLimit
	}
	if restore != nil {
		out = restore(out)
	}
	return out, nil
}

// Keep template expressions opaque while the HTML tokenizer reads attributes.
func protectBlocks(s string, extra []Delimiters) (string, func(string) string, error) {
	if len(extra) > 64 {
		return "", nil, ErrLimit
	}
	pairs := append([]Delimiters{{"<%", "%>"}, {"{{", "}}"}}, extra...)
	const marker = "JUICE_CODE_BLOCK_"
	var values []string
	// Juice applies each delimiter pair to the result of the preceding pass.
	for _, d := range pairs {
		if len(d.Prefix)+len(d.Suffix) > 512 {
			return "", nil, ErrLimit
		}
		if d.Prefix == "" || d.Suffix == "" {
			return "", nil, errors.New("empty template delimiter")
		}
		if !strings.Contains(s, d.Prefix) {
			continue
		}
		pattern := regexp.MustCompile("(?s)" + regexp.QuoteMeta(d.Prefix) + ".*?" + regexp.QuoteMeta(d.Suffix))
		s = pattern.ReplaceAllStringFunc(s, func(raw string) string {
			values = append(values, raw)
			return marker + strconv.Itoa(len(values)-1) + "_"
		})
	}
	if len(values) == 0 {
		return s, nil, nil
	}
	lookup := regexp.MustCompile(`(?i)JUICE_CODE_BLOCK_[0-9]+_(="")?`)
	return s, func(out string) string {
		return lookup.ReplaceAllStringFunc(out, func(v string) string {
			digits, _, _ := strings.Cut(v[len(marker):], "_")
			i, err := strconv.Atoi(digits)
			if err != nil || i >= len(values) {
				return v
			}
			return values[i]
		})
	}, nil
}
