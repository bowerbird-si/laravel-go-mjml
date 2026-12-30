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

const numberPattern = `[+-]?(?:[0-9]*\.[0-9]+|[0-9]+\.?)(?:[eE][+-]?[0-9]+)?`

var number = regexp.MustCompile("^" + numberPattern)

func parsePath(s string) []segment {
	var path []segment
	var op byte
	for {
		s = strings.TrimLeft(s, " \t\r\n")
		if op != 0 && strings.HasPrefix(s, ",") {
			s = strings.TrimLeft(s[1:], " \t\r\n")
			if number.FindString(s) == "" {
				break
			}
		}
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
				// SVGO retains numeric tokens following a close command.
				var extra []float64
				for {
					s = strings.TrimLeft(s, ", \t\n\r")
					tok := number.FindString(s)
					if tok == "" {
						break
					}
					x, err := strconv.ParseFloat(tok, 64)
					if err != nil {
						break
					}
					extra = append(extra, strongRound(x))
					s = s[len(tok):]
				}
				path = append(path, segment{op, extra})
				// Extra coordinates leave an incomplete argument list.
				if len(extra) > 0 {
					return path
				}
				op = 0
				continue
			}
			s = strings.TrimLeft(s, " \t\r\n")
			if len(s) > 0 && (arity[s[0]|32] > 0 || s[0]|32 == 'z') {
				continue
			}
		}
		if op == 0 || len(path) > 200000 {
			break
		}
		a := make([]float64, arity[op|32])
		for j := range a {
			s = strings.TrimLeft(s, " \t\r\n")
			if j > 0 && strings.HasPrefix(s, ",") {
				s = strings.TrimLeft(s[1:], " \t\r\n")
			}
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
			if op|32 == 'a' && j < 2 {
				x = math.Abs(x)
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
func optimizePath(n *html.Node, cssStroke bool) {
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
	if cssStroke && has(n, "class") {
		stroke = "dynamic"
	}
	safe := stroke == "" || stroke == "none" || cap == "round" && inherited(n, "stroke-linejoin") == "round"
	marker := inherited(n, "marker-mid") != "" || styleValue(n, "marker-mid") != ""
	hadTransform := has(n, "transform")
	mat, valid := pathTransform(n)
	if !valid {
		// SVGO applies an empty matrix for a malformed transform. Its
		// resulting path has no usable coordinates on the next pass.
		del(n, "d")
		return
	}

	for i := 0; i < len(path); i++ {
		if mat == identity && path[i].cmd|32 == 'c' && i+1 < len(path) {
			if arcs, count := joinCurves(path[i:], x, y); count > 0 {
				i += count - len(arcs)
				copy(path[i:], arcs)
			}
		}
		item := path[i]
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
		u, v := a[len(a)-2], a[len(a)-1]
		if relative {
			u += x
			v += y
		}
		bx, by := px, py
		if i == 0 {
			baseX, baseY, bx, by = 0, 0, 0, 0
		}
		if c == 'a' && hadTransform && !has(n, "transform") {
			mat.arc(a, u-x, v-y)
		}
		if relative && i > 0 {
			if mat != identity {
				start := 0
				if c == 'a' {
					start = 5
				}
				for j := start; j < len(a); j += 2 {
					a[j], a[j+1] = mat[0]*a[j]+mat[2]*a[j+1], mat[1]*a[j]+mat[3]*a[j+1]
				}
			}
		} else {
			start := 0
			if c == 'a' {
				start = 5
			}
			for j := start; j < len(a); j += 2 {
				a[j], a[j+1] = mat.point(a[j], a[j+1])
			}
			shift(c, a, -baseX, -baseY)
		}
		shift(c, a, baseX-bx, baseY-by)
		if c == 's' || c == 't' {
			if c == 's' && previous != 'c' || c == 't' && previous != 'q' {
				rx, ry = 0, 0
			}
			// Apply the same accumulated rounding correction to the reflected control point.
			if c == 't' && previous == 'q' {
				rx += baseX - bx
				ry += baseY - by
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

// Fit a circle through a cubic's start, midpoint and end. Adjacent cubics
// can share one arc when their sampled points lie on the same circle.
func atCubic(a []float64, t float64) point {
	u := 1 - t
	return point{3*u*u*t*a[0] + 3*u*t*t*a[2] + t*t*t*a[4], 3*u*u*t*a[1] + 3*u*t*t*a[3] + t*t*t*a[5]}
}
func centerOf(a []float64) (point, float64) {
	mid := atCubic(a, .5)
	x, y, dx, dy := mid.x, mid.y, a[4], a[5]
	det := 2 * (x*dy - y*dx)
	if det == 0 {
		return point{}, 0
	}
	cx := ((x*x+y*y)*dy - (dx*dx+dy*dy)*y) / det
	cy := ((dx*dx+dy*dy)*x - (x*x+y*y)*dx) / det
	return point{cx, cy}, math.Hypot(cx, cy)
}
func fitsArc(a []float64, center point, r float64) bool {
	if !(r > 0 && r < 1e15) {
		return false
	}
	for _, t := range []float64{0, .25, .5, .75, 1} {
		p := atCubic(a, t).minus(center)
		if math.Abs(math.Hypot(p.x, p.y)-r) > math.Min(.0025, .005*r) {
			return false
		}
	}
	return true
}
func cubicArc(a []float64) []float64 {
	center, r := centerOf(a)
	if !fitsArc(a, center, r) {
		return nil
	}
	sweep := 0.
	if a[5]*a[0] > a[4]*a[1] {
		sweep = 1
	}
	r = strongRound(r)
	return []float64{r, r, 0, 0, sweep, a[4], a[5]}
}
func joinCurves(path []segment, x, y float64) ([]segment, int) {
	var curves [][]float64
	var arc []float64
	arcAngle := func(c, end point) float64 {
		v := c.minus(end)
		return math.Acos(min(1, max(-1, c.dot(v)/math.Sqrt(c.dot(c)*v.dot(v)))))
	}
	var control, delta, center point
	var r, angle float64
	for _, cmd := range path {
		op := cmd.cmd | 32
		if op != 'c' && op != 's' {
			break
		}
		a := append([]float64(nil), cmd.args...)
		if cmd.cmd < 'a' {
			shift(op, a, -x, -y)
		}
		if op == 's' {
			a = append([]float64{control.x, control.y}, a...)
		}
		if len(curves) == 0 {
			center, r = centerOf(a)
			arc = cubicArc(a)
		}
		rel := center.minus(delta)
		if !fitsArc(a, rel, r) {
			// The next cubic may provide a better fit for both segments.
			if len(curves) > 1 {
				break
			}
			if len(curves) == 1 {
				rel, r = centerOf(a)
				center = point{rel.x + delta.x, rel.y + delta.y}
				arc = cubicArc(a)
				if arc == nil || !fitsArc(curves[0], center, r) {
					break
				}
				angle = arcAngle(center, delta)
			}
		}
		end := point{a[4], a[5]}
		theta := arcAngle(rel, end)
		if angle+theta > 2*math.Pi+.001 {
			break
		}
		angle += theta
		control = end.minus(point{a[2], a[3]})
		curves = append(curves, a)
		delta.x += end.x
		delta.y += end.y
		x += end.x
		y += end.y
		if 2*math.Pi-angle <= .001 {
			break
		}
	}
	count := len(curves)
	if count < 2 || arc == nil {
		return nil, 0
	}
	a := arc
	if angle > math.Pi {
		a[3] = 1
	}
	a[5], a[6] = delta.x, delta.y
	out := []segment{{'a', a}}
	if 2*math.Pi-angle <= .001 {
		a[5], a[6] = 2*(center.x-delta.x), 2*(center.y-delta.y)
		out = append(out, segment{'a', []float64{a[0], a[1], 0, 0, a[4], delta.x - a[5], delta.y - a[6]}})
	}
	if count < len(path) && path[count].cmd|32 == 's' {
		next := &path[count]
		args := append([]float64(nil), next.args...)
		if next.cmd == 'S' {
			shift('s', args, -x, -y)
		}
		*next = segment{'c', append([]float64{control.x, control.y}, args...)}
	}
	return out, count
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
		if !(math.Abs(height(v)-h) < .001) {
			break
		}
		r = v
	}
	return r
}
