// Adapted from SVGO 4.1.0 mergePaths and _path (MIT). See NOTICE.
package htmlnano

import (
	"cmp"
	"golang.org/x/net/html"
	"slices"
	"strings"
)

type point struct{ x, y float64 }

func cross(a, b, c point) float64 { return (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x) }
func hull(points []point) []point {
	if len(points) < 3 {
		return nil
	}
	slices.SortFunc(points, func(a, b point) int {
		if a.x != b.x {
			return cmp.Compare(a.x, b.x)
		}
		return cmp.Compare(a.y, b.y)
	})
	var h []point
	for range 2 {
		base := len(h)
		for _, p := range points {
			for len(h) >= base+2 && cross(h[len(h)-2], h[len(h)-1], p) <= 0 {
				h = h[:len(h)-1]
			}
			h = append(h, p)
		}
		h = h[:len(h)-1]
		slices.Reverse(points)
	}
	return h
}
func pathHulls(path []segment) [][]point {
	var all [][]point
	var points []point
	var x, y, mx, my, cx, cy float64
	prev := byte(0)
	for _, s := range path {
		op := s.cmd | 32
		a := slices.Clone(s.args)
		if op == 'z' {
			x, y = mx, my
			prev = op
			continue
		}
		if s.cmd >= 'a' {
			shift(op, a, x, y)
		}
		switch op {
		case 'm':
			if h := hull(points); len(h) >= 3 {
				all = append(all, h)
			}
			points = nil
			mx, my = a[0], a[1]
		case 'h':
			a = []float64{a[0], y}
		case 'v':
			a = []float64{x, a[0]}
		case 's':
			if prev != 's' && prev != 'c' {
				cx, cy = x, y
			}
			a = append([]float64{2*x - cx, 2*y - cy}, a...)
			fallthrough
		case 'c':
			points = append(points, point{(x + a[0]) / 2, (y + a[1]) / 2}, point{(a[0] + a[2]) / 2, (a[1] + a[3]) / 2}, point{(a[2] + a[4]) / 2, (a[3] + a[5]) / 2})
			cx, cy = a[2], a[3]
		case 't':
			if prev != 't' && prev != 'q' {
				cx, cy = x, y
			}
			a = append([]float64{2*x - cx, 2*y - cy}, a...)
			fallthrough
		case 'q':
			cx, cy = a[0], a[1]
			points = append(points, point{cx, cy})
		case 'a':
			points = append(points, point{x - a[0], y - a[1]}, point{x + a[0], y + a[1]})
		}
		x, y = a[len(a)-2], a[len(a)-1]
		points = append(points, point{x, y})
		prev = op
	}
	if h := hull(points); len(h) >= 3 {
		all = append(all, h)
	}
	return all
}

// Convex polygons are disjoint if one has a separating edge.
func separated(a, b []point, budget *int) bool {
	for i, p := range a {
		q := a[(i+1)%len(a)]
		outside := true
		for _, r := range b {
			*budget--
			if *budget < 0 {
				return false
			}
			if cross(p, q, r) > 0 {
				outside = false
				break
			}
		}
		if outside {
			return true
		}
	}
	return false
}
func overlaps(a, b [][]point, budget *int) bool {
	for _, p := range a {
		for _, q := range b {
			if !separated(p, q, budget) && !separated(q, p, budget) {
				return true
			}
		}
	}
	return false
}
func samePaint(n, c *html.Node) bool {
	if strings.Contains(attr(c, "style"), "url(") || strings.Contains(attr(c, "style"), "clip-path:") || strings.Contains(attr(c, "style"), "mask-image:") || has(c, "class") && hasStyle(c) || len(n.Attr) != len(c.Attr) {
		return false
	}
	for _, a := range n.Attr {
		if a.Key != "d" && a.Val != attr(c, a.Key) {
			return false
		}
	}
	for _, k := range []string{"marker-start", "marker-mid", "marker-end", "clip-path", "mask", "mask-image", "fill", "filter", "stroke"} {
		v := inherited(c, k)
		if v != "" && (strings.Contains(v, "url(") || k != "fill" && k != "stroke" && k != "filter") {
			return false
		}
	}
	return true
}
func mergePaths(parent *html.Node) {
	budget := 1000000
	for n := parent.FirstChild; n != nil && budget > 0; n = n.NextSibling {
		if n.Data != "path" || n.FirstChild != nil || n.NextSibling == nil || n.NextSibling.Data != "path" {
			continue
		}
		path := parsePath(attr(n, "d"))
		if len(path) == 0 {
			continue
		}
		bounds := pathHulls(path)
		merged := false
		for c := n.NextSibling; c != nil && c.Data == "path" && c.FirstChild == nil && samePaint(n, c); c = n.NextSibling {
			p := parsePath(attr(c, "d"))
			if len(p) == 0 {
				break
			}
			next := pathHulls(p)
			if overlaps(bounds, next, &budget) {
				break
			}
			bounds = append(bounds, next...)
			p[0].cmd = 'M'
			path = append(path, p...)
			parent.RemoveChild(c)
			merged = true
		}
		if merged {
			put(n, "d", pathString(path))
		}
	}
}
func hasStyle(n *html.Node) bool {
	for n != nil && n.Data != "svg" {
		n = n.Parent
	}
	if n != nil {
		for c := range n.Descendants() {
			if c.Data == "style" {
				return true
			}
		}
	}
	return false
}
