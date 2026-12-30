package postcss

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

func TestLite(t *testing.T) {
	f, err := os.Open("testdata/lite.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		count++
		var c struct{ CSS, Raw, Want, Error string }
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		tree, err := Parse(c.CSS)
		if err == nil && tree.String() != c.Raw {
			t.Errorf("case %d: CSS round trip = %q, want %q", count, tree.String(), c.Raw)
		}
		got, err := Minify(c.CSS, LiteOptions{})
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if got != c.Want || msg != c.Error {
			t.Errorf("case %d: got (%q,%q), want (%q,%q)", count, got, msg, c.Want, c.Error)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("empty fixture file")
	}
}

func TestSelectorListComment(t *testing.T) {
	got, err := Minify("ul,\n\n/* next selector */\n\nli { display: none; }", LiteOptions{})
	if err != nil || got != "ul, li{display:none}" {
		t.Fatalf("selector list: %q, %v", got, err)
	}
}
