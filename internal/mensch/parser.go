// Adapted from Mensch 0.3.4 (MIT). See NOTICE.

package mensch

import "strings"

// Node holds one rule, at-rule, declaration or comment.
type Node struct {
	Type         string   `json:"type"`
	Name         string   `json:"name,omitempty"`
	Value        string   `json:"value,omitempty"`
	Text         string   `json:"text,omitempty"`
	Prefix       string   `json:"prefix,omitempty"`
	Selectors    []string `json:"selectors,omitempty"`
	Declarations []Node   `json:"declarations,omitempty"`
	Rules        []Node   `json:"rules,omitempty"`
	Position     Position `json:"position"`
}

// Parse preserves comments, source positions and declaration order.
func Parse(css string) []Node {
	tokens := lex(css)
	depth := 0
	var parse func(bool, int) []Node
	parse = func(decls bool, nesting int) []Node {
		var out []Node
		for len(tokens) > 0 {
			t := tokens[0]
			if decls && t.kind != "property" && t.kind != "comment" || !decls && nesting > 0 && depth == 0 {
				if t.kind == "end" {
					tokens = tokens[1:]
				}
				break
			}
			tokens = tokens[1:]
			n := Node{Type: t.kind, Name: t.name, Value: t.value, Prefix: t.prefix, Position: t.pos}
			switch t.kind {
			case "property", "charset", "import", "namespace":
			case "comment":
				n.Text = t.text
			case "selector":
				n.Type = "rule"
				n.Selectors = strings.Split(t.text, ",")
				for i, v := range n.Selectors {
					n.Selectors[i] = trim(v)
				}
				n.Declarations = parse(true, nesting+1)
			case "at-group-end":
				depth--
				continue
			case "font-face", "viewport", "page":
				depth++
				n.Declarations = parse(true, nesting+1)
			case "media", "keyframes", "supports", "document":
				depth++
				if nesting > 512 {
					return out
				}
				n.Rules = parse(false, nesting+1)
			default:
				continue
			}
			out = append(out, n)
		}
		return out
	}
	return parse(false, 0)
}
