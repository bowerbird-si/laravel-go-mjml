// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"maps"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// Font maps a family to its stylesheet URL. Order determines import order.
type Font struct{ Name, URL string }

func isHeadComponent(tag string) bool {
	switch tag {
	case "mj-head", "mj-attributes", "mj-html-attributes", "mj-title", "mj-preview", "mj-breakpoint", "mj-font", "mj-style":
		return true
	}
	return false
}

func (r *renderer) header(root *Node) {
	if r.Fonts == nil {
		for _, name := range []string{"Open Sans", "Droid Sans", "Lato", "Roboto", "Ubuntu"} {
			r.fonts.set(name, "https://fonts.googleapis.com/css?family="+strings.ReplaceAll(name, " ", "+")+":300,400,500,700")
		}
	} else {
		for _, f := range r.Fonts {
			r.fonts.set(f.Name, f.URL)
		}
	}
	var before []string
	for _, c := range root.Children {
		if c.Tag == "mj-raw" && c.Attributes["position"] == "file-start" {
			before = append(before, c.Content)
		}
	}
	if len(before) > 0 {
		r.before = strings.Join(before, "\n") + "\n"
	}
	h := root.child("mj-head")
	if h == nil {
		return
	}
	r.inHead = true
	r.headChildren(h, true)
	r.inHead = false
}
func (r *renderer) headChildren(h *Node, outer bool) {
	first := len(r.raw)
	if !outer {
		defer func() { r.raw = r.raw[:first] }()
	}
	for _, n := range h.Children {
		if n.Tag == "mj-breakpoint" {
			if width, ok := n.Attributes["width"]; ok {
				r.bp = width
			}
		}
	}
	for _, n := range h.Children {
		if r.err != nil {
			return
		}
		a := n.Attributes
		if custom, _ := r.definition(n.Tag); custom.HeadStyle != nil {
			r.css = append(r.css, custom.HeadStyle(r.bp))
		}
		switch n.Tag {
		case "mj-html-attributes":
			for _, child := range n.Children {
				r.addSelector(child)
			}
		case "mj-title":
			r.title = n.Content
		case "mj-preview":
			r.preview = n.Content
		case "mj-breakpoint":
			if width, ok := a["width"]; ok {
				r.bp = width
			}
		case "mj-raw":
			r.raw = append(r.raw, jswhite.Trim(n.Content))
		case "mj-font":
			url, ok := a["href"]
			if !ok {
				url = "undefined"
			}
			name, present := a["name"]
			if !present {
				name = "undefined"
			}
			r.fonts.set(name, url)
		case "mj-style":
			if a["inline"] == "inline" || r.InlineStyles {
				r.inline = append(r.inline, n.Content)
			} else {
				r.css = append(r.css, n.Content)
			}
		case "mj-head":
			r.headChildren(n, false)
		case "mj-attributes":
			for _, child := range n.Children {
				dest, key := r.defaults, child.Tag
				if key == "mj-class" {
					dest, key = r.classes, child.Attributes["name"]
					if _, ok := child.Attributes["name"]; !ok {
						key = "undefined"
					}
					if r.inherited[key] == nil {
						r.inherited[key] = map[string]Attributes{}
					}
					for _, d := range child.Children {
						r.inherited[key][d.Tag] = d.Attributes
					}
				}
				if dest[key] == nil {
					dest[key] = Attributes{}
				}
				maps.Copy(dest[key], child.Attributes)
				if child.Tag == "mj-class" {
					delete(dest[key], "name")
				}
			}
		default:
			if !isHeadComponent(n.Tag) {
				if c := r.element(n, ""); c != nil {
					c.index = -1
					r.raw = append(r.raw, c.render())
				}
			}
		}
	}
}

func (r *renderer) mediaTags() string {
	if len(r.media.keys) == 0 {
		return ""
	}
	var rules []string
	groups := map[string][]string{}
	for _, k := range r.media.keys {
		v := r.media.values[k]
		if _, ok := groups[v]; !ok {
			rules = append(rules, v)
		}
		groups[v] = append(groups[v], "."+k)
	}
	var base, moz, owa []string
	for _, v := range rules {
		line := strings.Join(groups[v], ", ") + " " + v
		base = append(base, line)
		owa = append(owa, "[owa] "+line)
		moz = append(moz, ".moz-text-html "+strings.Join(groups[v], ", .moz-text-html ")+" "+v)
	}
	normal := strings.Join(base, "\n")
	printStyle, desktop := "", ""
	if r.PrinterSupport {
		printStyle = `<style type="text/css">
            @media only print {
              ` + normal + `
            }
          </style>`
	}
	if r.desktop {
		desktop = `<style type="text/css">` + "\n" + strings.Join(owa, "\n") + "\n</style>"
	}
	return `
    <style type="text/css">
      @media only screen and (min-width:` + r.bp + `) {
        ` + normal + `
      }
    </style>
    <style media="screen and (min-width:` + r.bp + `)">
      ` + strings.Join(moz, "\n") + `
    </style>
    ` + printStyle + `
    ` + desktop + `
  `
}

