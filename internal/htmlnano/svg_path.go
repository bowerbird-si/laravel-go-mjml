// Adapted from SVGO 4.1.0 lib/path, convertShapeToPath and convertPathData (MIT).
package htmlnano

import (
	"golang.org/x/net/html"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type segment struct {
	cmd  byte
	args []float64
}

var arity = [256]int{'m': 2, 'l': 2, 't': 2, 'q': 4, 's': 4, 'c': 6, 'a': 7, 'h': 1, 'v': 1}
var number = regexp.MustCompile(`^[+-]?(?:[0-9]*\.[0-9]+|[0-9]+\.?)(?:[eE][+-]?[0-9]+)?`)

func parsePath(s string) []segment {
	var path []segment
	var op byte
	for {
		s = strings.TrimLeft(s, ", \t\r\n")
		if s == "" {
			break
		}
		if c := s[0] | 32; arity[c] > 0 || c == 'z' {
			op = s[0]
			s = s[1:]
			if len(path) == 0 && c != 'm' {
				break
			}
			if c == 'z' {
				path = append(path, segment{op, nil})
				op = 0
				continue
			}
		}
		if op == 0 || len(path) > 200000 {
			break
		}
		a := make([]float64, arity[op|32])
		for j := range a {
			s = strings.TrimLeft(s, ", \t\r\n")
			v := number.FindString(s)
			if op|32 == 'a' && (j == 3 || j == 4) {
				if len(s) == 0 || s[0] != '0' && s[0] != '1' {
					return path
				}
				v = s[:1]
			}
			x, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return path
			}
			a[j] = x
			s = s[len(v):]
		}
		path = append(path, segment{op, a})
		if op|32 == 'm' {
			op--
		}
	}
	return path
}
func pathNumbers(a []float64) string {
	var b strings.Builder
	last := ""
	for _, x := range a {
		v := svgFloat(x)
		if last != "" && v[0] != '-' && !(v[0] == '.' && strings.Contains(last, ".")) {
			b.WriteByte(' ')
		}
		b.WriteString(v)
		last = v
	}
	return b.String()
}
func pathString(path []segment) string {
	var b strings.Builder
	if len(path) > 1 && path[1].cmd|32 == 'l' {
		path[0].cmd = path[1].cmd + 1
	}
	for i := 0; i < len(path); {
		c := path[i].cmd
		a := path[i].args
		i++
		for i < len(path) && (path[i].cmd == c && c|32 != 'm' || c|32 == 'm' && path[i].cmd == c-1) {
			a = append(a, path[i].args...)
			i++
		}
		b.WriteByte(c)
		b.WriteString(pathNumbers(a))
	}
	return b.String()
}
func shift(op byte, a []float64, x, y float64) {
	switch op {
	case 'h':
		a[0] += x
	case 'v':
		a[0] += y
	case 'a':
		a[5] += x
		a[6] += y
	default:
		for i := 0; i < len(a); i += 2 {
			a[i] += x
			a[i+1] += y
		}
	}
}
func optimizePath(n *html.Node) {
	d := attr(n, "d")
	path := parsePath(d)
	if len(path) == 0 {
		return
	}
	var x, y, mx, my float64
	var out []segment
	var bases []point
	var px, py, sx, sy, rx, ry float64
	var previous byte
	stroke := inherited(n, "stroke")
	cap := inherited(n, "stroke-linecap")
	if s := styleValue(n, "stroke"); s != "" {
		stroke = s
	}
	if s := styleValue(n, "stroke-linecap"); s != "" {
		cap = s
	}
	if has(n, "class") {
		for p := n.Parent; p != nil; p = p.Parent {
			if p.Data == "svg" {
				for e := range p.Descendants() {
					if e.Data == "style" && e.FirstChild != nil && strings.Contains(e.FirstChild.Data, "stroke:") {
						stroke = "dynamic"
						break
					}
				}
				break
			}
		}
	}
	safe := stroke == "" || stroke == "none" || cap == "round" && inherited(n, "stroke-linejoin") == "round"
	marker := inherited(n, "marker-mid") != "" || styleValue(n, "marker-mid") != ""
	mat := pathTransform(n, path)
	for i, item := range path {
		c, a := item.cmd|32, item.args
		oldRX, oldRY, oldOp := rx, ry, previous
		baseX, baseY := mat.point(x, y)
		if c == 'z' {
			if len(out) > 0 && out[len(out)-1].cmd|32 != 'z' && (px != sx || py != sy || !safe && out[len(out)-1].cmd|32 != 'm' || out[len(out)-1].cmd|32 == 'm' && (cap == "round" || cap == "square")) {
				out = append(out, item)
				bases = append(bases, point{})
			}
			x, y = mx, my
			px, py = sx, sy
			previous = 0
			continue
		}
		if c == 'h' {
			a = []float64{a[0], 0}
			if item.cmd == 'H' {
				a[1] = y
			}
			c = 'l'
		} else if c == 'v' {
			a = []float64{0, a[0]}
			if item.cmd == 'V' {
				a[0] = x
			}
			c = 'l'
		}
		relative := item.cmd >= 'a'
		if relative {
			shift(c, a, x, y)
		}
		u, v := a[len(a)-2], a[len(a)-1]
		bx, by := px, py
		if i == 0 {
			bx, by = 0, 0
		}
		if c == 'a' {
			a[5], a[6] = mat.point(u, v)
			if mat != identity && a[0] == a[1] {
				r := max(a[0]*math.Hypot(mat[0], mat[1]), math.Hypot(a[5]-baseX, a[6]-baseY)/2)
				a[0], a[1] = r, r
			}
		} else {
			for j := 0; j < len(a); j += 2 {
				a[j], a[j+1] = mat.point(a[j], a[j+1])
			}
		}
		if i == 0 {
			baseX, baseY = 0, 0
		}
		shift(c, a, -baseX, -baseY)
		shift(c, a, baseX-bx, baseY-by)
		if c == 's' || c == 't' {
			if c == 's' && previous != 'c' || c == 't' && previous != 'q' {
				rx, ry = 0, 0
			}
			a = append([]float64{rx, ry}, a...)
			if c == 's' {
				c = 'c'
			} else {
				c = 'q'
			}
		}
		previous = c
		if c == 'c' || c == 'q' {
			rx, ry = a[len(a)-2]-a[len(a)-4], a[len(a)-1]-a[len(a)-3]
		}
		if c == 'c' {
			if arc := cubicArc(a); arc != nil && len(pathNumbers(arc)) < len(pathNumbers(a)) {
				c = 'a'
				a = arc
			}
		}
		if c == 'a' && a[0] == a[1] {
			a[0] = arcRadius(a)
			a[1] = a[0]
		}

		for j := range a {
			a[j] = strongRound(a[j])
		}
		dx, dy := a[len(a)-2], a[len(a)-1]
		px, py = strongRound(px+dx), strongRound(py+dy)
		x, y = u, v
		if c == 'm' {
			mx, my = x, y
			sx, sy = px, py
		}
		if c == 'a' && (a[0] == 0 || a[1] == 0) {
			c = 'l'
			a = a[5:]
		}
		if (c == 'q' || c == 'c') && !(item.cmd|32 == 't' && (oldOp == 'q')) {
			straight := dx != 0 || dy != 0
			for j := 0; j < len(a)-2; j += 2 {
				if math.Abs(dx*a[j+1]-dy*a[j]) > .001*math.Hypot(dx, dy) {
					straight = false
				}
			}
			if straight {
				c = 'l'
				a = []float64{dx, dy}
			}
		}
		if c == 'c' && math.Abs(3*(a[0]-a[2])+dx) < .008 && math.Abs(3*(a[1]-a[3])+dy) < .008 {
			q := []float64{strongRound(.75*(a[0]+a[2]) - .25*dx), strongRound(.75*(a[1]+a[3]) - .25*dy), dx, dy}
			if len(pathNumbers(q)) < len(pathNumbers(a)) {
				c = 'q'
				a = q
			}
		}
		if c == 'c' || c == 'q' {
			var ux, uy float64
			if c == 'q' && oldOp == 'q' && len(out) > 0 && out[len(out)-1].cmd|32 == 't' {
				ux, uy = strongRound(oldRX), strongRound(oldRY)
			}
			if len(out) > 0 {
				prev := out[len(out)-1]
				b := prev.args
				if c == 'c' && (prev.cmd|32 == 'c' || prev.cmd|32 == 's') || c == 'q' && prev.cmd|32 == 'q' {
					ux, uy = b[len(b)-2]-b[len(b)-4], b[len(b)-1]-b[len(b)-3]
				}
			}
			if item.cmd|32 == 't' && oldOp == 'q' && len(out) > 0 && (out[len(out)-1].cmd|32 == 'q' || out[len(out)-1].cmd|32 == 't') || item.cmd|32 == 's' && oldOp == 'c' && len(out) > 0 && (out[len(out)-1].cmd|32 == 'c' || out[len(out)-1].cmd|32 == 's') || math.Abs(ux-a[0]) < .001 && math.Abs(uy-a[1]) < .001 {
				if c == 'c' {
					c = 's'
				} else {
					c = 't'
				}
				a = a[2:]
			}
		}
		if c != 'm' && dx == 0 && dy == 0 && !marker && safe {
			zero := true
			for _, v := range a {
				if v != 0 {
					zero = false
				}
			}
			if zero || c == 'a' {
				continue
			}
		}
		if c == 'l' {
			if dx == 0 && dy == 0 && !marker && (safe || cap != "round" && cap != "square") {
				continue
			}
			if dy == 0 {
				c = 'h'
				a = a[:1]
			} else if dx == 0 {
				c = 'v'
				a = a[1:]
			}
			if (safe || i+1 < len(path) && path[i+1].cmd|32 == 'z') && math.Abs(px-sx) < .001 && math.Abs(py-sy) < .001 {
				c = 'z'
				a = nil
			}
		}
		if len(out) > 0 && !marker && (c == 'h' || c == 'v' || c == 'm') {
			prev := &out[len(out)-1]
			if prev.cmd|32 == c && (c == 'm' || prev.args[0] >= 0 == (a[0] >= 0)) {
				for j := range a {
					prev.args[j] += a[j]
				}
				continue
			}
		}
		if i == 0 {
			c = 'M'
		}
		bases = append(bases, point{baseX, baseY})
		out = append(out, segment{c, a})
	}
	// SVGO collapses consecutive relative commands before choosing
	// the shorter of the relative and absolute spellings.
	for i := 1; i < len(out); i++ {
		c, a := out[i].cmd, out[i].args
		if c|32 == 'z' {
			continue
		}
		abs := append([]float64(nil), a...)
		shift(c, abs, bases[i].x, bases[i].y)
		for j := range abs {
			abs[j] = strongRound(abs[j])
		}
		diff := len(pathNumbers(a)) - len(pathNumbers(abs))
		prev := out[i-1]
		joined := prev.cmd == c && (a[0] < 0 || a[0] > 0 && a[0] < 1 && math.Mod(prev.args[len(prev.args)-1], 1) != 0)
		if diff > 0 && !(diff == 1 && joined) {
			out[i] = segment{c - 32, abs}
		}
	}
	if len(path) > 1 && len(out) == 1 && (has(n, "marker-start") || has(n, "marker-end")) {
		out = append(out, segment{'z', nil})
	}
	put(n, "d", pathString(out))
}

