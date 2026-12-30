# Security

Use trusted templates and escape any dynamic values before inserting them into HTML, attributes or styles.

The parser keeps raw markup. Validation checks MJML structure and attribute values. It cannot determine whether a link, script or style is safe.

## Limits

Defaults allow 4 MiB of source across all documents, 32 MiB of HTML, 50,000 elements, 128 levels of nesting, 256 includes and 16 nested includes. Each positive field of `Limits` overrides one default. Use `errors.Is(err, mjml.ErrLimit)` to identify a rejected document.

Include names resolve relative to the including document. Use `Options.Partials` for an in-memory collection. If you supply a loader, constrain reads to your own root and limit bytes before returning. Without partials or a loader the parser ignores includes.

See the [security policy](../SECURITY.md) for reporting instructions.

Set `FilePath` to a directory such as `mail` within the loader namespace. Use `IncludePath: []string{"shared"}` to also allow references such as `../shared/footer.mjml`. All names must stay under the loader root. The default directory is the namespace root. Use forward slashes.

A disallowed name produces the MJML denial comment. Set `FailOnDeniedInclude` to return an error instead. The CLI enables this option. Missing partials produce an include comment and a diagnostic under soft validation. Strict validation returns an error. Cycles and other loader failures return errors. Set `IgnoreIncludes` to disable an existing loader.
