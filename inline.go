// Adapted from MJML 5.4.1 (MIT). See NOTICE.
package mjml

// CSS priority and presentation attributes follow Juice 11.1.1 (MIT).
import (
	"errors"
	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// JuiceOptions controls inlining of styles marked inline.
type JuiceOptions struct {
	PreserveImportant                                                       bool
	ExtraCSS                                                                string
	DisableWidthAttributes, DisableHeightAttributes, DisableTableAttributes bool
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
				for parent != root && impliedClose(parent.Data, n.Data) {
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
	pseudo       bool
	selector     cascadia.Sel
	declarations string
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
	for _, sel := range selectors(n.Attributes["path"]) {
		r.selectors = append(r.selectors, rule{selector: sel, attrs: attrs})
	}
}

func selectors(s string) cascadia.SelectorGroup {
	if len(s) > 2048 || strings.Count(s, ":") > 16 {
		return nil
	}
	group, _ := cascadia.ParseGroup(s)
	return group
}

type declaration struct {
	key, value  string
	order       int
	priority    int
	specificity cascadia.Specificity
}

func compareDeclarations(a, b declaration) int {
	if a.priority != b.priority {
		return a.priority - b.priority
	}
	if a.specificity.Less(b.specificity) {
		return -1
	}
	if b.specificity.Less(a.specificity) {
		return 1
	}
	return a.order - b.order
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

func (o JuiceOptions) apply(n *html.Node, matches []rule) {
	var list []declaration
	index := map[string]int{}
	sequence := 0
	var chains = map[string][]declaration{}
	add := func(css string, priority int, spec cascadia.Specificity) {
		start := sequence
		for _, item := range cssSplit(css, ';') {
			k, v, ok := strings.Cut(item, ":")
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if !ok || k == "" || v == "" || k == "content" {
				continue
			}
			sequence++
			d := declaration{k, v, sequence, priority, spec}
			if strings.HasSuffix(v, "!important") {
				d.priority += 2
				if !o.PreserveImportant {
					d.value = strings.TrimSpace(strings.TrimSuffix(v, "!important"))
				}
			}
			if i, ok := index[k]; ok {
				if compareDeclarations(d, list[i]) >= 0 {
					if list[i].order > start {
						chains[k] = append(chains[k], list[i])
					} else {
						delete(chains, k)
					}
					list[i] = d
				}
			} else {
				index[k] = len(list)
				list = append(list, d)
			}
		}
	}
	for _, a := range n.Attr {
		if a.Key == "style" {
			add(a.Val, 1, cascadia.Specificity{})
		}
	}
	for _, m := range matches {
		spec := m.selector.Specificity()
		// Juice counts structural pseudo-classes with tag names.
		for _, name := range []string{":first-child", ":last-child", ":only-child", ":nth-child(", ":nth-last-child(", ":first-of-type", ":last-of-type", ":nth-of-type(", ":nth-last-of-type(", ":empty"} {
			count := min(spec[1], strings.Count(m.selector.String(), name))
			spec[1] -= count
			spec[2] += count
		}
		add(m.declarations, 0, spec)
	}
	orderedCSS := slices.Clone(list)
	for _, chain := range chains {
		orderedCSS = append(orderedCSS, chain...)
	}
	slices.SortStableFunc(orderedCSS, compareDeclarations)
	var css []string
	for _, d := range orderedCSS {
		css = append(css, d.key+": "+strings.ReplaceAll(d.value, `"`, "'")+";")
	}
	if len(css) > 0 {
		setAttr(n, "style", strings.Join(css, " "))
	}
	isTable := strings.Contains(" table th tr td caption colgroup col thead tbody tfoot ", " "+n.Data+" ")
	for _, key := range []string{"width", "height"} {
		if key == "width" && o.DisableWidthAttributes || key == "height" && o.DisableHeightAttributes {
			continue
		}
		if !strings.Contains(" table td th img ", " "+n.Data+" ") {
			continue
		}
		for _, d := range list {
			v := strings.TrimSpace(strings.TrimSuffix(d.value, "!important"))
			if d.key == key && (strings.Contains(v, "px") || strings.Contains(v, "auto") || isTable && strings.Contains(v, "%")) {
				setAttr(n, key, strings.Replace(v, "px", "", 1))
			}
		}
	}
	if isTable && !o.DisableTableAttributes {
		for _, d := range list {
			k := map[string]string{"background-color": "bgcolor", "background-image": "background", "text-align": "align", "vertical-align": "valign"}[d.key]
			if k != "" && !strings.Contains(d.value, "gradient(") {
				v := strings.TrimSpace(strings.TrimSuffix(d.value, "!important"))
				if k == "background" {
					v = strings.Trim(strings.TrimSuffix(strings.TrimPrefix(v, "url("), ")"), "'\"")
				}
				setAttr(n, k, v)
			}
		}
	}
}

var pseudoElement = regexp.MustCompile(`::?(before|after)$`)
var emptyStyle = regexp.MustCompile(`^(?:[[:space:];]*[-a-zA-Z]+:[[:space:]]*;?)+$`)
var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// Mensch emits a nameless property for a bare word terminated by a
// semicolon. At a closing brace it discards the incomplete property.
// Juice parses existing style attributes with the same lexer.
func invalidDeclaration(css string) bool {
	items := cssSplit(css, ';')
	for _, item := range items[:len(items)-1] {
		if strings.TrimSpace(item) != "" && !strings.Contains(item, ":") {
			return true
		}
	}
	return false
}

//lint:ignore ST1005 Keep the exception text returned by Juice.
var errCSSProperty = errors.New("Cannot read properties of undefined (reading 'indexOf')")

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
	if !xml {
		rules = nil
		css := r.JuiceOptions.ExtraCSS
		if css == "" {
			css = strings.Join(r.inline, "")
		}
		css = cssComment.ReplaceAllString(css, "")
		rules = inlineRules(css)
	}
	list, err := parts(s, r.Limits.htmlDepth(), true, xml)
	if err != nil {
		return "", err
	}
	if len(rules) > 0 && len(list) > 4000000/len(rules) {
		return "", ErrLimit
	}
	var out strings.Builder
	invalid := false
	for i, p := range list {
		n := p.node
		if n == nil {
			out.WriteString(p.raw)
			continue
		}
		if p.closing {
			if !xml || n.FirstChild != nil {
				out.WriteString(p.raw)
			}
			continue
		}
		var matches []rule
		for _, rule := range rules {
			if !xml && strings.Contains(" head title base link style meta script noscript ", " "+n.Data+" ") || !rule.selector.Match(n) {
				continue
			}
			if !r.charge(len(rule.declarations)) {
				return "", ErrLimit
			}
			if xml {
				for _, a := range rule.attrs {
					if !r.charge(len(a.Key) + len(a.Val)) {
						return "", ErrLimit
					}
					setAttr(n, a.Key, a.Val)
				}
			} else {
				if rule.pseudo {
					invalid = invalid || invalidDeclaration(rule.declarations)
					continue
				}
				matches = append(matches, rule)
			}
		}
		if len(matches) > 0 {
			for _, a := range n.Attr {
				if a.Key == "style" && a.Val != "" {
					if emptyStyle.MatchString(a.Val) {
						//lint:ignore ST1005 Keep the exception text returned by Juice.
						return "", errors.New("Cannot read properties of undefined (reading '1')")
					}
					invalid = invalid || invalidDeclaration(a.Val)
				}
			}
			for _, match := range matches {
				invalid = invalid || invalidDeclaration(match.declarations)
			}
			r.JuiceOptions.apply(n, matches)
		}
		empty := xml && (p.self || i+1 < len(list) && list[i+1].node == n)
		out.WriteString(tagText(n, empty, xml))
		if out.Len() > r.Limits.MaxOutput {
			return "", ErrLimit
		}
	}
	if invalid {
		return "", errCSSProperty
	}
	if restore != nil {
		return restore(out.String()), nil
	}
	return out.String(), nil
}

// Keep template expressions opaque while the HTML tokenizer reads attributes.
func protectBlocks(s string, extra []Delimiters) (string, func(string) string, error) {
	if len(extra) > 64 {
		return "", nil, ErrLimit
	}
	pairs := append([]Delimiters{{"<%", "%>"}, {"{{", "}}"}}, extra...)
	var patterns []string
	for _, d := range pairs {
		if len(d.Prefix)+len(d.Suffix) > 512 {
			return "", nil, ErrLimit
		}
		if d.Prefix == "" || d.Suffix == "" {
			return "", nil, errors.New("empty template delimiter")
		}
		if strings.Contains(s, d.Prefix) {
			patterns = append(patterns, regexp.QuoteMeta(d.Prefix)+".*?"+regexp.QuoteMeta(d.Suffix))
		}
	}
	if len(patterns) == 0 {
		return s, nil, nil
	}
	marker := "mjmlblock"
	for strings.Contains(strings.ToLower(s), marker) {
		marker += "_"
		if len(marker) > 64 {
			return "", nil, ErrLimit
		}
	}
	re, err := regexp.Compile("(?s)" + strings.Join(patterns, "|"))
	if err != nil {
		return "", nil, err
	}
	var values []string
	s = re.ReplaceAllStringFunc(s, func(raw string) string {
		values = append(values, raw)
		return marker + strconv.Itoa(len(values)-1) + "_"
	})
	lookup := regexp.MustCompile(marker + `[0-9]+_(="")?`)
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

func impliedClose(open, next string) bool {
	switch next {
	case "tr":
		return open == "td" || open == "tr" || open == "th"
	case "td":
		return open == "td" || open == "th" || open == "thead"
	case "th", "li", "option":
		return open == next
	case "body":
		return open == "head" || open == "link" || open == "script"
	case "select", "input", "output", "button", "datalist", "textarea":
		return strings.Contains(" input option optgroup select button datalist textarea ", " "+open+" ")
	case "optgroup":
		return open == "option" || open == "optgroup"
	case "dd", "dt":
		return open == "dd" || open == "dt"
	case "rt", "rp":
		return open == "rt" || open == "rp"
	case "tbody", "tfoot":
		return open == "thead" || open == "tbody"
	case "table", "pre", "details", "dl", "fieldset", "figcaption", "figure", "hr", "main", "p", "div", "section", "article", "address", "aside", "blockquote", "footer", "form", "header", "nav", "ol", "ul", "h1", "h2", "h3", "h4", "h5", "h6":
		return open == "p"
	}
	return false
}
