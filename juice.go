// Adapted from Juice 11.1.1 and Slick 1.12.2 (MIT). See NOTICE.

package mjml

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
)

// Juice consults comment nodes before expanding a selector group.
func juiceRules(css string, emit func(string, []mensch.Node)) {
	rules := mensch.Parse(css)
	ignore := false
	for i := 0; i < len(rules); i++ {
		n := rules[i]
		if n.Type == "comment" {
			switch jswhite.Trim(n.Text) {
			case "juice ignore":
				if i == 0 {
					return
				}
			case "juice start ignore":
				ignore = true
			case "juice end ignore":
				ignore = false
			case "juice ignore next":
				i++
			}
			continue
		}
		if ignore || n.Type != "rule" {
			continue
		}
		var decls []mensch.Node
		skip := false
		for _, d := range n.Declarations {
			if d.Type == "comment" && jswhite.Trim(d.Text) == "juice ignore next" {
				skip = true
			}
			if d.Type != "property" {
				continue
			}
			if skip {
				skip = false
				continue
			}
			decls = append(decls, d)
		}
		if len(decls) > 0 {
			for _, sel := range n.Selectors {
				emit(sel, decls)
			}
		}
	}
}

var markupSelector = regexp.MustCompile(`^[^<]*<[a-zA-Z!][^>]*>`)

func inlineRules(css string, xml bool) []rule {
	var rules []rule
	juiceRules(css, func(raw string, decls []mensch.Node) {
		if len(raw) > 2048 || strings.Count(raw, ":") > 16 {
			return
		}
		host, pseudo, spec, ignore := juiceSelector(raw)
		if ignore {
			return
		}
		cost := 0
		for _, p := range decls {
			cost += len(p.Name) + len(p.Value) + 2
		}
		// Cheerio treats a markup selector as a detached fragment.
		if markupSelector.MatchString(host) {
			if fragment, err := dom.Parse(host, dom.Options{Version: 7, XML: xml}, 64); err == nil {
				for n := fragment.FirstChild; n != nil; n = n.NextSibling {
					rules = append(rules, rule{raw: raw, detached: n, declarations: decls, cost: cost})
				}
			}
		} else if sel, err := selector.Parse(host, xml); err == nil {
			rules = append(rules, rule{raw: raw, selector: sel, pseudo: pseudo, specificity: spec, declarations: decls, cost: cost})
		}
	})
	return rules
}

// Specificity follows Slick's selector parts. Duplicate classes and IDs
// count once per part, pseudo-classes occupy the tag column, and :not
// contributes its argument's specificity.
func juiceSelector(s string) (host, pseudo string, spec [3]int, ignore bool) {
	var ident, tag bool
	var classes map[string]bool
	host = s
	end := 0
	for i := 0; i < len(s); {
		c := s[i]
		if htmlSpace(c) || strings.IndexByte(">+~", c) >= 0 {
			ident = false
			tag = false
			classes = nil
			pseudo = ""
			i++
			continue
		}
		if c == '[' {
			j := matchingEnd(s, i, '[', ']')
			if j < 0 {
				return s, "", [3]int{}, false
			}
			spec[1]++
			i = j + 1
			continue
		}
		start := i
		if c == '#' || c == '.' || c == ':' {
			i++
			for c == ':' && i < len(s) && s[i] == ':' {
				i++
			}
		}
		a := i
		for i < len(s) {
			if s[i] == '\\' && i+1 < len(s) {
				i += 2
				continue
			}
			if strings.IndexByte(" \t\r\n\f>+~#.:[]()", s[i]) >= 0 {
				break
			}
			i++
		}
		if i == a {
			return s, "", [3]int{}, false
		}
		word := strings.ReplaceAll(s[a:i], "\\", "")
		switch c {
		case '#':
			if !ident {
				spec[0]++
				ident = true
			}
		case '.':
			if classes == nil {
				classes = map[string]bool{}
			}
			if !classes[word] {
				classes[word] = true
				spec[1]++
			}
		case ':':
			arg := ""
			if i < len(s) && s[i] == '(' {
				j := matchingEnd(s, i, '(', ')')
				if j < 0 {
					return s, "", [3]int{}, false
				}
				arg = s[i+1 : j]
				i = j + 1
			}
			if word == "not" {
				_, _, sub, _ := juiceSelector(arg)
				for k := range sub {
					spec[k] += sub[k]
				}
			} else {
				spec[2]++
			}
			switch word {
			case "hover", "active", "focus", "visited", "link":
				ignore = true
			case "before", "after":
				if pseudo == "" {
					pseudo = word
				}
				host = s[:start] + s[i:]
				end = i
			}
		default:
			if !tag && word != "*" {
				tag = true
				spec[2]++
			}
		}
	}
	if pseudo == "" {
		host = s
	} else if end != 0 && host == "" {
		host = "*"
	}
	return
}

