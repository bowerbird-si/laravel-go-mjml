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

func TestReferenceIncludeOptions(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"templates", "shared"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	src := filepath.Join(dir, "templates", "mail.mjml")
	if err := os.WriteFile(src, []byte(`<mjml><mj-body><mj-include path="../shared/intro"/></mj-body></mjml>`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shared", "intro"), []byte("<mj-raw>Welcome</mj-raw>"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	args := []string{src, "-s", "--config.allowIncludes", "true", "--config.minify", "false"}
	var out, diagnostics bytes.Buffer
	if err := run(args, nil, &out, &diagnostics); err != nil || !strings.Contains(diagnostics.String(), "mail.mjml") || !strings.Contains(out.String(), "<!-- mj-include denied -->") {
		t.Fatal(err, diagnostics.String())
	}
	out.Reset()
	diagnostics.Reset()
	if err := run(append(args, "--config.includePath", `["shared"]`), nil, &out, &diagnostics); err != nil || diagnostics.Len() != 0 || !strings.Contains(out.String(), "Welcome") {
		t.Fatal(err, diagnostics.String())
	}
}

func TestVersionFlag(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-version"}, strings.NewReader(""), &out, &out); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got == "" || strings.HasPrefix(got, "v") {
		t.Fatalf("version = %q", got)
	}
}
