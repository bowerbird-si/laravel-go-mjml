// Adapted from css-select 5.2.2 and cheerio-select 2.1.0. See NOTICE.

package selector

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

type node = html.Node
type set map[*node]bool
type document struct {
	invalid bool
	unknown string
	nodes   []*node
	index   map[*node]ordinal
}
type ordinal struct {
	pos, total, typed, types int
	prev, next               *node
}

// Index records document order and sibling indices once for a batch of rules.
func Index(root *node) *document {
	d := &document{index: map[*node]ordinal{}}
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		d.nodes = append(d.nodes, n)
		if _, ok := d.index[n]; ok {
			continue
		}
		counts := map[string]int{}
		total := 0
		var prev *node
		for x := n; x != nil; x = x.NextSibling {
			if x.Type != html.ElementNode {
				continue
			}
			total++
			counts[x.Data]++
			d.index[x] = ordinal{pos: total, typed: counts[x.Data], prev: prev}
			if prev != nil {
				a := d.index[prev]
				a.next = x
				d.index[prev] = a
			}
			prev = x
		}
		for x := n; x != nil; x = x.NextSibling {
			if x.Type != html.ElementNode {
				continue
			}
			a := d.index[x]
			a.total = total
			a.types = counts[x.Data]
			d.index[x] = a
		}
	}
	return d
}

func members(nodes []*node) set {
	out := make(set, len(nodes))
	for _, n := range nodes {
		out[n] = true
	}
	return out
}

// Select returns matches in document order, once per element.
func (d *document) Select(g Group) ([]*node, error) {
	d.invalid = false
	d.unknown = ""
	result := d.selectGroup(g, d.nodes)
	if d.unknown != "" {
		return nil, errors.New("Unknown pseudo-class :" + d.unknown)
	}
	if d.invalid {
		return nil, errInvalid
	}
	return result, nil
}

func (d *document) selectGroup(g Group, scope []*node) []*node {
	union := set{}
	for _, steps := range g {
		current := scope
		var positional, impossible bool
		var context []*node
		for i, s := range steps {
			if i == 0 && s.relation != 0 {
				current = nil
			} else if i == 0 && len(s.filters) > 0 && s.filters[0].kind == '@' {
				current = subset(scope, func(n *node) bool { return n.Parent.Type == html.DocumentNode })
			} else if i != 0 {
				if positional {
					context = d.context(current, s.relation == '+' || s.relation == '~')
					current = context
				}
				current = d.traverse(current, s.relation, false)
				positional = false
			}
			// css-select compiles each compound in ascending procedure
			// order. Once a constant false predicate is compiled, later
			// predicates cannot trigger a compilation error.
			stop := 51
			for j, f := range s.filters {
				if f.kind == '@' {
					if context != nil {
						current = d.restrict(context, current)
						context = nil
					}
					positional = true
					if len(current) == 0 {
						break
					}
					impossible = false
					stop = 51
				} else if !impossible {
					if f.kind == 'E' && stop == 51 || f.kind == '!' && f.procedure() < stop {
						d.invalid = true
						if f.kind == '!' {
							d.unknown = f.name
						}
					}
					if f.never() {
						stop = min(stop, f.procedure())
					}
				}
				current = d.filter(current, s.filters[j:j+1])
				if f.kind == '@' && len(current) == 0 {
					break
				}
			}
			impossible = impossible || stop < 51
			if positional && len(current) == 0 {
				break
			}
		}
		if context != nil {
			current = d.restrict(context, current)
		}
		if len(g) == 1 {
			return current
		}
		for _, n := range current {
			union[n] = true
		}
	}
	return subset(scope, func(n *node) bool { return union[n] })
}
func subset(nodes []*node, ok func(*node) bool) []*node {
	var result []*node
	for _, n := range nodes {
		if ok(n) {
			result = append(result, n)
		}
	}
	return result
}

// Reverse traversal implements relative :has() queries without searching
// the same subtrees separately for every potential parent.
func (d *document) traverse(nodes []*node, relation byte, reverse bool) []*node {
	if len(nodes) == 0 {
		return nil
	}
	selected := members(nodes)
	ok := set{}
	if reverse {
		switch relation {
		case '>':
			relation = '<'
		case '<':
			relation = '>'
		case '+':
			relation = '-'
		case '~':
			relation = '^'
		case ' ', 0:
			relation = '!'
		}
	}
	switch relation {
	case '<':
		for _, n := range nodes {
			ok[n.Parent] = true
		}
	case '+':
		for _, n := range nodes {
			ok[d.index[n].next] = true
		}
	case '-':
		for _, n := range nodes {
			ok[d.index[n].prev] = true
		}
	case '!', '^':
		for i := len(d.nodes) - 1; i >= 0; i-- {
			n := d.nodes[i]
			if !selected[n] && !ok[n] {
				continue
			}
			if relation == '!' {
				ok[n.Parent] = true
			} else {
				ok[d.index[n].prev] = true
			}
		}
	default:
		for _, n := range d.nodes {
			switch relation {
			case '>':
				if selected[n.Parent] {
					ok[n] = true
				}
			case '~':
				prev := d.index[n].prev
				if selected[prev] || ok[prev] {
					ok[n] = true
				}
			default:
				if selected[n.Parent] || ok[n.Parent] {
					ok[n] = true
				}
			}
		}
	}
	return subset(d.nodes, func(n *node) bool { return ok[n] })
}
func (d *document) has(g Group) set {
	result := set{}
	for _, steps := range g {
		current := d.nodes
		for i := len(steps) - 1; i >= 0; i-- {
			s := steps[i]
			current = d.filter(current, s.filters)
			current = d.traverse(current, s.relation, true)
		}
		for _, n := range current {
			result[n] = true
		}
	}
	return result
}
func (d *document) filter(nodes []*node, filters []filter) []*node {
	for _, f := range filters {
		if len(nodes) == 0 {
			break
		}
		switch {
		case f.kind == '*':
			continue
		case f.kind == '@':
			nodes = position(nodes, f)
		case f.sub != nil:
			var hits set
			if f.name == "has" {
				hits = d.has(f.sub)
			} else {
				scope := d.nodes
				if f.name == "not" && f.sub.positional() {
					scope = nodes
				}
				hits = members(d.selectGroup(f.sub, scope))
			}
			nodes = subset(nodes, func(n *node) bool { return hits[n] != (f.name == "not") })
		default:
			nodes = subset(nodes, func(n *node) bool { return d.matches(n, f) })
		}
	}
	return nodes
}

