// Adapted from mjml-parser-xml 5.4.1 (MIT).

package mjml

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

// Attributes maps case-sensitive attribute names to literal values.
type Attributes map[string]string

// Component describes a tag. Ending tags retain their inner markup verbatim.
type Component struct {
	HeadStyle         func(breakpoint string) string
	Render            func(Context) (string, error)
	Ending            bool
	Allowed, Defaults Attributes
	Parents           []string
}

// Node records one parsed element. Order preserves source attribute order.
type Node struct {
	includeIssue string
	comment      bool
	Tag          string     `json:"tagName"`
	Content      string     `json:"content,omitempty"`
	File         string     `json:"file,omitempty"`
	Line         int        `json:"line,omitempty"`
	Attributes   Attributes `json:"attributes"`
	Order        []string   `json:"order,omitempty"`
	Children     []*Node    `json:"children,omitempty"`
}

func (n *Node) child(tag string) *Node {
	for _, c := range n.Children {
		if c.Tag == tag {
			return c
		}
	}
	return nil
}

// Limits applies across the document and its includes. Nonpositive values select defaults.
type Limits struct{ MaxInput, MaxOutput, MaxDepth, MaxElements, MaxIncludes, MaxIncludeDepth int }

func (l Limits) defaults() Limits {
	set := func(p *int, v int) {
		if *p <= 0 {
			*p = v
		}
	}
	set(&l.MaxInput, 4<<20)
	set(&l.MaxOutput, 32<<20)
	set(&l.MaxDepth, 128)
	set(&l.MaxElements, 50000)
	set(&l.MaxIncludes, 256)
	set(&l.MaxIncludeDepth, 16)
	return l
}

// Options configures one call. By default Parse validates softly and ignores includes.
// Loader receives canonical, slash-separated names relative to the virtual root.
type Options struct {
	OnDeniedInclude func()
	// FilePath names a directory in the loader namespace. IncludePath lists additional allowed directories.
	FilePath                                           string
	IncludePath                                        []string
	IgnoreIncludes, FailOnDeniedInclude                bool
	Presets                                            []map[string]Component
	JuicePreserveTags                                  []Delimiters
	SocialIconOrigin                                   string
	InlineStyles                                       bool
	Minify, Beautify, SanitizeStyles, AllowMixedSyntax bool
	TemplateSyntax                                     []Delimiters
	MinifyOptions                                      MinifyOptions
	JuiceOptions                                       JuiceOptions
	ActualPath                                         string
	Skeleton                                           func(content string) string
	NewID                                              func() string
	PrinterSupport                                     bool
	Fonts                                              []Font
	ValidationLevel                                    string
	DropComments                                       bool
	Partials                                           map[string]string
	Loader                                             func(string) (string, error)
	Preprocessors                                      []func(string) string
	Components                                         map[string]Component
	Limits                                             Limits
}

func (o Options) definition(tag string) (Component, bool) {
	if c, ok := o.Components[tag]; ok {
		return c, true
	}
	for i := len(o.Presets) - 1; i >= 0; i-- {
		if c, ok := o.Presets[i][tag]; ok {
			return c, true
		}
	}
	c, ok := preset[tag]
	return c, ok
}

// ErrLimit identifies exhausted compilation budgets.
var ErrLimit = errors.New("MJML limit exceeded")

type parser struct {
	Options
	active map[string]bool
}

func (p *parser) charge(n int) error {
	if n > p.Limits.MaxInput {
		return fmt.Errorf("%w: input", ErrLimit)
	}
	p.Limits.MaxInput -= n
	return nil
}

// Parse builds a fresh tree and returns diagnostics in reference order.
func Parse(source string, o Options) (*Node, []Diagnostic, error) {
	o.Limits = o.Limits.defaults()
	p := parser{o, make(map[string]bool)}
	root, err := p.document(source, ".", 0)
	if err != nil {
		return nil, nil, err
	}
	var issues []Diagnostic
	validation := &ValidationError{Path: o.ActualPath}
	if o.ValidationLevel != "skip" {
		issues = o.validate(root, issues, validation)
	}
	if o.ValidationLevel == "strict" && len(issues) > 0 {
		validation.Issues = issues
		return nil, issues, validation
	}
	return root, issues, nil
}

// The parser may close an ending component implicitly when an unfinished
// inner tag consumed its closing token. MJML slices the original source at
// the last matching marker within the closing event, including at EOF.
func (f *frame) finishLiteral(src string) {
	content := src[f.start:]
	if end := strings.LastIndex(content, "</"+f.tag); end >= 0 {
		f.node.Content = jswhite.Trim(content[:end])
	}
}

type frame struct {
	tag   string
	node  *Node
	start int
	text  strings.Builder
}

