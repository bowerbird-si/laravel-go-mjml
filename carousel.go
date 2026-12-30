// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"cmp"
	"errors"
	"strconv"
	"strings"
)

func (e *element) carouselStyle(id string, n int) string {
	if n == 0 {
		return ""
	}
	var groups [8][]string
	prefix := ".mj-carousel-" + id
	for i := range n {
		index := strconv.Itoa(i + 1)
		before := strings.Repeat("+ * ", i)
		after := strings.Repeat("+ * ", n-i-1)
		radio := prefix + "-radio-" + index + ":checked " + after + "+ .mj-carousel-content .mj-carousel-"
		groups[0] = append(groups[0], prefix+"-radio:checked "+before+"+ .mj-carousel-content .mj-carousel-image")
		groups[1] = append(groups[1], radio+"image-"+index)
		groups[2] = append(groups[2], radio+"next-"+strconv.Itoa((i+1)%n+1))
		groups[3] = append(groups[3], radio+"previous-"+strconv.Itoa((i+n-1)%n+1))
		groups[4] = append(groups[4], radio+id+"-thumbnail-"+index)
		groups[5] = append(groups[5], radio+id+"-thumbnail\n          ")
		groups[6] = append(groups[6], prefix+"-thumbnail:hover "+after+"+ .mj-carousel-main .mj-carousel-image")
		groups[7] = append(groups[7], prefix+"-thumbnail-"+index+":hover "+after+"+ .mj-carousel-main .mj-carousel-image-"+index)
	}
	a := e.a
	w, ok := a["icon-width"]
	if !ok {
		w = "undefined"
	}
	return `
    .mj-carousel {
      -webkit-user-select: none;
      -moz-user-select: none;
      user-select: none;
    }

    .mj-carousel-` + id + `-icons-cell {
      display: table-cell !important;
      width: ` + w + ` !important;
    }

    .mj-carousel-radio,
    .mj-carousel-next,
    .mj-carousel-previous {
      display: none !important;
    }

    .mj-carousel-thumbnail,
    .mj-carousel-next,
    .mj-carousel-previous {
      touch-action: manipulation;
    }

    ` + strings.Join(groups[0], ",") + ` {
      display: none !important;
    }

    ` + strings.Join(groups[1], ",") + ` {
      display: block !important;
    }

    .mj-carousel-previous-icons,
    .mj-carousel-next-icons,
    ` + strings.Join(groups[2], ",") + `,
    ` + strings.Join(groups[3], ",") + ` {
      display: block !important;
    }

    ` + strings.Join(groups[4], ",") + ` {
      border-color: ` + a["tb-selected-border-color"] + ` !important;
    }

    ` + strings.Join(groups[5], ",") + ` {
      display: inline-block !important;
    }

    .mj-carousel-image img + div,
    .mj-carousel-thumbnail img + div {
      display: none !important;
    }

    ` + strings.Join(groups[6], ",") + ` {
      display: none !important;
    }

    .mj-carousel-thumbnail:hover {
      border-color: ` + a["tb-hover-border-color"] + ` !important;
    }

    ` + strings.Join(groups[7], ",") + ` {
      display: block !important;
    }
    

      .mj-carousel noinput { display:block !important; }
      .mj-carousel noinput .mj-carousel-image-1 { display: block !important;  }
      .mj-carousel noinput .mj-carousel-arrows,
      .mj-carousel noinput .mj-carousel-thumbnails { display: none !important; }

      [owa] .mj-carousel-thumbnail { display: none !important; }
      
      @media screen yahoo {
          .mj-carousel-` + id + `-icons-cell,
          .mj-carousel-previous-icons,
          .mj-carousel-next-icons {
              display: none !important;
          }

          .mj-carousel-` + id + `-radio-1:checked ` + strings.Repeat("+ *", n-1) + `+ .mj-carousel-content .mj-carousel-` + id + `-thumbnail-1 {
              border-color: transparent;
          }
      }
    `
}
func (e *element) carousel() string {
	a, id, n := e.a, e.id(), len(e.Children)
	// The sibling selectors alone occupy at least 16 bytes per pair.
	if n > 0 && (n > e.Limits.MaxOutput/16/n || n > 2048) {
		e.err = ErrLimit
		return ""
	}
	if !e.charge(n*n*16 + n*700) {
		return ""
	}
	css := e.carouselStyle(id, n)
	if len(css) > e.Limits.MaxOutput {
		e.err = ErrLimit
		return ""
	}
	if !e.charge(len(css)) {
		return ""
	}
	e.individual = append(e.individual, css)
	base := "mj-carousel-" + id
	var radios, thumbs, images strings.Builder
	fallback := ""
	for i, node := range e.Children {
		c := e.element(node, e.classesForChildren)
		if c == nil {
			continue
		}
		if c.Tag != "mj-carousel-image" {
			e.err = errors.New("component.renderRadio is not a function")
			return ""
		}
		b := c.a
		for _, key := range []string{"tb-border", "tb-border-radius", "border-radius"} {
			if _, ok := c.specified[key]; !ok {
				b[key] = a[key]
			}
		}
		index := strconv.Itoa(i + 1)
		radio := base + "-radio-" + index
		check, hide := "", "display:none;mso-hide:all;"
		if i == 0 {
			check = attr("checked", "checked")
			hide = ""
		}
		radios.WriteString("<input" + attr("class", "mj-carousel-radio "+base+"-radio "+radio) + check + ` type="radio"` + attr("name", "mj-carousel-radio-"+id) + attr("id", radio) + ` style="display:none;mso-hide:all;" />`)
		cls := b["css-class"]
		if v := a["thumbnails"]; v == "visible" || v == "supported" {
			display := "inline-block"
			if v == "supported" {
				display = "none"
			}
			w := cmp.Or(a["tb-width"], "110px")
			ts := "border:" + b["tb-border"] + ";border-radius:" + b["tb-border-radius"] + ";display:" + display + ";overflow:hidden;width:" + w + ";"
			class := "mj-carousel-thumbnail " + base + "-thumbnail " + base + "-thumbnail-" + index + " " + strings.ReplaceAll(suffix(cls), "-outlook", "-thumbnail")
			src := b.attrs("src")
			if thumbnail := b["thumbnails-src"]; thumbnail != "" {
				src = attr("src", thumbnail)
			}
			thumbs.WriteString("<a" + attr("style", ts) + attr("href", "#"+index) + b.attrs("target") + attr("class", class) + " ><label" + attr("for", radio) + `><img style="display:block;width:100%;height:auto;"` + src + b.attrs("alt") + attr("width", num(intVal(w))) + " /></label></a>")
		}
		style := "border-radius:" + b["border-radius"] + ";display:block;width:" + e.width + ";max-width:100%;height:auto;"
		img := "<img" + b.attrs("title src alt") + attr("style", style) + attr("width", num(intVal(e.width))) + ` border="0" />`
		if b["href"] != "" {
			img = "<a" + b.attrs("href rel") + ` target="_blank">` + img + "</a>"
		}
		div := "<div" + attr("class", "mj-carousel-image mj-carousel-image-"+index+" "+cls) + attr("style", hide) + " >" + img + "</div>"
		if i == 0 {
			fallback = "\n    <!--[if mso]>" + div + "<![endif]-->\n  "
		}
		images.WriteString(div)
		if images.Len()+thumbs.Len()+radios.Len() > e.Limits.MaxOutput {
			e.err = ErrLimit
			return ""
		}
	}
	if n > 0 && fallback == "" {
		fallback = "\n    <!--[if mso]><![endif]-->\n  "
	}
	iconStyle := ""
	if w, ok := a["icon-width"]; ok {
		iconStyle = prop("width", w)
	}
	controls := func(direction, src string) string {
		var labels strings.Builder
		for i := range n {
			j := strconv.Itoa(i + 1)
			class := "mj-carousel-" + direction
			labels.WriteString("<label" + attr("for", base+"-radio-"+j) + attr("class", class+" "+class+"-"+j) + " ><img" + attr("src", src) + attr("alt", direction) + attr("style", "display:block;"+iconStyle+"height:auto;") + attr("width", num(intVal(a["icon-width"]))) + " /></label>")
			if labels.Len() > e.Limits.MaxOutput {
				e.err = ErrLimit
				return ""
			}
		}
		return "<td" + attr("class", base+"-icons-cell") + ` style="font-size:0px;display:none;mso-hide:all;padding:0px;" ><div` + attr("class", "mj-carousel-"+direction+"-icons") + ` style="display:none;mso-hide:all;" >` + labels.String() + "</div></td>"
	}
	return `
      
    <!--[if !mso]><!--><div class="mj-carousel" >` + radios.String() + "<div" + attr("class", "mj-carousel-content "+base+"-content") + ` style="display:table;width:100%;table-layout:fixed;text-align:center;font-size:0px;" >` + thumbs.String() + `<table style="caption-side:top;display:table-caption;table-layout:fixed;width:100%;" border="0" cellpadding="0" cellspacing="0" width="100%" role="presentation" class="mj-carousel-main" ><tbody><tr>` + controls("previous", a["left-icon"]) + `<td style="padding:0px;" ><div class="mj-carousel-images" >` + images.String() + "</div></td>" + controls("next", a["right-icon"]) + "</tr></tbody></table></div></div><!--<![endif]-->\n  \n      " + fallback + "\n    "
}

// A carousel image can also be rendered independently in soft and skip mode.
func (e *element) carouselImage() string {
	a := e.a
	style := a.style("border-radius") + "display:block;" + optionalStyle("width", e.width) + "max-width:100%;height:auto;"
	image := "\n      <img\n        " + a.attrs("title src alt") + attr("style", style) + attr("width", num(intVal(e.width))) + " border=\"0\" />\n    "
	if a["href"] != "" {
		image = "<a " + a.attrs("href rel") + " target=\"_blank\">" + image + "</a>"
	}
	hide, index := "display:none;mso-hide:all;", strconv.Itoa(e.index+1)
	if e.index == 0 {
		hide = ""
	}
	if e.index < 0 {
		index = "NaN"
	}
	return "\n      <div\n        " + attr("class", "mj-carousel-image mj-carousel-image-"+index+" "+a["css-class"]) + attr("style", hide) + "\n      >\n        " + image + "\n      </div>\n    "
}