func (g Group) positional() bool {
	for _, path := range g {
		for _, step := range path {
			for _, f := range step.filters {
				if f.kind == '@' || f.name == "not" && f.sub.positional() {
					return true
				}
			}
		}
	}
	return false
}

var integer = regexp.MustCompile(`^[+-]?\d+`)

func position(nodes []*node, f filter) []*node {
	switch f.name {
	case "first":
		return nodes[:1]
	case "last":
		return nodes[len(nodes)-1:]
	case "even", "odd":
		var out []*node
		for i, n := range nodes {
			if (i%2 == 0) == (f.name == "even") {
				out = append(out, n)
			}
		}
		return out
	}
	v, err := strconv.Atoi(integer.FindString(jswhite.Trim(f.value)))
	if err != nil {
		return nil
	}
	switch f.name {
	case "gt":
		v++
		if v < 0 {
			v += len(nodes)
		}
		return nodes[max(0, min(v, len(nodes))):]
	case "lt":
		if v < 0 {
			return nodes
		}
		return nodes[:min(v, len(nodes))]
	default:
		if v < 0 {
			v += len(nodes)
		}
		if v < 0 || v >= len(nodes) {
			return nil
		}
		return nodes[v : v+1]
	}
}

func (d *document) matches(n *node, f filter) bool {
	switch f.kind {
	case 't':
		return n.Data == f.name
	case '[':
		return f.attr(n)
	}
	idx := d.index[n]
	switch f.name {
	case "root", "scope":
		return n.Parent == nil || n.Parent.Type != html.ElementNode
	case "empty":
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.ElementNode || child.Type == html.TextNode && child.Data != "" {
				return false
			}
		}
		return true
	case "contains", "icontains":
		var text strings.Builder
		for x := range n.Descendants() {
			if x.Type == html.TextNode {
				text.WriteString(x.Data)
			}
		}
		if f.name == "icontains" {
			return strings.Contains(strings.ToLower(text.String()), strings.ToLower(f.value))
		}
		return strings.Contains(text.String(), f.value)
	case "first-child":
		return idx.pos == 1
	case "last-child":
		return idx.pos == idx.total
	case "only-child":
		return idx.total == 1
	case "first-of-type":
		return idx.typed == 1
	case "last-of-type":
		return idx.typed == idx.types
	case "only-of-type":
		return idx.types == 1
	case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
		pos, total := idx.pos, idx.total
		if strings.HasSuffix(f.name, "of-type") {
			pos, total = idx.typed, idx.types
		}
		if strings.HasPrefix(f.name, "nth-last") {
			pos = total - pos + 1
		}
		delta := pos - f.b
		return delta == 0 || f.a != 0 && delta%f.a == 0 && delta/f.a >= 0
	}
	return false
}
func (f filter) attr(n *node) bool {
	for _, a := range n.Attr {
		if a.Key != f.name {
			continue
		}
		x, y := a.Val, f.value
		if f.insensitive {
			x = strings.ToLower(x)
			y = strings.ToLower(y)
		}
		switch f.op {
		case "":
			return true
		case "=":
			return x == y
		case "!=":
			return x != y
		case "*=":
			return y != "" && strings.Contains(x, y)
		case "^=":
			return y != "" && strings.HasPrefix(x, y)
		case "$=":
			return y != "" && strings.HasSuffix(x, y)
		case "|=":
			return x == y || strings.HasPrefix(x, y+"-")
		case "~=":
			for _, token := range jswhite.Fields(x) {
				if token == y {
					return true
				}
			}
		}
		return false
	}
	return f.op == "!=" && f.value != ""
}

// Cheerio expands the context of a positional filter to include following
// siblings before it compiles an adjacent or general sibling traversal.
func (d *document) context(nodes []*node, following bool) []*node {
	expanded := append([]*node(nil), nodes...)
	seen := members(nodes)
	if following {
		added := set{}
		for _, n := range nodes {
			for x := d.index[n].next; x != nil && !added[x]; x = d.index[x].next {
				added[x] = true
				if !seen[x] {
					expanded = append(expanded, x)
					seen[x] = true
				}
			}
		}
	}
	return subset(expanded, func(n *node) bool {
		for p := n.Parent; p != nil; p = p.Parent {
			if seen[p] {
				return false
			}
		}
		return true
	})
}
func (d *document) restrict(roots, current []*node) []*node {
	keep := members(current)
	var result []*node
	for _, n := range roots {
		if keep[n] {
			result = append(result, n)
		}
		for x := range n.Descendants() {
			if keep[x] {
				result = append(result, x)
			}
		}
	}
	return result
}
