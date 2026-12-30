# Compiler

Compile trusted MJML in memory and choose how to report validation problems, resolve includes and format the resulting HTML.

## Rendering

Call `mjml.Compile(source, mjml.Options{})`. On success, read `HTML`, `Root` and `Issues` on the result. Soft validation collects diagnostics. Strict validation returns a `ValidationError`. Skip bypasses the validator. Set `ActualPath` for the file label in strict errors. An absent body fails rendering even in skip mode.

Use `Partials` or `Loader` for opt-in includes. See [Security](security.md). Use `Components` for custom renderers and head styles. A head style callback receives the final breakpoint. Set `Fonts` to an ordered slice to replace the built-in font list. An empty slice disables the defaults. The compiler emits stylesheet links without fetching them.

## Output

Set `DropComments` to discard ordinary MJML comments or `PrinterSupport` to add print rules. Carousels and hamburger menus use random IDs. Tests can supply `NewID`. Each ID in a real message should be unique.

CSS inside an inline style block uses Cascadia selectors and a Go implementation of the Juice cascade. Regular style blocks stay in the head. Set `JuiceOptions.PreserveImportant` to retain priority markers. Complex CSS, malformed HTML and JavaScript-specific Juice extensions can produce different output.

Minify takes precedence over Beautify. Use `MinifyOptions` for whitespace, CSS, empty attributes and comments. Enable `SanitizeStyles` to protect template expressions. Set `TemplateSyntax` to override the default brace and bracket pairs. Set `AllowMixedSyntax` to allow both declaration and block expressions. Formatting follows the MJML defaults in Go. Custom htmlnano plugins, cssnano presets and js-beautify settings cannot run in Go.

Node configuration files and JavaScript plugins are never loaded. Supply options and Go callbacks directly. A custom `Skeleton` replaces the default document around the rendered body.
