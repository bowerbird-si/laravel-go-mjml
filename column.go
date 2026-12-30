// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"fmt"
	"math"
	"strings"
)

func (e *element) size() (float64, string) {
	if v := e.a["width"]; v != "" {
		return widthOf(v)
	}
	return 100 / float64(e.count), "%"
}
func (e *element) pixels() float64 {
	v, u := e.size()
	if u == "%" {
		v = floatVal(e.width) * v / 100
	}
	if e.Tag == "mj-column" {
		v = math.Floor(v + 0.5)
	}
	return v
}
func (e *element) innerWidth() string {
	a := e.a
	v := math.Trunc(floatVal(e.width) / float64(e.count))
	if a["width"] != "" {
		var u string
		v, u = e.size()
		if u == "%" {
			v = floatVal(e.width) * v / 100
		}
	}
	if e.Tag == "mj-group" {
		return px(v - (a.side("padding", "left") + a.side("padding", "right")))
	}
	return px(v - a.horizontal() - a.borderWidth("inner-border", "left") - a.borderWidth("inner-border", "right"))
}
func (e *element) outlookStyle() string {
	if e.Tag != "mj-column" && e.Tag != "mj-group" {
		return ""
	}
	s := e.a.style("vertical-align") + prop("width", px(e.pixels()))
	if e.gutter != "" && e.Tag == "mj-column" {
		s += prop("padding", e.spacing("px", false))
	}
	return s
}
func norm(n float64) float64 { return math.Round(n*1e6) / 1e6 }
func (e *element) gapValue(unit string) float64 {
	v, u := widthOf(e.gutter)
	if u == unit || unit != "px" && unit != "%" || u != "px" && u != "%" {
		return v
	}
	if unit == "%" {
		return v / floatVal(e.width) * 100
	}
	return floatVal(e.width) * v / 100
}
func (e *element) spacing(unit string, mobile bool) string {
	gap := e.gapValue(unit)
	x, y := gap/2, gap/2
	if unit == "px" {
		x = math.Ceil(math.Floor(gap+0.5) / 2)
		y = math.Floor(math.Floor(gap+0.5) / 2)
	}
	if e.index == 0 {
		y = 0
	}
	if e.index+1 == e.total {
		x = 0
	}
	p := [4]float64{0, x, 0, y}
	if mobile {
		p = [4]float64{y, 0, x, 0}
	} else if e.direction == "rtl" {
		p[1], p[3] = y, x
	}
	var fields []string
	for _, v := range p {
		fields = append(fields, num(norm(v))+unit)
	}
	return strings.Join(fields, " ")
}
func token(v float64) string { return strings.Replace(num(v), ".", "-", 1) }
func (e *element) columnClass() (string, string, string) {
	v, u := e.size()
	mobile := "100%"
	pad := ""
	group := e.Tag == "mj-group"
	unit := "px"
	if u == "%" {
		unit = "per"
	}
	gutterClass := ""
	if !group && e.gutter != "" {
		g := e.gapValue(u)
		n := float64(e.total)
		v = math.Max(0, norm(v-g*(n-1)/n))
		if u == "px" {
			g = math.Floor(g + 0.5)
			floor := math.Floor(v)
			extra := math.Round(n * (v - floor))
			v = floor
			if float64(e.index) < extra {
				v++
			}
		}
		gutterClass = fmt.Sprintf("mj-column-gutter-%d-%d-%s-%s", e.total, e.index+1, cmp.Or(map[string]string{"%": "per"}[u], u), token(norm(g)))
		if e.direction == "rtl" {
			gutterClass += "-rtl"
		}
		pad = e.spacing("%", true)
		if e.group {
			pad = e.spacing(u, false)
		}
	}
	key := token(v)
	if group {
		key = num(math.Trunc(v))
	}
	class := "mj-column-" + unit + "-" + key
	value := num(v) + u
	e.media.set(class, "{ width:"+value+" !important; max-width: "+value+"; }")
	if gutterClass != "" {
		if !e.group {
			e.media.set(gutterClass, "{ padding: "+e.spacing(u, false)+" !important; }")
		}
		class += " " + gutterClass
	}
	if e.a["mobileWidth"] == "mobileWidth" {
		mobile = value
		if u != "%" {
			mobile = num(norm(v/intVal(e.width)*100)) + "%"
		} else if e.gutter == "" {
			mobile = e.a["width"]
			if mobile == "" {
				if _, ok := e.a["width"]; ok {
					mobile = "NaN%"
				} else {
					mobile = num(math.Trunc(v)) + "%"
				}
			}
		}
	}
	class += " mj-outlook-group-fix"
	if s := e.a["css-class"]; s != "" {
		class += " " + s
	}
	return class, mobile, pad
}