func (p *parser) document(src, file string, depth int) (*Node, error) {
	if err := p.charge(len(src)); err != nil {
		return nil, err
	}
	for _, f := range p.Preprocessors {
		before := len(src)
		src = f(src)
		if err := p.charge(max(0, len(src)-before)); err != nil {
			return nil, err
		}
	}
	if file != "." && !strings.Contains(src, "<mjml>") {
		src = "<mjml><mj-body>" + src + "</mj-body></mjml>"
	}
	var stack []*frame
	var root *Node
	var css []*Node
	var literal *frame
	line, offset := 1, 0
	var trailingLines int
	for event := range dom.ScanMJML(src) {
		kind, raw := event.Kind, event.Raw
		ln := line - trailingLines
		trailingLines = 0
		offset += len(raw)
		line += strings.Count(raw, "\n")
		var parent *frame
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		switch kind {
		case html.TextToken:
			if parent != nil && literal == nil {
				parent.text.WriteString(jswhite.Trim(event.Data))
			}
		case html.CommentToken:
			if literal == nil && parent != nil && !p.DropComments {
				if p.Limits.MaxElements <= 0 {
					return nil, fmt.Errorf("%w: elements", ErrLimit)
				}
				p.Limits.MaxElements--
				raw = "<!--" + event.Data + "-->"
				parent.node.Children = append(parent.node.Children, &Node{Tag: "mj-raw", comment: true, Content: raw, Attributes: Attributes{}, Line: ln, File: file})
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			if p.Limits.MaxElements <= 0 {
				return nil, fmt.Errorf("%w: elements", ErrLimit)
			}
			p.Limits.MaxElements--
			if depth+len(stack) >= p.Limits.MaxDepth {
				return nil, fmt.Errorf("%w: nesting", ErrLimit)
			}
			tag := event.Data
			single := kind == html.SelfClosingTagToken
			if literal != nil {
				// Implied closes also change which paragraph a later
				// explicit closing tag matches inside literal markup.
				for len(stack) > 0 && stack[len(stack)-1] != literal && dom.ImpliedClose(stack[len(stack)-1].tag, tag) {
					stack = stack[:len(stack)-1]
				}
				if !single {
					stack = append(stack, &frame{tag: tag})
				}
				continue
			}
			for parent != nil && dom.ImpliedClose(parent.tag, tag) {
				parent.node.Content = parent.text.String()
				stack = stack[:len(stack)-1]
				parent = nil
				if len(stack) > 0 {
					parent = stack[len(stack)-1]
				}
			}
			a := Attributes{}
			var order []string
			for _, attr := range event.Attrs {
				a[attr.Key] = attr.Val
				order = append(order, attr.Key)
			}
			if tag == "mj-include" {
				if parent != nil && !p.IgnoreIncludes && (p.Loader != nil || p.Partials != nil) {
					if err := p.include(a, file, ln, depth+len(stack), root, parent.node, &css); err != nil {
						if err == errDenied && !p.FailOnDeniedInclude {
							if p.OnDeniedInclude != nil {
								p.OnDeniedInclude()
							}
							parent.node.Children = append(parent.node.Children, &Node{Tag: "mj-raw", File: file, Line: ln, Content: "<!-- mj-include denied -->", Attributes: Attributes{}})
							continue
						}
						return nil, err
					}
				}
				continue
			}
			n := &Node{Tag: tag, Line: ln, Attributes: a, Order: order, File: file}
			if parent == nil {
				root = n
			} else {
				parent.node.Children = append(parent.node.Children, n)
			}
			if !single {
				f := &frame{tag: tag, node: n, start: offset}
				stack = append(stack, f)
				if c, _ := p.definition(tag); c.Ending {
					literal = f
				}
			}
		case html.EndTagToken:
			// htmlparser2 emits the close event at the first delimiter
			// after the name. The next event begins just past it.
			end := offset
			const delimiters = " \t\n\r\f"
			name := strings.TrimLeft(raw[2:], delimiters)
			if pos := strings.IndexAny(name, delimiters); pos >= 0 {
				i := len(raw) - len(name) + pos
				end -= len(raw) - i
				trailingLines = strings.Count(raw[i+1:], "\n")
			}
			tag := event.Data
			i := len(stack) - 1
			for i >= 0 && stack[i].tag != tag {
				i--
			}
			if i < 0 {
				// In HTML mode htmlparser2 synthesizes an opening p or br
				// for a closing tag without a matching start.
				if literal == nil && (tag == "p" || tag == "br") {
					if p.Limits.MaxElements <= 0 {
						return nil, fmt.Errorf("%w: elements", ErrLimit)
					}
					p.Limits.MaxElements--
					implied := &Node{Tag: tag, Line: ln, Attributes: Attributes{}, File: file}
					if parent == nil {
						root = implied
					} else {
						parent.node.Children = append(parent.node.Children, implied)
					}
				}
				continue
			}
			for _, f := range stack[i:] {
				if f == literal {
					f.finishLiteral(src[:end])
					literal = nil
				} else if f.node != nil {
					f.node.Content = f.text.String()
				}
			}
			stack = stack[:i]
		}
	}
	// An unfinished start tag can push a name on htmlparser2's stack
	// before its attributes complete. Its close event still runs at EOF.
	if literal != nil && strings.HasPrefix(src[offset:], "<") {
		rest := src[offset+1:]
		if i := strings.IndexAny(rest, " /\t\n\r\f"); i > 0 {
			if name := strings.ToLower(rest[:i]); name != literal.tag {
				if c, _ := p.definition(name); c.Ending {
					// MJML slices to the closing marker of the tag that
					// takes the ending-tag counter back to zero.
					literal.tag = name
				}
			}
		}
	}
	for _, f := range stack {
		if f == literal {
			f.finishLiteral(src[:offset])
		} else if f.node != nil {
			f.node.Content = f.text.String()
		}
	}
	if root == nil {
		//lint:ignore ST1005 Keep the exact upstream diagnostic.
		return nil, errors.New("Parsing failed. Check your mjml.")
	}
	if len(css) > 0 {
		h := head(root)
		h.Children = append(h.Children, css...)
	}
	return root, nil
}

func head(root *Node) *Node {
	if h := root.child("mj-head"); h != nil {
		return h
	}
	h := &Node{Tag: "mj-head", Attributes: Attributes{}}
	root.Children = append(root.Children, h)
	return h
}

var errDenied = fmt.Errorf("include denied: %w", fs.ErrInvalid)

func (p *parser) include(a Attributes, file string, line, depth int, root, parent *Node, css *[]*Node) error {
	if p.Limits.MaxIncludes <= 0 || len(p.active) >= p.Limits.MaxIncludeDepth {
		return fmt.Errorf("%w: includes", ErrLimit)
	}
	p.Limits.MaxIncludes--
	name := a["path"]
	for range 10 {
		v, err := url.PathUnescape(name)
		if err != nil || v == name {
			break
		}
		name = v
	}
	if name == "" || path.IsAbs(name) || strings.ContainsAny(name, "\\:\x00%") {
		return errDenied
	}
	base := path.Dir(file)
	if file == "." && p.FilePath != "" {
		base = p.FilePath
	}
	name = path.Join(base, name)
	if p.FilePath != "" && p.FilePath != "." {
		allowed := func(dir string) bool { return fs.ValidPath(dir) && (dir == "." || strings.HasPrefix(name, dir+"/")) }
		ok := allowed(p.FilePath)
		for _, dir := range p.IncludePath {
			ok = ok || allowed(dir)
		}
		if !ok {
			return errDenied
		}
	}
	if name == "." || !fs.ValidPath(name) {
		return errDenied
	}
	if p.active[name] {
		//lint:ignore ST1005 Keep the exact upstream diagnostic.
		return fmt.Errorf("Circular inclusion detected on file : %s", name)
	}
	content, ok := p.Partials[name]
	if !ok && p.Loader != nil {
		var err error
		content, err = p.Loader(name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: %w", name, err)
		}
		ok = err == nil
	}
	if !ok {
		message := "mj-include fails to read file : " + a["path"] + " at /" + name
		if err := p.charge(len(message)); err != nil {
			return err
		}
		parent.Children = append(parent.Children, &Node{Tag: "mj-raw", Line: line, File: file, Attributes: Attributes{}, Content: "<!-- " + message + " -->", includeIssue: message})
		return nil
	}
	if a["type"] == "css" || a["type"] == "html" {
		if err := p.charge(len(content)); err != nil {
			return err
		}
		n := &Node{File: name, Tag: "mj-raw", Content: content, Attributes: Attributes{}}
		if a["type"] == "css" {
			n.Tag = "mj-style"
			if a["css-inline"] == "inline" {
				n.Attributes["inline"] = "inline"
			}
			*css = append(*css, n)
		} else {
			parent.Children = append(parent.Children, n)
		}
		return nil
	}
	p.active[name] = true
	doc, err := p.document(content, name, depth)
	delete(p.active, name)
	if err != nil {
		return err
	}
	if b := doc.child("mj-body"); b != nil {
		parent.Children = append(parent.Children, b.Children...)
	}
	if h := doc.child("mj-head"); h != nil {
		dest := head(root)
		dest.Children = append(dest.Children, h.Children...)
	}
	return nil
}
