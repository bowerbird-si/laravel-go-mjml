package mjml

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestValidation(t *testing.T) {
	src := "<mjml><mj-body>\n" + `<mj-text foo="v" color="zz" width="1">hello</mj-text></mj-body></mjml>`
	data, err := os.ReadFile("testdata/issues.json")
	if err != nil {
		t.Fatal(err)
	}
	var want []Diagnostic
	if err = json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	for _, level := range []string{"", "soft", "strict", "skip"} {
		_, got, err := Parse(src, Options{ValidationLevel: level})
		if level == "skip" {
			if err != nil || len(got) != 0 {
				t.Fatal(got, err)
			}
			continue
		}
		if (level == "strict") != errors.As(err, new(*ValidationError)) || !reflect.DeepEqual(got, want) {
			t.Fatal(got, err)
		}
	}
}

func TestIncludes(t *testing.T) {
	src := `<mjml><mj-body><mj-include path="dir/a"/></mj-body></mjml>`
	o := Options{FailOnDeniedInclude: true, Partials: map[string]string{"dir/a": `<mj-include path="../style" type="css" css-inline="inline"/><mj-include path="b" type="html"/>`, "style": "p{}", "dir/b": "<b>hi</b>"}}
	root, _, err := Parse(src, o)
	if err != nil {
		t.Fatal(err)
	}
	if root.child("mj-body").child("mj-raw").Content != "<b>hi</b>" || root.child("mj-head").child("mj-style").Attributes["inline"] != "inline" {
		t.Fatal(root)
	}
	for _, name := range []string{"../../x", "%252e%252e/x", "/x", "C:/x", "\\x"} {
		_, _, err = Parse(strings.Replace(src, "dir/a", name, 1), o)
		if !errors.Is(err, fs.ErrInvalid) {
			t.Fatal(name, err)
		}
	}
	o.Partials["dir/a"] = `<mj-include path="a"/>`
	if _, _, err = Parse(src, o); err == nil {
		t.Fatal("cycle")
	}
}

