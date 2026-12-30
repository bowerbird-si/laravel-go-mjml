// Adapted from SVGO 4.1.0 _transforms and convertTransform (MIT).

package htmlnano

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"golang.org/x/net/html"
)

type matrix [6]float64

var identity = matrix{1, 0, 0, 1, 0, 0}

func (m matrix) point(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}
func (m matrix) mul(b matrix) matrix {
	x, y := m.point(b[4], b[5])
	return matrix{m[0]*b[0] + m[2]*b[1], m[1]*b[0] + m[3]*b[1], m[0]*b[2] + m[2]*b[3], m[1]*b[2] + m[3]*b[3], x, y}
}

var transformNumber = regexp.MustCompile(numberPattern)
var transforms = regexp.MustCompile(`(translate|rotate|scale|skewX|skewY|matrix)[` + jswhite.Class + `]*\(([^)]*)\)`)

func transform(s string) (matrix, bool) {
	m := identity
	matches := transforms.FindAllStringSubmatch(s, -1)
	for _, p := range matches {
		var a []float64
		for _, tok := range transformNumber.FindAllString(p[2], 7) {
			x, err := strconv.ParseFloat(tok, 64)
			if err != nil || len(a) >= 6 {
				return identity, false
			}
			a = append(a, x)
		}
		if len(a) == 0 {
			return identity, false
		}
		t := identity
		switch p[1] {
		case "matrix":
			if len(a) != 6 {
				return identity, false
			}
			copy(t[:], a)
		case "translate":
			t[4] = a[0]
			if len(a) > 1 {
				t[5] = a[1]
			}
		case "scale":
			t[0], t[3] = a[0], a[0]
			if len(a) > 1 {
				t[3] = a[1]
			}
		case "rotate":
			sin, cos := math.Sincos(a[0] * math.Pi / 180)
			t = matrix{cos, sin, -sin, cos, 0, 0}
			if len(a) == 3 {
				t[4] = a[1]*(1-cos) + a[2]*sin
				t[5] = a[2]*(1-cos) - a[1]*sin
			}
		case "skewX":
			t[2] = math.Tan(a[0] * math.Pi / 180)
		case "skewY":
			t[1] = math.Tan(a[0] * math.Pi / 180)
		}
		m = m.mul(t)
	}
	return m, len(matches) > 0
}
func pathTransform(n *html.Node) (matrix, bool) {
	t := attr(n, "transform")
	if t == "" || has(n, "id") || has(n, "style") {
		return identity, true
	}
	for _, a := range n.Attr {
		if svgReference.MatchString(a.Val) {
			return identity, true
		}
	}
	m, ok := transform(t)
	if !ok {
		return identity, false
	}
	if m[0] != 1 || m[3] != 1 || m[1] != 0 || m[2] != 0 {
		if stroke := inherited(n, "stroke"); stroke != "" && stroke != "none" {
			if math.Abs(m[0]) != math.Abs(m[3]) || math.Abs(m[1]) != math.Abs(m[2]) {
				return identity, true
			}
			if scale := math.Hypot(m[0], m[1]); scale != 1 && attr(n, "vector-effect") != "non-scaling-stroke" {
				width := inherited(n, "stroke-width")
				if width == "" {
					width = "1"
				}
				x, err := strconv.ParseFloat(width, 64)
				if err != nil {
					return identity, true
				}
				put(n, "stroke-width", svgFloat(x*scale))
				for _, k := range []string{"stroke-dasharray", "stroke-dashoffset"} {
					if v := attr(n, k); v != "" {
						put(n, k, dashNumbers.ReplaceAllStringFunc(v, func(s string) string { x, _ := strconv.ParseFloat(s, 64); return svgFloat(x * scale) }))
					}
				}
			}
		}
	}
	del(n, "transform")
	return m, true
}
func rounded(x float64, d int) float64 {
	p := math.Pow10(d)
	if d == 0 {
		return math.Floor(x + .5)
	}
	if x == math.Floor(x*p+.5)/p {
		return x
	}
	fixed := func(v float64, k int) float64 {
		z, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', k, 64), 64)
		return z
	}
	y := fixed(x, d-1)
	if fixed(math.Abs(y-x), d+1) >= 1/p {
		return fixed(x, d)
	}
	return y
}
func transformString(name string, data ...float64) string {
	var parts []string
	for _, v := range data {
		if v == 0 {
			v = 0
		}
		s := strconv.FormatFloat(v, 'f', -1, 64)
		if strings.HasPrefix(s, "0.") {
			s = s[1:]
		} else if strings.HasPrefix(s, "-0.") {
			s = "-" + s[2:]
		}
		parts = append(parts, s)
	}
	return name + "(" + strings.Join(parts, " ") + ")"
}

