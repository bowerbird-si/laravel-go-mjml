// Run from the module root against the generated reference stream.
package main

import (
	"bufio"
	"encoding/json"
	"github.com/bowerbird-si/laravel-go-mjml"
	"os"
	"slices"
)

type outcome struct {
	HTML, Error string
	Errors      []mjml.Diagnostic
	SameHTML    bool
}
type counts struct{ Total, Exact, HTML, Diagnostics, Failures int }

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 32<<20)
	report := map[string]*counts{}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for i := 0; sc.Scan(); i++ {
		var c struct {
			Source   string
			Outcomes []outcome
			Options  struct {
				PrinterSupport, KeepComments bool
				ActualPath                   string
			}
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		validity := "valid"
		if c.Outcomes[0].Error != "" || len(c.Outcomes[0].Errors) > 0 {
			validity = "invalid"
		}
		for j, level := range []string{"soft", "strict", "skip"} {
			key := validity + "/" + level
			if report[key] == nil {
				report[key] = &counts{}
			}
			stats := report[key]
			stats.Total++
			ref := c.Outcomes[j]
			if ref.SameHTML {
				ref.HTML = c.Outcomes[0].HTML
			}
			o := mjml.Options{PrinterSupport: c.Options.PrinterSupport, ValidationLevel: level, DropComments: !c.Options.KeepComments, ActualPath: c.Options.ActualPath, NewID: func() string { return "4444444444444444" }}
			res, err := mjml.Compile(c.Source, o)
			msg := ""
			if err != nil {
				msg = err.Error()
			}
			same := true
			if msg != ref.Error {
				stats.Failures++
				same = false
			}
			if res.HTML != ref.HTML {
				stats.HTML++
				same = false
			}
			if (ref.Error == "" || len(ref.Errors) > 0) && !slices.Equal(res.Issues, ref.Errors) {
				stats.Diagnostics++
				same = false
			}
			if same {
				stats.Exact++
				continue
			}
			k := 0
			for k < min(len(res.HTML), len(ref.HTML)) && res.HTML[k] == ref.HTML[k] {
				k++
			}
			snip := func(s string) string { return s[max(0, k-24):min(len(s), k+65)] }
			if err := enc.Encode([]any{i, key, c.Source, snip(res.HTML), snip(ref.HTML), res.Issues, ref.Errors, msg, ref.Error}); err != nil {
				panic(err)
			}
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	if err := json.NewEncoder(os.Stderr).Encode(report); err != nil {
		panic(err)
	}
	total := 0
	for _, c := range report {
		total += c.Total
		if c.Total != c.Exact {
			os.Exit(1)
		}
	}
	if total != 300000 {
		os.Exit(1)
	}
}
