# Security

Use trusted templates and escape any dynamic values before inserting them into HTML, attributes or styles.

The parser keeps raw markup. Validation checks MJML structure and attribute values. It cannot determine whether a link, script or style is safe.

## Limits

Defaults allow 4 MiB of source across all documents, 50,000 elements, 128 levels of nesting, 256 includes and 16 nested includes. Each positive field of `Limits` overrides one default. Use `errors.Is(err, mjml.ErrLimit)` to identify a rejected document.

Include names resolve relative to the including document. Use `Options.Partials` for an in-memory collection. If you supply a loader, constrain reads to your own root and limit bytes before returning. Without partials or a loader the parser ignores includes.

See the [security policy](../SECURITY.md) for reporting instructions.
