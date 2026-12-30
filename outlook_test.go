package mjml

import (
	"regexp"
	"testing"
)

func TestOutlookWhitespace(t *testing.T) {
	blocks := regexp.MustCompile(`(?s)(<!--\[if\s[^\]]+]>)(.*?)(<!\[endif]-->)`)
	merge := regexp.MustCompile(`<!\[endif]-->\s*<!--\[if mso \| IE]>`)
	for _, raw := range []string{"<table> \n <tr>\n   <td> </td>\n  </tr> </table>", "<span>one\n  two</span>", "Some  text\n  here", "<!-->\n  <div>One  two</div>\n<!--", "<td>  x\ny   z </td>", "<p>\n   First\n  second\n</p>", "\n<p>Hi</p>\n"} {
		input := "Before<!--[if mso]>" + raw + "<![endif]-->\n  <!--[if mso | IE]>" + raw + "<![endif]-->After"
		want := blocks.ReplaceAllStringFunc(input, func(part string) string {
			m := blocks.FindStringSubmatch(part)
			return m[1] + spaces.ReplaceAllString(gapSpace.ReplaceAllString(m[2], "$1$2"), " ") + m[3]
		})
		if got := outlook(input); got != want {
			t.Errorf("%q got %q want %q", raw, got, want)
		}
		if mergeOutlook(input) != merge.ReplaceAllString(input, "") {
			t.Error(raw)
		}
	}
}
