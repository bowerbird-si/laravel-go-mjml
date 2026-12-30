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

func setAttr(n *html.Node, k, v string) {
	for i, a := range n.Attr {
		if a.Key == k {
			n.Attr[i].Val = v
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: k, Val: v})
}

type rule struct {
	invalid      error
	detached     *html.Node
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
	if len(n.Children) == 0 {
		//lint:ignore ST1005 Keep the upstream diagnostic.
		r.err = errors.New("Cannot read properties of undefined (reading 'filter')")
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
	} else if len(attrs) == 0 {
		r.selectors = append(r.selectors, rule{})
	} else {
		r.selectors = append(r.selectors, rule{invalid: err})
	}
}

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
			if rule.invalid != nil {
				return "", rule.invalid
			}
			nodes, err := index.Select(rule.selector)
			if err != nil && len(rule.attrs) > 0 {
				return "", err
			}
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
