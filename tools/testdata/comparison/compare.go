package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml"
	"os"
	"slices"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 32<<20)
	count, html, issues, fail, exact := 0, 0, 0, 0, 0
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for sc.Scan() {
		var c struct {
			Source, HTML, Error string
			Partials            map[string]string
			Base                string
			Allowed             []string
			Errors              []mjml.Diagnostic
			Options             struct {
				PrinterSupport                                     bool
				KeepComments                                       *bool
				ValidationLevel                                    string
				Minify, Beautify, SanitizeStyles, AllowMixedSyntax bool
				TemplateSyntax                                     []mjml.Delimiters
				MinifyOptions                                      mjml.MinifyOptions
			}
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			panic(err)
		}
		o := mjml.Options{Minify: c.Options.Minify, Beautify: c.Options.Beautify, SanitizeStyles: c.Options.SanitizeStyles, AllowMixedSyntax: c.Options.AllowMixedSyntax, TemplateSyntax: c.Options.TemplateSyntax, MinifyOptions: c.Options.MinifyOptions, PrinterSupport: c.Options.PrinterSupport, ValidationLevel: c.Options.ValidationLevel, DropComments: c.Options.KeepComments != nil && !*c.Options.KeepComments, NewID: func() string { return "4444444444444444" }}
		o.Partials = c.Partials
		o.FilePath = c.Base
		o.IncludePath = c.Allowed
		o.Components = map[string]mjml.Component{"mj-head-component-with-function-style": {Ending: true, HeadStyle: func(bp string) string {
			return "\n        @media only screen and (max-width:" + bp + ") {\n          h1 {\n            font-size: 20px;\n          }\n        }\n      "
		}}}
		res, err := mjml.Compile(c.Source, o)
		count++
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		same := true
		if msg != c.Error {
			fail++
			same = false
		}
		if res.HTML != c.HTML {
			html++
			same = false
		}
		if c.Error == "" && !slices.Equal(res.Issues, c.Errors) {
			issues++
			same = false
		}
		if same {
			exact++
			continue
		}
		i := 0
		for i < min(len(res.HTML), len(c.HTML)) && res.HTML[i] == c.HTML[i] {
			i++
		}
		snip := func(s string) string { return strings.TrimSpace(s[max(0, i-24):min(len(s), i+65)]) }
		enc.Encode([]any{count - 1, c.Source, snip(res.HTML), snip(c.HTML), res.Issues, c.Errors, msg, c.Error})
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stderr, count, "documents", exact, "exact", html, "HTML", issues, "diagnostics", fail, "failures")
	if count != exact || len(os.Args) != 2 || fmt.Sprint(count) != os.Args[1] {
		os.Exit(1)
	}
}
