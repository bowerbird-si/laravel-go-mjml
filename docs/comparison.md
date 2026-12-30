# Comparison with MJML 5.4.1

The reference is the [official compiler](https://github.com/mjmlio/mjml/tree/v5.4.1). The Go implementation covers the 31 components in its default preset. The results below describe the inputs we ran. Other inputs can expose differences.

## HTML and XML trees

Run `bash tools/testdata/comparison/dom/run.sh` from the module root. The script checks out pinned test sources, extracts literal inputs and options from the test files and asks the JavaScript libraries to parse and serialize each document. The Go comparison checks node types, nesting, names, ordered attribute pairs, text, comments, directives, CDATA and the serialized bytes. Set `GOLDEN=1` to refresh the 60 generated cases in the Go test suite.

| Reference inputs | Exact | Differences |
| --- | ---: | ---: |
| htmlparser2 7.2.0, 9.1.0 and 10.1.0 | 289 | 0 |
| domhandler 5.0.3 | 31 | 0 |
| dom-serializer 2.0.0 | 56 | 0 |
| entities 3.0.1, 4.5.0 and 7.0.1 in HTML and XML | 13,574 | 0 |
| Generated fragments, 100,000 per parser version | 300,000 | 0 |

Counts represent inputs and option combinations, including repeated inputs. They measure the tree and serialization operations used in MJML. The upstream test runners also exercise JavaScript APIs outside these operations.

| Excluded assertions | Reason |
| --- | --- |
| htmlparser2 custom tokenizer, API exports, callback errors, event indices, parser reset and pause | The compiler consumes complete strings and returns a tree without event callbacks or source offsets. |
| createDomStream, createDocumentStream, WritableStream chunk handling and fragmented Unicode | The document files run as complete strings. The Go API accepts UTF-8. |
| FeedHandler RSS, Atom and RDF objects | The XML files run as XML trees. MJML does not extract feed metadata. |
| domhandler snapshot formatting, clone methods, clone error, tagged TypeScript types and node indices | The comparison checks the original node tree. Go uses its own node types. |
| entities streaming, decoder offsets, error callbacks and chunk boundaries | The tokenizer consumes the complete input. |
| entities standalone encoder aliases, HTML5 named output and strict HTML decoder API | The comparison exercises the encodings and decoding modes used by the parser and serializer. |
| entities 4 and 7 lone surrogate in encodeHTML | An isolated UTF-16 surrogate cannot be represented in UTF-8. |

## CSS inlining and selector matching

Run each command from the module root. The scripts fetch pinned test sources into temporary directories and compare the Go results with the JavaScript libraries.

| Command under `tools/testdata/comparison/` | Upstream inputs | Generated inputs | Differences |
| --- | ---: | ---: | ---: |
| `bash mensch/run.sh` | 90 | 100,000 | 0 |
| `bash selector/run.sh` | 2,456 | 100,000 | 0 |
| `bash juice/run.sh` | 130 | 100,000 | 0 |

The Mensch 0.3.4 comparison checks parsed rules, positions, comments and printed CSS. The selector comparison checks rejection and ordered element indices in HTML and XML. It draws literal queries from css-what 6.2.2, css-select 5.2.2, cheerio-select 2.1.0 and nth-check 2.1.1. It uses the accompanying HTML when available and a shared document for standalone selectors. The Juice 11.1.1 comparison checks specificity, serialized HTML and errors. Counts include repeated inputs.

| Excluded assertions | Reason |
| --- | --- |
| Mensch exports, standalone token arrays and formatting settings outside Juice | The compiler consumes parsed rules and uses the Juice printer settings. |
| css-what token shapes, stringification and parser error wording | Cheerio consumes selector strings. Juice skips selectors that fail to compile. |
| css-select adapter hooks, custom pseudos, cache identity, function predicates and context arrays | MJML queries the document with string selectors. |
| cheerio-select filter and single-element APIs, JavaScript callbacks and dynamically constructed assertions | The comparison runs literal queries through document selection. |
| nth-check sequence generators and standalone numerical predicates | The comparison uses formulas in child selectors. |
| Juice CLI, TypeScript, object identity, prebuilt Cheerio objects and utility APIs | MJML calls the string API. |
| Juice file cases doctype, no_css, two_styles, remote_url and spaces_in_path | MJML does not call juiceFile. The juice-content cases run in memory without resource loading. |

## Stylesheet minification

Run `bash tools/testdata/comparison/postcss/run.sh` to compare PostCSS 8.5.35 and cssnano-preset-lite 4.0.6. The comparison checks the original parse and print round trip, minified CSS and error messages. It matched 261 upstream inputs and 100,000 generated inputs. Of the 100,261 inputs, 31,626 produced CSS and 68,635 produced matching errors. Set `GOLDEN=1` to refresh 58 generated regression cases.

The comparison uses postcss-parser-tests 8.10.0, literal inputs from the PostCSS parser, tokenizer, stringifier and node tests, and tests for the lite preset and its three plugins. The plugins discard comments, normalize whitespace and discard empty nodes. Embedded selector and value parsing run through those plugins.

| Excluded assertions | Reason |
| --- | --- |
| Source maps, filenames, code frames and browser builds | MJML passes a CSS string with no source filename. |
| JavaScript node constructors, custom stringifiers, mutations, proxies and plugin callbacks | The comparison runs the lite transformations on complete stylesheets. |
| Standalone token objects, AST snapshots and source offsets | The comparison observes printed CSS and error locations. |
| Other cssnano presets, custom plugin settings and nonliteral test inputs | The comparison uses the MJML lite preset and extractable input strings. |

## HTML minification

Run `bash tools/testdata/comparison/htmlnano/run.sh` to compare against htmlnano 3.3.1 with the options MJML passes. The comparison matched 136 upstream inputs and 100,000 generated inputs. It compares HTML bytes and error messages. Set `GOLDEN=1` to refresh 47 generated cases. The script also checks the attribute and SVG color tables against the pinned libraries.

The generator extracts string inputs from the 13 enabled module suites. It runs each through the combined MJML configuration, including the CSS lite preset. It varies whitespace, comment removal, CSS minification and empty attribute removal independently on generated inputs.

| Excluded assertions | Reason |
| --- | --- |
| CLI, configuration files, type checks, warnings, callbacks and plugin registration | MJML calls the in-memory processor with an options object. |
| Custom, mergeScripts, mergeStyles, minifyConditionalComments, minifyJs, minifyUrls, removeAttributeQuotes, removeEmptyElements, removeOptionalTags, removeRedundantAttributes, removeUnusedCss and sortAttributes | The MJML configuration disables these modules or supplies an identity function. |
| Other presets, custom processors, per-plugin settings and JavaScript object assertions | The same input strings run through the MJML configuration. |
| Independent CSSO configurations and plugins | SVG styles run in the SVG comparison below. |

## Embedded SVG

Run `bash tools/testdata/comparison/svgo/run.sh` to check the SVG optimizer. The script pins SVGO 4.1.0 at commit `5765cbe4e0a930dca648c6b81d335b1522cd7375` (MIT). It checks the element, attribute and default tables, then feeds 283 inputs from the default preset's plugin suites and 100,000 generated SVG fragments through htmlnano 3.3.1. All 100,283 comparisons matched. Set `GOLDEN=1` to refresh 32 generated inputs for Go tests.

The reference uses htmlnano's safe preset with multiple passes. It disables group collapsing and shape conversion to paths. The original fixture expectations use different plugin settings, so the comparison uses the input of each fixture and records the output of the combined preset. The compiler tests also place SVG in the head, raw content, text and table cells. These include undeclared namespaces and references to IDs outside the SVG. The measurements cover these inputs and settings. They do not establish equivalence for arbitrary geometry, styles or scripts.

## HTML, CSS and JavaScript formatting

Run `bash tools/testdata/comparison/beautify/run.sh` to compare against js-beautify 2.0.3. The generator collects distinct input strings from the HTML, CSS and JavaScript test suites at commit `20ff725dbe9fe28fbf779c3ef38efdd827cea995` (MIT). It passes each string through both formatters with the settings used by MJML. Set `GOLDEN=1` to refresh the smaller set of generated examples used by Go tests.

| Input | Exact | Total |
| --- | ---: | ---: |
| CSS suite | 1,013 | 1,013 |
| Generated CSS | 100,000 | 100,000 |
| HTML suite | 4,076 | 4,076 |
| Generated HTML | 100,000 | 100,000 |
| JavaScript suite | 7,899 | 7,899 |
| Generated JavaScript | 100,000 | 100,000 |

The Go HTML formatter passes embedded JavaScript, JSON and JSON-LD to the JavaScript formatter. Whole-document comparisons check the resulting bytes, ordered diagnostics and failure messages against an unmodified MJML compilation.

| Excluded assertions | Reason |
| --- | --- |
| Nondefault formatting options, alternate line endings selected through options and duplicate runs of a source string | MJML calls the formatters with one fixed option set. Source line endings remain part of the inputs. |
| Command line, editors, JavaScript option objects and Python implementation | The comparison exercises the in-memory HTML, CSS and JavaScript formatters used by MJML. |

## Component placement and public fixtures

The main comparison puts each of the 31 preset components inside every component, including itself and the head. All 2,883 combinations of parent, child and output mode matched. This includes errors raised by the renderer after soft validation.

Run `bash tools/testdata/comparison/corpus/run.sh` to test source fragments drawn from the MIT-licensed js-beautify 2.0.3, postcss-parser-tests 8.10.0 and SVGO 4.1.0 suites. The script pins the commits and keeps the source trees outside the module. Each input rotates to the next preset component and appears once in its content and once in its `css-class` attribute. JavaScript and CSS inputs use script and style elements in the content cases. The compiler runs all three output modes.

The first run matched 79,526 of 79,818 documents. Of the 292 differing documents, 226 had HTML differences, 69 had diagnostic differences and six had different failure messages. These counts overlap. After correcting CRLF handling in conditional comments, parsing of templated closing tags, paragraph boundaries, diagnostic line offsets and CSS formatter directives, all 79,818 matched.

The following counts group documents by the result returned by MJML. Valid means the compiler produced HTML without diagnostics in the selected mode. Other includes diagnostics and thrown errors. The mail generator sometimes skips validation.

| Input | Mode | Valid | Other | Differences |
| --- | --- | ---: | ---: | ---: |
| Public fixtures | Default | 19,170 | 7,436 | 0 |
| Public fixtures | Beautify | 19,170 | 7,436 | 0 |
| Public fixtures | Minify | 18,681 | 7,925 | 0 |
| Mail | Default | 2,311 | 4,357 | 0 |
| Mail | Beautify | 2,253 | 4,415 | 0 |
| Mail | Minify | 1,228 | 5,436 | 0 |
| Mail without scripts or BOMs | Default | 2,374 | 4,294 | 0 |
| Mail without scripts or BOMs | Beautify | 2,208 | 4,460 | 0 |
| Mail without scripts or BOMs | Minify | 1,284 | 5,380 | 0 |

Set `MAIL_VOCABULARY=1` on the main comparison command to include both 20,000-document mail batches. Each uses four seeds spaced 1,000,003 apart, starting at 712044511 and 383650912 respectively. The second generator removes scripts and byte order marks from the input before either compiler sees it. The first runs matched 19,956 and 19,951 documents. Both now match all 20,000.

The separate `edges.cjs` set covers 36 inputs, including unfinished markup, whitespace, standalone carousel images, template declarations, SVG, JavaScript and JSON. All 324 combinations of input, validation level and output mode matched.

## Tokenization and damaged documents

The parser uses htmlparser2 9 token boundaries with entity decoding disabled, case-sensitive attributes, CDATA text and explicit self-closing tags. The comparison command includes 603 checks in `tokenizer.cjs`. They cover all 31 components inside a head without a body, short comments, legacy HTML elements, attribute separators, closing tags and embedded JSON and SVG.

Set `MIXED_TAGS=1` on the main comparison command to generate three batches of 20,000 documents. Each batch uses four seeds starting at 651022013 and spaced 1000003 apart. The full vocabulary combines HTML, scripts, CSS, SVG and mail merge expressions. The simple variant omits selected legacy elements and unusual comment endings. The third variant makes one to four random edits to each full-vocabulary document.

Set `DAMAGED=1` on the public corpus command to run four more groups of 10,000 documents. Each document receives one to six edits, including deletion, duplication and changes to tag delimiters. Output modes rotate independently of validation levels so all nine combinations occur. The first run matched 39,997 of 40,000. Two diagnostic line numbers differed after whitespace inside closing tags. One CSS comment remained between selectors. All three matched after the fixes.

The table counts exact matches by output mode. Each cell gives the number without diagnostics followed by the number with diagnostics or a thrown error.

| Generator | Default | Beautified | Minified | Exact |
| --- | ---: | ---: | ---: | ---: |
| Full | 2,429 / 4,239 | 2,304 / 4,364 | 1,129 / 5,535 | 20,000 |
| Simple | 2,377 / 4,291 | 2,272 / 4,396 | 1,084 / 5,580 | 20,000 |
| Edited mail | 1,969 / 4,699 | 1,840 / 4,828 | 855 / 5,809 | 20,000 |
| Edited public fixtures | 5,896 / 7,438 | 5,881 / 7,452 | 5,845 / 7,488 | 40,000 |

Set `NEWSLETTERS=1` to compare 40,000 newsletter templates and 40,000 more with random edits. The templates include tracking snippets, mail merge tags, long lines, CSS colour functions and SVG effects. The seeds are in `tools/testdata/comparison/run.sh`. Regenerate the smaller regression set from the module root with `node tools/testdata/comparison/formatting.cjs > testdata/formatting.json` using MJML 5.4.1.

## Second HTML vocabulary

Set `VARIED_HTML=1` on the full comparison command to include `varied-html.cjs`. It changes the HTML elements, attribute values, selectors, CSS declarations and text. Four 5,000-document batches start at seed 777000111 with a step of 1000003. The table counts byte-for-byte matches.

| Output | Valid, exact / total | Other, exact / total |
| --- | ---: | ---: |
| Default | 2,504 / 2,504 | 4,164 / 4,164 |
| Beautify | 2,395 / 2,395 | 4,273 / 4,273 |
| Minify | 1,520 / 1,520 | 5,144 / 5,144 |

All 20,000 documents matched, including embedded JavaScript. The reference raised 695 TypeErrors, all matched as error strings. Ordered diagnostics and failure messages matched.

## Malformed HTML, SVG and mail merge tags

The full comparison command runs three additional sets against the official compiler.

- `endings.cjs` checks unfinished tags, comments, declarations, processing instructions and style placeholders. It covers nine MJML elements and table cells. All 207 inputs matched in default, minified and beautified output (621 comparisons).
- `svgo/documents.cjs` places 11 fragments in four positions with and without a namespace declaration. All 88 minified documents matched.
- `dispatch.cjs` builds an SVG element hierarchy from the pinned SVGO tables. It tests each element and its attributes, then adds global events and shorthand properties. It also exercises malformed HTML, entities and mail merge tags in text, attributes, URLs and styles. The first run matched all 5,967 documents. The expanded run matched 6,017 of 6,017 documents, covering 86 elements and 327 attribute names.

Set `MIXED_MAIL=1` for two further generators. Both combine SVG, malformed markup and mail merge expressions in a single document. They use separate sets of text, template tags and HTML fragments.

| Generator | Default | Beautified | Minified | Exact |
| --- | ---: | ---: | ---: | ---: |
| `observatory.cjs` | 6,667 | 6,666 | 6,667 | 20,000 / 20,000 |
| `festival.cjs` | 4,000 | 4,000 | 4,000 | 12,000 / 12,000 |

The first generator exposed five differences in SVG handling. After the fixes, the second generator matched on its first run. It renders each of 4,000 sources in all three modes.

## Semantic HTML vocabulary

Set `SEMANTIC=1` to run `semantic.cjs` with seeds 903017, 913019, 923021 and 933023. This generator takes a separate vocabulary from HTML grouping and text-level elements, CSS Text, Fonts, Writing Modes and Selectors. It varies elements such as figure, figcaption, ruby and time, language and date attributes, sibling and attribute selectors, CSS declarations, whitespace, wrappers and column counts.

The first run matched all 20,000 documents under strict validation. Default and beautified output each matched 6,668 of 6,668. Minified output matched 6,664 of 6,664. There were no diagnostics, failures or formatting differences.

## Varied inputs

An independent generator combines several attributes per component with random CSS rules, layout widths, nested HTML and malformed tags. Its first 600 cases exposed 288 differences in the previous implementation. Default output matched 152 of 200, beautified output matched 56 of 200 and minified output matched 104 of 200. These inputs are separate from the two fixed corpora below. Success on those corpora does not imply equivalence on arbitrary templates.

The comparison command also runs `varied.cjs` with seeds 7, 100007, 200007 and 300007. Each batch contains 5,000 inputs, rotating between default, beautified and minified output. The reference generator fixes the first 500 random draws in each call. Later draws use the runtime random source so that helpers can obtain distinct identifiers.

The current implementation matched all 20,000 comparisons. In this generator "valid" means the selected invocation returned HTML without diagnostics. A skipped validation step can therefore count as valid. The other column includes validation diagnostics and thrown errors. The last column is a subset of those other results.

| Output | Valid, exact | Other, exact | Reference TypeErrors, exact |
| --- | ---: | ---: | ---: |
| Default | 3,088 | 3,580 | 392 |
| Beautify | 3,077 | 3,591 | 378 |
| Minify | 1,876 | 4,788 | 382 |

All 1,152 internal JavaScript TypeErrors matched as error strings. For example, a matched inline rule with a bare property followed by a semicolon can cause Juice to read `indexOf` on an undefined property name. The same bare word at the closing brace is discarded. The comparison counts a matching failure separately from rendered HTML.

A fifth seed (8978791) matched 2,000 of 2,000 further inputs, including 108 TypeErrors. The separate `interactions.cjs` grid crossed five inline style sheets with five HTML fragments in all three modes. All 75 comparisons matched, including three TypeErrors. Rebuild the 15 CI cases from the comparison directory with the reference installed by piping `node interactions.cjs` into `node golden.cjs --interactions` and saving the result to `testdata/interactions.json` at the module root.

## Validation corpus

From the repository root, run `bash tools/testdata/comparison/run.sh` with Go, Node.js, npm, Git and GNU sed. It installs the reference in a temporary directory, verifies the source revision, runs the suites and checks the generated documents. It exits unsuccessfully on a difference or an unexpected count. CI runs the Go tests, checked-in reference fixtures and fuzz seeds. The full Node comparison is a separate development check.

The generator uses seed 541. It gives each source a unique title, chooses a content case by index and uses a linear congruential generator for the other choices. Layouts include sections, grouped columns, wrappers, heroes and misplaced columns. Widths include pixels, percentages and invalid strings. Cases vary padding, direction, alignment, colors, background images, gutters, comments, unknown tags and unclosed content. The generator varies print support and comment retention, sets the diagnostic path and runs all three validation levels. Both implementations use a fixed source of random IDs during comparison. Production IDs vary.

Validity here means the reference returned HTML without diagnostics in soft mode. Each comparison checks every HTML byte, ordered line, tag and message fields when available, and the thrown error text. Counts are documents per level.

| Validation | Valid, exact | Invalid, exact | Differences |
| --- | ---: | ---: | ---: |
| Soft | 32,160 | 67,840 | 0 |
| Strict | 32,160 | 67,840 | 0 |
| Skip | 32,160 | 67,840 | 0 |

The [component inventory](https://github.com/bowerbird-si/laravel-go-mjml/blob/main/design/parity.toml) lists opening tag counts, declared attributes, default keys, generated attributes and every declared attribute absent from this generator. Counts include invalid positions. This first generator uses 25 of the 31 preset components. It omits mj-breakpoint, mj-html-attributes, mj-font, mj-preview, mj-style and mj-accordion-title. It also omits mj-all, mj-selector, mj-html-attribute and mj-include. The other options in the inventory are outside this generator.

## Component and formatting corpus

Run `GALLERY=1 bash tools/testdata/comparison/surface.sh` for the second corpus and the local gallery comparison. Omit `GALLERY=1` to skip downloading the gallery. The scripts use an isolated temporary installation. The [coverage table](https://github.com/bowerbird-si/laravel-go-mjml/blob/main/design/surface.md) records each tag, declared attribute and allowed parent-child pair. The script regenerates the table and checks it against the committed copy.

Seed 5412026 selects values from the default preset's attribute types. Each document focuses on one declared attribute. Values include shorthand and full colors, zero, fractions, percentages, negative units, enum choices, empty strings and invalid input. Every fifth pass uses an invalid value or an unknown component. Sources include global, component and named class defaults, conditional comments, international text, entities and template delimiters. Every one of the 394 declared attributes occurs at least 254 times. All 88 parent-child pairs, including the expanded wildcard in mj-attributes, occur at least 394 times.

Each of the 100,394 sources runs through the default output path and both formatters. Validation rotates between soft, strict and skip. Classification uses reference diagnostics or failure before formatting, with a soft pass when validation is skipped. Each row counts the same sources. The three rows do not represent three separate input sets.

| Output | Valid, exact | Invalid, exact | Differences |
| --- | ---: | ---: | ---: |
| Default | 80,279 | 20,115 | 0 |
| Beautified | 80,279 | 20,115 | 0 |
| Minified | 80,279 | 20,115 | 0 |

Inline and head styles include media queries, nested conditionals, attribute selectors, pseudo-classes, multiple matching declarations, vendor prefixes, shorthand and invalid CSS. For example, an unclosed bold tag in a text block can gain a closing tag during minification. The comparison uses the reference result in each mode, including failures. The Go tests retain 30 reference outputs or errors from ten of these sources. The development script `golden.cjs` reads the reference stream and writes these cases.

## Separate comparisons

| Input | Matched | Scope |
| --- | ---: | --- |
| Compiler tests | 100/100 calls | 91 upstream tests including includes, styles and formatting |
| Parser tests | 9/9 calls | Eight parser cases and one preprocessor case |
| Examples | 49/49 | 41 complete MJML blocks from the upstream Markdown and the eight parser sources at default settings |
| Attributes | 851/851 | Each preset component's declared attributes and css-class, with samples by type and enum |
| Combined options | 16/16 | Custom head, inheritance, image, table styles, HTML attributes, comments and formatting |
| Settings | 69/69 | 23 settings and combinations in three output modes, including presets, preprocessors, inline CSS, custom fonts, delimiter pairs and a skeleton |
| Real templates | 87/87 | 29 templates in all three output modes |

The comparison runs 107 of the 111 upstream tests in the compiler and parser packages. Seven CLI tests run first against Node and then against the Go binary with the same arguments and assertions. Four tests of watch mode are excluded. The compiler tests run through a recorder that adapts fixture files to a virtual namespace and supplies a Go equivalent of the custom head component. Parser assertions run in JavaScript. The Go comparison checks compilation after the upstream preprocessor expands its template. It does not compare the internal parser objects.

The real templates come from [mjml-app](https://github.com/mjmlio/mjml-app/tree/815823cbd13aae72b0e9aa70d710ff03f56711c9) (three) and [gulp-mjml](https://github.com/mjmlio/gulp-mjml/tree/44ec51b1537087b87f2421a371c2d1e511fd0712) (one), both MIT licensed. The remaining 25 come from the [email template gallery](https://github.com/mjmlio/email-templates/tree/a7230b13086c1746524839768fe0bc15a897d960). We could not verify a redistribution licence for those templates. They are compared locally and are absent from this repository.

## Timing the formatting changes

Build the same `tools/testdata/comparison/bench/speed.go` against each version of the module. Feed both binaries the JSON lines from `node varied-html.cjs 777000111 5000`. The benchmark uses the first 300 valid documents per mode, two Go processors, one warmup and the median of five timed batches. The repeated layout uses an inline stylesheet and three compilations per batch. These are elapsed milliseconds per document on one shared Linux host.

| Output | Varied at 78f1711 | Varied at febbdaa | 100 sections at febbdaa | 200 sections | 400 sections |
| --- | ---: | ---: | ---: | ---: | ---: |
| Default | 0.757 | 0.918 | 6.42 | 11.66 | 21.17 |
| Beautify | 1.372 | 1.535 | 8.15 | 17.66 | 39.54 |
| Minify | 1.667 | 0.896 | 13.08 | 26.52 | 54.02 |

## Compatibility boundaries

- Go loads no JavaScript. For example, a .mjmlconfig that requires a component package needs an explicit Go registration. Use `Options.Components` or `Options.Presets` and pass configuration values to `Options`. A Go skeleton takes the rendered body. It cannot evaluate a Node module path.
- File metadata uses a virtual namespace so a template cannot authorize a directory. For example, a missing footer under `FilePath: "mail"` names `/mail/footer.mjml` in the diagnostic. A filesystem-based compiler reports its absolute host path. An application loader can also return its own error. The Go compiler stops at resource limits. A 5 MiB source exceeds its default 4 MiB limit.
- For CSS, use literal template delimiters such as `{%` and `%}`. JavaScript regular expressions in Juice plugins have no corresponding runtime in this package. The standalone Go mail inliner rejected both comparison samples with external font stylesheets. This compiler implements the inlining step directly.
- MJML delegates minification to htmlnano with cssnano and indentation to js-beautify. Go implements their MJML defaults and the switches in MinifyOptions. The legacy minifyCSS spelling and minifyCss map to MinifyCSS. A custom JavaScript plugin such as a function supplied in a cssnano preset must run outside the compiler.
- The CLI accepts one file or stdin. Use an external watcher for rebuilds and a shell loop for batches. The Rust package uses a different compiler. Output and validation can differ between languages.

## Ending components and template declarations

The full comparison runs 207 inputs from `endings.cjs` in three modes. All 621 outputs, diagnostics and failure messages matched MJML 5.4.1. The inputs include unfinished HTML tags and attributes, comments, processing instructions, doctypes, table cells and standalone CSS template declarations. The reference leaves an ending component empty when an unterminated quoted attribute consumes the remainder of the document.
