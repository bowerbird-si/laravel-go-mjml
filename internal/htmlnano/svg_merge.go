// Adapted from SVGO 4.1.0 mergePaths and _path (MIT). See NOTICE.
package htmlnano

import (
	"cmp"
	"golang.org/x/net/html"
	"math"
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
func pathHulls(path []segment) []polygon {
	var all []polygon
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
				all = append(all, boundsOf(h))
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
			points = arcPoints(points, x, y, a)
		}
		x, y = a[len(a)-2], a[len(a)-1]
		points = append(points, point{x, y})
		prev = op
	}
	if h := hull(points); len(h) >= 3 {
		all = append(all, boundsOf(h))
	}
	return all
}

// SVGO tests each pair of convex hulls with the Gilbert-Johnson-Keerthi
// algorithm. The starting vertex matters when edges touch.
func (a point) minus(b point) point { return point{a.x - b.x, a.y - b.y} }
func (a point) neg() point          { return point{-a.x, -a.y} }
func (a point) dot(b point) float64 { return a.x*b.x + a.y*b.y }
func (a point) normal(from point) point {
	o := point{-a.y, a.x}
	if o.dot(from) > 0 {
		return o.neg()
	}
	return o
}

type polygon struct {
	vertices                 []point
	left, right, top, bottom int
}

func boundsOf(p []point) polygon {
	h := polygon{vertices: p}
	for i, v := range p {
		if v.x > p[h.right].x || v.x == p[h.right].x && v.y > p[h.right].y {
			h.right = i
		}
		if v.y < p[h.bottom].y {
			h.bottom = i
		}
		if v.y > p[h.top].y || v.y == p[h.top].y && v.x > p[h.top].x {
			h.top = i
		}
	}
	return h
}
func (h polygon) support(dir point) point {
	i := h.right
	switch {
	case dir.y >= 0 && dir.x < 0:
		i = h.top
	case dir.y < 0 && dir.x < 0:
		i = h.left
	case dir.y < 0:
		i = h.bottom
	}
	p := h.vertices
	for {
		j := (i + 1) % len(p)
		if !(p[j].dot(dir) > p[i].dot(dir)) {
			return p[i]
		}
		i = j
	}
}
func intersects(p, q polygon, budget *int) bool {
	support := func(dir point) point { return p.support(dir).minus(q.support(dir.neg())) }
	b := support(point{1, 0})
	dir := b.neg()
	var c point
	line := false
	for range 10000 {
		*budget -= len(p.vertices) + len(q.vertices)
		if *budget < 0 {
			return true
		}
		a := support(dir)
		if dir.dot(a) <= 0 {
			return false
		}
		ao, ab := a.neg(), b.minus(a)
		dir = ao
		if !line {
			if ab.dot(ao) > 0 {
				dir = ab.normal(a)
				c = b
				line = true
			}
		} else {
			ac := c.minus(a)
			u, v := ab.normal(ac), ac.normal(ab)
			line = false
			switch {
			case u.dot(ao) > 0:
				if ab.dot(ao) > 0 {
					dir = u
					c = b
					line = true
				}
			case v.dot(ao) > 0:
				if ac.dot(ao) > 0 {
					dir = v
					line = true
				}
			default:
				return true
			}
		}
		b = a
	}
	return true
}
func overlaps(a, b []polygon, budget *int) bool {
	possible := false
	for _, p := range a {
		for _, q := range b {
			*budget--
			if *budget < 0 {
				return true
			}
			if p.vertices[p.right].x > q.vertices[q.left].x && q.vertices[q.right].x > p.vertices[p.left].x && p.vertices[p.top].y > q.vertices[q.bottom].y && q.vertices[q.top].y > p.vertices[p.bottom].y {
				possible = true
				break
			}
		}
		if possible {
			break
		}
	}
	if possible {
		for _, p := range a {
			for _, q := range b {
				if intersects(p, q, budget) {
					return true
				}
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
			if c.Data == "style" && c.FirstChild != nil && strings.Contains(c.FirstChild.Data, "url(") {
				return true
			}
		}
	}
	return false
}

// Convert an endpoint arc to its center parametrization, then split at
// 120 degrees as in SVGO's cubic approximation for intersection testing.
func arcPoints(dst []point, x, y float64, a []float64) []point {
	rx, ry := math.Abs(a[0]), math.Abs(a[1])
	if rx == 0 || ry == 0 || x == a[5] && y == a[6] {
		return dst
	}
	sin, cos := math.Sincos(a[2] * math.Pi / 180)
	dx, dy := (x-a[5])/2, (y-a[6])/2
	u, v := cos*dx+sin*dy, cos*dy-sin*dx
	r := math.Hypot(u/rx, v/ry)
	if r > 1 {
		rx *= r
		ry *= r
		r = 1
	}
	factor := math.Sqrt(math.Max(0, 1-r*r)) / r
	if a[3] == a[4] {
		factor = -factor
	}
	cx, cy := factor*rx*v/ry, -factor*ry*u/rx
	start := math.Atan2((v-cy)/ry, (u-cx)/rx)
	delta := math.Atan2((-v-cy)/ry, (-u-cx)/rx) - start
	if delta > 0 && a[4] == 0 {
		delta -= 2 * math.Pi
	} else if delta < 0 && a[4] != 0 {
		delta += 2 * math.Pi
	}
	center := point{x - dx + cos*cx - sin*cy, y - dy + sin*cx + cos*cy}
	at := func(t, k float64) point {
		s, c := math.Sincos(t)
		i, j := rx*(c-k*s), ry*(s+k*c)
		return point{center.x + cos*i - sin*j, center.y + sin*i + cos*j}
	}
	mid := func(p, q point) point { return point{(p.x + q.x) / 2, (p.y + q.y) / 2} }
	for math.Abs(delta) > 1e-10 {
		step := math.Copysign(math.Min(math.Abs(delta), 2*math.Pi/3), delta)
		k := 4.0 / 3 * math.Tan(step/4)
		a, b := at(start, 0), at(start, k)
		start += step
		delta -= step
		c, d := at(start, -k), at(start, 0)
		dst = append(dst, mid(a, b), mid(b, c), mid(c, d))
		if math.Abs(delta) > 1e-10 {
			dst = append(dst, d)
		}
	}
	return dst
}
