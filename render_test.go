// Adapted from MJML 5.4.1 (MIT). See NOTICE.

package mjml

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestLayout(t *testing.T) { golden(t, "layout") }
func golden(t *testing.T, name string) {
	data, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ Source, HTML string }
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		got, err := Compile(c.Source, Options{NewID: func() string { return "4444444444444444" }})
		if err != nil {
			t.Fatal(err)
		}
		if got.HTML != c.HTML {
			j := 0
			for j < min(len(got.HTML), len(c.HTML)) && got.HTML[j] == c.HTML[j] {
				j++
			}
			t.Errorf("case %d byte %d\ngot  %q\nwant %q", i, j, got.HTML[max(0, j-30):min(j+90, len(got.HTML))], c.HTML[max(0, j-30):min(j+90, len(c.HTML))])
		}
	}
}
func TestOutputLimit(t *testing.T) {
	src := `<mjml><mj-body/></mjml>`
	res, err := Compile(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	o := Options{Limits: Limits{MaxOutput: len(res.HTML)}}
	if _, err = Compile(src, o); err != nil {
		t.Fatal(err)
	}
	o.Limits.MaxOutput--
	if _, err = Compile(src, o); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}
func FuzzCompile(f *testing.F) {
	f.Add("<mjml><mj-body><mj-section><mj-column/></mj-section></mj-body></mjml>")
	f.Fuzz(func(t *testing.T, s string) { _, _ = Compile(s, Options{}) })
}

func TestCustomComponent(t *testing.T) {
	o := Options{Components: map[string]Component{"headline": {
		Ending: true, Parents: []string{"mj-body"},
		Render: func(c Context) (string, error) {
			return "<h1>" + c.Node.Content + "</h1>", nil
		},
	}}}
	r, err := Compile("<mjml><mj-body><headline>News</headline></mj-body></mjml>", o)
	if err != nil || len(r.Issues) != 0 || !strings.Contains(r.HTML, "<h1>News</h1>") {
		t.Fatal(err, r.Issues)
	}
}
func TestContent(t *testing.T) { golden(t, "content") }
func TestHead(t *testing.T)    { golden(t, "head") }

func TestOutputModes(t *testing.T) {
	data, err := os.ReadFile("testdata/head.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ Source string }
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"minify", "beautify"} {
		want, err := os.ReadFile("testdata/" + mode + ".html")
		if err != nil {
			t.Fatal(err)
		}
		result, err := Compile(cases[3].Source, Options{Minify: mode == "minify", Beautify: true})
		if err != nil || result.HTML != string(want) {
			t.Fatalf("%s mismatch: %v", mode, err)
		}
	}
}

func TestTemplateExpressions(t *testing.T) {
	o := Options{SanitizeStyles: true, Minify: true}
	src := `<mjml><mj-body><mj-raw><div style="color: {{color}};">Hello</div></mj-raw></mj-body></mjml>`
	got, err := Compile(src, o)
	if err != nil || !strings.Contains(got.HTML, "color:{{color}}") {
		t.Fatal(err)
	}
	if _, err = Compile(strings.Replace(src, "}}", "", 1), o); err == nil {
		t.Fatal("unbalanced")
	}
}

func TestStrictMessage(t *testing.T) {
	_, err := Compile("<mjml><mj-body><unknown/></mj-body></mjml>", Options{ValidationLevel: "strict", ActualPath: "/input.mjml"})
	if err == nil || err.Error() != "ValidationError: \n Line 1 of /input.mjml (unknown) — Element unknown doesn't exist or is not registered" {
		t.Fatal(err)
	}
}

func FuzzFormatting(f *testing.F) {
	f.Add("p {color: red}", "<p>Text</p>")
	f.Fuzz(func(t *testing.T, css, content string) {
		src := `<mjml><mj-head><mj-style inline="inline">` + css + `</mj-style></mj-head><mj-body><mj-raw>` + content + `</mj-raw></mj-body></mjml>`
		_, _ = Compile(src, Options{Minify: true, SanitizeStyles: true})
	})
}

func TestUnnamedFont(t *testing.T) {
	r, err := Compile(`<mjml><mj-head><mj-font href="value"/></mj-head><mj-body/></mjml>`, Options{})
	if err != nil || strings.Contains(r.HTML, `href="value"`) {
		t.Fatal("unexpected stylesheet", err)
	}
}

func BenchmarkSections(b *testing.B) {
	for _, n := range []int{64, 128, 256} {
		source := "<mjml><mj-body>" + strings.Repeat("<mj-section><mj-column><mj-text>Text</mj-text></mj-column></mj-section>", n) + "</mj-body></mjml>"
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				if _, err := Compile(source, Options{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestPresetsAndRoots(t *testing.T) {
	src := `<mjml><mj-body><mj-include path="../shared/intro"/></mj-body></mjml>`
	o := Options{FailOnDeniedInclude: true, FilePath: "mail", Partials: map[string]string{"shared/intro": "<headline>Intro</headline>"}, Presets: []map[string]Component{{"headline": {Ending: true, Parents: []string{"mj-body"}, Render: func(c Context) (string, error) { return "<h1>" + c.Node.Content + "</h1>", nil }}}}}
	if _, err := Compile(src, o); !errors.Is(err, os.ErrInvalid) {
		t.Fatal(err)
	}
	o.IncludePath = []string{"shared"}
	got, err := Compile(src, o)
	if err != nil || len(got.Issues) > 0 || !strings.Contains(got.HTML, "<h1>Intro</h1>") {
		t.Fatal(err, got.Issues)
	}
	o.IgnoreIncludes = true
	got, err = Compile(src, o)
	if err != nil || strings.Contains(got.HTML, "Intro") {
		t.Fatal(err)
	}
}

func TestInlineExpressions(t *testing.T) {
	src := `<mjml><mj-head><mj-style inline="inline">p { color:red }</mj-style></mj-head><mj-body><mj-raw><p {% if x %} title="{{a > b}}" {% endif %}>x</p></mj-raw></mj-body></mjml>`
	r, err := Compile(src, Options{JuicePreserveTags: []Delimiters{{"{%", "%}"}}})
	if err != nil || !strings.Contains(r.HTML, `{% if x %} title="{{a > b}}" {% endif %}`) {
		t.Fatal(err, r.HTML)
	}
}

func TestTreeInput(t *testing.T) {
	src := `<mjml><mj-body><mj-raw>Welcome</mj-raw></mj-body></mjml>`
	want, err := Compile(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var root Node
	err = json.Unmarshal([]byte(`{"tagName":"mjml","children":[{"tagName":"mj-body","children":[{"tagName":"mj-raw","content":"Welcome"}]}]}`), &root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CompileTree(&root, Options{})
	if err != nil || got.HTML != want.HTML {
		t.Fatal(err)
	}
	root.Children = append(root.Children, &root)
	if _, err := CompileTree(&root, Options{}); err == nil {
		t.Fatal("cycle")
	}
}

func TestImageSerialization(t *testing.T) {
	src := `<mjml><mj-head><mj-style inline="inline">td {background-color:#fff}</mj-style></mj-head><mj-body><mj-section><mj-column><mj-image src="logo.png"/></mj-column></mj-section></mj-body></mjml>`
	got, err := Compile(src, Options{})
	if err != nil || !strings.Contains(got.HTML, `<img alt src="logo.png"`) || !strings.Contains(got.HTML, `align="center" bgcolor="#fff"`) {
		t.Fatal(err)
	}
}

func TestReferenceFormats(t *testing.T) {
	for _, name := range []string{"surface", "interactions", "endings", "formatting"} {
		t.Run(name, func(t *testing.T) { checkReferenceFormats(t, name) })
	}
}
func checkReferenceFormats(t *testing.T, name string) {
	data, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Source   string
		Partials map[string]string
		Options  struct {
			PrinterSupport, KeepComments, SanitizeStyles, AllowMixedSyntax bool
			ValidationLevel, ActualPath                                    string
			JuiceOptions                                                   JuiceOptions
			TemplateSyntax                                                 []Delimiters
			Fonts                                                          map[string]string
		}
		Outputs map[string]struct{ HTML, Error string }
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		opt := c.Options
		o := Options{Partials: c.Partials, PrinterSupport: opt.PrinterSupport, ValidationLevel: opt.ValidationLevel, ActualPath: opt.ActualPath, DropComments: !opt.KeepComments, JuiceOptions: opt.JuiceOptions, SanitizeStyles: opt.SanitizeStyles, AllowMixedSyntax: opt.AllowMixedSyntax, TemplateSyntax: opt.TemplateSyntax, NewID: func() string { return "4444444444444444" }}
		if opt.Fonts != nil {
			o.Fonts = []Font{}
			for k, v := range opt.Fonts {
				o.Fonts = append(o.Fonts, Font{k, v})
			}
		}
		for _, mode := range []string{"default", "beautify", "minify"} {
			want, ok := c.Outputs[mode]
			if !ok {
				t.Fatalf("case %d missing %s", i, mode)
			}
			o.Beautify = mode == "beautify"
			o.Minify = mode == "minify"
			got, err := Compile(c.Source, o)
			msg := ""
			if err != nil {
				msg = err.Error()
			}
			if msg != want.Error || got.HTML != want.HTML {
				t.Errorf("case %d %s mismatch, error %q", i, mode, msg)
			}
		}
	}
}