func matchingEnd(s string, start int, open, close byte) int {
	level := 0
	var quote byte
	for i := start; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if quote == c {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case open:
			level++
		case close:
			level--
			if level == 0 {
				return i
			}
		}
	}
	return -1
}

type property struct {
	key, value string
	rank       [6]int
	selector   int
	next       *property
}
type styledElement struct {
	node, parent *html.Node
	pseudo       string
	keys         []string
	props        map[string]*property
}

func (el *styledElement) add(decls []mensch.Node, id int, spec [3]int, opts JuiceOptions) error {
	for _, d := range decls {
		if d.Value == "" {
			//lint:ignore ST1005 Keep the exception text returned by Juice.
			return errors.New("Cannot read properties of undefined (reading 'match')")
		}
		p := &property{key: d.Name, value: d.Value, selector: id, rank: [6]int{0, spec[0], spec[1], spec[2], d.Position.Start.Line, d.Position.Start.Col}}
		if id == 0 {
			p.rank[0]++
		}
		if strings.HasSuffix(d.Value, "!important") {
			p.rank[0] += 2
			if !opts.PreserveImportant {
				p.value = withoutImportant(p.value)
			}
		}
		if slices.Contains(opts.ExcludedProperties, p.key) {
			continue
		}
		old := el.props[p.key]
		if old == nil {
			el.keys = append(el.keys, p.key)
		} else if opts.InlineDuplicateProperties && old.selector != id {
			for old.next != nil {
				old = old.next
			}
			old.next = p
			continue
		} else if opts.InlineDuplicateProperties || slices.Compare(old.rank[:], p.rank[:]) <= 0 {
			if old.selector == id {
				p.next = old
			} else {
				idx := slices.Index(el.keys, p.key)
				el.keys = append(slices.Delete(el.keys, idx, idx+1), p.key)
			}
		} else {
			continue
		}
		el.props[p.key] = p
	}
	return nil
}
func withoutImportant(v string) string {
	if strings.HasSuffix(v, "!important") {
		return jswhite.Trim(strings.TrimSuffix(v, "!important"))
	}
	return v
}

var gradient = regexp.MustCompile(`(?i)(linear|radial)-gradient\(`)
var tableAttrs = map[string]string{"background-color": "bgcolor", "background-image": "background", "text-align": "align", "vertical-align": "valign"}

func (o JuiceOptions) presentation(el *styledElement) {
	n := el.node
	table := strings.Contains(" table th tr td caption colgroup col thead tbody tfoot ", " "+strings.ToLower(n.Data)+" ")
	if strings.Contains(" table td th img ", " "+strings.ToLower(n.Data)+" ") {
		for _, key := range []string{"width", "height"} {
			if key == "width" && o.DisableWidthAttributes || key == "height" && o.DisableHeightAttributes {
				continue
			}
			if p := el.props[key]; p != nil {
				v := withoutImportant(p.value)
				if strings.Contains(v, "px") || strings.Contains(v, "auto") {
					setAttr(n, key, strings.Replace(v, "px", "", 1))
				} else if table && strings.Contains(v, "%") {
					setAttr(n, key, v)
				}
			}
		}
	}
	if table && !o.DisableTableAttributes {
		for _, k := range el.keys {
			attr := tableAttrs[k]
			if attr == "" {
				continue
			}
			v := withoutImportant(el.props[k].value)
			if attr == "background" && strings.HasPrefix(v, "url(") && strings.HasSuffix(v, ")") {
				body := v[4 : len(v)-1]
				if len(body) > 1 && (body[0] == '\'' || body[0] == '"') && body[len(body)-1] == body[0] {
					body = body[1 : len(body)-1]
				}
				if body != "" && !strings.ContainsAny(body, "'\"") {
					v = body
				}
			}
			if !gradient.MatchString(v) {
				setAttr(n, attr, v)
			}
		}
	}
}

