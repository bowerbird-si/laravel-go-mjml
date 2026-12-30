package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml"
	"github.com/bowerbird-si/laravel-go-mjml/internal/jswhite"
)

// The reference CLI accepts an input before the flags and separate boolean
// values. Keep the Go flag parser responsible for rejecting unknown options.
func normalizeArgs(args []string) []string {
	var out []string
	input := ""
	if len(args) > 0 && (!strings.HasPrefix(args[0], "-") || args[0] == "-") {
		input, args = args[0], args[1:]
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--config.allowIncludes", "--config.minify", "--config.beautify", "--config.keepComments", "--config.printerSupport":
			if i+1 < len(args) {
				if value, err := strconv.ParseBool(args[i+1]); err == nil {
					i++
					arg += "=" + strconv.FormatBool(value)
				}
			}
		}
		out = append(out, arg)
	}
	if input != "" {
		out = append(out, input)
	}
	return out
}

type includeConfig struct {
	allow            bool
	directory, extra string
}

func (cfg includeConfig) setup(o *mjml.Options) (func(), error) {
	base := cfg.directory
	if base == "" {
		base = filepath.Dir(o.ActualPath)
	}
	var dirs []string
	if strings.HasPrefix(jswhite.Trim(cfg.extra), "[") {
		if err := json.Unmarshal([]byte(cfg.extra), &dirs); err != nil {
			return nil, err
		}
	} else if cfg.extra != "" {
		dirs = []string{cfg.extra}
	}
	roots := map[string]*os.Root{}
	closeRoots := func() {
		for _, dir := range roots {
			_ = dir.Close()
		}
	}
	for i, dir := range append([]string{base}, dirs...) {
		abs, err := filepath.Abs(dir)
		if err != nil {
			closeRoots()
			return nil, err
		}
		key := strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(abs, filepath.VolumeName(abs))), "/")
		if key == "" {
			closeRoots()
			return nil, errors.New("include directory must be below the filesystem root")
		}
		if i == 0 {
			o.FilePath = key
		} else {
			o.IncludePath = append(o.IncludePath, key)
		}
		if _, ok := roots[key]; ok {
			continue
		}
		root, err := os.OpenRoot(abs)
		if err != nil {
			closeRoots()
			return nil, err
		}
		roots[key] = root
	}
	o.Loader = func(name string) (string, error) {
		best := ""
		for key := range roots {
			if len(key) > len(best) && strings.HasPrefix(name, key+"/") {
				best = key
			}
		}
		if best == "" {
			return "", fs.ErrPermission
		}
		file, err := roots[best].Open(filepath.FromSlash(name[len(best)+1:]))
		if err != nil {
			return "", err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("%s is not a regular file", name)
		}
		return read(file, o.Limits.MaxInput)
	}
	return closeRoots, nil
}
