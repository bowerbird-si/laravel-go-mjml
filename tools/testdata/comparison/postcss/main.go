package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml/internal/postcss"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 128<<20)
	total, bad, fixtures, valid := 0, 0, 0, 0
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for sc.Scan() {
		var c struct{ File, CSS, Raw, Want, Error string }
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		total++
		if c.File != "" {
			fixtures++
		}
		sheet, err := postcss.Parse(c.CSS)
		var raw, got, msg string
		if err == nil {
			raw = sheet.String()
			got, err = postcss.Minify(c.CSS, postcss.LiteOptions{})
		}
		if err != nil {
			msg = err.Error()
		}
		if c.Error == "" {
			valid++
		}
		if msg != c.Error || got != c.Want || raw != c.Raw {
			bad++
			enc.Encode([]any{total, c.File, c.CSS, got, c.Want, msg, c.Error, raw, c.Raw})
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, total, "inputs,", fixtures, "fixtures,", valid, "valid,", bad, "different")
	if total == 0 || bad != 0 {
		os.Exit(1)
	}
}
