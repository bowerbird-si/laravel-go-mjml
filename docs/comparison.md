# Comparison with MJML 5.4.1

The reference is the [official compiler](https://github.com/mjmlio/mjml/tree/v5.4.1). The Go implementation covers the 31 components in its default preset. The results below describe the inputs we ran. Other inputs can expose differences.

## Generated documents

From the repository root, run `bash tools/testdata/comparison/run.sh` with Go, Node.js, npm, Git and GNU sed. It installs the reference in a temporary directory, verifies the source revision, runs the suites and checks the generated documents. It exits unsuccessfully on a difference or an unexpected count. CI runs the Go tests, checked-in reference fixtures and fuzz seeds. The full Node comparison is a separate development check.

The generator uses seed 541. It gives each source a unique title, chooses a content case by index and uses a linear congruential generator for the other choices. Layouts include sections, grouped columns, wrappers, heroes and misplaced columns. Widths include pixels, percentages and invalid strings. Cases vary padding, direction, alignment, colors, background images, gutters, comments, unknown tags and unclosed content. The generator varies print support and comment retention, sets the diagnostic path and runs all three validation levels. Both implementations use a fixed source of random IDs during comparison. Production IDs vary.

Validity here means the reference returned HTML without diagnostics in soft mode. Each comparison checks every HTML byte, ordered line, tag and message fields when available, and the thrown error text. Counts are documents per level.

| Validation | Valid, exact | Invalid, exact | Differences |
| --- | ---: | ---: | ---: |
| Soft | 32,160 | 67,840 | 0 |
| Strict | 32,160 | 67,840 | 0 |
| Skip | 32,160 | 67,840 | 0 |

The [component inventory](https://github.com/bowerbird-si/laravel-go-mjml/blob/main/design/parity.toml) lists opening tag counts, declared attributes, default keys, generated attributes and every declared attribute absent from this generator. Counts include invalid positions. The generator uses 25 of the 31 preset components. It omits mj-breakpoint, mj-html-attributes, mj-font, mj-preview, mj-style and mj-accordion-title. It also omits mj-all, mj-selector, mj-html-attribute and mj-include. The other options in the inventory are outside this generator.

## Separate comparisons

| Input | Matched | Scope |
| --- | ---: | --- |
| Compiler tests | 100/100 calls | 91 upstream tests including includes, styles and formatting |
| Parser tests | 9/9 calls | Eight parser cases and one preprocessor case |
| Examples | 49/49 | 41 complete MJML blocks from the upstream Markdown and the eight parser sources at default settings |
| Attributes | 851/851 | Each preset component's declared attributes and css-class, with samples by type and enum |
| Combined options | 16/16 | Custom head, inheritance, image, table styles, HTML attributes, comments and formatting |

The comparison runs 100 of the 111 upstream tests in the compiler and parser packages. It excludes 11 tests that start the Node CLI, comprising six include flag tests, one multiple-root test and four watcher tests. Go CLI tests run separately. The compiler tests run through a recorder that adapts fixture files to a virtual namespace and supplies a Go equivalent of the custom head component. Parser assertions run in JavaScript. The Go comparison checks compilation after the upstream preprocessor expands its template. It does not compare the internal parser objects. The separate email template gallery had no verified redistribution licence and was excluded.

## Compatibility boundaries

- Go uses explicit options, per-call component registries and callbacks. It skips discovery and execution of .mjmlconfig, JavaScript plugins and skeleton files. A Go skeleton receives the rendered body. Tree output omits Node filesystem metadata. Supply attribute order for trees decoded from JSON.
- Include roots use virtual names. A loader or partial map enables includes. Missing files and loader failures return Go errors instead of a generated file error comment. Denied paths produce the reference comment unless the caller requests an error. Cycles report a virtual path. The Go compiler also enforces resource limits.
- CSS uses Cascadia and a Go implementation of the Juice cascade. Template delimiters are literal. JavaScript regular expressions and plugins are outside this API. CSS parsing handles declaration blocks. Nested at-rules, selectors outside Cascadia, quoted semicolons and malformed HTML can differ. The standalone Go mail inliner rejected both comparison samples with external font stylesheets.
- MJML delegates minification to htmlnano with cssnano and indentation to js-beautify. Go implements the default transformations and the switches in MinifyOptions. The legacy minifyCSS spelling and minifyCss map to MinifyCSS. Arbitrary plugin settings, JavaScript minification and custom CSS presets have no Go equivalent. Whitespace, unusual HTML and CSS values outside the fixtures can differ.
- The CLI accepts one file or stdin. Use an external watcher for rebuilds and a shell loop for batches. The Rust package uses a different compiler. Output and validation can differ between languages.
