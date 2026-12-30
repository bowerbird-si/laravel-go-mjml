package mjml

import (
	"errors"
	"maps"
	"slices"
)

// CompileTree renders a parsed or programmatically constructed MJML tree.
// Preprocessors and includes operate on source text only. Supply Order when
// the order of diagnostics or output attributes matters.
func CompileTree(root *Node, o Options) (Result, error) {
	limits := o.Limits.defaults()
	seen := map[*Node]bool{}
	var copyTree func(*Node, int) (*Node, error)
	copyTree = func(n *Node, depth int) (*Node, error) {
		if n == nil || seen[n] {
			return nil, errors.New("invalid MJML tree")
		}
		if depth > limits.MaxDepth || limits.MaxElements == 0 || len(n.Children) >= limits.MaxElements {
			return nil, ErrLimit
		}
		limits.MaxElements--
		seen[n] = true
		defer delete(seen, n)
		consume := func(s string) bool { limits.MaxInput -= len(s); return limits.MaxInput >= 0 }
		if !consume(n.Tag) || !consume(n.Content) || !consume(n.File) {
			return nil, ErrLimit
		}
		for k, v := range n.Attributes {
			if !consume(k) || !consume(v) {
				return nil, ErrLimit
			}
		}
		c := *n
		c.Order = nil
		keys := maps.Clone(n.Attributes)
		for _, k := range n.Order {
			if _, ok := keys[k]; !ok {
				return nil, errors.New("invalid MJML attribute order")
			}
			c.Order = append(c.Order, k)
			delete(keys, k)
		}
		c.Order = append(c.Order, slices.Sorted(maps.Keys(keys))...)
		c.Children = nil
		for _, child := range n.Children {
			node, err := copyTree(child, depth+1)
			if err != nil {
				return nil, err
			}
			c.Children = append(c.Children, node)
		}
		return &c, nil
	}
	tree, err := copyTree(root, 1)
	if err != nil {
		return Result{}, err
	}
	res := Result{Root: tree}
	validation := &ValidationError{Path: o.ActualPath}
	if o.ValidationLevel != "skip" {
		res.Issues = o.validate(tree, nil, validation)
	}
	if o.ValidationLevel == "strict" && len(res.Issues) > 0 {
		validation.Issues = res.Issues
		return Result{Issues: res.Issues}, validation
	}
	return renderDocument(tree, res, o)
}
