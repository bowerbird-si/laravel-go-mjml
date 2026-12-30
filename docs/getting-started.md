# Getting started

This page shows how to add laravel-go-mjml to a project and where to go from there.

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-mjml
```

Then follow the quick start in the [README](https://github.com/bowerbird-si/laravel-go-mjml#quick-start).

Use Go 1.27 or newer. This example checks the rendered HTML and prints the diagnostic count.

```go
package main

import (
    "fmt"
    "strings"

    "github.com/bowerbird-si/laravel-go-mjml"
)

func main() {
    result, err := mjml.Compile(`<mjml><mj-body><mj-section><mj-column>
        <mj-text>Payment received</mj-text>
    </mj-column></mj-section></mj-body></mjml>`, mjml.Options{ValidationLevel: "strict"})
    if err != nil {
        panic(err)
    }
    fmt.Println(strings.Contains(result.HTML, "Payment received"), len(result.Issues))
}
```

## Validation

Soft validation returns the tree and all diagnostics. Set `ValidationLevel` to `"strict"` to stop on validation errors or `"skip"` to omit validation. A parse error still stops all three modes.

Read [Security](security.md) before enabling includes.
