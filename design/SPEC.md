# MJML for Go

Go applications can compile trusted MJML email templates without running a browser or JavaScript process. The reference is the default preset of MJML 5.4.1. The comparison ledger records measured coverage.

## Parsing and diagnostics

Call `root, issues, err := mjml.Parse(source, mjml.Options{})`. An empty document fails. Each node records the original line, tag, attributes, children and literal content. Soft validation collects diagnostics in traversal order. Strict returns a ValidationError when there are diagnostics. Skip omits validation. Comments become raw nodes unless DropComments is set.

Supply `Options{Partials: map[string]string{"footer.mjml": footer}}` to resolve named fragments. Includes are ignored by default. Relative paths resolve inside the supplied namespace. No implicit file system or network access occurs. Loaders return errors to the caller. Limits cover input, nesting, elements, expanded includes and output. Nonpositive fields select defaults independently.

Each call owns its document and diagnostics. Concurrent calls may share read-only options if callbacks support concurrent use. Custom components declare their attributes, parents and whether their contents are literal.

## Scope

Templates may contain raw HTML. Escape interpolated data before compilation. Rendering provides no HTML sanitization, delivery guarantees or mailbox testing. Node configuration discovery and loading JavaScript extensions are outside the Go API.

## Rendering

Call `result, err := mjml.Compile(source, mjml.Options{})`. Read `result.HTML`, `result.Root` and `result.Issues`. A missing body is an error. The default HTML preserves whitespace and Outlook conditional blocks. A custom component can supply a Render function that receives a Context with the original node, resolved attributes, parent width and rendered children.

## Transactional mail and CLI

EmailTemplate.Render returns HTML and text together. The Laravel service compiles in FromTemplate or FromMJML. Its Mailable.Build only returns prepared fields because Laravel's Build signature cannot return an error. Application services hold read-only options. The CLI uses the same compiler and reads includes only from an explicit root.

See [parity.toml](parity.toml) for the MJML component and option inventory and [measurements](measurements.md) for the benchmark protocol.
