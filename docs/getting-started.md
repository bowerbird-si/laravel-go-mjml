# Getting started

This page shows how to add laravel-go-mjml to a project and where to go from there.

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-mjml
```

Then follow the quick start in the [README](https://github.com/bowerbird-si/laravel-go-mjml#quick-start).

Use Go 1.27 or newer. This example prints the root tag and diagnostic count.

```go
package main

import (
    "fmt"

    "github.com/bowerbird-si/laravel-go-mjml"
)

func main() {
    root, issues, err := mjml.Parse("<mjml><mj-body/></mjml>", mjml.Options{})
    if err != nil {
        panic(err)
    }
    fmt.Println(root.Tag, len(issues))
}
```

## Validation

Soft validation returns the tree and all diagnostics. Set `ValidationLevel` to `"strict"` to stop on validation errors or `"skip"` to omit validation. A parse error still stops all three modes.

Read [Security](security.md) before enabling includes.