func attrValue(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

type styles map[*html.Node]*styledElement

func (s styles) variable(el *styledElement, name string) string {
	for el != nil {
		if p := el.props[name]; p != nil {
			return p.value
		}
		parent := el.parent
		for parent != nil && s[parent] == nil {
			parent = parent.Parent
		}
		el = s[parent]
	}
	return ""
}

var cssVariable = regexp.MustCompile(`(?i)var[\t\n\r\f ]*\(`)

func (r *renderer) resolveValue(all styles, el *styledElement, value string, depth int) (string, error) {
	if depth > 64 {
		return "", ErrLimit
	}
	var out strings.Builder
	for {
		loc := cssVariable.FindStringIndex(value)
		if loc == nil {
			break
		}
		i := loc[0]
		j := matchingEnd(value, loc[1]-1, '(', ')')
		if j < 0 {
			// Juice can still resolve complete inner functions in a truncated value.
			out.WriteString(value[:loc[1]])
			value = value[loc[1]:]
			continue
		}
		out.WriteString(value[:i])
		name, fallback, _ := strings.Cut(value[loc[1]:j], ",")
		replacement := all.variable(el, jswhite.Trim(name))
		if replacement == "" {
			replacement = jswhite.Trim(fallback)
		}
		if replacement != "" {
			if !r.charge(len(replacement)) {
				return "", ErrLimit
			}
			resolved, err := r.resolveValue(all, el, replacement, depth+1)
			if err != nil {
				return "", err
			}
			out.WriteString(resolved)
		} else {
			out.WriteString(value[i : j+1])
		}
		value = value[j+1:]
	}
	if out.Len() == 0 {
		return value, nil
	}
	out.WriteString(value)
	return out.String(), nil
}

func (r *renderer) inlineDocument(root *html.Node, rules []rule, matched map[string]bool) error {
	opts := r.JuiceOptions
	key := opts.StyleAttributeName
	if key == "" {
		key = "style"
	}
	all := styles{}
	var edited []*styledElement
	counts := map[*html.Node]*counters{}
	global := map[string]int{}
	type pseudoKey struct {
		host *html.Node
		name string
	}
	pseudos := map[pseudoKey]*html.Node{}
	index := selector.Index(root)
	for id, rule := range rules {
		var nodes []*html.Node
		if rule.detached != nil {
			nodes = []*html.Node{rule.detached}
		} else {
			nodes, _ = index.Select(rule.selector)
		}
		for _, host := range nodes {
			if strings.Contains(" head title base link style meta script noscript ", " "+strings.ToLower(host.Data)+" ") {
				continue
			}
			matched[rule.raw] = true
			if opts.InlinePseudoElements && counts[host] == nil {
				counts[host] = &counters{parent: counts[host.Parent], values: map[string]int{}}
			}
			if !r.charge(rule.cost) {
				return ErrLimit
			}
			n, parent := host, host.Parent
			if rule.pseudo != "" {
				k := pseudoKey{host, rule.pseudo}
				if pseudos[k] == nil {
					pseudos[k] = &html.Node{Type: html.ElementNode, Data: "span"}
				}
				n, parent = pseudos[k], host
			}
			el := all[n]
			if el == nil {
				el = &styledElement{node: n, parent: parent, pseudo: rule.pseudo, props: map[string]*property{}}
				all[n] = el
				edited = append(edited, el)
				if raw := attrValue(n, key); raw != "" {
					if opts.DecodeStyleAttributes {
						raw = dom.DecodeXML(raw)
					}
					var decls []mensch.Node
					juiceRules("* { "+raw+" } ", func(_ string, d []mensch.Node) {
						if decls == nil {
							decls = d
						}
					})
					if decls == nil {
						//lint:ignore ST1005 Keep the exception text returned by Juice.
						return errors.New("Cannot read properties of undefined (reading '1')")
					}
					if opts.InlinePseudoElements {
						counts[host].apply(decls, global)
					}
					if err := el.add(decls, 0, [3]int{}, opts); err != nil {
						return err
					}
				}
			}
			if opts.InlinePseudoElements {
				counts[host].apply(rule.declarations, global)
			}
			if err := el.add(rule.declarations, id+1, rule.specificity, opts); err != nil {
				return err
			}
		}
	}
	for _, el := range edited {
		var props []*property
		for _, k := range el.keys {
			for p := el.props[k]; p != nil; p = p.next {
				props = append(props, p)
			}
		}
		slices.SortStableFunc(props, func(a, b *property) int { return slices.Compare(a.rank[:], b.rank[:]) })
		var css strings.Builder
		for _, p := range props {
			if !opts.DisableCSSVariables {
				if p.key == "" {
					//lint:ignore ST1005 Keep the exception text returned by Juice.
					return errors.New("Cannot read properties of undefined (reading 'indexOf')")
				}
				if strings.HasPrefix(p.key, "--") {
					continue
				}
			}
			if p.key == "content" {
				continue
			}
			if !opts.DisableCSSVariables {
				v, err := r.resolveValue(all, el, p.value, 0)
				if err != nil {
					return err
				}
				p.value = v
			}
			if css.Len() != 0 {
				css.WriteByte(' ')
			}
			css.WriteString(p.key + ": " + strings.ReplaceAll(p.value, "\"", "'") + ";")
		}
		if css.Len() > 0 {
			setAttr(el.node, key, css.String())
		}
	}
	for _, el := range edited {
		if opts.InlinePseudoElements {
			all.addContent(el, counts[el.parent])
		}
		opts.presentation(el)
	}
	return nil
}
