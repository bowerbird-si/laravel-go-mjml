package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/bowerbird-si/laravel-go-mjml"
	"os"
	"slices"
	"strings"
)

// A JavaScript object preserves insertion order. Do not iterate over a Go
// map when reconstructing the font list for the reference run.
type fontList []mjml.Font

func (fonts *fontList) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token == nil {
		return nil
	}
	if token != json.Delim('{') {
		return fmt.Errorf("expected a font object")
	}
	*fonts = fontList{}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var url string
		if err := dec.Decode(&url); err != nil {
			return err
		}
		*fonts = append(*fonts, mjml.Font{Name: key.(string), URL: url})
	}
	_, err = dec.Token()
	return err
}

type report struct{ Total, Exact, HTML, Diagnostics, Failures, ReferenceTypeErrors, ScriptOnly int }

func main() {
	scripts := 0
	reports := map[string]*report{}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 32<<20)
	count, html, issues, fail, exact := 0, 0, 0, 0, 0
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for sc.Scan() {
		var c struct {
			Source, HTML, Error, ScriptAlternative string
			Mode                                   string
			I                                      int
			Focus                                  []string
			Preprocess, Skeleton, Presets          bool
			Valid                                  *bool
			Partials                               map[string]string
			Base                                   string
			Allowed                                []string
			Errors                                 []mjml.Diagnostic
			Options                                struct {
				PrinterSupport bool
				Fonts          fontList
				ActualPath     string
				JuiceOptions   struct {
					mjml.JuiceOptions
					ApplyWidthAttributes, ApplyHeightAttributes, ApplyAttributesTableElements                        *bool
					ResolveCSSVariables, PreserveMediaQueries, PreserveFontFaces, PreserveKeyFrames, PreservePseudos *bool
				}
				JuicePreserveTags map[string]struct{ Start, End string }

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
		o.ActualPath = c.Options.ActualPath
		juice := c.Options.JuiceOptions
		o.JuiceOptions = juice.JuiceOptions
		o.JuiceOptions.DisableWidthAttributes = juice.ApplyWidthAttributes != nil && !*juice.ApplyWidthAttributes
		o.JuiceOptions.DisableHeightAttributes = juice.ApplyHeightAttributes != nil && !*juice.ApplyHeightAttributes
		o.JuiceOptions.DisableTableAttributes = juice.ApplyAttributesTableElements != nil && !*juice.ApplyAttributesTableElements
		o.JuiceOptions.DisableCSSVariables = juice.ResolveCSSVariables != nil && !*juice.ResolveCSSVariables
		o.JuiceOptions.DisablePreserveMediaQueries = juice.PreserveMediaQueries != nil && !*juice.PreserveMediaQueries
		o.JuiceOptions.DisablePreserveFontFaces = juice.PreserveFontFaces != nil && !*juice.PreserveFontFaces
		o.JuiceOptions.DisablePreserveKeyFrames = juice.PreserveKeyFrames != nil && !*juice.PreserveKeyFrames
		o.JuiceOptions.DisablePreservePseudos = juice.PreservePseudos != nil && !*juice.PreservePseudos
		for _, d := range c.Options.JuicePreserveTags {
			o.JuicePreserveTags = append(o.JuicePreserveTags, mjml.Delimiters{Prefix: d.Start, Suffix: d.End})
		}
		if c.Skeleton {
			o.Skeleton = func(s string) string { return "<main>" + s + "</main>" }
		}
		if c.Presets {
			o.Presets = []map[string]mjml.Component{{"mj-sample": {Ending: true, Parents: []string{"mj-body"}, Render: func(c mjml.Context) (string, error) { return "<span>" + c.Node.Content + "</span>", nil }}}}
		}
		if c.Preprocess {
			o.Preprocessors = []func(string) string{func(s string) string { return strings.Replace(s, "Case ", "Email ", 1) }}
		}
		o.Fonts = c.Options.Fonts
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
		group := c.Mode
		if c.Valid != nil {
			if *c.Valid {
				group += "/valid"
			} else {
				group += "/invalid"
			}
		}
		if reports[group] == nil {
			reports[group] = &report{}
		}
		stats := reports[group]
		stats.Total++
		if strings.HasPrefix(c.Error, "Cannot read properties of undefined (reading ") {
			stats.ReferenceTypeErrors++
		}
		same := true
		scriptOnly := res.HTML != c.HTML && c.ScriptAlternative != "" && res.HTML == c.ScriptAlternative
		if msg != c.Error {
			fail++
			stats.Failures++
			same = false
		}
		if res.HTML != c.HTML && !scriptOnly {
			html++
			stats.HTML++
			same = false
		}
		if (c.Error == "" || len(c.Errors) > 0) && !slices.Equal(res.Issues, c.Errors) {
			issues++
			stats.Diagnostics++
			same = false
		}
		if same && scriptOnly {
			stats.ScriptOnly++
			scripts++
			continue
		}
		if same {
			exact++
			stats.Exact++
			continue
		}
		i := 0
		for i < min(len(res.HTML), len(c.HTML)) && res.HTML[i] == c.HTML[i] {
			i++
		}
		snip := func(s string) string { return strings.TrimSpace(s[max(0, i-24):min(len(s), i+65)]) }
		if c.Mode != "" {
			enc.Encode([]any{c.I, c.Mode, c.Focus, snip(res.HTML), snip(c.HTML), res.Issues, c.Errors, msg, c.Error})
			continue
		}
		enc.Encode([]any{count - 1, c.Source, snip(res.HTML), snip(c.HTML), res.Issues, c.Errors, msg, c.Error})
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	if len(reports) > 1 {
		if err := json.NewEncoder(os.Stderr).Encode(reports); err != nil {
			panic(err)
		}
	}
	fmt.Fprintln(os.Stderr, count, "documents", exact, "exact", scripts, "script only", html, "HTML", issues, "diagnostics", fail, "failures")
	if count != exact+scripts || html != 0 || issues != 0 || fail != 0 || len(os.Args) != 2 || fmt.Sprint(count) != os.Args[1] {
		os.Exit(1)
	}
}
