# MJML for Go

Go applications can compile trusted MJML email templates without running a browser or JavaScript process. The reference is the default preset of MJML 5.4.1. The comparison ledger records measured coverage.

## Parsing and diagnostics

Call `root, issues, err := mjml.Parse(source, mjml.Options{})`. An empty document fails. Each node records the original line, tag, attributes, children and literal content. Soft validation collects diagnostics in traversal order. Strict returns a ValidationError when there are diagnostics. Skip omits validation. Comments become raw nodes unless DropComments is set.

Supply `Options{Partials: map[string]string{"footer.mjml": footer}}` to resolve named fragments. Includes are ignored by default. Relative paths resolve inside the supplied namespace. No implicit file system or network access occurs. Loaders return errors to the caller. Limits cover input, nesting, elements, expanded includes and output. Nonpositive fields select defaults independently.

Each call owns its document and diagnostics. Concurrent calls may share read-only options if callbacks support concurrent use. Custom components declare their attributes, parents and whether their contents are literal.

## Scope

Templates may contain raw HTML. Escape interpolated data before compilation. Rendering provides no HTML sanitization, delivery guarantees or mailbox testing. Node configuration discovery and loading JavaScript extensions are outside the Go API.