func strongRound(x float64) float64 {
	fixed := math.Floor(x*1000+.5) / 1000
	if fixed != x {
		rounded := math.Floor(x*100+.5) / 100
		if math.Round(math.Abs(rounded-x)*10000) < 10 {
			return rounded
		}
	}
	return fixed
}

// Fit a circle through the endpoints and midpoint. Check both quarter
// points using the preset's absolute and radius-relative tolerances.
func cubicArc(a []float64) []float64 {
	at := func(t float64) (float64, float64) {
		u := 1 - t
		return 3*u*u*t*a[0] + 3*u*t*t*a[2] + t*t*t*a[4], 3*u*u*t*a[1] + 3*u*t*t*a[3] + t*t*t*a[5]
	}
	x, y := at(.5)
	dx, dy := a[4], a[5]
	det := 2 * (x*dy - y*dx)
	if det == 0 {
		return nil
	}
	cx := ((x*x+y*y)*dy - (dx*dx+dy*dy)*y) / det
	cy := ((dx*dx+dy*dy)*x - (x*x+y*y)*dx) / det
	r := math.Hypot(cx, cy)
	if r >= 1e15 {
		return nil
	}
	for _, t := range []float64{.25, .75} {
		px, py := at(t)
		if math.Abs(math.Hypot(px-cx, py-cy)-r) > math.Min(.0025, .005*r) {
			return nil
		}
	}
	sweep := 0.0
	if x*dy > y*dx {
		sweep = 1
	}
	r = strongRound(r)
	return []float64{r, r, 0, 0, sweep, dx, dy}
}
func arcRadius(a []float64) float64 {
	r := a[0]
	if r != a[1] || a[3] != 0 {
		return r
	}
	l := math.Hypot(a[5], a[6]) / 2
	height := func(r float64) float64 { return r - math.Sqrt(r*r-l*l) }
	h := height(r)
	if h < .001 {
		return 0
	}
	for _, scale := range []float64{1000, 100, 10, 1} {
		v := math.Round(r*scale) / scale
		if math.Abs(height(v)-h) >= .001 {
			break
		}
		r = v
	}
	return r
}