func (r *renderer) fontTags(content string) string {
	var links, imports []string
	var families strings.Builder
	// Only style fragments containing a family can trigger an import. Avoid
	// allocating a lower-case copy of the complete body and a slice of fields.
	_, quoted, _ := strings.Cut(content, `"`)
	for {
		chunk, rest, found := strings.Cut(quoted, `"`)
		if !found {
			break
		}
		quoted = rest
		for len(chunk) >= len("font-family:") {
			i := strings.IndexByte(chunk, ':')
			if i < 0 {
				break
			}
			if i >= 11 && strings.EqualFold(chunk[i-11:i], "font-family") {
				families.WriteString(strings.ToLower(chunk[i+1:]))
				families.WriteByte('\n')
				break
			}
			chunk = chunk[i+1:]
		}
	}
	for _, css := range r.inline {
		for _, v := range strings.FieldsFunc(strings.ToLower(css), func(c rune) bool { return c == ';' || c == '}' }) {
			if _, value, ok := strings.Cut(v, "font-family:"); ok {
				families.WriteString(value)
				families.WriteByte('\n')
			}
		}
	}
	for _, name := range r.fonts.keys {
		if !r.charge(families.Len() / 4) {
			return ""
		}
		if families.Len() == 0 || !strings.Contains(families.String(), strings.ToLower(name)) {
			continue
		}
		url := r.fonts.values[name]
		links = append(links, `<link href="`+url+`" rel="stylesheet" type="text/css">`)
		imports = append(imports, "@import url("+url+");")
	}
	if len(links) == 0 {
		return ""
	}
	return `
      <!--[if !mso]><!-->
        ` + strings.Join(links, "\n") + `
        <style type="text/css">
          ` + strings.Join(imports, "\n") + `
        </style>
      <!--<![endif]-->

    `
}
func styleTag(styles []string, prefix string) string {
	if len(styles) == 0 {
		return ""
	}
	return prefix + `
    <style type="text/css">
` + strings.Join(styles, "\n") + `
    </style>`
}

func (e *element) body() string {
	a := e.a
	style := attr("style", "word-spacing:normal;"+a.style("background-color"))
	preview := ""
	if e.preview != "" {
		preview = `
    <div style="display:none;font-size:1px;color:#ffffff;line-height:1px;max-height:0px;max-width:0px;opacity:0;overflow:hidden;">` + e.preview + `</div>
  `
	}
	return `
      <body ` + a.attrs("id css-class") + style + `>
        ` + preview + `
        <div
          ` + optional("aria-label", e.title) + ` aria-roledescription="email" role="article"` + attr("lang", e.lang) + attr("dir", e.dir) + style + `
        >
        ` + e.children(a["width"], nil) + `
      </div>
      </body>
    `
}
func (r *renderer) skeleton(content string) string {
	return r.before + `<!doctype html>
<html lang="` + r.lang + `" dir="` + r.dir + `" xmlns="http://www.w3.org/1999/xhtml" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
  <head>
    <title>` + r.title + `</title>
    <!--[if !mso]><!-->
    <meta http-equiv="X-UA-Compatible" content="IE=edge">
    <!--<![endif]-->
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style type="text/css">
      #outlook a { padding:0; }
      body { margin:0;padding:0;-webkit-text-size-adjust:100%;-ms-text-size-adjust:100%; }
      table, td { border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt; }
      img { border:0;height:auto;line-height:100%; outline:none;text-decoration:none;-ms-interpolation-mode:bicubic; }
      p { display:block;margin:13px 0; }
    </style>
    <!--[if mso]>
    <noscript>
    <xml>
    <o:OfficeDocumentSettings>
      <o:AllowPNG/>
      <o:PixelsPerInch>96</o:PixelsPerInch>
    </o:OfficeDocumentSettings>
    </xml>
    </noscript>
    <![endif]-->
    <!--[if lte mso 11]>
    <style type="text/css">
      .mj-outlook-group-fix { width:100% !important; }
    </style>
    <![endif]-->
    ` + r.fontTags(content) + `
    ` + r.mediaTags() + `
    ` + styleTag(append(r.individual, r.styles.list()...), "") + `
    ` + styleTag(r.css, " ") + `
    ` + strings.Join(r.raw, "\n") + `
  </head>
  ` + content + `
</html>
  `
}
