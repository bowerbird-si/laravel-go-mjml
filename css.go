package mjml

import (
	"fmt"
	"strings"
)

// Split only at the outermost braces. A conditional block stays in the
// stylesheet. Its contents cannot be applied to every email client.
func inlineRules(css string) []rule {
	var rules []rule
	start, body, depth := 0, 0, 0
	var selector string
	var quote byte
	for i := 0; i < len(css); i++ {
		c := css[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if quote == c {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		switch c {
		case ';':
			if depth == 0 {
				start = i + 1
			}
		case '{':
			if depth == 0 {
				selector = strings.TrimSpace(css[start:i])
				body = i + 1
			}
			depth++
		case '}':
			if depth == 0 {
				continue
			}
			depth--
			if depth != 0 {
				continue
			}
			start = i + 1
			if strings.HasPrefix(selector, "@") {
				// The reference parser stops reading after nested conditional at-rules.
				if strings.Contains(css[body:i], "@media") {
					return rules
				}
				continue
			}
			for _, sel := range selectors(selector) {
				rules = append(rules, rule{selector: sel, declarations: css[body:i]})
			}
		}
	}
	return rules
}

func declarationError(s string) error {
	for i, line := range strings.Split(s, "\n") {
		start := 0
		for j, c := range line {
			switch c {
			case '{':
				start = j + 1
			case ';', '}':
				v := strings.TrimSpace(line[start:j])
				if v != "" && !strings.ContainsAny(v, ":@") && !strings.HasPrefix(v, "/*") && strings.Contains(line[:start], "{") {
					return fmt.Errorf("<css input>:%d:%d: Unknown word %s", i+1, start+strings.Index(line[start:j], v)+1, strings.Fields(v)[0])
				}
				start = j + 1
			}
		}
	}
	return nil
}
