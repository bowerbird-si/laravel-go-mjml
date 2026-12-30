// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"errors"
	"maps"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// Result contains rendered HTML, diagnostics and the original parsed tree.
type Result struct {
	HTML   string
	Issues []Diagnostic
	Root   *Node
}

// Context supplies a custom component with resolved attributes and rendered children.
type Context struct {
	Node            *Node
	Attributes      Attributes
	Width, Children string
}

type renderer struct {
	work      int
	inHead    bool
	selectors []rule
	Options
	title, preview, bp, lang, dir, before string
	desktop                               bool
	defaults, classes                     map[string]Attributes
	inherited                             map[string]map[string]Attributes
	media, fonts, styles                  ordered
	raw, css, inline, individual          []string
	err                                   error
}

type ordered struct {
	keys   []string
	values Attributes
}

func (o *ordered) set(k, v string) {
	if o.values == nil {
		o.values = Attributes{}
	}
	if _, ok := o.values[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.values[k] = v
}
func (o ordered) list() []string {
	var result []string
	for _, k := range o.keys {
		result = append(result, o.values[k])
	}
	return result
}

type element struct {
	family          string
	accordionFamily string
	specified       Attributes
	*renderer
	*Node
	a                                                 Attributes
	width, gutter, gap, direction, classesForChildren string
	index, total, count                               int
	group, hasGap                                     bool
}

var shortColor = regexp.MustCompile(`^#\w{3}$`)

func (r *renderer) element(n *Node, parent string) *element {
	if r.inHead {
		switch n.Tag {
		case "mj-column", "mj-group":
			r.err = errors.New("addMediaQuery is not a function")
			return nil
		case "mj-image", "mj-navbar", "mj-accordion":
			r.err = errors.New("component.context.addHeadStyle is not a function")
			return nil
		case "mj-carousel":
			r.err = errors.New("component.context.addComponentHeadSyle is not a function")
			return nil
		}
	}
	d, ok := r.definition(n.Tag)
	if !ok {
		return nil
	}
	a := Attributes{}
	if !r.inHead && (!r.overlay(a, r.defaults[n.Tag]) || !r.classValues(a, n, parent)) {
		return nil
	}
	// Attribute types are looked up on a JavaScript object upstream.
	for key := range n.Attributes {
		switch key {
		case "constructor", "toString", "toLocaleString", "valueOf", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable", "__defineGetter__", "__defineSetter__", "__lookupGetter__", "__lookupSetter__":
			r.err = errors.New("typeConfig.match is not a function")
			return nil
		}
	}
	maps.Copy(a, n.Attributes)
	if v, ok := a["mj-class"]; ok {
		parent = v
		delete(a, "mj-class")
	}
	specified := a
	a = maps.Clone(d.Defaults)
	if a == nil {
		a = Attributes{}
	}
	if !r.inHead && !r.overlay(a, r.defaults["mj-all"]) {
		return nil
	}
	maps.Copy(a, specified)
	for k, v := range a {
		if d.Allowed[k] == "color" && shortColor.MatchString(v) {
			a[k] = "#" + strings.Repeat(v[1:2], 2) + strings.Repeat(v[2:3], 2) + strings.Repeat(v[3:], 2)
		}
	}
	return &element{renderer: r, Node: n, a: a, specified: specified, classesForChildren: parent, count: 1, total: 1}
}

func (e *element) children(width string, wrap func(*element) string) string {
	var children []string
	size, count := 0, 0
	for _, n := range e.Children {
		if n.Tag != "mj-raw" {
			count++
		}
	}
	for i, n := range e.Children {
		if e.err != nil {
			break
		}
		c := e.element(n, e.classesForChildren)
		if c == nil {
			continue
		}
		if isHeadComponent(n.Tag) {
			msg := "component.render is not a function"
			switch e.Tag {
			case "mj-column", "mj-section", "mj-wrapper", "mj-group", "mj-hero", "mj-social":
				msg = "component.htmlAttributes is not a function"
			}
			e.err = errors.New(msg)
			return ""
		}
		e.passAttributes(c)
		c.index, c.total, c.count, c.width = i, len(e.Children), count, width
		c.gutter, c.gap, c.direction, c.group = e.gutter, e.gap, e.direction, e.group
		switch e.Tag {
		case "mj-section", "mj-wrapper":
			c.gutter = e.a["gutter"]
			c.gap, c.hasGap = e.a["gap"]
			c.direction = e.a["direction"]
		case "mj-group":
			c.group = true
			c.direction = e.a["direction"]
			c.a["mobileWidth"] = "mobileWidth"
		}
		var s string
		if wrap != nil && n.Tag != "mj-raw" {
			s = wrap(c)
		} else {
			s = c.render()
		}
		if len(s) > e.Limits.MaxOutput-size || !e.charge(len(s)/16) {
			e.err = ErrLimit
			return ""
		}
		if len(e.Children) == 1 {
			return s
		}
		size += len(s)
		children = append(children, s)
	}
	return strings.Join(children, "")
}

func (e *element) render() string {
	if c, _ := e.definition(e.Tag); c.Render != nil {
		out, err := c.Render(Context{e.Node, e.a, e.width, e.children(e.width, nil)})
		if err != nil {
			e.err = err
		}
		return out
	}
	switch e.Tag {
	case "mj-body":
		return e.body()
	case "mj-section", "mj-wrapper":
		return e.section()
	case "mj-hero":
		return e.hero()
	case "mj-group", "mj-column":
		return e.column()
	case "mj-text":
		return e.text()
	case "mj-image":
		return e.image()
	case "mj-divider":
		return e.divider()
	case "mj-button":
		return e.button()
	case "mj-table":
		return e.tableContent()
	case "mj-spacer":
		return "\n      <div\n        " + attr("style", e.a.style("height")+prop("line-height", e.a["height"])) + "\n      >&#8202;</div>\n    "
	case "mj-accordion", "mj-accordion-title", "mj-accordion-text", "mj-accordion-element":
		return e.accordion()
	case "mj-navbar", "mj-navbar-link":
		return e.navbar()
	case "mj-social", "mj-social-element":
		return e.social()
	case "mj-carousel-image":
		return e.carouselImage()
	case "mj-carousel":
		return e.carousel()
	case "mj-raw":
		return jswhite.Trim(e.Content)
	}
	return ""
}

// Compile parses and renders source. Check Issues even when err is nil in soft mode.
func Compile(source string, o Options) (Result, error) {
	root, issues, err := Parse(source, o)
	res := Result{Root: root, Issues: issues}
	if err != nil {
		return res, err
	}
	return renderDocument(root, res, o)
}

func renderDocument(root *Node, res Result, o Options) (Result, error) {
	var err error
	o.Limits = o.Limits.defaults()
	r := &renderer{Options: o, bp: "480px", lang: cmp.Or(root.Attributes["lang"], "und"), dir: cmp.Or(root.Attributes["dir"], "auto"), desktop: root.Attributes["owa"] == "desktop", defaults: map[string]Attributes{}, classes: map[string]Attributes{}, inherited: map[string]map[string]Attributes{}}
	r.work = max(1<<20, min(o.Limits.MaxOutput, 1<<29)*3)
	r.header(root)
	if r.err != nil {
		return res, r.err
	}
	body := root.child("mj-body")
	if body == nil {
		//lint:ignore ST1005 Keep the exact upstream diagnostic.
		return res, errors.New("Malformed MJML. Check that your structure is correct and enclosed in <mjml> tags.")
	}
	entry := r.element(body, "")
	if entry == nil {
		return res, r.err
	}
	s := entry.render()
	if r.err != nil {
		return res, r.err
	}
	if len(s) > o.Limits.MaxOutput {
		return res, ErrLimit
	}
	s = outlook(s)
	if len(r.selectors) > 0 {
		s, err = r.rewrite(s, true)
		if err != nil {
			return res, err
		}
	}
	if o.Skeleton != nil {
		s = o.Skeleton(s)
	} else {
		s = r.skeleton(s)
	}
	if r.err != nil {
		return res, r.err
	}
	if len(r.inline) > 0 || o.JuiceOptions.ExtraCSS != "" {
		s, err = r.rewrite(s, false)
		if err != nil {
			return res, err
		}
	}
	s = mergeOutlook(s)
	if len(s) > o.Limits.MaxOutput {
		return res, ErrLimit
	}
	if o.Minify || o.Beautify {
		s, err = o.format(s)
		if err != nil {
			return res, err
		}
		if len(s) > o.Limits.MaxOutput {
			return res, ErrLimit
		}
	}
	res.HTML = s
	return res, nil
}

func attr(k, v string) string { return " " + k + `="` + v + `"` }
func prop(k, v string) string { return k + ":" + v + ";" }
func (a Attributes) as(key, name string) string {
	if v, ok := a[key]; ok {
		return attr(name, v)
	}
	return ""
}
func optional(k, v string) string {
	if v == "" {
		return ""
	}
	return attr(k, v)
}
func (a Attributes) attrs(keys string) string {
	var b strings.Builder
	for k := range strings.FieldsSeq(keys) {
		if v, ok := a[k]; ok {
			if k == "css-class" {
				k = "class"
			}
			b.WriteString(attr(k, v))
		}
	}
	return b.String()
}
func (a Attributes) style(keys string) string {
	var b strings.Builder
	for k := range strings.FieldsSeq(keys) {
		if v, ok := a[k]; ok {
			b.WriteString(prop(strings.TrimPrefix(k, "inner-"), v))
		}
	}
	return b.String()
}
func suffix(s string) string {
	if s == "" {
		return ""
	}
	return strings.ReplaceAll(s, " ", "-outlook ") + "-outlook"
}
func num(v float64) string {
	if math.IsInf(v, -1) {
		return "-Infinity"
	}
	if math.IsInf(v, 1) {
		return "Infinity"
	}
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
func px(v float64) string { return num(v) + "px" }

var decimal = regexp.MustCompile(`^[+-]?(?:(?:\d+\.?\d*|\.\d+)(?:[Ee][+-]?\d+)?|Infinity)`)
var integer = regexp.MustCompile(`^[+-]?\d+`)
var border = regexp.MustCompile(`(?:^| )(\d+)`)

func parse(v string) float64 {
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return math.NaN()
	}
	return n
}
func intVal(v string) float64   { return parse(integer.FindString(jswhite.Trim(v))) }
func floatVal(v string) float64 { return parse(decimal.FindString(jswhite.Trim(v))) }
func widthUnit(v string) string {
	i := strings.LastIndexAny(v, "0123456789")
	return cmp.Or(strings.TrimLeft(v[i+1:], ".,"), "px")
}
func widthOf(v string) (float64, string) {
	if widthUnit(v) == "%" {
		return floatVal(v), "%"
	}
	return intVal(v), widthUnit(v)
}
func (a Attributes) side(key, side string) float64 {
	v := a[key+"-"+side]
	if v != "" {
		return intVal(v)
	}
	if a[key] == "" {
		return 0
	}
	parts := jswhite.Fields(a[key])
	if len(parts) == 0 {
		return math.NaN()
	}
	i := 0
	switch side {
	case "left":
		if len(parts) >= 4 {
			i = 3
		} else if len(parts) > 1 {
			i = 1
		}
	case "right":
		if len(parts) > 1 {
			i = 1
		}
	case "bottom":
		if len(parts) > 2 {
			i = 2
		}
	}
	return intVal(parts[i])
}
func (a Attributes) borderWidth(key, side string) float64 {
	if m := border.FindStringSubmatch(cmp.Or(a[key+"-"+side], a[key])); m != nil {
		return parse(m[1])
	}
	return 0
}
func (a Attributes) horizontal() float64 {
	return a.side("padding", "left") + a.side("padding", "right") + a.borderWidth("border", "left") + a.borderWidth("border", "right")
}
func (e *element) box() float64 { return intVal(e.width) - e.a.horizontal() }

const padding = "padding padding-top padding-right padding-bottom padding-left"
const table = ` border="0" cellpadding="0" cellspacing="0" role="presentation"`

var gapSpace = regexp.MustCompile(`(?m)(^|>)[` + jswhite.Class + `]+(<|$)`)
var spaces = regexp.MustCompile(`[` + jswhite.Class + `]{2,}`)

const endCondition = "<![endif]-->"

func htmlSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// Merge adjacent conditional tables without copying a document that has none.
func mergeOutlook(s string) string {
	const start = "<!--[if mso | IE]>"
	var out strings.Builder
	last := 0
	for pos := 0; pos < len(s); {
		k := strings.Index(s[pos:], endCondition)
		if k < 0 {
			break
		}
		k += pos
		pos = k + len(endCondition)
		pos = len(s) - len(strings.TrimLeftFunc(s[pos:], jswhite.Is))
		if strings.HasPrefix(s[pos:], start) {
			if out.Len() == 0 {
				out.Grow(len(s))
			}
			out.WriteString(s[last:k])
			pos += len(start)
			last = pos
		}
	}
	if last == 0 {
		return s
	}
	out.WriteString(s[last:])
	return out.String()
}

// The reference removes whitespace bounded by tag or line edges, then
// collapses runs of two or more characters. ECMAScript multiline anchors
// can match between the CR and LF of a single line ending.
func conditionalContent(b *strings.Builder, s string) {
	for len(s) > 0 {
		i := strings.IndexFunc(s, jswhite.Is)
		if i < 0 {
			b.WriteString(s)
			return
		}
		b.WriteString(s[:i])
		rest := strings.TrimLeftFunc(s[i:], jswhite.Is)
		gap := s[i : len(s)-len(rest)]
		left, right := i == 0 || s[i-1] == '>', len(rest) == 0 || rest[0] == '<'
		const breaks = "\r\n\u2028\u2029"
		lo, hi := 0, len(gap)
		if !left {
			if j := strings.IndexAny(gap, breaks); j >= 0 {
				_, width := utf8.DecodeRuneInString(gap[j:])
				lo = j + width
			} else {
				lo = len(gap)
			}
		}
		if !right {
			hi = strings.LastIndexAny(gap, breaks)
		}
		if hi > lo {
			gap = gap[:lo] + gap[hi:]
		}
		if len(gap) > 0 {
			if _, n := utf8.DecodeRuneInString(gap); n < len(gap) {
				b.WriteByte(' ')
			} else {
				b.WriteString(gap)
			}
		}
		s = rest
	}
}

func outlook(s string) string {
	const marker = "<!--[if"
	var b strings.Builder
	last := 0
	for pos := 0; pos < len(s); {
		k := strings.Index(s[pos:], marker)
		if k < 0 {
			break
		}
		pos += k + len(marker)
		if pos >= len(s) || !htmlSpace(s[pos]) {
			continue
		}
		end := strings.IndexByte(s[pos:], ']')
		if end < 0 {
			break
		}
		pos += end + 1
		if end < 2 || pos == len(s) || s[pos] != '>' {
			continue
		}
		pos++
		closeAt := strings.Index(s[pos:], endCondition)
		if closeAt < 0 {
			break
		}
		closeAt += pos
		if b.Len() == 0 {
			b.Grow(len(s))
		}
		b.WriteString(s[last:pos])
		conditionalContent(&b, s[pos:closeAt])
		last = closeAt
		pos = closeAt + len(endCondition)
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}
func (a Attributes) asStyle(key, name string) string {
	if v, ok := a[key]; ok {
		return prop(name, v)
	}
	return ""
}
func optionalStyle(key, v string) string {
	if v == "" {
		return ""
	}
	return prop(key, v)
}
