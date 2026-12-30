// Adapted from the SVGO 4.1.0 default preset and _collections (MIT). See NOTICE.

package htmlnano

import (
	_ "embed"
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

//go:embed svgo.json
var svgTables []byte

type deprecated struct{ Safe []string }
type svgSpec struct {
	Attrs, AttrsGroups, Content, ContentGroups []string
	Defaults                                   map[string]string
	Deprecated                                 deprecated
}

var spec struct {
	Elems                                                                                                             map[string]svgSpec
	ElemsGroups, AttrsGroups                                                                                          map[string][]string
	AttrsGroupsDefaults                                                                                               map[string]map[string]string
	AttrsGroupsDeprecated                                                                                             map[string]deprecated
	InheritableAttrs, PresentationNonInheritableGroupAttrs, EditorNamespaces, ReferencesProps, ColorsProps, TextElems []string
}

func init() {
	if err := json.Unmarshal(svgTables, &spec); err != nil {
		panic(err)
	}
	for name, e := range spec.Elems {
		if e.Defaults == nil {
			e.Defaults = map[string]string{}
		}
		for _, g := range e.AttrsGroups {
			e.Attrs = append(e.Attrs, spec.AttrsGroups[g]...)
			e.Deprecated.Safe = append(e.Deprecated.Safe, spec.AttrsGroupsDeprecated[g].Safe...)
			for k, v := range spec.AttrsGroupsDefaults[g] {
				e.Defaults[k] = v
			}
		}
		for _, g := range e.ContentGroups {
			e.Content = append(e.Content, spec.ElemsGroups[g]...)
		}
		spec.Elems[name] = e
	}
}
func put(n *html.Node, k, v string) {
	for i, a := range n.Attr {
		if a.Key == k {
			n.Attr[i].Val = v
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: k, Val: v})
}
func del(n *html.Node, keys ...string) {
	n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return slices.Contains(keys, a.Key) })
}
func inherited(n *html.Node, key string) string {
	for ; n != nil && n.Type == html.ElementNode; n = n.Parent {
		if v := styleValue(n, key); v != "" {
			return v
		}
		if !slices.Contains(spec.InheritableAttrs, key) {
			break
		}
	}
	return ""
}

var numericUnit = regexp.MustCompile(`^([-+]?\d*\.?\d+(?:[Ee][-+]?\d+)?)(px|pt|pc|mm|cm|m|in|ft|em|ex|%)?$`)
var svgSeparator = regexp.MustCompile(`(?:[` + jswhite.Class + `],?|,)[` + jswhite.Class + `]*`)
var units = map[string]float64{"cm": 96 / 2.54, "mm": 96 / 25.4, "in": 96, "pt": 4.0 / 3, "pc": 16, "px": 1}

func roundSVG(v float64) float64 {
	v = math.Round(v*1000) / 1000
	if v == 0 {
		return 0
	}
	return v
}
func svgFloat(v float64) string {
	s := strconv.FormatFloat(roundSVG(v), 'f', -1, 64)
	if strings.HasPrefix(s, "0.") {
		return s[1:]
	}
	if strings.HasPrefix(s, "-0.") {
		return "-" + s[2:]
	}
	return s
}
func numeric(k, v string) string {
	if k == "viewBox" {
		list := svgSeparator.Split(v, -1)
		for i, x := range list {
			if num, err := strconv.ParseFloat(x, 64); err == nil {
				list[i] = strconv.FormatFloat(roundSVG(num), 'f', -1, 64)
			}
		}
		return strings.Join(list, " ")
	}
	if k == "version" {
		return v
	}
	m := numericUnit.FindStringSubmatch(v)
	if m == nil {
		return v
	}
	x, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return v
	}
	u := m[2]
	if scale, ok := units[u]; ok && len(strconv.FormatFloat(roundSVG(x*scale), 'f', -1, 64)) < len(v) {
		x *= scale
		u = "px"
	}
	x, _ = strconv.ParseFloat(strconv.FormatFloat(x, 'f', 3, 64), 64)
	return svgFloat(x) + strings.TrimSuffix(u, "px")
}
func allowed(n *html.Node, k, v string) bool {
	e, known := spec.Elems[n.Data]
	if !known || k == "xmlns" || strings.HasPrefix(k, "aria-") || strings.HasPrefix(k, "data-") {
		return true
	}
	if ns, _, ok := strings.Cut(k, ":"); ok && ns != "xml" && ns != "xlink" {
		return true
	}
	if !slices.Contains(e.Attrs, k) || slices.Contains(e.Deprecated.Safe, k) || k == "xml:lang" && has(n, "lang") {
		return false
	}
	if has(n, "id") {
		return true
	}
	parent := ""
	if slices.Contains(spec.AttrsGroups["presentation"], k) {
		parent = inherited(n.Parent, k)
	}
	if parent == "" {
		def, ok := e.Defaults[k]
		return !ok || def != v
	}
	return slices.Contains(spec.PresentationNonInheritableGroupAttrs, k) || parent != v
}
func paint(n *html.Node) {
	if !slices.Contains(spec.ElemsGroups["shape"], n.Data) {
		return
	}
	for a := n; a != nil; a = a.Parent {
		if has(a, "id") {
			return
		}
	}
	s := inherited(n, "stroke")
	z := inherited(n, "stroke-width") == "0"
	if (s == "" || s == "none" || z || inherited(n, "stroke-opacity") == "0") && (z || inherited(n, "marker-end") == "") {
		n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return strings.HasPrefix(a.Key, "stroke") })
		if p := inherited(n.Parent, "stroke"); p != "" && p != "none" {
			put(n, "stroke", "none")
		}
	}
	if inherited(n, "fill") == "none" || inherited(n, "fill-opacity") == "0" {
		n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return strings.HasPrefix(a.Key, "fill-") })
		if inherited(n, "fill") != "none" {
			put(n, "fill", "none")
		}
	}
}

func styleValue(n *html.Node, k string) string {
	for _, part := range strings.Split(attr(n, "style"), ";") {
		if name, v, _ := strings.Cut(part, ":"); name == k {
			return strings.TrimSuffix(v, "!important")
		}
	}
	return attr(n, k)
}
func inGroup(n *html.Node, key string) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if slices.Contains(spec.ElemsGroups[key], p.Data) {
			return true
		}
	}
	return false
}
