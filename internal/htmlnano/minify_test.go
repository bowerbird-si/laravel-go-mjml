package htmlnano

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

func TestMinify(t *testing.T) {
	for _, name := range []string{"minify", "svg"} {
		t.Run(name, func(t *testing.T) { checkMinify(t, "testdata/"+name+".jsonl") })
	}
}

func checkMinify(t *testing.T, path string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		count++
		var c struct {
			HTML, Want, Error string
			Options
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		got, err := Minify(c.HTML, c.Options, 512, 32<<20)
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
