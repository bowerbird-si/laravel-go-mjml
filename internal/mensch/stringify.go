// Adapted from Mensch 0.3.4 (MIT). See NOTICE.

package mensch

import "strings"

// Stringify formats CSS preserved in style tags with Juice's indentation.
func Stringify(nodes []Node, comments bool) string {
	var format func([]Node, int, bool) string
	format = func(items []Node, depth int, group bool) string {
		indent := strings.Repeat("  ", depth)
		var body []string
		for _, n := range items {
			if n.Type == "comment" {
				if comments {
					body = append(body, "/*"+n.Text+"*/\n")
				}
				continue
			}
			if depth != 0 && !group {
				if n.Type == "property" {
					label := ""
					if n.Name != "" {
						label = n.Name + ": "
					}
					v := n.Value
					if v == "" {
						v = "undefined"
					}
					body = append(body, indent+label+v+";")
				}
				continue
			}
			if !group {
				switch n.Type {
				case "charset", "import", "namespace":
					body = append(body, "@"+n.Type+" "+n.Value+";\n")
					continue
				case "property":
					continue
				}
			}
			isGroup := n.Type == "media" || n.Type == "keyframes" || n.Type == "supports" || n.Type == "document"
			label := indent + strings.Join(n.Selectors, ",\n")
			if n.Type != "rule" {
				label = "@" + n.Prefix + n.Type
				if group {
					label = indent + "@" + n.Type
				}
				if n.Name != "" {
					label += " " + n.Name
				}
			}
			children := n.Declarations
			if isGroup {
				children = n.Rules
			}
			inner := format(children, depth+1, isGroup)
			if inner != "" {
				inner = "\n" + inner
				if group || n.Type == "page" || n.Type == "rule" {
					inner += "\n"
				}
			}
			body = append(body, label+" {"+inner+indent+"}\n")
		}
		return strings.Join(body, "\n")
	}
	return trim(format(nodes, 0, false))
}
