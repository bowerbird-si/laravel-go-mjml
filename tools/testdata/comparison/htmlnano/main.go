package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml/internal/htmlnano"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 32<<20)
	total, bad, fixtures := 0, 0, 0
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for sc.Scan() {
		var c struct {
			File, HTML, Want, Error string
			htmlnano.Options
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		total++
		if c.File != "" {
			fixtures++
		}
		got, err := htmlnano.Minify(c.HTML, c.Options, 512, 32<<20)
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if got != c.Want || msg != c.Error {
			bad++
			enc.Encode([]any{total, c.File, c.HTML, got, c.Want, msg, c.Error})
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
