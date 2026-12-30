// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"math"
)

func (e *element) hero() string {
	a := e.a
	widthStyle := func(key, value string) string {
		if e.index < 0 && value == "" {
			return ""
		}
		return prop(key, value)
	}
	w := px(floatVal(e.width) - (a.side("padding", "left") + a.side("padding", "right")))
	img := "border:0;"
	if h, ok := a["background-height"]; ok {
		img += prop("height", h)
	}
	img += "mso-position-horizontal:center;position:absolute;top:0;" + widthStyle("width", cmp.Or(a["background-width"], e.width)) + "z-index:-3;"
	url := a["background-url"]
	bg := a["background-color"]
	if url != "" {
		if bg != "" {
			bg += " "
		}
		bg += "url('" + url + "') no-repeat " + a["background-position"] + " / cover"
	}
	style := prop("background", bg) + a.style("background-position") + "background-repeat:no-repeat;" + a.style("border-radius padding padding-top padding-left padding-right padding-bottom vertical-align")
	content := e.heroContent(w)
	mode := ""
	if a["mode"] == "fluid-height" {
		ratio := math.Round(intVal(a["background-height"]) / intVal(a["background-width"]) * 100)
		magic := attr("style", "width:0.01%;padding-bottom:"+num(ratio)+"%;mso-padding-bottom-alt:0;")
		mode = `
          <td ` + magic + ` />
          <td ` + a.as("background-url", "background") + attr("style", style) + `>
            ` + content + `
          </td>
          <td ` + magic + ` />
        `
	} else {
		h := intVal(a["height"]) - a.side("padding", "top") - a.side("padding", "bottom")
		mode = `
          <td
            ` + a.as("background-url", "background") + attr("style", style+prop("height", px(h))) + attr("height", num(h)) + `
          >
            ` + content + `
          </td>
        `
	}
	return `
      <!--[if mso | IE]>
        <table
           align="center"` + table + attr("style", widthStyle("width", e.width)) + attr("width", num(intVal(e.width))) + `
        >
          <tr>
            <td  style="line-height:0;font-size:0;mso-line-height-rule:exactly;">
              <v:image
                ` + attr("style", img) + a.as("background-url", "src") + ` xmlns:v="urn:schemas-microsoft-com:vml"
              />
      <![endif]-->
      <div
        ` + a.attrs("align css-class") + attr("style", "margin:0 auto;"+widthStyle("max-width", e.width)) + `
      >
        <table
          ` + table + ` style="width:100%;"
        >
          <tbody>
            <tr
               style="vertical-align:top;"
            >
              ` + mode + `
            </tr>
          </tbody>
      </table>
    </div>
    <!--[if mso | IE]>
          </td>
        </tr>
      </table>
    <![endif]-->
    `
}
func (e *element) heroContent(w string) string {
	a := e.a
	bg := a.style("inner-background-color")
	pad := a.style("inner-padding inner-padding-top inner-padding-left inner-padding-right inner-padding-bottom")
	div := bg
	if v := a["align"]; v != "" {
		div += prop("float", v)
	}
	div += "margin:0px auto;" + a.style("width") + pad
	return `
      <!--[if mso | IE]>
        <table
          ` + a.attrs("align") + ` border="0" cellpadding="0" cellspacing="0"` + attr("style", prop("width", w)) + attr("width", num(intVal(w))) + `
        >
          <tr>
            <td ` + attr("style", bg+pad) + `>
      <![endif]-->
      <div
        ` + a.attrs("align") + ` class="mj-hero-content"` + attr("style", div) + `
      >
        <table
          ` + table + ` style="width:100%;margin:0px;"
        >
          <tbody>
            <tr>
              <td  style="" >
                <table
                  ` + table + ` style="width:100%;margin:0px;"
                >
                  <tbody>
                    ` + e.children(w, func(c *element) string {
		return `
                        <tr>
                          <td
                            ` + c.cell(true) + `
                          >
                            ` + c.render() + `
                          </td>
                        </tr>
                      `
	}) + `
                  </tbody>
                </table>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <!--[if mso | IE]>
            </td>
          </tr>
        </table>
      <![endif]-->
    `
}
