package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml/internal/beautify"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 32<<20)
	total, bad, fixtures := 0, 0, 0
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	format := beautify.CSS
	if os.Args[1] == "html" {
		format = beautify.HTML
	}
	scripts, upstreamScripts := 0, 0
	for sc.Scan() {
		var c struct {
			Src, Want string
			Alt       *string
			Fixture   bool
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		total++
		if c.Fixture {
			fixtures++
		}
		got, err := format(c.Src, 32<<20)
		if err == nil && got != c.Want && c.Alt != nil {
			if got == *c.Alt {
				scripts++
				if c.Fixture {
					upstreamScripts++
				}
				continue
			}
			c.Want = *c.Alt
		}
		if got != c.Want || err != nil {
			bad++
			enc.Encode([]any{total, c.Fixture, c.Src, got, c.Want, err})
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, scripts, "script-only differences,", upstreamScripts, "upstream")
	fmt.Fprintln(os.Stderr, total, "inputs,", fixtures, "fixtures,", bad, "different")
	if total == 0 || bad != 0 {
		os.Exit(1)
	}
}
