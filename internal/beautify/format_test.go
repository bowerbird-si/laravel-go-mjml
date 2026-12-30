package beautify

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

func TestFormat(t *testing.T) {
	for kind, format := range map[string]func(string, int) (string, error){"css": CSS, "html": HTML} {
		t.Run(kind, func(t *testing.T) {
			f, err := os.Open("testdata/" + kind + ".jsonl")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			count := 0
			for sc.Scan() {
				count++
				var c struct {
					Src, Want string
					Alt       *string
				}
				if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
					t.Fatal(err)
				}
				got, err := format(c.Src, 512<<10)
				if c.Alt != nil {
					c.Want = *c.Alt
				}
				if err != nil || got != c.Want {
					t.Errorf("case %d: got (%q,%v), want %q", count, got, err, c.Want)
				}
			}
			if err := sc.Err(); err != nil {
				t.Fatal(err)
			}
			if count == 0 {
				t.Fatal("empty fixture file")
			}
		})
	}
}

func TestOutputLimit(t *testing.T) {
	for _, src := range []string{"<section><p>text</p></section>", "<style>td{color:red}</style>", "<script>a\nb\nc\nd</script>"} {
		result, err := HTML(src, 1024)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := HTML(src, len(result)); err != nil || got != result {
			t.Errorf("exact limit: %q, %v", got, err)
		}
		if _, err := HTML(src, len(result)-1); err != ErrLimit {
			t.Errorf("expected limit error, got %v", err)
		}
	}
}
