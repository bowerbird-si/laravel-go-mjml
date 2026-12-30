package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml/internal/mensch"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 65536), 128<<20)
	total, bad, fixtures := 0, 0, 0
	for sc.Scan() {
		var c struct {
			Source, Printed string
			Want            []mensch.Node
			Fixture         bool
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		total++
		if c.Fixture {
			fixtures++
		}
		got := mensch.Parse(c.Source)
		if len(got) == 0 && len(c.Want) == 0 {
			continue
		}
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(c.Want)
		if !bytes.Equal(a, b) || mensch.Stringify(got, true) != c.Printed {
			bad++
			if bad < 500 {
				json.NewEncoder(os.Stdout).Encode([]any{total, c.Source, got, c.Want, mensch.Stringify(got, true), c.Printed})
			}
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
