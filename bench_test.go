package mjml

import (
	"os"
	"strings"
	"testing"
)

func BenchmarkLargeReceipt(b *testing.B) {
	data, err := os.ReadFile("tools/testdata/comparison/bench/sample.mjml")
	if err != nil {
		b.Fatal(err)
	}
	input := string(data)
	section := input[strings.Index(input, "<mj-section>"):strings.Index(input, "</mj-body>")]
	source := strings.Replace(input, section, strings.Repeat(section, 100), 1)
	b.ReportAllocs()
	for b.Loop() {
		r, err := Compile(source, Options{})
		if err != nil || len(r.HTML) != 289302 {
			b.Fatal(err, len(r.HTML))
		}
	}
}
