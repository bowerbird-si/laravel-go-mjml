package mjml

import "strings"

// Charge intermediate expansion across siblings as well as the final HTML.
// Callers may select very small output limits, so allow fixed rendering overhead.
func (r *renderer) charge(n int) bool {
	if n < 0 || n > r.work {
		r.err = ErrLimit
		return false
	}
	r.work -= n
	return true
}

func (r *renderer) overlay(dst, src Attributes) bool {
	for key, value := range src {
		if !r.charge(len(key) + len(value) + 1) {
			return false
		}
		dst[key] = value
	}
	return true
}

func (r *renderer) classValues(a Attributes, n *Node, parent string) bool {
	var css []string
	names := n.Attributes["mj-class"]
	if !r.charge(len(names) + len(parent)) {
		return false
	}
	for name := range strings.SplitSeq(names, " ") {
		values := r.classes[name]
		if !r.overlay(a, values) {
			return false
		}
		if v := values["css-class"]; v != "" {
			css = append(css, v)
		}
	}
	if len(css) > 0 {
		a["css-class"] = strings.Join(css, " ")
	}
	for name := range strings.SplitSeq(parent, " ") {
		if !r.overlay(a, r.inherited[name][n.Tag]) {
			return false
		}
	}
	return true
}

// Generated HTML uses additional wrapper tags beyond the MJML source.
func (l Limits) htmlDepth() int { return min(l.MaxDepth, 1024) + 256 }
