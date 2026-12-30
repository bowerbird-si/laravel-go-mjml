// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"errors"
	"math"
	"regexp"
)

func cond(s string) string { return "\n    <!--[if mso | IE]>\n    " + s + "\n    <![endif]-->\n  " }
func (e *element) text() string {
	a := e.a
	style := a.style("font-family font-size font-style font-weight letter-spacing line-height") + prop("text-align", a["align"]) + a.style("text-decoration text-transform color height")
	s := `
      <div
        ` + attr("style", style) + `
      >` + e.Content + `</div>
    `
	if h := a["height"]; h != "" {
		return "\n        " + cond(`
          <table role="presentation" border="0" cellpadding="0" cellspacing="0"><tr><td height="`+h+`" style="vertical-align:top;height:`+h+`;">
        `) + "\n        " + s + "\n        " + cond("\n          </td></tr></table>\n        ") + "\n      "
	}
	return s
}
func (e *element) button() string {
	a := e.a
	tag, target := "p", ""
	if a["href"] != "" {
		tag = "a"
		target = a.attrs("target")
	}
	width := ""
	if w := a["width"]; w != "" && widthUnit(w) == "px" {
		width = prop("width", px(intVal(w)-a.borderWidth("border", "left")-a.borderWidth("border", "right")-a.side("inner-padding", "left")-a.side("inner-padding", "right")))
	}
	color := a["background-color"]
	bg := attr("bgcolor", color)
	if color == "none" {
		bg = ""
	}
	ts := "border-collapse:separate;" + a.style("width") + "line-height:100%;"
	td := a.style("border border-bottom border-left border-radius border-right border-top") + "cursor:auto;" + a.style("font-style height") + prop("mso-padding-alt", a["inner-padding"]) + a.style("text-align") + prop("background", color)
	style := "display:inline-block;" + width + prop("background", color) + a.style("color font-family font-size font-style font-weight line-height letter-spacing") + "margin:0;" + a.style("text-decoration text-transform inner-padding") + "mso-padding-alt:0px;" + a.style("border-radius")
	return `
      <table
        ` + table + attr("style", ts) + `
      >
        <tbody>
          <tr>
            <td
               align="center"` + bg + ` role="presentation"` + attr("style", td) + attr("valign", a["vertical-align"]) + `
            >
              <` + tag + `
                ` + a.attrs("href name rel title") + attr("style", style) + target + `
              >
                ` + e.Content + `
              </` + tag + `>
            </td>
          </tr>
        </tbody>
      </table>
    `
}
func (e *element) divider() string {
	a := e.a
	margin := "0px auto"
	switch a["align"] {
	case "left":
		margin = "0px"
	case "right":
		margin = "0px 0px 0px auto"
	}
	style := "border-top:" + a["border-style"] + " " + a["border-width"] + " " + a["border-color"] + ";font-size:1px;margin:" + margin + ";"
	w := a["width"]
	available := intVal(e.width) - a.side("padding", "left") - a.side("padding", "right")
	if widthUnit(w) == "%" {
		w = px(available * (intVal(w) / 100))
	} else if widthUnit(w) != "px" {
		w = px(available)
	}
	return `
      <p
        ` + attr("style", style+a.style("width")) + `
      >
      </p>
      
      <!--[if mso | IE]>
        <table
          ` + a.attrs("align") + ` border="0" cellpadding="0" cellspacing="0"` + attr("style", style+prop("width", w)) + ` role="presentation"` + attr("width", w) + `
        >
          <tr>
            <td style="height:0;line-height:0;">
              &nbsp;
            </td>
          </tr>
        </table>
      <![endif]-->
    
    `
}

var notNumeric = regexp.MustCompile(`[^\d.]`)

func (e *element) tableContent() string {
	a := e.a
	style := a.style("color font-family font-size line-height table-layout width border")
	if floatVal(notNumeric.ReplaceAllString(a["cellspacing"], "")) > 0 {
		style += "border-collapse:separate;"
	}
	w := a["width"]
	if w != "auto" && widthUnit(w) != "%" {
		w = num(intVal(w))
	}
	return `
      <table
        ` + a.attrs("cellpadding cellspacing role") + attr("width", w) + ` border="0"` + attr("style", style) + `
      >
        ` + e.Content + `
      </table>
    `
}

var pixels = regexp.MustCompile(`\d+`)

func lower(bp string) string {
	if v := pixels.FindString(bp); v != "" {
		return px(parse(v) - 1)
	}
	return bp
}
func (e *element) image() string {
	a := e.a
	e.styles.set(e.Tag, `
    @media only screen and (max-width:`+lower(e.bp)+`) {
      table.mj-full-width-mobile { width: 100% !important; }
      td.mj-full-width-mobile { width: auto !important; }
    }
  `)
	w := e.box()
	if v := intVal(a["width"]); !math.IsNaN(v) && (v < w || math.IsNaN(w)) {
		w = v
	}
	if math.IsNaN(w) {
		if a["width"] == "" {
			w = math.Inf(1)
		} else {
			//lint:ignore ST1005 Keep the exact upstream diagnostic.
			e.err = errors.New("Cannot read properties of undefined (reading 'toString')")
			return ""
		}
	}
	style := a.style("border border-left border-right border-top border-bottom border-radius") + "display:block;outline:none;text-decoration:none;" + a.style("height max-height")
	ts, td := "", prop("width", px(w))
	if math.IsInf(w, 1) {
		td = prop("width", "NaNInfinity")
	}
	if a["full-width"] == "full-width" {
		style += "min-width:100%;width:100%;max-width:100%;"
		ts = "min-width:100%;max-width:100%;" + td
		td = ""
	} else {
		style += "width:100%;"
	}
	style += a.style("font-size")
	h := a["height"]
	if h != "" && h != "auto" {
		h = num(intVal(h))
	}
	img := `
      <img
        ` + a.attrs("alt src srcset sizes") + attr("style", style) + a.attrs("title") + attr("width", num(w)) + a.attrs("usemap") + optional("height", h) + `
      />
    `
	if a["href"] != "" {
		img = `
        <a
          ` + a.attrs("href target rel name title") + `
        >
          ` + img + `
        </a>
      `
	}
	class := ""
	if v := a["fluid-on-mobile"]; v != "" && v != "false" {
		class = attr("class", "mj-full-width-mobile")
	}
	return `
      <table
        ` + table + attr("style", ts+"border-collapse:collapse;border-spacing:0px;") + class + `
      >
        <tbody>
          <tr>
            <td ` + attr("style", td) + class + `>
              ` + img + `
            </td>
          </tr>
        </tbody>
      </table>
    `
}