func (e *element) column() string {
	a := e.a
	class, mobile, pad := e.columnClass()
	width := e.innerWidth()
	if e.Tag == "mj-group" {
		style := "font-size:0;line-height:0;text-align:left;display:inline-block;width:100%;" + a.style("direction vertical-align background-color")
		bg := a.as("background-color", "bgcolor")
		if a["background-color"] == "none" {
			bg = ""
		}
		children := e.children(width, func(c *element) string {
			return `
              <!--[if mso | IE]>
              <td` + attr("style", c.a.style("align vertical-align")+prop("width", e.groupChildWidth(c))) + ` >
              <![endif]-->
                ` + c.render() + `
              <!--[if mso | IE]>
              </td>
              <![endif]-->
          `
		})
		return `
      <div
        ` + attr("class", class) + attr("style", style) + `
      >
        <!--[if mso | IE]>
        <table` + bg + table + ` >
          <tr>
        <![endif]-->
          ` + children + `
        <!--[if mso | IE]>
          </tr>
          </table>
        <![endif]-->
      </div>
    `
	}
	style := "font-size:0px;text-align:left;" + a.style("direction") + "display:inline-block;" + a.style("vertical-align") + prop("width", mobile)
	if pad != "" {
		style += prop("padding", pad)
	}
	outer := a.style("background-color border border-bottom border-left border-radius border-right border-top vertical-align")
	separate := ""
	if a["border-radius"] != "" {
		outer += "border-collapse:separate;"
		separate = attr("style", "border-collapse:separate;")
	}
	ts := outer
	gutter := a.style(padding)
	if gutter != "" {
		ts = a.style("inner-background-color inner-border inner-border-bottom inner-border-left inner-border-radius inner-border-right inner-border-top")
	}
	if a["inner-border-radius"] != "" && !strings.Contains(ts, "border-collapse:") {
		ts += "border-collapse:separate;"
	}
	children := e.children(width, func(c *element) string {
		return `
              <tr>
                <td
                  ` + c.cell(false) + `
                >
                  ` + c.render() + `
                </td>
              </tr>
            `
	})
	content := `
      <table
        ` + table + attr("style", ts) + ` width="100%"
      >
        <tbody>
          ` + children + `
        </tbody>
      </table>
    `
	if gutter != "" {
		content = `
      <table
        ` + table + ` width="100%"` + separate + `
      >
        <tbody>
          <tr>
            <td ` + attr("style", outer+gutter) + `>
              ` + content + `
            </td>
          </tr>
        </tbody>
      </table>
    `
	}
	return `
      <div
        ` + attr("class", class) + attr("style", style) + `
      >
        ` + content + `
      </div>
    `
}
func (e *element) cell(hero bool) string {
	a := e.a
	at := a.attrs("align")
	style := ""
	if v, ok := a["container-background-color"]; ok {
		style = prop("background", v)
		if hero {
			at += attr("background", v)
		}
	}
	return at + a.attrs("css-class") + attr("style", style+"font-size:0px;"+a.style(padding)+"word-break:break-word;")
}

func groupPixel(n float64) string {
	if math.IsNaN(n) {
		return "NaNNaNpx"
	}
	return px(n)
}

func (e *element) groupChildWidth(c *element) string {
	if c.Tag == "mj-column" || c.Tag == "mj-group" {
		return groupPixel(math.Trunc(c.pixels()))
	}
	if w := c.a["width"]; w != "" {
		v, u := widthOf(w)
		if u == "%" {
			return "NaNpx"
		}
		return num(v) + u
	}
	return px(intVal(e.width) / float64(e.count))
}
