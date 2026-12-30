// Adapted from mjml-validator and mjml-core 5.4.1 (MIT).

package mjml

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// Diagnostic identifies a validation problem in the source.
type Diagnostic struct {
	Line    int    `json:"line"`
	Tag     string `json:"tagName"`
	Message string `json:"message"`
}

// ValidationError contains every diagnostic produced in strict mode.
type ValidationError struct {
	Issues   []Diagnostic
	Path     string
	comments map[int]bool
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	b.WriteString("ValidationError: \n ")
	path := e.Path
	if path == "" {
		path = "."
	}
	for i, d := range e.Issues {
		if i > 0 {
			b.WriteByte('\n')
		}
		file := path
		if e.comments[i] {
			file = "undefined"
		}
		fmt.Fprintf(&b, "Line %d of %s (%s) — %s", d.Line, file, d.Tag, d.Message)
	}
	return b.String()
}

func (o Options) validate(n *Node, out []Diagnostic, validation *ValidationError) []Diagnostic {
	add := func(n *Node, msg string) {
		if n.comment {
			if validation.comments == nil {
				validation.comments = map[int]bool{}
			}
			validation.comments[len(out)] = true
		}
		out = append(out, Diagnostic{n.Line, n.Tag, msg})
	}
	if n.includeIssue != "" {
		add(n, n.includeIssue)
	}
	c, known := o.definition(n.Tag)
	if n.Tag != "mjml" && known {
		var illegal []string
		for _, k := range n.Order {
			if c.Allowed[k] == "" && k != "css-class" && k != "mj-class" {
				illegal = append(illegal, k)
			}
		}
		if len(illegal) == 1 {
			add(n, "Attribute "+illegal[0]+" is illegal")
		} else if len(illegal) > 1 {
			add(n, "Attributes "+strings.Join(illegal, ", ")+" are illegal")
		}
		for _, ch := range n.Children {
			if def, ok := o.definition(ch.Tag); ok && ch.Tag != "mjml" && n.Tag != "mj-attributes" && !slices.Contains(def.Parents, n.Tag) {
				if !slices.Contains(def.Parents, "mj-attributes") {
					def.Parents = append(slices.Clone(def.Parents), "mj-attributes")
				}
				add(ch, ch.Tag+" cannot be used inside "+n.Tag+", only inside: "+strings.Join(def.Parents, ", "))
			}
		}
		for _, k := range n.Order {
			if why := invalid(c.Allowed[k], n.Attributes[k]); why != "" {
				add(n, "Attribute "+k+" has invalid value: "+n.Attributes[k]+" for type "+why)
			}
		}
	} else if !known {
		switch n.Tag {
		case "mjml", "mj-all", "mj-class", "mj-selector", "mj-html-attribute":
		default:
			add(n, "Element "+n.Tag+" doesn't exist or is not registered")
		}
	}
	for _, ch := range n.Children {
		out = o.validate(ch, out, validation)
	}
	return out
}

var colorPattern = regexp.MustCompile(`(?i)^#([0-9a-f]{3}){1,2}$|rgb\(\d{1,3},[` + jswhite.Class + `]?\d{1,3},[` + jswhite.Class + `]?\d{1,3}\)|rgba\(\d{1,3},[` + jswhite.Class + `]?\d{1,3},[` + jswhite.Class + `]?\d{1,3},[` + jswhite.Class + `]?\d(\.\d{1,3})?\)`)
var digit = regexp.MustCompile(`\d`)
var units = func() map[string]*regexp.Regexp {
	result := map[string]*regexp.Regexp{}
	for _, c := range preset {
		for _, t := range c.Allowed {
			if !strings.HasPrefix(t, "unit") || result[t] != nil {
				continue
			}
			values, count := parameters(t)
			digits := `[\d.,]+`
			if strings.HasPrefix(t, "unitWithNegative") {
				digits = `[-\d.,]+`
			}
			auto := ""
			if slices.Contains(values, "auto") {
				auto = "|auto"
				values = slices.DeleteFunc(values, func(s string) bool { return s == "auto" })
			}
			result[t] = regexp.MustCompile("^(((" + digits + ")(" + strings.Join(values, "|") + ")|0" + auto + ") ?){" + count + "}$")
		}
	}
	return result
}()

func parameters(t string) ([]string, string) {
	_, rest, _ := strings.Cut(t, "(")
	args, count, _ := strings.Cut(rest, ")")
	if count == "" {
		count = "1"
	}
	return strings.Split(args, ","), strings.Trim(count, "{}")
}

func invalid(t, v string) string {
	switch t {
	case "integer":
		if !digit.MatchString(v) {
			return "NInteger "
		}
	case "boolean":
		if v != "true" && v != "false" {
			return "Boolean "
		}
	case "color":
		if !colors[v] && !colorPattern.MatchString(v) {
			return "Color "
		}
	default:
		if strings.HasPrefix(t, "enum(") {
			choices, _ := parameters(t)
			if !slices.Contains(choices, v) {
				return "Enum, only accepts " + strings.Join(choices, ", ")
			}
		}
		if re := units[t]; re != nil && !re.MatchString(v) {
			values, count := parameters(t)
			return "Unit, only accepts (" + strings.Join(values, ", ") + ") units and " + strings.ReplaceAll(count, ",", " to ") + " value(s)"
		}
	}
	return ""
}
