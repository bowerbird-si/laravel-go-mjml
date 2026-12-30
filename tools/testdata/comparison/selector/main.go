package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml/internal/dom"
	"github.com/bowerbird-si/laravel-go-mjml/internal/selector"
	"golang.org/x/net/html"
	"os"
	"slices"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 16<<20)
	total, bad, fixtures := 0, 0, 0
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for sc.Scan() {
		var c struct {
			File, Source, Selector string
			Invalid, XML           bool
			Want                   []int
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		total++
		if c.File != "" {
			fixtures++
		}
		g, err := selector.Parse(c.Selector, c.XML)
		var got []int
		if err == nil {
			root, e := dom.Parse(c.Source, dom.Options{XML: c.XML}, 1024)
			if e != nil {
				panic(e)
			}
			index := map[*html.Node]int{}
			for n := range root.Descendants() {
				if n.Type == html.ElementNode {
					index[n] = len(index)
				}
			}
			var matches []*html.Node
			matches, err = selector.Index(root).Select(g)
			for _, n := range matches {
				got = append(got, index[n])
			}
		}
		if (err != nil) != c.Invalid || !slices.Equal(got, c.Want) {
			bad++
			enc.Encode([]any{total, c.File, c.Selector, c.XML, err != nil, c.Invalid, got, c.Want})
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, total, "inputs,", fixtures, "fixtures,", bad, "different")
	if total == 0 || bad != 0 {
		os.Exit(1)
	}
}