func TestLimits(t *testing.T) {
	src := `<mjml><mj-body/></mjml>`
	for _, l := range []Limits{{MaxInput: len(src)}, {MaxDepth: 2}, {MaxElements: 2}, {MaxInput: -1}} {
		if _, _, err := Parse(src, Options{Limits: l}); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range []Limits{{MaxInput: len(src) - 1}, {MaxDepth: 1}, {MaxElements: 1}} {
		if _, _, err := Parse(src, Options{Limits: l}); !errors.Is(err, ErrLimit) {
			t.Fatal(err)
		}
	}
}

func TestLiteral(t *testing.T) {
	root, _, err := Parse(`<mjml><mj-body><!--x--><mj-text data-X="a&amp;b"> <b>ok</b><!--y--> </mj-text></mj-body></mjml>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	body := root.child("mj-body")
	n := body.child("mj-text")
	if body.Children[0].Content != "<!--x-->" || n.Content != "<b>ok</b><!--y-->" || n.Attributes["data-X"] != "a&amp;b" {
		t.Fatal(n)
	}
}

func FuzzParse(f *testing.F) {
	f.Add("<mjml><mj-body/></mjml>")
	f.Fuzz(func(t *testing.T, s string) { _, _, _ = Parse(s, Options{}) })
}

func TestIncludeBounds(t *testing.T) {
	const src = `<mjml><mj-body><mj-include path="a"/></mj-body></mjml>`
	o := Options{Partials: map[string]string{"a": `<mj-include path="b"/>`, "b": "<mj-section/>"}}
	for _, limits := range []Limits{{MaxIncludes: 1}, {MaxIncludeDepth: 1}} {
		o.Limits = limits
		if _, _, err := Parse(src, o); !errors.Is(err, ErrLimit) {
			t.Fatal(err)
		}
	}
	o.Limits = Limits{MaxIncludes: 2, MaxIncludeDepth: 2}
	if _, _, err := Parse(src, o); err != nil {
		t.Fatal(err)
	}
}

func TestPartialLimits(t *testing.T) {
	defaults := Limits{}.defaults()
	for _, one := range []Limits{{MaxInput: 1}, {MaxOutput: 1}, {MaxDepth: 1}, {MaxElements: 1}, {MaxIncludes: 1}, {MaxIncludeDepth: 1}} {
		got := one.defaults()
		for i := range reflect.TypeFor[Limits]().NumField() {
			want := reflect.ValueOf(defaults).Field(i).Int()
			if reflect.ValueOf(one).Field(i).Int() > 0 {
				want = 1
			}
			if reflect.ValueOf(got).Field(i).Int() != want {
				t.Fatal(got)
			}
		}
	}
}
func TestPartialBytes(t *testing.T) {
	src := `<mjml><mj-body><mj-include path="a"/></mj-body></mjml>`
	o := Options{Partials: map[string]string{"a": "<mj-section/>"}}
	o.Limits.MaxInput = len(src) + len(o.Partials["a"])
	if _, _, err := Parse(src, o); err != nil {
		t.Fatal(err)
	}
	o.Limits.MaxInput--
	if _, _, err := Parse(src, o); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}
func TestExpansionBudget(t *testing.T) {
	src := `<mjml><mj-head><mj-attributes><mj-class name="a" css-class="` + strings.Repeat("x", 8192) + `"/></mj-attributes></mj-head><mj-body><mj-section mj-class="` + strings.Repeat("a ", 1024) + `"/></mj-body></mjml>`
	if _, err := Compile(src, Options{Limits: Limits{MaxOutput: 32768}}); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}

func TestDeniedComment(t *testing.T) {
	r, err := Compile(`<mjml><mj-body><mj-include path="../x"/></mj-body></mjml>`, Options{ValidationLevel: "strict", Loader: func(string) (string, error) { t.Fatal("unexpected loader call"); return "", nil }})
	if err != nil || !strings.Contains(r.HTML, "<!-- mj-include denied -->") {
		t.Fatal(err)
	}
}

func TestMissingInclude(t *testing.T) {
	src := `<mjml><mj-body><mj-include path="footer.mjml"/></mj-body></mjml>`
	o := Options{FilePath: "mail", ActualPath: "/mail/index.mjml", Partials: map[string]string{}}
	for _, level := range []string{"soft", "strict", "skip"} {
		o.ValidationLevel = level
		r, err := Compile(src, o)
		if level == "strict" {
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatal(err)
			}
		} else if err != nil || !strings.Contains(r.HTML, "<!-- mj-include fails to read file : footer.mjml at /mail/footer.mjml -->") {
			t.Fatal(level, err)
		}
		if level == "skip" && len(r.Issues) > 0 || level != "skip" && (len(r.Issues) != 1 || r.Issues[0].Tag != "mj-raw") {
			t.Fatal(level, r.Issues)
		}
	}
}

func TestMJMLTokenizer(t *testing.T) {
	root, _, err := Parse("<mjml><mj-body><!--><frame><keygen><isindex><noscript><mj-text a/j b=/>Hi</mj-text></noscript><!----!>c", Options{})
	if err != nil {
		t.Fatal(err)
	}
	nodes := root.child("mj-body").Children
	if len(nodes) != 6 || nodes[0].Content != "<!---->" || nodes[5].Content != "<!----!>c-->" {
		t.Fatalf("unexpected children: %#v", nodes)
	}
	text := nodes[4].child("mj-text")
	if text == nil || text.Content != "Hi" || !reflect.DeepEqual(text.Attributes, Attributes{"a": "", "j": "", "b": "/"}) {
		t.Fatalf("nested text: %#v", text)
	}
}

func TestClosingTagLine(t *testing.T) {
	root, _, err := Parse("<mjml><mj-head></\r\nmj-head><mj-body/></mjml>", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if body := root.child("mj-body"); body == nil || body.Line != 2 {
		t.Fatalf("body after multiline close: %#v", body)
	}
}
