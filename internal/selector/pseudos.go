// Adapted from css-select 5.2.2 and nth-check 2.1.1. See NOTICE.

package selector

import (
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

var aliases = map[string]string{
	"any-link": ":is(a, area, link)[href]",
	"link":     ":any-link:not(:visited)",
	"disabled": ":is(:is(button, input, select, textarea, optgroup, option)[disabled],optgroup[disabled] > option,fieldset[disabled]:not(fieldset[disabled] legend:first-of-type *))",
	"enabled":  ":not(:disabled)",
	"checked":  ":is(:is(input[type=radio], input[type=checkbox])[checked], option:selected)",
	"required": ":is(input, select, textarea)[required]",
	"optional": ":is(input, select, textarea):not([required])",
	"selected": "option:is([selected], select:not([multiple]):not(:has(> option[selected])) > :first-of-type)",
	"checkbox": "[type=checkbox]", "file": "[type=file]", "password": "[type=password]", "radio": "[type=radio]", "reset": "[type=reset]", "image": "[type=image]", "submit": "[type=submit]",
	"parent": ":not(:empty)", "header": ":is(h1, h2, h3, h4, h5, h6)", "button": ":is(button, input[type=button])", "input": ":is(input, textarea, select, button)", "text": "input:is(:not([type!='']), [type=text])",
}

func formula(s string) (int, int, bool) {
	s = strings.ToLower(jswhite.Trim(s))
	switch s {
	case "even":
		return 2, 0, true
	case "odd":
		return 2, 1, true
	}
	sign := func() int {
		if strings.HasPrefix(s, "-") {
			s = s[1:]
			return -1
		}
		s = strings.TrimPrefix(s, "+")
		return 1
	}
	number := func() (int, bool) {
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == 0 {
			return 0, false
		}
		n, _ := strconv.Atoi(s[:i])
		s = s[i:]
		return n, true
	}
	k := sign()
	n, ok := number()
	if len(s) == 0 {
		return 0, k * n, ok
	}
	if s[0] != 'n' {
		return 0, 0, false
	}
	if !ok {
		n = 1
	}
	a := k * n
	s = jswhite.Trim(s[1:])
	if s == "" {
		return a, 0, true
	}
	k = sign()
	s = jswhite.Trim(s)
	n, ok = number()
	return a, k * n, ok && s == ""
}

func (f filter) never() bool {
	if f.kind != ':' {
		return false
	}
	switch f.name {
	case "hover", "active", "visited":
		return true
	case "not":
		return len(f.sub) == 1 && len(f.sub[0]) == 1 && len(f.sub[0][0].filters) == 1 && f.sub[0][0].filters[0].kind == '*'
	}
	return false
}

func (f filter) procedure() int {
	switch f.kind {
	case '*':
		return 50
	case 't':
		return 30
	case '[':
		rank := 4
		switch f.op {
		case "":
			rank = 10
		case "=":
			rank = 8
			if f.name == "id" {
				rank = 9
			}
		case "!=":
			rank = 7
		case "^=", "$=":
			rank = 6
		case "*=":
			rank = 5
		}
		if f.insensitive {
			rank >>= 1
		}
		return rank
	}
	if f.name == "has" || f.name == "contains" {
		return 0
	}
	if f.sub != nil {
		rank := 50
		for _, path := range f.sub {
			for _, step := range path {
				if step.relation != 0 {
					return 0
				}
				for _, child := range step.filters {
					rank = min(rank, child.procedure())
				}
			}
		}
		return rank
	}
	if f.value != "" {
		return 2
	}
	return 3
}
