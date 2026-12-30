// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand/v2"
	"strings"
)

func (e *element) passAttributes(c *element) {
	keys := ""
	c.family, c.accordionFamily = e.family, e.accordionFamily
	switch e.Tag {
	case "mj-accordion", "mj-accordion-element":
		keys = "border icon-align icon-width icon-height icon-position icon-wrapped-url icon-wrapped-alt icon-unwrapped-url icon-unwrapped-alt"
		if e.Tag == "mj-accordion" {
			c.accordionFamily = e.a["font-family"]
		} else {
			c.family = e.a["font-family"]
		}
	case "mj-navbar":
		c.a["navbarBaseUrl"] = e.a["base-url"]
	case "mj-social":
		keys = "border border-radius color font-family font-size font-weight font-style icon-size icon-height icon-padding text-padding line-height text-decoration"
		if v := e.a["inner-padding"]; v != "" {
			if _, ok := c.specified["padding"]; !ok {
				c.a["padding"] = v
			}
		}
	}
	for k := range strings.FieldsSeq(keys) {
		if _, ok := c.specified[k]; !ok {
			if v, ok := e.a[k]; ok {
				c.a[k] = v
			} else if e.Tag == "mj-accordion-element" {
				delete(c.a, k)
			}
		}
	}
}
func (e *element) accordion() string {
	a := e.a
	switch e.Tag {
	case "mj-accordion":
		e.styles.set(e.Tag, accordionCSS)
		style := "width:100%;border-collapse:collapse;" + a.style("border") + "border-bottom:none;" + a.style("font-family")
		return `
      <table
         cellspacing="0" cellpadding="0" class="mj-accordion"` + attr("style", style) + `
      >
        <tbody>
          ` + e.children(e.width, nil) + `
        </tbody>
      </table>
    `
	case "mj-accordion-element":
		children := e.children(e.width, nil)
		missing := func(tag string) string {
			d, ok := e.definition(tag)
			if !ok {
				return ""
			}
			c := &element{Node: &Node{Tag: tag}, renderer: e.renderer, a: maps.Clone(d.Defaults)}
			e.passAttributes(c)
			return c.accordion()
		}
		if e.child("mj-accordion-title") == nil {
			children = missing("mj-accordion-title") + "\n" + children
		}
		if e.child("mj-accordion-text") == nil {
			children += "\n" + missing("mj-accordion-text")
		}
		return `
      <tr
        ` + a.attrs("css-class") + `
      >
        <td ` + attr("style", "padding:0px;"+a.style("background-color")) + `>
          <label
             class="mj-accordion-element"` + attr("style", "font-size:13px;"+a.style("font-family")) + `
          >
            
    <!--[if !mso | IE]><!-->` + "\n    \n" + `              <input
                 class="mj-accordion-checkbox" type="checkbox" style="display:none;"
              />` + "\n            \n" + `    <!--<![endif]-->
  
            <div>
              ` + children + `
            </div>
          </label>
        </td>
      </tr>
    `
	}
	family := cmp.Or(e.family, e.accordionFamily)
	if _, ok := e.Attributes["font-family"]; ok {
		family = a["font-family"]
	}
	font := ""
	if _, specified := e.Attributes["font-family"]; family != "" || specified {
		font = prop("font-family", family)
	}
	bg := ""
	if v, ok := a["background-color"]; ok {
		bg = prop("background", v)
	}
	title := e.Tag == "mj-accordion-title"
	style := bg + a.style("font-size") + font + a.style("font-weight letter-spacing line-height color")
	div := `<div
         class="mj-accordion-content"
      >`
	if title {
		style = "width:100%;" + a.style("background-color color font-size") + font + a.style("font-weight")
		div = `<div  class="mj-accordion-title">`
	}
	style += a.style("padding padding-bottom padding-left padding-right padding-top")
	content := `
      <td
        ` + a.attrs("css-class") + attr("style", style) + `
      >
        ` + e.Content + `
      </td>
    `
	if title {
		ico := "padding:16px;" + bg + a.asStyle("icon-align", "vertical-align")
		img := func(k, cl string) string {
			return "\n        <img\n          " + a.as("icon-"+k+"-url", "src") + a.as("icon-"+k+"-alt", "alt") + attr("class", "mj-accordion-"+cl) + attr("style", "display:none;"+a.asStyle("icon-width", "width")+a.asStyle("icon-height", "height")) + "\n        />"
		}
		icons := `
    <!--[if !mso | IE]><!-->` + "\n    \n" + `      <td
         class="mj-accordion-ico"` + attr("style", ico) + "\n      >" + img("wrapped", "more") + img("unwrapped", "less") + "\n      </td>\n    \n    <!--<![endif]-->\n  "
		if a["icon-position"] == "right" {
			content += "\n" + icons
		} else {
			content = icons + "\n" + content
		}
	}
	ts := "width:100%;"
	if v, ok := a["border"]; ok {
		ts += prop("border-bottom", v)
	}
	return "\n      " + div + `
        <table
           cellspacing="0" cellpadding="0"` + attr("style", ts) + `
        >
          <tbody>
            <tr>
              ` + content + `
            </tr>
          </tbody>
        </table>
      </div>
    `
}

