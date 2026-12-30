// Adapted from htmlnano 3.3.1 (MIT). See NOTICE.

package htmlnano

import (
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
	"github.com/bowerbird-si/laravel-go-mjml/internal/postcss"
)

// htmlnano wraps style attributes in a rule so the stylesheet parser
// sees a declaration list. The lite preset can discard the entire rule.
func minifyCSS(css string, inline bool) (string, error) {
	if jswhite.Trim(css) == "" {
		return css, nil
	}
	if inline {
		css = "a{" + css + "}"
	}
	result, err := postcss.Minify(css, postcss.LiteOptions{})
	if err != nil {
		return "", err
	}
	if inline && len(result) >= 3 {
		result = result[2 : len(result)-1]
	}
	return result, nil
}
