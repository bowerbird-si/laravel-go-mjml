package dom

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func TestReference(t *testing.T) {
	f, err := os.Open("testdata/roundtrip.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		var c struct {
			Source, Want string
			O            Options
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		root, err := Parse(c.Source, c.O, 1024)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Render(root, c.O, len(c.Want))
		if err != nil || got != c.Want {
			t.Errorf("%q: got %q (%v), want %q", c.Source, got, err, c.Want)
		}
		if c.Want != "" {
			if _, err := Render(root, c.O, len(c.Want)-1); !errors.Is(err, ErrLimit) {
				t.Errorf("output limit: got %v", err)
			}
		}
		count++
	}
	if sc.Err() != nil || count != 60 {
		t.Fatalf("read %d records: %v", count, sc.Err())
	}
}
func TestDepth(t *testing.T) {
	for _, limit := range []int{1, 2} {
		_, err := Parse("<div><span>", Options{}, limit)
		if errors.Is(err, ErrLimit) != (limit == 1) {
			t.Fatalf("depth %d: %v", limit, err)
		}
	}
}