// Consider both QR decompositions, starting with either column of the
// linear part. A translation followed by rotation has a fixed center.
func decompose(m matrix, second bool, precision, angle int) string {
	a, b, c, d, tx, ty := m[0], m[1], m[2], m[3], m[4], m[5]
	det := a*d - b*c
	sx := math.Hypot(a, b)
	sy := det / sx
	r := math.Atan2(b, a)
	skew := math.Atan((a*c + b*d) / (a*a + b*b))
	axis := "skewX"
	if second {
		sy = math.Hypot(c, d)
		sx = det / sy
		r = math.Pi/2 - math.Copysign(math.Acos(-c/sy), d)
		skew = math.Atan((a*c + b*d) / (c*c + d*d))
		axis = "skewY"
	}
	deg := rounded(r*180/math.Pi, angle)
	x, y := rounded(tx, 3), rounded(ty, 3)
	sx, sy = rounded(sx, precision), rounded(sy, precision)
	var out string
	if deg == 180 || deg == -180 {
		deg = 0
		sx, sy = -sx, -sy
	}
	if deg != 0 {
		if x != 0 || y != 0 {
			sn, cs := math.Sincos(r)
			f := 1 - cs
			cy := (f*ty + sn*tx) / (f*f + sn*sn)
			cx := (tx - sn*cy) / f
			out = transformString("rotate", deg, rounded(cx, 3), rounded(cy, 3))
		} else {
			out = transformString("rotate", deg)
		}
	} else if y != 0 {
		out = transformString("translate", x, y)
	} else if x != 0 {
		out = transformString("translate", x)
	}
	if sx != 1 || sy != 1 {
		if sx == sy {
			out += transformString("scale", sx)
		} else {
			out += transformString("scale", sx, sy)
		}
	}
	if k := rounded(skew*180/math.Pi, angle); k != 0 {
		out += transformString(axis, k)
	}
	return out
}
func simplifyTransform(n *html.Node, k string) {
	v := attr(n, k)
	if v == "" {
		return
	}
	m, ok := transform(v)
	if !ok {
		del(n, k)
		return
	}
	precision, angle := 5, 3
	matches := transforms.FindAllStringSubmatch(v, -1)
	if len(matches) == 1 && matches[0][1] != "matrix" {
		name := matches[0][1]
		var vals []float64
		for _, part := range transformNumber.FindAllString(matches[0][2], 7) {
			num, err := strconv.ParseFloat(part, 64)
			if err != nil {
				return
			}
			p := 3
			if name == "scale" {
				p = 5
			}
			vals = append(vals, rounded(num, p))
		}
		if len(vals) == 2 && (name == "scale" && vals[0] == vals[1] || name == "translate" && vals[1] == 0) {
			vals = vals[:1]
		}
		if name == "rotate" && len(vals) > 0 && vals[0] == 0 || len(vals) == 1 && (name == "scale" && vals[0] == 1 || name != "scale" && vals[0] == 0) {
			del(n, k)
		} else {
			put(n, k, transformString(name, vals...))
		}
		return
	}
	digits, frac := 0, 0
	for _, match := range matches {
		if match[1] != "matrix" {
			continue
		}
		parts := transformNumber.FindAllString(match[2], 7)
		if len(parts) < 4 {
			continue
		}
		for _, part := range parts[:4] {
			v, _ := strconv.ParseFloat(part, 64)
			s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
			if math.Abs(v) < 1e-6 && v != 0 {
				s = strconv.FormatFloat(math.Abs(v), 'e', -1, 64)
				s = strings.ReplaceAll(s, "e-0", "e-")
			}
			_, f, _ := strings.Cut(s, ".")
			frac = max(frac, len(f))
			digits = max(digits, len(strings.NewReplacer(".", "", "e-", "").Replace(s)))
		}
	}
	if digits != 0 {
		if frac != 0 {
			precision = min(precision, frac)
		}
		angle = max(0, min(3, digits-2))
	}
	r := m
	for i := range r {
		p := precision
		if i >= 4 {
			p = 3
		}
		r[i] = rounded(r[i], p)
	}
	best := transformString("matrix", r[:]...)
	if m[0]*m[3] != m[1]*m[2] {
		u, v := decompose(m, false, precision, angle), decompose(m, true, precision, angle)
		if len(v) < len(u) {
			u = v
		}
		if len(u) <= len(best) {
			best = u
		}
	}
	if best == "" {
		del(n, k)
	} else {
		put(n, k, best)
	}
}

var dashNumbers = regexp.MustCompile(`[+-]?(?:\d*\.)?\d+`)

// Transform an ellipse by decomposing its new axes. SVG first expands the
// input radii when the endpoints are farther apart than the diameter.
func (m matrix) arc(a []float64, x, y float64) {
	s, c := math.Sincos(a[2] * math.Pi / 180)
	rx, ry := a[0], a[1]
	if rx > 0 && ry > 0 {
		h := math.Hypot((x*c+y*s)/(2*rx), (y*c-x*s)/(2*ry))
		if h > 1 {
			rx *= h
			ry *= h
		}
	}
	t := m.mul(matrix{rx * c, rx * s, -ry * s, ry * c, 0, 0})
	last := t[2]*t[2] + t[3]*t[3]
	sum := t[0]*t[0] + t[1]*t[1] + last
	root := math.Hypot(t[0]-t[3], t[1]+t[2]) * math.Hypot(t[0]+t[3], t[1]-t[2])
	major, minor := (sum+root)/2, (sum-root)/2
	a[0], a[1], a[2] = math.Sqrt(major), math.Sqrt(max(0, minor)), 0
	if root != 0 {
		d := major - last
		swap := math.Abs(d) <= 1e-6
		if swap {
			d = minor - last
		}
		r := t[0]*t[2] + t[1]*t[3]
		u, v := t[0]*d+t[2]*r, t[1]*d+t[3]*r
		if swap {
			u, v = v, -u
		}
		a[2] = math.Atan2(v, u) * 180 / math.Pi
		if math.Abs(a[2]) > 80 {
			a[0], a[1] = a[1], a[0]
			a[2] -= math.Copysign(90, a[2])
		}
	}
	if (m[0] < 0) != (m[3] < 0) {
		a[4] = 1 - a[4]
	}
}
