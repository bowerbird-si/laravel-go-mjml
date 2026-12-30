# laravel-go-mjml

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-mjml/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-mjml/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-mjml) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-mjml/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND BSD-2-Clause](https://img.shields.io/badge/licence-MIT%20AND%20BSD--2--Clause-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Render MJML email layouts and content in Go. Use head attributes, CSS inlining, minification and formatting. See the [compiler guide](docs/compiler.md) and [comparison with MJML 5.4.1](docs/comparison.md).

**Status:** alpha. The API may change before 1.0.

The compiler matched MJML 5.4.1 on 79,818 documents built from public test suites and 40,000 generated mail templates. The comparisons check HTML bytes, diagnostics and failure messages. The formatter also matched js-beautify on 107,899 JavaScript inputs, including template literals and formatter directives. See the [comparison report](docs/comparison.md) for the inputs, settings and compatibility limits.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-mjml
```

```go
package mjml_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-mjml"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	result, err := mjml.Compile(`<mjml><mj-body><mj-section><mj-column>
        <mj-text>Payment received</mj-text>
    </mj-column></mj-section></mj-body></mjml>`, mjml.Options{ValidationLevel: "strict"})
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(result.HTML, "Payment received"), len(result.Issues))
	// Output: true 0
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## Installation and configuration

The root package is framework-free. Import the [Laravel adapter](docs/mail.md) for mailables. See the [guide](https://github.com/bowerbird-si/laravel-go-mjml/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-mjml` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
45 tests · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-mjml`](https://github.com/bowerbird-si/laravel-rust-mjml): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Adapted from [MJML 5.4.1](https://github.com/mjmlio/mjml/tree/v5.4.1). See [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND BSD-2-Clause`. See the [MIT licence](LICENSE). See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for third-party licences.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
