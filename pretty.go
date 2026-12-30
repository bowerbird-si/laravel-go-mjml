// Adapted from js-beautify's HTML printer and tag stack. See NOTICE.
package mjml

import (
	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"strings"
)

func inlineTag(s string) bool {
	return strings.Contains(s, "-") || strings.Contains(" a abbr area audio b bdi bdo br button canvas cite code data datalist del dfn em embed i iframe img input ins kbd keygen label map mark math meter noscript object output progress q ruby s samp select small span strong sub sup svg template textarea time u var video wbr text acronym big strike tt ", " "+s+" ")
}

// Keep quotes, unquoted values and whitespace inside quoted attributes intact.
func prettyTag(raw string) string {
	var b strings.Builder
	var quote byte
	space := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if quote != 0 {
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		if htmlSpace(c) {
			space = true
			continue
		}
		if c == 39 || c == '"' {
			quote = c
		}
		if c == '/' && i+2 == len(raw) {
			space = true
		}
		if space && c != '>' && c != '=' && !strings.HasSuffix(b.String(), "=") {
			b.WriteByte(' ')
		}
		b.WriteByte(c)
		space = false
	}
	return b.String()
}

func pretty(list []htmlPart, limit int) (string, error) {
	type frame struct {
		name  string
		depth int
		multi bool
	}
	var stack []frame
	var b strings.Builder
	depth := 0
	space, newline, text, prevInline, prevOpen := false, false, false, false, false
	prev := ""
	emit := func(v string) {
		if newline && b.Len() > 0 {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat("  ", depth))
		} else if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(v)
		newline = false
		space = false
	}
	pop := func(name, stop string) (frame, bool) {
		for i := len(stack) - 1; i >= 0; i-- {
			f := stack[i]
			if f.name == name {
				stack = stack[:i]
				depth = f.depth
				return f, true
			}
			if strings.Contains(stop, " "+f.name+" ") {
				break
			}
		}
		return frame{}, false
	}
	for _, p := range list {
		if b.Len() > limit {
			return "", ErrLimit
		}
		raw := p.raw
		n := p.node
		parent := ""
		if len(stack) > 0 {
			parent = stack[len(stack)-1].name
		}
		if parent == "pre" || parent == "textarea" {
			b.WriteString(raw)
			if p.closing && n != nil && n.Data == parent {
				pop(parent, "")
				prevOpen = false
				prev = parent
				prevInline = inlineTag(prev)
			}
			continue
		}
		comment := strings.HasPrefix(raw, "<!")
		closing := p.closing || strings.HasPrefix(raw, "</")
		if n == nil && !comment && !closing {
			if parent == "style" {
				formatted, err := prettyCSS(strings.TrimSpace(raw), depth, limit-b.Len())
				if err != nil {
					return "", err
				}
				b.WriteString(formatted)
				newline = true
				continue
			}
			v := strings.TrimSpace(raw)
			if v == "" {
				space = true
				newline = newline || !text && strings.Contains(raw, "\n")
				continue
			}
			if strings.HasPrefix(v, "{{") && strings.Contains(raw[:strings.Index(raw, v)], "\n") {
				newline = true
				if len(stack) > 0 && !inlineTag(parent) {
					stack[len(stack)-1].multi = true
				}
			}
			space = space || htmlSpace(raw[0])
			emit(ws.ReplaceAllString(v, " "))
			space = htmlSpace(raw[len(raw)-1])
			text = !strings.HasSuffix(v, "}}")
			if !text {
				prevInline = true
				prevOpen = false
				newline = strings.Contains(raw[strings.LastIndex(raw, v)+len(v):], "\n")
			}
			continue
		}
		name := ""
		if n != nil {
			name = n.Data
		} else if closing {
			name = strings.Trim(raw, "</> ")
		}
		in := inlineTag(name) || strings.HasPrefix(raw, "<!--")
		empty := p.self || comment
		if closing {
			f, found := pop(name, "")
			if found && f.multi || !in && !prevInline && !(prevOpen && prev == name) && !text {
				newline = true
			}
		} else if !empty {
			if name == "td" || name == "th" {
				const stops = " table thead tbody tfoot tr "
				if _, ok := pop("td", stops); ok {
					newline = true
				} else if _, ok := pop("th", stops); ok {
					newline = true
				}
			} else if name == "li" {
				if _, ok := pop("li", " ol ul menu "); ok {
					newline = true
				}
			} else if parent == "p" && dom.ImpliedClose("p", name) && (len(stack) < 2 || !strings.Contains(" a audio del ins map noscript video ", " "+stack[len(stack)-2].name+" ")) {
				pop("p", "")
				newline = true
			}
			if !in && (!text || name == "pre") {
				newline = true
			}
		} else if !in {
			newline = true
		}
		if (name == "head" || name == "body") && !closing || name == "html" && closing {
			b.WriteByte('\n')
			newline = true
		}
		if !closing && len(stack) > 0 && newline && !(in && inlineTag(parent)) {
			stack[len(stack)-1].multi = true
		}
		if !comment {
			raw = prettyTag(raw)
		}
		emit(raw)
		if !closing && !empty {
			stack = append(stack, frame{name, depth, false})
			if name != "html" {
				depth++
			}
		}
		text = false
		prevOpen = !closing && !empty
		prevInline = in
		prev = name
	}
	return b.String(), nil
}
