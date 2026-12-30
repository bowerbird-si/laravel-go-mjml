package selector

import (
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
)

func TestDocumentOrder(t *testing.T) {
	root, err := dom.Parse("<main><p id='one'>A</p><p id='two'><b>B</b></p><p id='three'>C</p></main>", dom.Options{}, 100)
	if err != nil {
		t.Fatal(err)
	}
	index := Index(root)
	for query, want := range map[string]string{
		"p:nth-child(-n+2), p:first-child": "one two",
		"p:has(> b) + p":                   "three",
		"p:where(:contains(B),[id^=th])":   "two three",
		"p:first ~ p:eq(1)":                "three",
		"p:not(:has(b))":                   "one three",
		"p:hover:nth-child(bad)":           "invalid",
		"p:not(*)::after":                  "",
		"p:bad":                            "invalid",
	} {
		group, err := Parse(query, false)
		if err != nil {
			t.Fatal(err)
		}
		hits, err := index.Select(group)
		var ids []string
		for _, n := range hits {
			for _, a := range n.Attr {
				if a.Key == "id" {
					ids = append(ids, a.Val)
				}
			}
		}
		got := strings.Join(ids, " ")
		if err != nil {
			got = "invalid"
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", query, got, want)
		}
	}
}
