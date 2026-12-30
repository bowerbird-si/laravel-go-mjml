// Feed reference records on stdin. Each record compares a complete DOM round trip.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"golang.org/x/net/html"
	"os"
	"slices"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 16<<20)
	total, bad := 0, 0
	counts := map[string]int{}
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	for sc.Scan() {
		var c struct {
			Source, Want, Suite string
			Tree                []string
			O                   dom.Options
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		total++
		counts[c.Suite]++
		root, err := dom.Parse(c.Source, c.O, 1024)
		if err != nil {
			panic(err)
		}
		got, err := dom.Render(root, c.O, 32<<20)
		if err != nil {
			panic(err)
		}
		if c.Tree != nil && !slices.Equal(tree(root), c.Tree) {
			bad++
			out.Encode([]any{total, c.Suite, c.O, c.Source, tree(root), c.Tree})
		} else if got != c.Want {
			bad++
			out.Encode([]any{total, c.Suite, c.O, c.Source, got, c.Want})
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, total, "inputs,", bad, "different", counts)
	if total == 0 || bad != 0 {
		os.Exit(1)
	}
}

func tree(root *html.Node) []string {
	var fields []string
	var walk func(*html.Node)
	walk = func(parent *html.Node) {
		for n := parent.FirstChild; n != nil; n = n.NextSibling {
			switch n.Type {
			case html.ElementNode:
				fields = append(fields, "open", n.Data)
				for _, a := range n.Attr {
					fields = append(fields, a.Key, a.Val)
				}
				fields = append(fields, "")
				walk(n)
				fields = append(fields, "close")
			case html.CommentNode:
				fields = append(fields, "comment", n.Data)
			case html.TextNode:
				fields = append(fields, "text", n.Data)
			case dom.Directive:
				fields = append(fields, "directive", n.Data)
			case dom.CDATA:
				fields = append(fields, "cdata", n.Data)
			}
		}
	}
	walk(root)
	return fields
}
