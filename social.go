// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"errors"
	"path"
	"strings"
)

func (e *element) social() string {
	a := e.a
	if e.Tag == "mj-social-element" {
		return e.socialElement()
	}
	if a["mode"] != "horizontal" {
		return `
      
      <table
        ` + table + ` style="margin:0px;"
      >
        <tbody>
          ` + e.children(e.width, nil) + `
        </tbody>
      </table>
    
    `
	}
	at := a.attrs("align") + table
	return `
      
     <!--[if mso | IE]>
      <table
        ` + at + `
      >
        <tr>
      <![endif]-->
      ` + e.children(e.width, func(c *element) string {
		return `
            <!--[if mso | IE]>
              <td>
            <![endif]-->
              <table
                ` + at + ` style="float:none;display:inline-table;"
              >
                <tbody>
                  ` + c.render() + `
                </tbody>
              </table>
            <!--[if mso | IE]>
              </td>
            <![endif]-->
          `
	}) + `
      <!--[if mso | IE]>
          </tr>
        </table>
      <![endif]-->
    
    `
}
func (e *element) socialElement() string {
	a := e.a
	name := a["name"]
	network := networks[strings.TrimSuffix(name, "-noshare")]
	src := network["src"]
	if origin := e.SocialIconOrigin; origin != "" && src != "" {
		if !webURL(origin) || strings.ContainsAny(origin, "\"<>?#") {
			e.err = errors.New("invalid social icon origin")
			return ""
		}
		src = strings.TrimRight(origin, "/") + "/" + path.Base(src)
	}
	href := a["href"]
	if pattern := network["share-url"]; href != "" && pattern != "" && !strings.HasSuffix(name, "-noshare") {
		href = strings.Replace(pattern, "[[URL]]", href, 1)
	}
	size := a["icon-size"]
	ts := ""
	if bg := cmp.Or(a["background-color"], network["background-color"]); bg != "" {
		ts = prop("background", bg)
	}
	ts += a.style("border-radius") + optionalProperty("width", size)
	ico := ""
	if v, ok := a["icon-padding"]; ok {
		ico = prop("padding", v)
	}
	ico += "font-size:0;" + optionalProperty("height", cmp.Or(a["icon-height"], size)) + "vertical-align:middle;" + optionalProperty("width", size)
	link, close := "", ""
	if href != "" {
		link = "<a " + attr("href", href) + a.attrs("rel target") + ">"
		close = "</a>"
	}
	img := a.attrs("alt title") + optional("src", cmp.Or(a["src"], src)) + attr("style", a.style("border border-radius")+"display:block;") + attr("width", num(intVal(size))) + optional("sizes", a["sizes"]) + optional("srcset", a["srcset"])
	icon := `
        <td ` + attr("style", a.style(padding+" vertical-align")) + `>
          <table
            ` + table + attr("style", ts) + `
          >
            <tbody>
              <tr>
                <td ` + attr("style", ico) + `>
                  ` + link + `
                    <img
                      ` + img + `
                    />
                  ` + close + `
                </td>
              </tr>
            </tbody>
          </table>
        </td>
      `
	text := ""
	if e.Content != "" {
		style := attr("style", a.style("color font-size font-weight font-style font-family line-height text-decoration"))
		link = "<span\n                    " + style + ">"
		close = "</span>"
		if href != "" {
			link = "<a\n                " + attr("href", href) + style + a.attrs("rel target") + ">"
			close = "</a>"
		}
		text = `
          <td ` + attr("style", "vertical-align:middle;padding:"+a["text-padding"]+";text-align:"+a["align"]+";") + `>
            ` + link + `
              ` + e.Content + `
            ` + close + `
          </td>
          `
	}
	text = "\n        " + text + "\n      "
	if a["icon-position"] != "left" {
		icon, text = text, icon
	}
	return "\n      <tr\n        " + a.attrs("css-class") + "\n      >\n        " + icon + " " + text + "\n      </tr>\n    "
}

func optionalProperty(k, v string) string {
	if v == "" {
		return ""
	}
	return prop(k, v)
}