func (e *element) id() string {
	if e.NewID != nil {
		return e.NewID()
	}
	return fmt.Sprintf("%016x", rand.Uint64())
}
func (e *element) navbar() string {
	a := e.a
	if e.Tag == "mj-navbar-link" {
		pad := a.style("padding padding-top padding-left padding-right padding-bottom")
		style := "display:inline-block;" + a.style("color font-family font-size font-style font-weight letter-spacing line-height text-decoration text-transform") + pad
		class := "mj-link"
		if a["css-class"] != "" {
			class += " " + a["css-class"]
		}
		href := a.attrs("href")
		if base := a["navbarBaseUrl"]; base != "" {
			link, ok := a["href"]
			if !ok {
				link = "undefined"
			}
			href = attr("href", base+link)
		}
		return "\n        " + cond("\n          <td\n            "+attr("style", pad)+attr("class", suffix(a["css-class"]))+"\n          >\n        ") + `
        
      <a
        ` + attr("class", class) + href + a.attrs("rel target name") + attr("style", style) + `
      >
        ` + e.Content + `
      </a>
    
        ` + cond("\n          </td>\n        ") + "\n      "
	}
	e.styles.set(e.Tag, strings.ReplaceAll(navbarCSS, "{{breakpoint}}", lower(e.bp)))
	menu := ""
	if a["hamburger"] == "hamburger" {
		id := e.id()
		label := "display:block;cursor:pointer;mso-hide:all;-moz-user-select:none;user-select:none;"
		for k := range strings.FieldsSeq("color font-size font-family text-transform text-decoration line-height " + padding) {
			if v, ok := a["ico-"+k]; ok {
				label += prop(k, v)
			}
		}
		menu = `
      
    <!--[if !mso]><!--><input type="checkbox" id="` + id + `" class="mj-menu-checkbox" style="display:none !important; max-height:0; visibility:hidden;" /><!--<![endif]-->
  
      <div
         class="mj-menu-trigger" style="display:none;max-height:0px;max-width:0px;font-size:0px;overflow:hidden;"
      >
        <label
          ` + attr("for", id) + ` class="mj-menu-label"` + attr("style", label) + attr("align", a["ico-align"]) + `
        >
          <span
             class="mj-menu-icon-open" style="mso-hide:all;"
          >
            ` + a["ico-open"] + `
          </span>
          <span
             class="mj-menu-icon-close" style="display:none;mso-hide:all;"
          >
            ` + a["ico-close"] + `
          </span>
        </label>
      </div>
    `
	}
	return `
        ` + menu + `
        <div
           class="mj-inline-links" style=""
        >
        ` + cond(`<table role="presentation" border="0" cellpadding="0" cellspacing="0"`+a.attrs("align")+"><tr>") + "\n          " + e.children(e.width, nil) + "\n          " + cond("</tr></table>") + "\n        </div>\n    "
}
