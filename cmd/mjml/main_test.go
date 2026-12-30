package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "body"), []byte("<mj-raw>Welcome</mj-raw>"), 0600); err != nil {
		t.Fatal(err)
	}
	src := `<mjml><mj-body><mj-include path="body"/></mj-body></mjml>`
	var out bytes.Buffer
	if err := run([]string{"-include-root", dir, "-minify", "-"}, strings.NewReader(src), &out, io.Discard); err != nil || !strings.Contains(out.String(), "Welcome") {
		t.Fatal(err)
	}
	if err := run([]string{"-validate"}, strings.NewReader("<mjml><mj-body><unknown/></mj-body></mjml>"), io.Discard, io.Discard); err == nil {
		t.Fatal("validation")
	}
	other := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(other, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	if err := run([]string{"-include-root", dir}, strings.NewReader(strings.Replace(src, `"body"`, `"link"`, 1)), io.Discard, io.Discard); err == nil {
		t.Fatal("link outside include root")
	}
}
