// Command mjml compiles email templates from a file or standard input.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml"
)

func read(r io.Reader, limit int) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return "", err
	}
	if len(data) > limit {
		return "", mjml.ErrLimit
	}
	return string(data), nil
}

// buildVersion is the module version Go recorded when it built the command.
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

func run(args []string, in io.Reader, out, diagnostics io.Writer) error {
	f := flag.NewFlagSet("mjml", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	var o mjml.Options
	var output, root string
	var cfg includeConfig
	var stdout bool
	keepComments := true
	f.BoolVar(&stdout, "s", false, "write to stdout")
	f.BoolVar(&cfg.allow, "config.allowIncludes", false, "resolve includes from the input directory")
	f.StringVar(&cfg.directory, "config.filePath", "", "template directory")
	f.StringVar(&cfg.extra, "config.includePath", "", "additional include directory or JSON array")
	f.BoolVar(&o.Minify, "config.minify", false, "minify HTML and CSS")
	f.BoolVar(&o.Beautify, "config.beautify", false, "indent HTML and CSS")
	f.BoolVar(&o.PrinterSupport, "config.printerSupport", false, "include print media rules")
	f.BoolVar(&keepComments, "config.keepComments", true, "retain comments")
	var validate, version, asJSON bool
	f.StringVar(&output, "o", "", "write HTML to a file")
	f.StringVar(&output, "output", "", "write HTML to a file")
	f.StringVar(&root, "include-root", "", "allow includes only beneath this directory")
	f.StringVar(&o.ValidationLevel, "validation-level", "soft", "soft, strict or skip")
	f.BoolVar(&o.Minify, "minify", false, "minify HTML and CSS")
	f.BoolVar(&o.Beautify, "beautify", false, "indent HTML and CSS")
	f.BoolVar(&o.PrinterSupport, "printer-support", false, "include print media rules")
	f.BoolVar(&o.DropComments, "no-comments", false, "discard ordinary comments")
	f.BoolVar(&o.SanitizeStyles, "sanitize-styles", false, "protect template expressions in CSS")
	f.BoolVar(&o.AllowMixedSyntax, "allow-mixed-syntax", false, "allow mixed template expressions")
	f.BoolVar(&validate, "validate", false, "report diagnostics without writing HTML")
	f.BoolVar(&asJSON, "json", false, "emit the parse tree and diagnostics as JSON")
	f.BoolVar(&version, "version", false, "print the compiler version")
	f.IntVar(&o.Limits.MaxInput, "max-input", 4<<20, "input byte limit")
	f.IntVar(&o.Limits.MaxOutput, "max-output", 32<<20, "HTML byte limit")
	args = normalizeArgs(args)
	if err := f.Parse(args); err != nil {
		return err
	}
	if version {
		_, err := fmt.Fprintln(out, buildVersion())
		return err
	}
	if f.NArg() > 1 {
		return errors.New("expected at most one input file")
	}
	if o.Limits.MaxInput <= 0 || o.Limits.MaxInput > 1<<30 || o.Limits.MaxOutput <= 0 {
		return errors.New("invalid byte limit")
	}
	switch o.ValidationLevel {
	case "soft", "strict", "skip":
	default:
		return errors.New("unknown validation level")
	}
	if f.NArg() == 1 && f.Arg(0) != "-" {
		file, err := os.Open(f.Arg(0))
		if err != nil {
			return err
		}
		defer file.Close()
		in = file
		o.ActualPath = file.Name()
	}
	o.DropComments = o.DropComments || !keepComments
	if stdout {
		output = "-"
	}
	if cfg.allow {
		if root != "" {
			return errors.New("choose one include configuration")
		}
		closeRoots, err := cfg.setup(&o)
		if err != nil {
			return err
		}
		defer closeRoots()
		o.OnDeniedInclude = func() {
			fmt.Fprintf(diagnostics, "%s: Some mj-include paths were denied because they are outside the allowed directories.\n", filepath.Base(o.ActualPath))
		}
	}
	if root != "" {
		o.FailOnDeniedInclude = true
		dir, err := os.OpenRoot(root)
		if err != nil {
			return err
		}
		defer dir.Close()
		o.Loader = func(name string) (string, error) {
			file, err := dir.Open(filepath.FromSlash(name))
			if err != nil {
				return "", err
			}
			defer file.Close()
			return read(file, o.Limits.MaxInput)
		}
	}
	src, err := read(in, o.Limits.MaxInput)
	if err != nil {
		return err
	}
	res, err := mjml.Compile(src, o)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(struct {
			Root   *mjml.Node
			Issues []mjml.Diagnostic
		}{res.Root, res.Issues})
	}
	for _, d := range res.Issues {
		if _, err = fmt.Fprintf(diagnostics, "line %d (%s) %s\n", d.Line, d.Tag, d.Message); err != nil {
			return err
		}
	}
	if validate {
		if len(res.Issues) > 0 {
			return errors.New("validation failed")
		}
		return nil
	}
	if output != "" && output != "-" {
		return os.WriteFile(output, []byte(res.HTML), 0600)
	}
	_, err = io.WriteString(out, res.HTML)
	return err
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
