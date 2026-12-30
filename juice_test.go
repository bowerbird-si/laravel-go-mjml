package mjml

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestJuiceReference(t *testing.T) {
	file := os.Getenv("MJML_JUICE_CASES")
	if file == "" {
		file = "testdata/juice.jsonl"
	}
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 32<<20)
	total, bad, fixtures := 0, 0, 0
	for sc.Scan() {
		var c struct {
			HTML, Want, Error, File, Selector string
			Spec                              [3]int
			Opt                               JuiceOptions
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		total++
		if c.File != "" {
			fixtures++
		}
		if c.Selector != "" {
			_, _, got, _ := juiceSelector(c.Selector)
			if got != c.Spec {
				bad++
				t.Errorf("%s: got %v, want %v", c.Selector, got, c.Spec)
			}
			continue
		}
		r := renderer{Options: Options{JuiceOptions: c.Opt, Limits: Limits{}.defaults()}, work: 96 << 20}
		got, err := r.rewrite(c.HTML, false)
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if got != c.Want || msg != c.Error {
			bad++
			if bad <= 500 {
				data, _ := json.Marshal([]any{total, c.File, got, c.Want, msg, c.Error})
				fmt.Println(string(data))
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d comparisons, %d upstream inputs, %d differences", total, fixtures, bad)
	if bad > 0 || total == 0 {
		t.Fail()
	}
}
