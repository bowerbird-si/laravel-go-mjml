// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"regexp"
	"strings"
)

func (e *element) section() string {
	a := e.a
	full := a["full-width"] == "full-width"
	url, has := a["background-url"]
	color := a["background-color"]
	bg := optional("bgcolor", color)
	top, margin := "", ""
	if e.gap != "" {
		bg = ""
	}
	if e.hasGap {
		if e.index > 0 {
			top = prop("padding-top", e.gap)
			margin = prop("margin-top", e.gap)
		}
	}
	outlookWidth := e.width
	maxWidth := prop("max-width", e.width)
	if e.index < 0 {
		outlookWidth = "undefined"
		maxWidth = ""
	}
	before := `
      <!--[if mso | IE]>
      <table
         align="center" border="0" cellpadding="0" cellspacing="0"` + attr("class", suffix(a["css-class"])) + ` role="presentation"` + attr("style", prop("width", outlookWidth)+top) + attr("width", num(intVal(e.width))) + bg + `
      >
        <tr>
          <td style="line-height:0px;font-size:0px;mso-line-height-rule:exactly;">
      <![endif]-->
    `
	after := `
      <!--[if mso | IE]>
          </td>
        </tr>
      </table>
      <![endif]-->
    `
	inner, closeDiv, background := "", "", ""
	if _, ok := a["background-color"]; ok {
		background = prop("background", color) + prop("background-color", color)
	}
	x, y := a.position()
	if has {
		inner = `<div  style="line-height:0;font-size:0;">`
		closeDiv = "</div>"
		if url != "" {
			value := "url('" + url + "') " + x + " " + y + " / " + a["background-size"]
			if color != "" {
				value = color + " " + value
			}
			if repeat := a["background-repeat"]; repeat != "" {
				value += " " + repeat
			}
			background = prop("background", value) + prop("background-position", x+" "+y) + a.style("background-repeat background-size")
		}
	}
	divClass, tableBG, local := a.attrs("css-class"), a.as("background-url", "background"), background
	if full {
		divClass, tableBG, local = "", "", ""
	}
	div := local + "margin:0px auto;" + maxWidth + a.style("border-radius")
	ts := local + "width:100%;"
	if a["border-radius"] != "" {
		ts += "border-collapse:separate;"
		div += "overflow:hidden;"
	}
	td := a.style("border border-bottom border-left border-right border-top border-radius direction") + "font-size:0px;" + a.style("padding padding-bottom padding-left padding-right padding-top text-align")
	section := `
      <div ` + divClass + attr("style", div+margin) + `>
        ` + inner + `
        <table
           align="center"` + tableBG + table + attr("style", ts) + `
        >
          <tbody>
            <tr>
              <td
                ` + attr("style", td) + `
              >
                <!--[if mso | IE]>
                  <table role="presentation" border="0" cellpadding="0" cellspacing="0">
                <![endif]-->
                  ` + e.wrapped() + `
                <!--[if mso | IE]>
                  </table>
                <![endif]-->
              </td>
            </tr>
          </tbody>
        </table>
        ` + closeDiv + `
      </div>
    `
	if !full {
		if has {
			section = e.vml(section, x, y, false)
		}
		return "\n      " + before + "\n      " + section + "\n      " + after + "\n    "
	}
	content := "\n        " + before + "\n        " + section + "\n        " + after + "\n      "
	if has {
		content = e.vml(content, x, y, true)
	}
	return `
      <table
         align="center"` + a.attrs("css-class") + a.as("background-url", "background") + table + attr("style", background+"width:100%;") + `
      >
        <tbody>
          <tr>
            <td>
              ` + content + `
            </td>
          </tr>
        </tbody>
      </table>
    `
}

func (e *element) wrapped() string {
	wrapper := e.Tag == "mj-wrapper"
	items := e.children(px(e.box()), func(c *element) string {
		at := c.a.attrs("align") + attr("class", suffix(c.a["css-class"]))
		if wrapper {
			return `
          <!--[if mso | IE]>
            <tr>
              <td` + at + attr("width", e.width) + ` >
          <![endif]-->
            ` + c.render() + `
          <!--[if mso | IE]>
              </td>
            </tr>
          <![endif]-->
        `
		}
		return `
          <!--[if mso | IE]>
            <td` + at + attr("style", c.outlookStyle()) + ` >
          <![endif]-->
            ` + c.render() + `
          <!--[if mso | IE]>
            </td>
          <![endif]-->
    `
	})
	if wrapper {
		return "\n      " + items + "\n    "
	}
	return `
      <!--[if mso | IE]>
        <tr>
      <![endif]-->
      ` + items + `

      <!--[if mso | IE]>
        </tr>
      <![endif]-->
    `
}
func (a Attributes) position() (string, string) {
	p := strings.Split(a["background-position"], " ")
	x, y := "center", "top"
	if len(p) <= 2 {
		x, y = p[0], "center"
		if len(p) == 2 {
			y = p[1]
		}
		if x == "top" || x == "bottom" || x == "center" && (y == "left" || y == "right") {
			x, y = y, x
		}
	}
	return cmp.Or(a["background-position-x"], x), cmp.Or(a["background-position-y"], y)
}

var percent = regexp.MustCompile(`^\d+(\.\d+)?%$`)

func (e *element) vml(content, x, y string, full bool) string {
	a := e.a
	style := prop("width", e.width)
	if e.index < 0 {
		style = ""
	}
	if full {
		style = "mso-width-percent:1000;"
	}
	coord := func(s string, v float64) string {
		switch s {
		case "left", "top":
			v = 0
		case "center":
			v = .5
		case "right", "bottom":
			v = 1
		default:
			if percent.MatchString(s) {
				v = intVal(s) / 100
			}
		}
		if a["background-repeat"] != "repeat" {
			v = (v*100 - 50) / 100
		}
		return num(v)
	}
	pos := coord(x, .5) + ", " + coord(y, 0)
	kind, extra := "tile", ""
	if a["background-repeat"] == "no-repeat" {
		kind = "frame"
	}
	switch size := a["background-size"]; size {
	case "auto":
		kind = "tile"
		pos = "0.5, 0"
	case "cover":
		extra = ` size="1,1" aspect="atleast"`
	case "contain":
		extra = ` size="1,1" aspect="atmost"`
	default:
		extra = attr("size", strings.ReplaceAll(size, " ", ","))
		if !strings.Contains(size, " ") {
			extra += ` aspect="atmost"`
		}
	}
	return `
      <!--[if mso | IE]>
        <v:rect ` + attr("style", style) + ` xmlns:v="urn:schemas-microsoft-com:vml" fill="true" stroke="false">
        <v:fill ` + attr("origin", pos) + attr("position", pos) + attr("src", a["background-url"]) + a.as("background-color", "color") + attr("type", kind) + extra + ` />
        <v:textbox style="mso-fit-shape-to-text:true" inset="0,0,0,0">
      <![endif]-->
          ` + content + `
        <!--[if mso | IE]>
        </v:textbox>
      </v:rect>
    <![endif]-->
    `
}
